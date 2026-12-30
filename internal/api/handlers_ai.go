package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"tally/internal/clock"
	"tally/internal/db"
)

type parsedChatResult struct {
	Action       string   `json:"action"` // "create" | "append_log"
	TargetItemID string   `json:"target_item_id,omitempty"`
	Kind         db.Kind  `json:"kind"`
	ColumnID     string   `json:"column_id"`
	Title        string   `json:"title"`
	Source       string   `json:"source,omitempty"`
	Priority     int      `json:"priority"`
	DueAt        string   `json:"due_at,omitempty"`
	Person       string   `json:"person,omitempty"`
	WaitingOn    string   `json:"waiting_on,omitempty"`
	ParentID     string   `json:"parent_id,omitempty"`
	Markdown     string   `json:"markdown"`
	LogText      string   `json:"log_text,omitempty"`
	Refs         []db.Ref `json:"refs"`
	Tags         []string `json:"tags,omitempty"`
	UsedLLM      bool     `json:"used_llm"`
	Model        string   `json:"model,omitempty"`
	Warning      string   `json:"warning,omitempty"`
}

var (
	reWeChatHeader  = regexp.MustCompile(`^.{1,40}\s+\d{4}[-/]\d{1,2}[-/]\d{1,2}\s+\d{1,2}:\d{2}(?::\d{2})?$`)
	rePureTimestamp = regexp.MustCompile(`^\d{4}[-/]\d{1,2}[-/]\d{1,2}\s+\d{1,2}:\d{2}(?::\d{2})?$`)
	reWeChatNoise   = regexp.MustCompile(`^(\[?(图片|表情|语音|视频|动画表情|撤回了一条消息)\]?|收到|好的|嗯|ok|OK|谢谢|辛苦了|明白)[！!。.~～]*$`)
	reBracketSource = regexp.MustCompile(`【([^】]{2,24})】`)
	reFactorySource = regexp.MustCompile(`([\p{Han}A-Za-z0-9]{2,12}(?:厂|产线|车间|客户|公司|项目组))`)
	reExactDue      = regexp.MustCompile(`(\d{4}[-/]\d{1,2}[-/]\d{1,2})(?:\s+(\d{1,2}:\d{2}))?`)
	reRelTime       = regexp.MustCompile(`(今天|明天|后天)\s*(?:上午|下午|晚上)?\s*(\d{1,2})[:：点](\d{2})?`)
)

func (s *Server) llmHTTPClient() *http.Client {
	if s.LLMHTTPClient != nil {
		return s.LLMHTTPClient
	}
	return &http.Client{Timeout: 35 * time.Second}
}

func llmChatCompletionsURL(baseURL string) string {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		u = "https://api.openai.com/v1"
	}
	if strings.HasSuffix(u, "/chat/completions") {
		return u
	}
	return u + "/chat/completions"
}

func (s *Server) handleAITest(w http.ResponseWriter, r *http.Request) {
	cfg, err := db.LoadAppSettings(s.DB)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	llmCfg := cfg.LLM
	if r.ContentLength > 0 {
		var draft db.LLMConfig
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&draft); err == nil {
			if strings.TrimSpace(draft.BaseURL) != "" {
				llmCfg.BaseURL = strings.TrimSpace(draft.BaseURL)
			}
			if strings.TrimSpace(draft.APIKey) != "" {
				llmCfg.APIKey = strings.TrimSpace(draft.APIKey)
			}
			if strings.TrimSpace(draft.Model) != "" {
				llmCfg.Model = strings.TrimSpace(draft.Model)
			}
		}
	}
	if strings.TrimSpace(llmCfg.BaseURL) == "" || strings.TrimSpace(llmCfg.APIKey) == "" || strings.TrimSpace(llmCfg.Model) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "请先填写 Base URL、API Key 和模型名称"})
		return
	}

	start := time.Now()
	reply, err := s.callOpenAICompatible(r.Context(), llmCfg,
		"You are a connectivity test. Reply with OK.",
		"ping",
		16,
	)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"model":      llmCfg.Model,
		"reply":      truncate(strings.TrimSpace(reply), 60),
		"latency_ms": time.Since(start).Milliseconds(),
	})
}

func (s *Server) handleAIParseChat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
		Mode string `json:"mode"` // "auto" | "rules" | "llm"
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	rawText := strings.TrimSpace(body.Text)
	if rawText == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请先粘贴聊天记录或文本内容"})
		return
	}

	cols, err := s.listColumns()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	items, err := s.listItems()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	cfg, _ := db.LoadAppSettings(s.DB)
	now := s.now()

	mode := strings.ToLower(strings.TrimSpace(body.Mode))
	if mode == "" {
		mode = "auto"
	}

	fallback := parseChatByRules(rawText, cols, now)

	if mode == "rules" || !cfg.HasLLMConfigured() {
		if mode == "llm" && !cfg.HasLLMConfigured() {
			fallback.Warning = "尚未在「设置 → AI 与快捷导入」启用并配置模型，已使用本地规则整理。"
		}
		writeJSON(w, http.StatusOK, fallback)
		return
	}

	parsed, err := s.parseChatWithLLM(r.Context(), cfg.LLM, rawText, cols, items, now, fallback)
	if err != nil {
		fallback.Warning = "AI 整理失败，已自动降级为本地规则：" + truncate(err.Error(), 140)
		writeJSON(w, http.StatusOK, fallback)
		return
	}
	writeJSON(w, http.StatusOK, parsed)
}

func (s *Server) callOpenAICompatible(ctx context.Context, llm db.LLMConfig, systemPrompt, userPrompt string, maxTokens int) (string, error) {
	endpoint := llmChatCompletionsURL(llm.BaseURL)
	payload := map[string]any{
		"model":       strings.TrimSpace(llm.Model),
		"temperature": 0.2,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	if maxTokens > 0 {
		payload["max_tokens"] = maxTokens
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(llm.APIKey))

	resp, err := s.llmHTTPClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("请求模型接口失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(respBytes, &errResp) == nil && strings.TrimSpace(errResp.Error.Message) != "" {
			return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, errResp.Error.Message)
		}
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(strings.TrimSpace(string(respBytes)), 180))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", fmt.Errorf("解析模型响应失败: %w", err)
	}
	if len(chatResp.Choices) == 0 || strings.TrimSpace(chatResp.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("模型返回空内容")
	}
	return chatResp.Choices[0].Message.Content, nil
}

func (s *Server) parseChatWithLLM(
	ctx context.Context,
	llm db.LLMConfig,
	rawText string,
	cols []db.Column,
	items []db.Item,
	now time.Time,
	fallback parsedChatResult,
) (parsedChatResult, error) {
	colLines := make([]string, 0, len(cols))
	colIDs := map[string]bool{}
	archiveCols := map[string]bool{}
	for _, c := range cols {
		colIDs[c.ID] = true
		if c.IsArchive {
			archiveCols[c.ID] = true
			continue
		}
		colLines = append(colLines, fmt.Sprintf("- %s: %s", c.ID, c.Name))
	}

	itemLines := make([]string, 0, 32)
	activeItemIDs := map[string]bool{}
	activeProjects := map[string]bool{}
	for _, it := range items {
		if archiveCols[it.ColumnID] {
			continue
		}
		activeItemIDs[it.ID] = true
		if it.Kind == db.KindProject {
			activeProjects[it.ID] = true
		}
		if len(itemLines) < 35 {
			extra := ""
			if it.Source != "" {
				extra = " [来源:" + it.Source + "]"
			}
			itemLines = append(itemLines, fmt.Sprintf("- %s (%s): %s%s", it.ID, it.Kind, truncate(it.Title, 50), extra))
		}
	}

	var sys strings.Builder
	sys.WriteString("你是 Tally 个人工作控制面的整理秘书。请将用户粘贴的微信聊天记录/语音转文字/零碎备忘整理为严格的 JSON 对象（不要输出任何 Markdown 代码块以外的解释文字）。\n\n")
	sys.WriteString("当前时间: " + clock.FormatTime(now) + " (" + now.Weekday().String() + ")\n")
	sys.WriteString("可用非归档列:\n" + strings.Join(colLines, "\n") + "\n")
	if len(itemLines) > 0 {
		sys.WriteString("当前活跃卡片（用于判断是否关联 parent_id 或追加进展 append_log）:\n" + strings.Join(itemLines, "\n") + "\n")
	}
	sys.WriteString(`
JSON 字段规范:
{
  "action": "create" 或 "append_log"（仅当内容明显是上面某张活跃卡片的后续进展/客户回复时选 append_log，否则选 create）,
  "target_item_id": "若 action 为 append_log，填匹配的卡片 ID，否则空字符串",
  "kind": "quick"（琐事/催办/定时发消息）| "issue"（客户/工厂现场问题/故障反馈）| "project"（跨天推进项目）,
  "column_id": "从可用列 ID 中选最合适的一个",
  "title": "精炼明确的中文标题（<= 45字）",
  "source": "客户/工厂/产线来源（如华东A厂，无则空）",
  "priority": 1到4的整数（1低 2中 3高 4紧急）,
  "due_at": "若提到明确或相对截止/提醒时间，换算为 YYYY-MM-DD HH:MM，无则空",
  "person": "涉及对接人/催办对象，无则空",
  "waiting_on": "若正在等待某人回复/发资料，写等谁，无则空",
  "parent_id": "若属于上面某个 active project 的子事项，填其 ID，否则空",
  "markdown": "结构化正文：提炼关键背景/现象，用 - [ ] 列出具体待办，必要时保留关键客户原话摘录",
  "log_text": "若 action 为 append_log，写 1-2 句清晰的进展摘要",
  "tags": ["最多3个简短标签"],
  "refs": [{"type": "url|obsidian|path|gitlab|github|pingcode|drive", "label": "简短标题", "uri": "完整链接或路径"}]
}
`)
	if strings.TrimSpace(llm.CustomPrompt) != "" {
		sys.WriteString("\n用户自定义整理规则（优先遵守）:\n" + strings.TrimSpace(llm.CustomPrompt) + "\n")
	}

	reply, err := s.callOpenAICompatible(ctx, llm, sys.String(), truncate(rawText, 12000), 1200)
	if err != nil {
		return parsedChatResult{}, err
	}

	jsonStr := extractJSONBlock(reply)
	var out parsedChatResult
	if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
		return parsedChatResult{}, fmt.Errorf("模型未返回有效 JSON: %w", err)
	}

	// Sanitize and fill defaults from fallback
	if out.Action != "append_log" || !activeItemIDs[out.TargetItemID] {
		out.Action = "create"
		out.TargetItemID = ""
	}
	if out.Kind != db.KindQuick && out.Kind != db.KindIssue && out.Kind != db.KindProject {
		out.Kind = fallback.Kind
	}
	if !colIDs[out.ColumnID] || archiveCols[out.ColumnID] {
		out.ColumnID = defaultColForKind(out.Kind, cols)
	}
	if strings.TrimSpace(out.Title) == "" {
		out.Title = fallback.Title
	}
	out.Title = truncate(strings.TrimSpace(out.Title), 160)
	out.Source = truncate(strings.TrimSpace(out.Source), 80)
	out.Person = truncate(strings.TrimSpace(out.Person), 60)
	out.WaitingOn = truncate(strings.TrimSpace(out.WaitingOn), 80)
	out.DueAt = strings.TrimSpace(out.DueAt)
	if out.DueAt != "" {
		if norm, err := clock.NormalizeDueAt(out.DueAt, s.loc()); err == nil {
			out.DueAt = norm
		} else {
			out.DueAt = fallback.DueAt
		}
	}
	if out.Priority < 1 || out.Priority > 4 {
		out.Priority = fallback.Priority
	}
	if out.ParentID != "" && !activeProjects[out.ParentID] {
		out.ParentID = ""
	}
	if out.Kind == db.KindProject {
		out.ParentID = ""
	}
	out.Markdown = strings.TrimSpace(out.Markdown)
	if out.Markdown == "" {
		out.Markdown = fallback.Markdown
	}
	if out.Action == "append_log" && strings.TrimSpace(out.LogText) == "" {
		out.LogText = out.Title
	}

	// Merge regex-extracted refs with LLM refs so no URL is lost.
	mergedRefs := make([]db.Ref, 0, len(out.Refs)+len(fallback.Refs))
	seenURI := map[string]bool{}
	for _, rf := range out.Refs {
		uri := strings.TrimSpace(rf.URI)
		if uri == "" || seenURI[uri] {
			continue
		}
		seenURI[uri] = true
		if strings.TrimSpace(rf.Type) == "" {
			rf.Type = inferRefType(uri)
		}
		if strings.TrimSpace(rf.Label) == "" {
			rf.Label = inferRefLabel(uri)
		}
		mergedRefs = append(mergedRefs, db.Ref{
			Type:  truncate(strings.TrimSpace(rf.Type), 24),
			Label: truncate(strings.TrimSpace(rf.Label), 60),
			URI:   truncate(uri, 1000),
		})
	}
	for _, rf := range fallback.Refs {
		if seenURI[rf.URI] {
			continue
		}
		seenURI[rf.URI] = true
		mergedRefs = append(mergedRefs, rf)
	}
	out.Refs = mergedRefs
	out.UsedLLM = true
	out.Model = llm.Model
	return out, nil
}

func extractJSONBlock(raw string) string {
	s := strings.TrimSpace(raw)
	if idx := strings.Index(s, "```"); idx >= 0 {
		rest := s[idx+3:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		}
		if end := strings.Index(rest, "```"); end >= 0 {
			s = strings.TrimSpace(rest[:end])
		}
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func parseChatByRules(rawText string, cols []db.Column, now time.Time) parsedChatResult {
	lines := strings.Split(strings.ReplaceAll(rawText, "\r\n", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		if reWeChatHeader.MatchString(l) || rePureTimestamp.MatchString(l) || reWeChatNoise.MatchString(l) {
			continue
		}
		cleaned = append(cleaned, l)
	}
	if len(cleaned) == 0 {
		cleaned = []string{strings.TrimSpace(rawText)}
	}

	fullClean := strings.Join(cleaned, "\n")
	lower := strings.ToLower(fullClean)

	kind := db.KindQuick
	issueKeywords := []string{"故障", "报错", "异常", "断网", "断连", "停线", "现场", "排查", "客户反馈", "问题", "死机", "卡顿", "日志", "bug", "error"}
	projectKeywords := []string{"项目", "排期", "联调", "方案", "需求", "里程碑", "版本规划"}
	for _, kw := range issueKeywords {
		if strings.Contains(lower, kw) {
			kind = db.KindIssue
			break
		}
	}
	if kind == db.KindQuick {
		for _, kw := range projectKeywords {
			if strings.Contains(lower, kw) {
				kind = db.KindProject
				break
			}
		}
	}

	priority := 2
	for _, kw := range []string{"紧急", "停线", "立刻", "马上", "严重", "崩了", "生产事故"} {
		if strings.Contains(lower, kw) {
			priority = 4
			break
		}
	}
	if priority == 2 {
		for _, kw := range []string{"尽快", "今天", "催", "重要", "故障", "报错", "异常"} {
			if strings.Contains(lower, kw) {
				priority = 3
				break
			}
		}
	}

	source := ""
	if m := reBracketSource.FindStringSubmatch(fullClean); len(m) > 1 {
		source = strings.TrimSpace(m[1])
	} else if m := reFactorySource.FindStringSubmatch(fullClean); len(m) > 1 {
		source = strings.TrimSpace(m[1])
	}

	dueAt := extractRuleDueAt(fullClean, now)
	refs := extractRefsFromText(rawText)

	title := cleaned[0]
	title = strings.TrimLeft(title, "-*•[]() ")
	if reExtractLink.MatchString(title) && len(cleaned) > 1 {
		title = cleaned[1]
	}
	title = truncate(title, 48)

	var md strings.Builder
	if len(cleaned) > 1 {
		md.WriteString("### 聊天摘要\n")
		for _, l := range cleaned {
			md.WriteString("- " + l + "\n")
		}
	} else {
		md.WriteString(fullClean)
	}

	return parsedChatResult{
		Action:   "create",
		Kind:     kind,
		ColumnID: defaultColForKind(kind, cols),
		Title:    title,
		Source:   source,
		Priority: priority,
		DueAt:    dueAt,
		Markdown: strings.TrimSpace(md.String()),
		Refs:     refs,
		UsedLLM:  false,
	}
}

func extractRuleDueAt(text string, now time.Time) string {
	if m := reExactDue.FindStringSubmatch(text); len(m) > 1 {
		datePart := strings.ReplaceAll(m[1], "/", "-")
		timePart := "09:00"
		if len(m) > 2 && m[2] != "" {
			timePart = m[2]
		}
		if norm, err := clock.NormalizeDueAt(datePart+" "+timePart, now.Location()); err == nil {
			return norm
		}
	}
	if m := reRelTime.FindStringSubmatch(text); len(m) > 2 {
		dayOffset := 0
		switch m[1] {
		case "明天":
			dayOffset = 1
		case "后天":
			dayOffset = 2
		}
		var hh, mm int
		_, _ = fmt.Sscanf(m[2], "%d", &hh)
		if len(m) > 3 && m[3] != "" {
			_, _ = fmt.Sscanf(m[3], "%d", &mm)
		}
		if hh >= 0 && hh <= 23 && mm >= 0 && mm <= 59 {
			target := now.AddDate(0, 0, dayOffset)
			t := time.Date(target.Year(), target.Month(), target.Day(), hh, mm, 0, 0, now.Location())
			return clock.FormatTime(t)
		}
	}
	return ""
}

func defaultColForKind(kind db.Kind, cols []db.Column) string {
	want := "inbox"
	switch kind {
	case db.KindIssue:
		want = "issues"
	case db.KindProject:
		want = "doing"
	}
	for _, c := range cols {
		if c.ID == want && !c.IsArchive {
			return c.ID
		}
	}
	for _, c := range cols {
		if !c.IsArchive && !c.IsFuture {
			return c.ID
		}
	}
	if len(cols) > 0 {
		return cols[0].ID
	}
	return "inbox"
}

func extractRefsFromText(text string) []db.Ref {
	matches := reExtractLink.FindAllString(text, -1)
	refs := make([]db.Ref, 0, len(matches))
	seen := map[string]bool{}
	for _, raw := range matches {
		u := strings.TrimRight(strings.TrimSpace(raw), ".,;!?，。；！？）)]")
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		refs = append(refs, db.Ref{
			Type:  inferRefType(u),
			Label: inferRefLabel(u),
			URI:   truncate(u, 1000),
		})
	}
	return refs
}

func inferRefType(uri string) string {
	low := strings.ToLower(strings.TrimSpace(uri))
	switch {
	case strings.HasPrefix(low, "obsidian://"):
		return "obsidian"
	case strings.HasPrefix(low, "path:"):
		return "path"
	case strings.Contains(low, "github.com"):
		return "github"
	case strings.Contains(low, "gitlab"):
		return "gitlab"
	case strings.Contains(low, "pingcode"):
		return "pingcode"
	case strings.Contains(low, "onedrive") || strings.Contains(low, "sharepoint") || strings.Contains(low, "weiyun") || strings.Contains(low, "alipan") || strings.Contains(low, "aliyundrive") || strings.Contains(low, "pan.baidu"):
		return "drive"
	default:
		return "url"
	}
}

func inferRefLabel(uri string) string {
	low := strings.ToLower(strings.TrimSpace(uri))
	switch {
	case strings.HasPrefix(low, "obsidian://"):
		return "Obsidian 笔记"
	case strings.HasPrefix(low, "path:"):
		return "本地路径"
	case strings.Contains(low, "github.com"):
		return "GitHub 链接"
	case strings.Contains(low, "gitlab"):
		return "GitLab 链接"
	case strings.Contains(low, "pingcode"):
		return "PingCode 链接"
	case strings.Contains(low, "onedrive") || strings.Contains(low, "sharepoint") || strings.Contains(low, "weiyun") || strings.Contains(low, "alipan") || strings.Contains(low, "aliyundrive") || strings.Contains(low, "pan.baidu"):
		return "网盘资料"
	default:
		return "外部链接"
	}
}

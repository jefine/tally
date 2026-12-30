package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"tally/internal/clock"
	"tally/internal/db"
	"tally/internal/notify"
)

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := db.LoadAppSettings(s.DB)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var cfg db.AppSettings
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.Telegram.BotToken = strings.TrimSpace(cfg.Telegram.BotToken)
	cfg.Telegram.ChatID = strings.TrimSpace(cfg.Telegram.ChatID)
	cfg.Telegram.APIBase = strings.TrimSpace(cfg.Telegram.APIBase)
	if cfg.Telegram.APIBase == "" {
		cfg.Telegram.APIBase = "https://api.telegram.org"
	}
	cfg.WeCom.WebhookURL = strings.TrimSpace(cfg.WeCom.WebhookURL)
	cfg.DingTalk.WebhookURL = strings.TrimSpace(cfg.DingTalk.WebhookURL)
	cfg.DingTalk.Secret = strings.TrimSpace(cfg.DingTalk.Secret)
	cfg.GenericWebhook.URL = strings.TrimSpace(cfg.GenericWebhook.URL)
	cfg.LLM.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.LLM.BaseURL), "/")
	if cfg.LLM.BaseURL == "" {
		cfg.LLM.BaseURL = "https://api.openai.com/v1"
	}
	cfg.LLM.APIKey = strings.TrimSpace(cfg.LLM.APIKey)
	cfg.LLM.Model = strings.TrimSpace(cfg.LLM.Model)
	cfg.LLM.CustomPrompt = strings.TrimSpace(cfg.LLM.CustomPrompt)

	cfg.BriefingTime = strings.TrimSpace(cfg.BriefingTime)
	if cfg.BriefingTime == "" {
		cfg.BriefingTime = "08:45"
	}
	if cfg.StaleDaysIssue < 0 {
		cfg.StaleDaysIssue = 0
	}
	if cfg.StaleDaysWaiting < 0 {
		cfg.StaleDaysWaiting = 0
	}
	if cfg.StaleDaysProject < 0 {
		cfg.StaleDaysProject = 0
	}

	rules := make([]db.CustomRefRule, 0, len(cfg.CustomRefRules))
	for _, rule := range cfg.CustomRefRules {
		match := strings.TrimSpace(rule.Match)
		name := strings.TrimSpace(rule.Name)
		if match == "" || name == "" {
			continue
		}
		id := strings.TrimSpace(rule.ID)
		if id == "" {
			id = "rule_" + randHex(3)
		}
		icon := strings.TrimSpace(rule.Icon)
		if icon == "" {
			icon = "link"
		}
		rules = append(rules, db.CustomRefRule{
			ID:    id,
			Name:  truncate(name, 30),
			Match: truncate(match, 120),
			Icon:  truncate(icon, 24),
		})
	}
	cfg.CustomRefRules = rules

	if err := db.SaveAppSettings(s.DB, cfg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": cfg})
}

func (s *Server) handleTestNotify(w http.ResponseWriter, r *http.Request) {
	cfg, err := db.LoadAppSettings(s.DB)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	// Optionally accept unsaved draft settings in the request body so users can test before saving.
	if r.ContentLength > 0 {
		var draft db.AppSettings
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&draft); err == nil {
			if draft.HasAnyChannelEnabled() {
				cfg = draft
			}
		}
	}
	if !cfg.HasAnyChannelEnabled() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请先至少启用并填写一个推送渠道"})
		return
	}
	disp := s.Dispatcher
	if disp == nil {
		disp = notify.NewDispatcher()
	}
	ts := clock.FormatTime(s.now())
	results := disp.SendAll(r.Context(), cfg, notify.Message{
		Event:     "test",
		Title:     "Tally 推送测试",
		Text:      fmt.Sprintf("连接正常（时区 %s，时间 %s）。到期提醒与每日早报将通过此渠道送达。", s.loc().String(), ts),
		URL:       strings.TrimRight(cfg.BaseURL, "/"),
		Timestamp: ts,
	})
	allOK := len(results) > 0
	for _, res := range results {
		if !res.OK {
			allOK = false
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": allOK, "results": results})
}

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	dir := s.BackupDir
	if dir == "" {
		dir = "./backups"
	}
	files, err := db.ListBackups(dir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	lastDate, _, _ := db.GetSetting(s.DB, "last_backup_date")
	writeJSON(w, http.StatusOK, map[string]any{
		"dir":              dir,
		"keep":             s.BackupKeep,
		"last_backup_date": lastDate,
		"files":            files,
	})
}

func (s *Server) handleRunBackup(w http.ResponseWriter, r *http.Request) {
	dir := s.BackupDir
	if dir == "" {
		dir = "./backups"
	}
	name, err := db.RunHotBackup(s.DB, dir, s.BackupKeep, s.now())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = db.SetSetting(s.DB, "last_backup_date", clock.FormatDate(s.now()))
	files, _ := db.ListBackups(dir)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "file": name, "files": files})
}

func (s *Server) handleExportJSON(w http.ResponseWriter, r *http.Request) {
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
	now := s.now()
	cfg, _ := db.LoadAppSettings(s.DB)
	annotateItems(items, cols, cfg, now)

	// Scrub notification tokens? Keep only non-secret operational settings in export, or clear tokens for safety.
	export := map[string]any{
		"exported_at": clock.FormatTime(now),
		"timezone":    s.loc().String(),
		"columns":     cols,
		"items":       items,
	}
	filename := fmt.Sprintf("tally-export-%s.json", clock.FormatDate(now))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(export)
}

func (s *Server) handleExportMarkdown(w http.ResponseWriter, r *http.Request) {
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
	now := s.now()
	var b strings.Builder
	fmt.Fprintf(&b, "# Tally 导出总账本 (%s)\n\n", clock.FormatTime(now))
	byCol := map[string][]db.Item{}
	for _, it := range items {
		byCol[it.ColumnID] = append(byCol[it.ColumnID], it)
	}
	for _, col := range cols {
		fmt.Fprintf(&b, "## %s\n\n", col.Name)
		list := byCol[col.ID]
		if len(list) == 0 {
			b.WriteString("_空_\n\n")
			continue
		}
		for _, it := range list {
			fmt.Fprintf(&b, "### [%s] %s (`%s`)\n\n", it.ID, it.Title, it.Kind)
			var meta []string
			if it.Source != "" {
				meta = append(meta, "来源: "+it.Source)
			}
			if it.ParentID != "" {
				meta = append(meta, "所属项目: "+it.ParentID)
			}
			if it.Person != "" {
				meta = append(meta, "对象: "+it.Person)
			}
			if it.WaitingOn != "" {
				meta = append(meta, "等待: "+it.WaitingOn)
			}
			if it.DueAt != "" {
				meta = append(meta, "计划时间: "+it.DueAt)
			} else if it.Due != "" {
				meta = append(meta, "时间: "+it.Due)
			}
			if it.Repeat != "" {
				meta = append(meta, "重复: "+it.Repeat)
			}
			if len(it.Tags) > 0 {
				meta = append(meta, "标签: "+strings.Join(it.Tags, ", "))
			}
			if len(meta) > 0 {
				fmt.Fprintf(&b, "> %s\n\n", strings.Join(meta, " · "))
			}
			if strings.TrimSpace(it.Resolution) != "" {
				fmt.Fprintf(&b, "**最终解决方案**：%s\n\n", strings.TrimSpace(it.Resolution))
			}
			if strings.TrimSpace(it.Markdown) != "" {
				fmt.Fprintf(&b, "%s\n\n", strings.TrimSpace(it.Markdown))
			}
			if len(it.Refs) > 0 {
				b.WriteString("**外部指针 (refs)**：\n")
				for _, rf := range it.Refs {
					fmt.Fprintf(&b, "- [%s] %s: `%s`\n", rf.Type, rf.Label, rf.URI)
				}
				b.WriteString("\n")
			}
			if len(it.Logs) > 0 {
				b.WriteString("**时间轴日志**：\n")
				for _, lg := range it.Logs {
					ev := ""
					if lg.Evidence != "" {
						ev = fmt.Sprintf(" (`%s`)", lg.Evidence)
					}
					fmt.Fprintf(&b, "- `%s` [%s] %s%s\n", lg.CreatedAt, lg.Actor, lg.Text, ev)
				}
				b.WriteString("\n")
			}
		}
	}
	filename := fmt.Sprintf("tally-export-%s.md", clock.FormatDate(now))
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write([]byte(b.String()))
}

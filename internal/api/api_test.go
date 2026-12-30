package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tally/internal/auth"
	"tally/internal/clock"
	"tally/internal/db"
)

func setupTestAPI(t *testing.T, now time.Time) (*Server, http.Handler, string) {
	t.Helper()
	dir := t.TempDir()
	loc := clock.LoadLocation("Asia/Shanghai")
	conn, err := db.Open(filepath.Join(dir, "tally.db"), loc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	limiter := auth.NewRateLimiter(5, 15*time.Minute)
	agentTok := "tally_test_agent_token"
	authCfg := AuthConfig{
		DB:          conn,
		AgentToken:  agentTok,
		RateLimiter: limiter,
		NowFunc:     func() time.Time { return now },
	}
	srv := &Server{
		DB:          conn,
		Loc:         loc,
		AuthCfg:     authCfg,
		BackupDir:   filepath.Join(dir, "backups"),
		BackupKeep:  7,
		RateLimiter: limiter,
		NowFunc:     func() time.Time { return now },
	}
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)
	return srv, GuardMiddleware(authCfg, mux), agentTok
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestColumnsItemsParentSyncRecurrenceStaleAndSearch(t *testing.T) {
	loc := clock.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, loc)
	_, h, _ := setupTestAPI(t, now)

	// 1. Dynamic column create, rename, move, delete
	rec := doJSON(t, h, "POST", "/api/columns", map[string]any{"id": "qa_col", "name": "待验证"}, nil)
	if rec.Code != 201 {
		t.Fatalf("create col: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, h, "PATCH", "/api/columns/qa_col", map[string]any{"name": "等工厂验证"}, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "等工厂验证") {
		t.Fatalf("rename col: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, h, "DELETE", "/api/columns/qa_col", nil, nil)
	if rec.Code != 200 {
		t.Fatalf("delete col: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Strict 1-level parent linkage validation
	rec = doJSON(t, h, "POST", "/api/items", map[string]any{
		"kind": "project", "title": "Nested project", "parent_id": "T-103",
	}, nil)
	if rec.Code != 400 {
		t.Fatalf("expected project parent_id rejected, got %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, h, "POST", "/api/items", map[string]any{
		"kind": "quick", "title": "Invalid parent", "parent_id": "T-101",
	}, nil)
	if rec.Code != 400 {
		t.Fatalf("expected non-project parent_id rejected, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. Issue archive auto-writes parent project sync log
	rec = doJSON(t, h, "PATCH", "/api/items/T-102", map[string]any{
		"column_id": "done", "resolution": "更换 AP 固件解决漫游丢包",
	}, nil)
	if rec.Code != 200 {
		t.Fatalf("archive T-102: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, h, "GET", "/api/items/T-103", nil, nil)
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "关联项 T-102（现场问题）已归档") || !strings.Contains(rec.Body.String(), "更换 AP 固件解决漫游丢包") {
		t.Fatalf("expected automatic parent sync log on T-103, got: %s", rec.Body.String())
	}

	// 4. Stale detection + Future due_at suppression
	rec = doJSON(t, h, "POST", "/api/items", map[string]any{
		"kind": "issue", "title": "十天后回访的现场问题", "source": "测试厂",
	}, nil)
	var created struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	// Backdate updated_at by 5 days (should trigger stale without future due_at)
	rec = doJSON(t, h, "GET", "/api/board", nil, nil)
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	// Backdate directly via helper server isn't exposed; use a quick issue via setup helper in next block.
	// Here let's verify T-102 wouldn't be stale if moved back & given future due_at, and instead verify via global DB below.
	_ = created

	// 5. Repeating quick item completion rolls forward and clears reminded_at
	rec = doJSON(t, h, "POST", "/api/items", map[string]any{
		"kind": "quick", "title": "每周五发周报", "due_at": "2026-12-25 16:00", "repeat": "weekly",
	}, nil)
	if rec.Code != 201 {
		t.Fatalf("create recurring: %d %s", rec.Code, rec.Body.String())
	}
	var recItem struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rec.Body.Bytes(), &recItem)
	rec = doJSON(t, h, "POST", "/api/items/"+recItem.ID+"/complete", nil, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"mode":"recurred"`) || !strings.Contains(rec.Body.String(), `"next_due_at":"2027-01-01 16:00"`) {
		t.Fatalf("complete recurring unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// 6. Global search matches archived issue resolution (苏州B厂 seed T-104)
	rec = doJSON(t, h, "GET", "/api/items?q=心跳超时由", nil, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "T-104") || !strings.Contains(rec.Body.String(), "苏州B厂") {
		t.Fatalf("expected global search to match archived T-104 resolution, got: %s", rec.Body.String())
	}
}

func TestStaleFutureDueSuppression(t *testing.T) {
	loc := clock.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, loc)
	srv, h, _ := setupTestAPI(t, now)

	// Insert an issue updated 5 days ago with NO due_at -> MUST be stale (default issue stale threshold = 2 days).
	_, err := srv.DB.Exec(
		`INSERT INTO items (id, column_id, kind, parent_id, title, markdown, source, resolution, due, due_at, reminded_at, repeat, person, waiting_on, refs_json, tags_json, created_by, needs_review, created_at, updated_at)
		 VALUES
		 ('T-501', 'issues', 'issue', '', '未排期停滞问题', '', 'A厂', '', '', '', '', '', '', '', '[]', '[]', 'human', 0, '2026-12-20 10:00', '2026-12-21 10:00'),
		 ('T-502', 'issues', 'issue', '', '已排期十天后回访', '', 'B厂', '', '2027-01-05 10:00', '2027-01-05 10:00', '', '', '', '', '[]', '[]', 'human', 0, '2026-12-20 10:00', '2026-12-21 10:00')`,
	)
	if err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, h, "GET", "/api/items/T-501", nil, nil)
	var i1 db.Item
	_ = json.Unmarshal(rec.Body.Bytes(), &i1)
	if !i1.IsStale || i1.StaleDays < 5 {
		t.Fatalf("expected T-501 to be stale >= 5 days, got is_stale=%v days=%d", i1.IsStale, i1.StaleDays)
	}

	rec = doJSON(t, h, "GET", "/api/items/T-502", nil, nil)
	var i2 db.Item
	_ = json.Unmarshal(rec.Body.Bytes(), &i2)
	if i2.IsStale {
		t.Fatalf("expected T-502 with future due_at to suppress stale alert, got is_stale=true")
	}

	// Changing due_at must reset reminded_at.
	_, _ = srv.DB.Exec("UPDATE items SET reminded_at = '2026-12-25 10:00' WHERE id = 'T-502'")
	doJSON(t, h, "PATCH", "/api/items/T-502", map[string]any{"due_at": "2027-01-06 10:00"}, nil)
	var rem string
	_ = srv.DB.QueryRow("SELECT reminded_at FROM items WHERE id = 'T-502'").Scan(&rem)
	if rem != "" {
		t.Fatalf("expected reminded_at cleared when due_at changed, got %q", rem)
	}
}

func TestAIGuardrailsAndStagingInbox(t *testing.T) {
	loc := clock.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, loc)
	_, h, tok := setupTestAPI(t, now)
	ai := map[string]string{"Authorization": "Bearer " + tok}

	// Invalid token rejected
	if rec := doJSON(t, h, "GET", "/api/briefing", nil, map[string]string{"Authorization": "Bearer bad"}); rec.Code != 401 {
		t.Fatalf("expected 401 for bad bearer token, got %d", rec.Code)
	}

	// Forbidden endpoints for AI
	checks := []struct{ method, path string; body any }{
		{"DELETE", "/api/items/T-101", nil},
		{"POST", "/api/columns", map[string]any{"name": "Hack"}},
		{"PATCH", "/api/columns/inbox", map[string]any{"name": "Hack"}},
		{"GET", "/api/settings", nil},
		{"PUT", "/api/settings", map[string]any{}},
		{"POST", "/api/notify/test", nil},
		{"POST", "/api/backup", nil},
		{"GET", "/api/update/check", nil},
		{"POST", "/api/update/apply", nil},
		{"GET", "/api/auth/sessions", nil},
		{"PATCH", "/api/items/T-103", map[string]any{"title": "Overwrite"}},
		{"PATCH", "/api/items/T-103", map[string]any{"markdown": "Overwrite"}},
		{"PATCH", "/api/items/T-103", map[string]any{"kind": "quick"}},
		{"PATCH", "/api/items/T-102", map[string]any{"resolution": "Fake"}},
		{"PATCH", "/api/items/T-101", map[string]any{"parent_id": ""}},
		{"PATCH", "/api/items/T-101", map[string]any{"needs_review": false}},
		{"PATCH", "/api/items/T-101", map[string]any{"priority": 4}},
		{"PATCH", "/api/items/T-101", map[string]any{"position": 100}},
		{"POST", "/api/items/reorder", map[string]any{"column_id": "inbox", "item_ids": []string{"T-101"}}},
		{"PATCH", "/api/items/T-103/refs/0", map[string]any{"label": "Hijack", "uri": "https://evil.example"}},
		{"PATCH", "/api/items/T-101", map[string]any{"column_id": "done"}}, // quick archive forbidden
		{"PATCH", "/api/items/T-102", map[string]any{"column_id": "done"}}, // unresolved issue archive forbidden
		{"POST", "/api/items", map[string]any{"title": "InDone", "column_id": "done"}},
	}
	for _, c := range checks {
		rec := doJSON(t, h, c.method, c.path, c.body, ai)
		if rec.Code != 403 {
			t.Fatalf("expected 403 for AI %s %s, got %d: %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}

	// AI create forces needs_review=true
	rec := doJSON(t, h, "POST", "/api/items", map[string]any{
		"kind": "issue", "source": "华南C厂", "title": "客户反馈串口偶发乱码", "needs_review": false,
	}, ai)
	if rec.Code != 201 {
		t.Fatalf("AI create failed: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"needs_review":true`) {
		t.Fatalf("expected AI create to force needs_review=true: %s", rec.Body.String())
	}

	// Multi-message staging inbox -> commit draft with extracted refs
	doJSON(t, h, "POST", "/api/inbox/stage", map[string]any{
		"session_key": "tg:100", "sender": "客户李", "content": "3号机升级后还是断连",
	}, ai)
	doJSON(t, h, "POST", "/api/inbox/stage", map[string]any{
		"session_key": "tg:100", "sender": "客户李", "content": "日志放这了 https://onedrive.live.com/log123 以及 obsidian://open?vault=Work&file=L3",
	}, ai)
	rec = doJSON(t, h, "POST", "/api/inbox/commit", map[string]any{
		"session_key": "tg:100", "kind": "issue", "source": "华北D厂",
	}, ai)
	if rec.Code != 201 {
		t.Fatalf("inbox commit failed: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"merged_count":2`) || !strings.Contains(rec.Body.String(), `"extracted_refs":2`) || !strings.Contains(rec.Body.String(), `"needs_review":true`) {
		t.Fatalf("unexpected inbox commit result: %s", rec.Body.String())
	}

	// Staging inbox -> append to existing item + AI clear via POST
	doJSON(t, h, "POST", "/api/inbox/stage", map[string]any{
		"session_key": "wecom:1", "content": "新需求：补充回滚文档 https://github.com/example/repo/issues/9",
	}, ai)
	rec = doJSON(t, h, "POST", "/api/inbox/commit", map[string]any{
		"session_key": "wecom:1", "append_to_item_id": "T-103",
	}, ai)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"mode":"appended"`) || !strings.Contains(rec.Body.String(), `"extracted_refs":1`) {
		t.Fatalf("inbox append failed: %d %s", rec.Code, rec.Body.String())
	}
	doJSON(t, h, "POST", "/api/inbox/stage", map[string]any{"session_key": "wecom:2", "content": "abort me"}, ai)
	rec = doJSON(t, h, "POST", "/api/inbox/stage/clear", map[string]any{"session_key": "wecom:2"}, ai)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"cleared":1`) {
		t.Fatalf("AI stage clear failed: %d %s", rec.Code, rec.Body.String())
	}

	// JSON & Markdown export endpoints
	if rec := doJSON(t, h, "GET", "/api/export/json", nil, nil); rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), ".json") {
		t.Fatalf("export json failed: %d", rec.Code)
	}
	if rec := doJSON(t, h, "GET", "/api/export/markdown", nil, nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "# Tally 导出总账本") {
		t.Fatalf("export markdown failed: %d", rec.Code)
	}
}

func Test2FAAndRateLimitedLoginFlow(t *testing.T) {
	loc := clock.LoadLocation("Asia/Shanghai")
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, loc)
	_, h, _ := setupTestAPI(t, now)

	// 1. Setup 2FA
	rec := doJSON(t, h, "POST", "/api/auth/2fa/setup", nil, nil)
	if rec.Code != 200 {
		t.Fatalf("2fa setup: %d %s", rec.Code, rec.Body.String())
	}
	var setup struct {
		Secret string `json:"secret"`
		QRSVG  string `json:"qr_svg"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &setup)
	if setup.Secret == "" || !strings.HasPrefix(setup.QRSVG, "<svg ") {
		t.Fatalf("missing secret or qr_svg")
	}

	// 2. Confirm 2FA with valid TOTP code
	code, _ := auth.ComputeTOTP(setup.Secret, now)
	rec = doJSON(t, h, "POST", "/api/auth/2fa/confirm", map[string]any{"code": code}, nil)
	if rec.Code != 200 {
		t.Fatalf("2fa confirm: %d %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != auth.SessionCookieName {
		t.Fatalf("expected session cookie issued on 2FA confirm")
	}

	// 3. Unauthenticated request now returns 401
	if rec := doJSON(t, h, "GET", "/api/board", nil, nil); rec.Code != 401 {
		t.Fatalf("expected 401 when locked, got %d", rec.Code)
	}

	// 4. Request with valid session cookie succeeds
	req := httptest.NewRequest("GET", "/api/board", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 with session cookie, got %d", rec.Code)
	}

	// 5. Brute-force 5 wrong codes -> 6th returns 429
	for i := 0; i < 5; i++ {
		bad := doJSON(t, h, "POST", "/api/auth/login", map[string]any{"code": "123456"}, nil)
		if bad.Code != 401 {
			t.Fatalf("expected 401 on wrong code %d, got %d", i, bad.Code)
		}
	}
	locked := doJSON(t, h, "POST", "/api/auth/login", map[string]any{"code": code}, nil)
	if locked.Code != 429 {
		t.Fatalf("expected 429 rate-limit lockout after 5 wrong codes, got %d: %s", locked.Code, locked.Body.String())
	}
}

func TestAIParseChatRulesAndOpenAICompatible(t *testing.T) {
	srv, h, agentTok := setupTestAPI(t, time.Date(2026, 6, 15, 10, 0, 0, 0, clock.LoadLocation("Asia/Shanghai")))

	// 1. AI token must be blocked from /api/ai/*
	aiHdr := map[string]string{"Authorization": "Bearer " + agentTok}
	if rec := doJSON(t, h, "POST", "/api/ai/parse-chat", map[string]any{"text": "测试"}, aiHdr); rec.Code != 403 {
		t.Fatalf("expected 403 for AI token on /api/ai/parse-chat, got %d", rec.Code)
	}

	// 2. Local deterministic rules (no LLM configured)
	chatSample := "李工 2026-06-15 09:40\n华东A厂3号产线紧急报错停线，麻烦明天 15:00 前确认日志\nhttps://github.com/jefine/tally/issues/12\n收到"
	rec := doJSON(t, h, "POST", "/api/ai/parse-chat", map[string]any{"text": chatSample}, nil)
	if rec.Code != 200 {
		t.Fatalf("rules parse: %d %s", rec.Code, rec.Body.String())
	}
	var res parsedChatResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.UsedLLM || res.Kind != db.KindIssue || res.Priority != 4 {
		t.Fatalf("unexpected rules parse result: %+v", res)
	}
	if res.Source == "" || res.DueAt != "2026-06-16 15:00" || len(res.Refs) != 1 {
		t.Fatalf("expected source, due_at=2026-06-16 15:00, and 1 ref; got %+v", res)
	}

	// 3. Mock OpenAI-compatible server
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer sk-test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		content := "```json\n{\"action\":\"create\",\"kind\":\"issue\",\"column_id\":\"issues\",\"title\":\"华东A厂3号产线紧急停线排查\",\"source\":\"华东A厂\",\"priority\":4,\"due_at\":\"2026-06-16 15:00\",\"markdown\":\"- [ ] 核查现场日志\",\"tags\":[\"现场\",\"停线\"]}\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": content}},
			},
		})
	}))
	defer mockLLM.Close()
	srv.LLMHTTPClient = mockLLM.Client()

	// Save LLM settings
	cfg, _ := db.LoadAppSettings(srv.DB)
	cfg.LLM = db.LLMConfig{
		Enabled: true,
		BaseURL: mockLLM.URL + "/v1",
		APIKey:  "sk-test-key",
		Model:   "deepseek-chat",
	}
	if rec := doJSON(t, h, "PUT", "/api/settings", cfg, nil); rec.Code != 200 {
		t.Fatalf("save llm settings: %d %s", rec.Code, rec.Body.String())
	}

	// Test connectivity endpoint
	rec = doJSON(t, h, "POST", "/api/ai/test", nil, nil)
	if rec.Code != 200 {
		t.Fatalf("ai test: %d %s", rec.Code, rec.Body.String())
	}
	var testOut map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &testOut)
	if testOut["ok"] != true {
		t.Fatalf("expected ai test ok=true, got %+v", testOut)
	}

	// Parse with LLM (and verify URL from raw text is preserved via merge)
	rec = doJSON(t, h, "POST", "/api/ai/parse-chat", map[string]any{"text": chatSample}, nil)
	if rec.Code != 200 {
		t.Fatalf("llm parse: %d %s", rec.Code, rec.Body.String())
	}
	var llmRes parsedChatResult
	_ = json.Unmarshal(rec.Body.Bytes(), &llmRes)
	if !llmRes.UsedLLM || llmRes.Title != "华东A厂3号产线紧急停线排查" || len(llmRes.Refs) != 1 {
		t.Fatalf("unexpected llm parse result: %+v", llmRes)
	}
}


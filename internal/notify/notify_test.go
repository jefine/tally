package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"tally/internal/clock"
	"tally/internal/db"
)

func TestDispatcherAllChannelsAndScheduler(t *testing.T) {
	var mu sync.Mutex
	var hits []string
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		hits = append(hits, r.URL.Path+"?"+r.URL.RawQuery+"|"+string(body))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "/bot"):
			_, _ = w.Write([]byte(`{"ok":true}`))
		case strings.Contains(r.URL.Path, "/wecom"), strings.Contains(r.URL.Path, "/dingtalk"):
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			_, _ = w.Write([]byte(`{"received":true}`))
		}
	}))
	defer mock.Close()

	cfg := db.DefaultAppSettings()
	cfg.BaseURL = "https://tally.example.com"
	cfg.BriefingEnabled = true
	cfg.BriefingTime = "08:45"
	cfg.BriefingWeekdaysOnly = true
	cfg.Telegram = db.TelegramConfig{Enabled: true, BotToken: "TOK123", ChatID: "999", APIBase: mock.URL}
	cfg.WeCom = db.WeComConfig{Enabled: true, WebhookURL: mock.URL + "/wecom"}
	cfg.DingTalk = db.DingTalkConfig{Enabled: true, WebhookURL: mock.URL + "/dingtalk?access_token=abc", Secret: "SEC_KEY"}
	cfg.GenericWebhook = db.GenericWebhookConfig{Enabled: true, URL: mock.URL + "/hook"}

	disp := &Dispatcher{Client: mock.Client()}
	res := disp.SendAll(context.Background(), cfg, Message{
		Event: "test", Title: "Test Push", Text: "Hello", ItemID: "T-101",
	})
	if len(res) != 4 {
		t.Fatalf("expected 4 channel results, got %d", len(res))
	}
	for _, r := range res {
		if !r.OK {
			t.Fatalf("channel %s failed: %s", r.Channel, r.Error)
		}
	}

	mu.Lock()
	sawDingSign := false
	for _, h := range hits {
		if strings.Contains(h, "/dingtalk") && strings.Contains(h, "timestamp=") && strings.Contains(h, "sign=") {
			sawDingSign = true
		}
	}
	hits = nil
	mu.Unlock()
	if !sawDingSign {
		t.Fatalf("expected DingTalk request to include timestamp and HMAC sign")
	}

	// Scheduler idempotency test: due reminder fires once, briefing fires once on weekday >= 08:45.
	dir := t.TempDir()
	loc := clock.LoadLocation("Asia/Shanghai")
	conn, err := db.Open(filepath.Join(dir, "tally.db"), loc)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := db.SaveAppSettings(conn, cfg); err != nil {
		t.Fatal(err)
	}

	mondayMorning := time.Date(2026, 12, 28, 9, 0, 0, 0, loc) // Monday
	_, err = conn.Exec(
		`INSERT INTO items (id, column_id, kind, parent_id, title, markdown, source, resolution, due, due_at, reminded_at, repeat, person, waiting_on, refs_json, tags_json, created_by, needs_review, created_at, updated_at)
		 VALUES ('T-200', 'inbox', 'quick', '', '立即提醒测试', '待发测试文案', '', '', '08:50', '2026-12-28 08:50', '', '', '王总', '', '[]', '[]', 'human', 0, '2026-12-28 08:00', '2026-12-28 08:00')`,
	)
	if err != nil {
		t.Fatal(err)
	}

	sched := &Scheduler{
		DB:         conn,
		Loc:        loc,
		Dispatcher: disp,
		BackupDir:  filepath.Join(dir, "backups"),
		BackupKeep: 5,
		NowFunc:    func() time.Time { return mondayMorning },
	}
	sched.TickOnce(context.Background())
	sched.TickOnce(context.Background()) // second tick must NOT duplicate reminder or briefing

	var reminded string
	_ = conn.QueryRow("SELECT reminded_at FROM items WHERE id = 'T-200'").Scan(&reminded)
	if reminded == "" {
		t.Fatalf("expected T-200 reminded_at to be populated")
	}

	mu.Lock()
	var reminderCount, briefingCount int
	for _, h := range hits {
		parts := strings.SplitN(h, "|", 2)
		if strings.Contains(parts[0], "/hook") {
			var m Message
			if json.Unmarshal([]byte(parts[1]), &m) == nil {
				if m.Event == "due_reminder" && m.ItemID == "T-200" {
					reminderCount++
				}
				if m.Event == "daily_briefing" {
					briefingCount++
				}
			}
		}
	}
	mu.Unlock()
	if reminderCount != 1 {
		t.Fatalf("expected exactly 1 due reminder webhook, got %d", reminderCount)
	}
	if briefingCount != 1 {
		t.Fatalf("expected exactly 1 daily briefing webhook, got %d", briefingCount)
	}
}

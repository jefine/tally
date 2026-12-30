package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"tally/internal/clock"

	_ "modernc.org/sqlite"
)

const schemaSQL = `
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA busy_timeout = 5000;

CREATE TABLE IF NOT EXISTS columns (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	position INTEGER NOT NULL,
	is_archive INTEGER NOT NULL DEFAULT 0,
	is_future INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS items (
	id TEXT PRIMARY KEY,
	column_id TEXT NOT NULL,
	kind TEXT NOT NULL CHECK(kind IN ('quick', 'issue', 'project')),
	parent_id TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	markdown TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	resolution TEXT NOT NULL DEFAULT '',
	due TEXT NOT NULL DEFAULT '',
	due_at TEXT NOT NULL DEFAULT '',
	reminded_at TEXT NOT NULL DEFAULT '',
	repeat TEXT NOT NULL DEFAULT '' CHECK(repeat IN ('', 'daily', 'weekdays', 'weekly', 'monthly')),
	person TEXT NOT NULL DEFAULT '',
	waiting_on TEXT NOT NULL DEFAULT '',
	refs_json TEXT NOT NULL DEFAULT '[]',
	tags_json TEXT NOT NULL DEFAULT '[]',
	priority INTEGER NOT NULL DEFAULT 0,
	position REAL NOT NULL DEFAULT 0,
	created_by TEXT NOT NULL DEFAULT 'human',
	needs_review INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	FOREIGN KEY (column_id) REFERENCES columns(id)
);

CREATE INDEX IF NOT EXISTS idx_items_parent ON items(parent_id);
CREATE INDEX IF NOT EXISTS idx_items_due_at ON items(due_at);
CREATE INDEX IF NOT EXISTS idx_items_column ON items(column_id);

CREATE TABLE IF NOT EXISTS logs (
	id TEXT PRIMARY KEY,
	item_id TEXT NOT NULL,
	actor TEXT NOT NULL CHECK(actor IN ('human', 'ai', 'system')),
	text TEXT NOT NULL,
	evidence TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_logs_item ON logs(item_id);

CREATE TABLE IF NOT EXISTS inbox_buffer (
	id TEXT PRIMARY KEY,
	session_key TEXT NOT NULL,
	content TEXT NOT NULL,
	sender TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_inbox_buffer_session ON inbox_buffer(session_key);

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	token_hash TEXT NOT NULL UNIQUE,
	label TEXT NOT NULL DEFAULT '',
	ip TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	last_seen_at TEXT NOT NULL,
	expires_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`

const AppSettingsKey = "app_settings"

// Open initializes the pure-Go SQLite database in WAL mode and seeds default columns/items if empty.
func Open(path string, loc *time.Location) (*sql.DB, error) {
	if loc == nil {
		loc = clock.LoadLocation("")
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single writer connection eliminates SQLITE_BUSY contention under WAL mode.
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec(schemaSQL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	if err := migrateSchema(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	if err := seedDefaults(conn, time.Now().In(loc)); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed defaults: %w", err)
	}
	return conn, nil
}

func migrateSchema(conn *sql.DB) error {
	rows, err := conn.Query("PRAGMA table_info(items)")
	if err != nil {
		return err
	}
	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			_ = rows.Close()
			return err
		}
		cols[name] = true
	}
	_ = rows.Close()

	if !cols["priority"] {
		if _, err := conn.Exec("ALTER TABLE items ADD COLUMN priority INTEGER NOT NULL DEFAULT 0"); err != nil {
			return err
		}
	}
	if !cols["position"] {
		if _, err := conn.Exec("ALTER TABLE items ADD COLUMN position REAL NOT NULL DEFAULT 0"); err != nil {
			return err
		}
	}
	return nil
}

func seedDefaults(conn *sql.DB, now time.Time) error {
	var colCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM columns").Scan(&colCount); err != nil {
		return err
	}
	if colCount == 0 {
		defaults := []Column{
			{ID: "inbox", Name: "待办", Position: 1, IsArchive: false, IsFuture: false},
			{ID: "issues", Name: "问题跟踪", Position: 2, IsArchive: false, IsFuture: false},
			{ID: "doing", Name: "进行中", Position: 3, IsArchive: false, IsFuture: false},
			{ID: "future", Name: "稍后处理", Position: 4, IsArchive: false, IsFuture: true},
			{ID: "done", Name: "已归档", Position: 5, IsArchive: true, IsFuture: false},
		}
		for _, c := range defaults {
			if _, err := conn.Exec(
				"INSERT INTO columns (id, name, position, is_archive, is_future) VALUES (?, ?, ?, ?, ?)",
				c.ID, c.Name, c.Position, BoolToInt(c.IsArchive), BoolToInt(c.IsFuture),
			); err != nil {
				return err
			}
		}
	}

	var itemCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM items").Scan(&itemCount); err != nil {
		return err
	}
	if itemCount == 0 {
		ts := clock.FormatTime(now)
		tomorrow15 := time.Date(now.Year(), now.Month(), now.Day(), 15, 0, 0, 0, now.Location()).AddDate(0, 0, 1)
		stale3Days := clock.FormatTime(now.AddDate(0, 0, -3))
		weekAgo := clock.FormatTime(now.AddDate(0, 0, -7))

		projRefs, _ := json.Marshal([]Ref{
			{Type: "obsidian", Label: "Obsidian 联调笔记", URI: "obsidian://open?vault=Work&file=协议联调"},
			{Type: "path", Label: "本地固件仓", URI: "path:~/work/printer-fw"},
			{Type: "github", Label: "GitHub 协议仓", URI: "https://github.com/example/printer-proto"},
			{Type: "pingcode", Label: "PingCode #4021", URI: "https://pingcode.example.com/p/4021"},
		})
		issueRefs, _ := json.Marshal([]Ref{
			{Type: "onedrive", Label: "华东A厂抓包目录", URI: "https://onedrive.live.com/?id=east-china-a"},
		})

		t102Md := "## 现象\n现场 Wi-Fi 抖动 20 秒后设备长时间离线，需要手工重启。\n\n## 临时处理\n已远程开启看门狗每小时探测重启。"
		t103Md := "收敛弱网下的重复上报与心跳超时问题。\n\n- [x] 抓包定位心跳超时阈值\n- [ ] ⚡ 5分钟对齐：错误码 4003 是否改指数退避\n- [ ] 补齐 V2.4 灰度回滚预案"
		t104Md := "## 现象\n客户反馈产线夜间换班时段出现连续离线告警。\n\n## 排查过程\n对比服务端连接池与固件日志，确认默认 15s 心跳阈值在 AP 漫游时过严。"

		_, err := conn.Exec(
			`INSERT INTO items (
				id, column_id, kind, parent_id, title, markdown, source, resolution,
				due, due_at, reminded_at, repeat, person, waiting_on, refs_json, tags_json,
				created_by, needs_review, created_at, updated_at
			) VALUES
			('T-101', 'inbox', 'quick', 'T-103', '明天 15:00 给客户张总发版本确认消息', '张总您好，V2.4 弱网重连补丁已通过内部回归，方便的话麻烦明天确认一下是否按原计划推灰度。', '', '', '明天 15:00', ?, '', '', '张总', '', '[]', '["客户"]', 'human', 0, ?, ?),
			('T-102', 'issues', 'issue', 'T-103', '华东A厂 3 号机断网后无法自动重连', ?, '华东A厂 / 3号机', '', '', '', '', '', '李工', '现场李工回传日志', ?, '["现场问题","断连"]', 'human', 0, ?, ?),
			('T-103', 'doing', 'project', '', '协议联调与异常重试收敛', ?, '', '', '', '', '', '', '', '老王（服务端）', ?, '["核心项目"]', 'human', 0, ?, ?),
			('T-104', 'done', 'issue', '', '设备每晚偶发掉线且重连耗时超过 2 分钟', ?, '苏州B厂 / 2号产线', '将心跳超时由 15s 调至 45s 并升级 V2.3.1 固件后连续运行 7 天无断连。', '', '', '', '', '', '', '[]', '["现场问题","已复盘"]', 'human', 0, ?, ?)`,
			clock.FormatTime(tomorrow15), ts, ts,
			t102Md, string(issueRefs), stale3Days, stale3Days,
			t103Md, string(projRefs), ts, ts,
			t104Md, weekAgo, weekAgo,
		)
		if err != nil {
			return err
		}

		_, err = conn.Exec(
			`INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES
			('L-seed1', 'T-102', 'human', '已电话同步现场李工，等待下午导出现场 AP 切换日志。', '电话记录', ?),
			('L-seed2', 'T-103', 'ai', '从本地仓提交记录确认重连退避逻辑已切到独立分支 feat/retry-cap。', 'git:feat/retry-cap', ?)`,
			stale3Days, ts,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// GetSetting reads a raw setting value from SQLite.
func GetSetting(conn *sql.DB, key string) (string, bool, error) {
	var val string
	err := conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// SetSetting writes a raw setting value into SQLite.
func SetSetting(conn *sql.DB, key, value string) error {
	_, err := conn.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
		key, value,
	)
	return err
}

// DeleteSetting removes a setting key from SQLite.
func DeleteSetting(conn *sql.DB, key string) error {
	_, err := conn.Exec("DELETE FROM settings WHERE key = ?", key)
	return err
}

// LoadAppSettings loads settings from SQLite and applies environment variable fallbacks
// when DB fields are empty.
func LoadAppSettings(conn *sql.DB) (AppSettings, error) {
	cfg := DefaultAppSettings()
	raw, ok, err := GetSetting(conn, AppSettingsKey)
	if err != nil {
		return cfg, err
	}
	if ok && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.Telegram.APIBase == "" {
		cfg.Telegram.APIBase = "https://api.telegram.org"
	}
	if cfg.BriefingTime == "" {
		cfg.BriefingTime = "08:45"
	}
	if cfg.CustomRefRules == nil {
		cfg.CustomRefRules = []CustomRefRule{}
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

	// Environment variable fallbacks (never overwrite explicit DB values).
	if cfg.BaseURL == "" {
		cfg.BaseURL = strings.TrimSpace(os.Getenv("TALLY_BASE_URL"))
	}
	if cfg.Telegram.BotToken == "" {
		cfg.Telegram.BotToken = strings.TrimSpace(os.Getenv("TALLY_TG_BOT_TOKEN"))
	}
	if cfg.Telegram.ChatID == "" {
		cfg.Telegram.ChatID = strings.TrimSpace(os.Getenv("TALLY_TG_CHAT_ID"))
	}
	if os.Getenv("TALLY_TG_API_BASE") != "" && cfg.Telegram.APIBase == "https://api.telegram.org" {
		cfg.Telegram.APIBase = strings.TrimSpace(os.Getenv("TALLY_TG_API_BASE"))
	}
	if !ok && cfg.Telegram.BotToken != "" && cfg.Telegram.ChatID != "" {
		cfg.Telegram.Enabled = true
	}
	if cfg.WeCom.WebhookURL == "" {
		cfg.WeCom.WebhookURL = strings.TrimSpace(os.Getenv("TALLY_WECOM_WEBHOOK"))
		if !ok && cfg.WeCom.WebhookURL != "" {
			cfg.WeCom.Enabled = true
		}
	}
	if cfg.DingTalk.WebhookURL == "" {
		cfg.DingTalk.WebhookURL = strings.TrimSpace(os.Getenv("TALLY_DINGTALK_WEBHOOK"))
		if cfg.DingTalk.Secret == "" {
			cfg.DingTalk.Secret = strings.TrimSpace(os.Getenv("TALLY_DINGTALK_SECRET"))
		}
		if !ok && cfg.DingTalk.WebhookURL != "" {
			cfg.DingTalk.Enabled = true
		}
	}
	if cfg.GenericWebhook.URL == "" {
		cfg.GenericWebhook.URL = strings.TrimSpace(os.Getenv("TALLY_WEBHOOK_URL"))
		if !ok && cfg.GenericWebhook.URL != "" {
			cfg.GenericWebhook.Enabled = true
		}
	}
	if cfg.LLM.BaseURL == "" {
		cfg.LLM.BaseURL = "https://api.openai.com/v1"
	}
	if envURL := strings.TrimSpace(os.Getenv("TALLY_LLM_BASE_URL")); envURL != "" && (!ok || cfg.LLM.BaseURL == "https://api.openai.com/v1") {
		cfg.LLM.BaseURL = envURL
	}
	if cfg.LLM.APIKey == "" {
		cfg.LLM.APIKey = strings.TrimSpace(os.Getenv("TALLY_LLM_API_KEY"))
	}
	if cfg.LLM.Model == "" {
		cfg.LLM.Model = strings.TrimSpace(os.Getenv("TALLY_LLM_MODEL"))
	}
	if cfg.LLM.CustomPrompt == "" {
		cfg.LLM.CustomPrompt = strings.TrimSpace(os.Getenv("TALLY_LLM_CUSTOM_PROMPT"))
	}
	if !ok && cfg.LLM.APIKey != "" && cfg.LLM.Model != "" {
		cfg.LLM.Enabled = true
	}

	return cfg, nil
}

// SaveAppSettings persists AppSettings as JSON in SQLite.
func SaveAppSettings(conn *sql.DB, cfg AppSettings) error {
	if cfg.Telegram.APIBase == "" {
		cfg.Telegram.APIBase = "https://api.telegram.org"
	}
	if cfg.LLM.BaseURL == "" {
		cfg.LLM.BaseURL = "https://api.openai.com/v1"
	}
	if cfg.BriefingTime == "" {
		cfg.BriefingTime = "08:45"
	}
	if cfg.CustomRefRules == nil {
		cfg.CustomRefRules = []CustomRefRule{}
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return SetSetting(conn, AppSettingsKey, string(b))
}

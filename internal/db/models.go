package db

import "strings"

// Actor identifies who initiated a request or created a log entry.
type Actor string

const (
	ActorHuman  Actor = "human"
	ActorAI     Actor = "ai"
	ActorInbox  Actor = "inbox"
	ActorSystem Actor = "system"
)

// Kind explicitly separates chores, field issues, and multi-day projects.
type Kind string

const (
	KindQuick   Kind = "quick"
	KindIssue   Kind = "issue"
	KindProject Kind = "project"
)

// ValidKind reports whether k is one of quick, issue, project.
func ValidKind(k Kind) bool {
	return k == KindQuick || k == KindIssue || k == KindProject
}

// ValidRepeat reports whether r is a supported quick recurrence rule.
func ValidRepeat(r string) bool {
	switch r {
	case "", "daily", "weekdays", "weekly", "monthly":
		return true
	default:
		return false
	}
}

type Column struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Position  int    `json:"position"`
	IsArchive bool   `json:"is_archive"`
	IsFuture  bool   `json:"is_future"`
}

// Ref is a universal external resource pointer (Obsidian, local path, GitHub/GitLab, PingCode, Drive, S3, custom).
type Ref struct {
	Type  string `json:"type"`
	Label string `json:"label"`
	URI   string `json:"uri"`
}

type LogEntry struct {
	ID        string `json:"id"`
	ItemID    string `json:"item_id"`
	Actor     Actor  `json:"actor"`
	Text      string `json:"text"`
	Evidence  string `json:"evidence"`
	CreatedAt string `json:"created_at"`
}

type Item struct {
	ID          string     `json:"id"`
	ColumnID    string     `json:"column_id"`
	Kind        Kind       `json:"kind"`
	ParentID    string     `json:"parent_id"`
	ParentTitle string     `json:"parent_title,omitempty"`
	Title       string     `json:"title"`
	Markdown    string     `json:"markdown"`
	Source      string     `json:"source"`
	Resolution  string     `json:"resolution"`
	Due         string     `json:"due"`
	DueAt       string     `json:"due_at"`
	RemindedAt  string     `json:"reminded_at"`
	Repeat      string     `json:"repeat"`
	Person      string     `json:"person"`
	WaitingOn   string     `json:"waiting_on"`
	Refs        []Ref      `json:"refs"`
	Tags        []string   `json:"tags"`
	Priority    int        `json:"priority"`
	Position    float64    `json:"position"`
	CreatedBy   Actor      `json:"created_by"`
	NeedsReview bool       `json:"needs_review"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
	Logs        []LogEntry `json:"logs"`

	// Computed runtime fields (not stored as columns).
	IsOverdue      bool   `json:"is_overdue"`
	StaleDays      int    `json:"stale_days"`
	IsStale        bool   `json:"is_stale"`
	StaleReason    string `json:"stale_reason,omitempty"`
	ChildCount     int    `json:"child_count"`
	OpenChildCount int    `json:"open_child_count"`
	Children       []Item `json:"children,omitempty"`
}

type InboxMessage struct {
	ID         string `json:"id"`
	SessionKey string `json:"session_key"`
	Content    string `json:"content"`
	Sender     string `json:"sender"`
	CreatedAt  string `json:"created_at"`
}

type Session struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	IP         string `json:"ip"`
	CreatedAt  string `json:"created_at"`
	LastSeenAt string `json:"last_seen_at"`
	ExpiresAt  string `json:"expires_at"`
	Current    bool   `json:"current"`
}

type BriefingItem struct {
	ID        string `json:"id"`
	Kind      Kind   `json:"kind"`
	Title     string `json:"title"`
	Due       string `json:"due"`
	DueAt     string `json:"due_at"`
	IsOverdue bool   `json:"is_overdue"`
	Person    string `json:"person"`
	Source    string `json:"source"`
	WaitingOn string `json:"waiting_on"`
	StaleDays int    `json:"stale_days,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type BriefingQuickSync struct {
	ItemID  string `json:"item_id"`
	Project string `json:"project"`
	Topic   string `json:"topic"`
}

type Briefing struct {
	GeneratedAt        string              `json:"generated_at"`
	QuickChores        []BriefingItem      `json:"quick_chores"`
	PeoplePings        []BriefingItem      `json:"people_pings"`
	ActiveIssues       []BriefingItem      `json:"active_issues"`
	StaleItems         []BriefingItem      `json:"stale_items"`
	QuickSync5Min      []BriefingQuickSync `json:"quick_sync_5min"`
	PendingReviewCount int                 `json:"pending_review_count"`
	StagedInboxCount   int                 `json:"staged_inbox_count"`
}

// Notification & System Settings models stored in settings table (key = "app_settings").
type TelegramConfig struct {
	Enabled  bool   `json:"enabled"`
	BotToken string `json:"bot_token"`
	ChatID   string `json:"chat_id"`
	APIBase  string `json:"api_base"`
}

type WeComConfig struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhook_url"`
}

type DingTalkConfig struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhook_url"`
	Secret     string `json:"secret"`
}

type GenericWebhookConfig struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
}

type CustomRefRule struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Match string `json:"match"`
	Icon  string `json:"icon"`
}

type LLMConfig struct {
	Enabled      bool   `json:"enabled"`
	BaseURL      string `json:"base_url"`
	APIKey       string `json:"api_key"`
	Model        string `json:"model"`
	CustomPrompt string `json:"custom_prompt"`
}

type AppSettings struct {
	BaseURL              string               `json:"base_url"`
	Telegram             TelegramConfig       `json:"telegram"`
	WeCom                WeComConfig          `json:"wecom"`
	DingTalk             DingTalkConfig       `json:"dingtalk"`
	GenericWebhook       GenericWebhookConfig `json:"generic_webhook"`
	LLM                  LLMConfig            `json:"llm"`
	BriefingEnabled      bool                 `json:"briefing_enabled"`
	BriefingTime         string               `json:"briefing_time"`
	BriefingWeekdaysOnly bool                 `json:"briefing_weekdays_only"`
	StaleDaysIssue       int                  `json:"stale_days_issue"`
	StaleDaysWaiting     int                  `json:"stale_days_waiting"`
	StaleDaysProject     int                  `json:"stale_days_project"`
	CustomRefRules       []CustomRefRule      `json:"custom_ref_rules"`
}

func DefaultAppSettings() AppSettings {
	return AppSettings{
		Telegram:             TelegramConfig{APIBase: "https://api.telegram.org"},
		LLM:                  LLMConfig{BaseURL: "https://api.openai.com/v1"},
		BriefingEnabled:      false,
		BriefingTime:         "08:45",
		BriefingWeekdaysOnly: true,
		StaleDaysIssue:       2,
		StaleDaysWaiting:     3,
		StaleDaysProject:     5,
		CustomRefRules:       []CustomRefRule{},
	}
}

func (s AppSettings) HasAnyChannelEnabled() bool {
	return (s.Telegram.Enabled && s.Telegram.BotToken != "" && s.Telegram.ChatID != "") ||
		(s.WeCom.Enabled && s.WeCom.WebhookURL != "") ||
		(s.DingTalk.Enabled && s.DingTalk.WebhookURL != "") ||
		(s.GenericWebhook.Enabled && s.GenericWebhook.URL != "")
}

func (s AppSettings) HasLLMConfigured() bool {
	return s.LLM.Enabled &&
		strings.TrimSpace(s.LLM.BaseURL) != "" &&
		strings.TrimSpace(s.LLM.APIKey) != "" &&
		strings.TrimSpace(s.LLM.Model) != ""
}

package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tally/internal/db"
)

type Message struct {
	Event     string `json:"event"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	ItemID    string `json:"item_id,omitempty"`
	URL       string `json:"url,omitempty"`
	Timestamp string `json:"timestamp"`
}

type ChannelResult struct {
	Channel string `json:"channel"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

type Dispatcher struct {
	Client *http.Client
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

// SendAll delivers msg to every enabled and configured channel in settings.
func (d *Dispatcher) SendAll(ctx context.Context, cfg db.AppSettings, msg Message) []ChannelResult {
	if msg.Timestamp == "" {
		msg.Timestamp = time.Now().Format("2006-01-02 15:04")
	}
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	var results []ChannelResult

	if cfg.Telegram.Enabled && cfg.Telegram.BotToken != "" && cfg.Telegram.ChatID != "" {
		err := d.sendTelegram(ctx, client, cfg.Telegram, msg)
		results = append(results, toResult("telegram", err))
	}
	if cfg.WeCom.Enabled && cfg.WeCom.WebhookURL != "" {
		err := d.sendWeCom(ctx, client, cfg.WeCom, msg)
		results = append(results, toResult("wecom", err))
	}
	if cfg.DingTalk.Enabled && cfg.DingTalk.WebhookURL != "" {
		err := d.sendDingTalk(ctx, client, cfg.DingTalk, msg)
		results = append(results, toResult("dingtalk", err))
	}
	if cfg.GenericWebhook.Enabled && cfg.GenericWebhook.URL != "" {
		err := d.sendGenericWebhook(ctx, client, cfg.GenericWebhook, msg)
		results = append(results, toResult("webhook", err))
	}
	return results
}

func toResult(channel string, err error) ChannelResult {
	if err != nil {
		return ChannelResult{Channel: channel, OK: false, Error: err.Error()}
	}
	return ChannelResult{Channel: channel, OK: true}
}

func (d *Dispatcher) sendTelegram(ctx context.Context, client *http.Client, tg db.TelegramConfig, msg Message) error {
	apiBase := strings.TrimRight(strings.TrimSpace(tg.APIBase), "/")
	if apiBase == "" {
		apiBase = "https://api.telegram.org"
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", apiBase, tg.BotToken)
	text := formatPlainMessage(msg)
	payload := map[string]any{
		"chat_id":                  tg.ChatID,
		"text":                     text,
		"disable_web_page_preview": true,
	}
	return postJSON(ctx, client, endpoint, payload, func(body []byte) error {
		var resp struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(body, &resp); err == nil && !resp.OK {
			if resp.Description != "" {
				return fmt.Errorf("telegram error: %s", resp.Description)
			}
			return fmt.Errorf("telegram returned ok=false")
		}
		return nil
	})
}

func (d *Dispatcher) sendWeCom(ctx context.Context, client *http.Client, wc db.WeComConfig, msg Message) error {
	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": formatMarkdownMessage(msg),
		},
	}
	return postJSON(ctx, client, wc.WebhookURL, payload, func(body []byte) error {
		var resp struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if err := json.Unmarshal(body, &resp); err == nil && resp.ErrCode != 0 {
			return fmt.Errorf("wecom error %d: %s", resp.ErrCode, resp.ErrMsg)
		}
		return nil
	})
}

func (d *Dispatcher) sendDingTalk(ctx context.Context, client *http.Client, dt db.DingTalkConfig, msg Message) error {
	endpoint := strings.TrimSpace(dt.WebhookURL)
	if strings.TrimSpace(dt.Secret) != "" {
		endpoint = SignDingTalkURL(endpoint, dt.Secret, time.Now().UnixMilli())
	}
	title := msg.Title
	if title == "" {
		title = "Tally 提醒"
	}
	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  formatMarkdownMessage(msg),
		},
	}
	return postJSON(ctx, client, endpoint, payload, func(body []byte) error {
		var resp struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if err := json.Unmarshal(body, &resp); err == nil && resp.ErrCode != 0 {
			return fmt.Errorf("dingtalk error %d: %s", resp.ErrCode, resp.ErrMsg)
		}
		return nil
	})
}

// SignDingTalkURL appends timestamp and HMAC-SHA256 signature query parameters required by DingTalk signed robots.
func SignDingTalkURL(rawURL, secret string, timestampMs int64) string {
	toSign := fmt.Sprintf("%d\n%s", timestampMs, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(toSign))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%stimestamp=%d&sign=%s", rawURL, sep, timestampMs, url.QueryEscape(sig))
}

func (d *Dispatcher) sendGenericWebhook(ctx context.Context, client *http.Client, wh db.GenericWebhookConfig, msg Message) error {
	return postJSON(ctx, client, wh.URL, msg, nil)
}

func postJSON(ctx context.Context, client *http.Client, endpoint string, payload any, checkBody func([]byte) error) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return fmt.Errorf("http %d: %s", resp.StatusCode, msg)
	}
	if checkBody != nil {
		return checkBody(body)
	}
	return nil
}

func formatPlainMessage(msg Message) string {
	var b strings.Builder
	if msg.Title != "" {
		b.WriteString(msg.Title)
	}
	if msg.Text != "" {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(msg.Text)
	}
	if msg.URL != "" {
		b.WriteString("\n\n打开 Tally: ")
		b.WriteString(msg.URL)
	}
	return b.String()
}

func formatMarkdownMessage(msg Message) string {
	var b strings.Builder
	if msg.Title != "" {
		b.WriteString("### ")
		b.WriteString(msg.Title)
	}
	if msg.Text != "" {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(msg.Text)
	}
	if msg.URL != "" {
		b.WriteString("\n\n[打开 Tally](")
		b.WriteString(msg.URL)
		b.WriteString(")")
	}
	return b.String()
}

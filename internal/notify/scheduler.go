package notify

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"tally/internal/clock"
	"tally/internal/db"
	"tally/internal/update"
)

var reQuickSync = regexp.MustCompile(`^\s*-\s+\[\s\]\s+⚡\s*(.+)$`)

const (
	lastBriefingKey       = "last_briefing_date"
	lastBackupKey         = "last_backup_date"
	lastOTACheckDateKey   = "last_ota_check_date"
	lastOTANotifiedVerKey = "last_ota_notified_version"
)

type Scheduler struct {
	DB         *sql.DB
	Loc        *time.Location
	Dispatcher *Dispatcher
	Updater    *update.Checker
	BackupDir  string
	BackupKeep int
	NowFunc    func() time.Time
}

func (s *Scheduler) now() time.Time {
	loc := s.Loc
	if loc == nil {
		loc = clock.LoadLocation("")
	}
	if s.NowFunc != nil {
		return s.NowFunc().In(loc)
	}
	return time.Now().In(loc)
}

// Start runs TickOnce immediately after a short delay and then every 60 seconds until ctx is canceled.
func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	// Check once shortly after boot to catch missed reminders.
	select {
	case <-time.After(3 * time.Second):
		s.TickOnce(ctx)
	case <-ctx.Done():
		return
	}

	for {
		select {
		case <-ticker.C:
			s.TickOnce(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// TickOnce evaluates due reminders, daily briefing push, OTA update notifications, and daily hot backup idempotently.
func (s *Scheduler) TickOnce(ctx context.Context) {
	now := s.now()
	cfg, err := db.LoadAppSettings(s.DB)
	if err != nil {
		log.Printf("[scheduler] load settings error: %v", err)
		return
	}
	disp := s.Dispatcher
	if disp == nil {
		disp = NewDispatcher()
	}

	if cfg.HasAnyChannelEnabled() {
		s.runDueReminders(ctx, cfg, disp, now)
		s.runDailyBriefing(ctx, cfg, disp, now)
		s.runOTACheck(ctx, cfg, disp, now)
	}
	s.runDailyBackup(now)
}

func (s *Scheduler) runOTACheck(ctx context.Context, cfg db.AppSettings, disp *Dispatcher, now time.Time) {
	if s.Updater == nil {
		return
	}
	today := clock.FormatDate(now)
	if lastDate, ok, _ := db.GetSetting(s.DB, lastOTACheckDateKey); ok && lastDate == today {
		return
	}
	res := s.Updater.Check(ctx, true)
	if res.Error != "" {
		return
	}
	_ = db.SetSetting(s.DB, lastOTACheckDateKey, today)
	if !res.HasUpdate || res.LatestVersion == "" {
		return
	}
	if lastVer, ok, _ := db.GetSetting(s.DB, lastOTANotifiedVerKey); ok && lastVer == res.LatestVersion {
		return
	}
	text := fmt.Sprintf("当前版本: %s -> 最新版本: %s", res.CurrentVersion, res.LatestVersion)
	if res.ReleaseNotes != "" {
		text += "\n\n" + res.ReleaseNotes
	}
	results := disp.SendAll(ctx, cfg, Message{
		Event:     "ota_update",
		Title:     fmt.Sprintf("Tally 发现新版本 %s", res.LatestVersion),
		Text:      text,
		URL:       res.ReleaseURL,
		Timestamp: clock.FormatTime(now),
	})
	for _, r := range results {
		if r.OK {
			_ = db.SetSetting(s.DB, lastOTANotifiedVerKey, res.LatestVersion)
			break
		}
	}
}

func (s *Scheduler) runDueReminders(ctx context.Context, cfg db.AppSettings, disp *Dispatcher, now time.Time) {
	nowStr := clock.FormatTime(now)
	rows, err := s.DB.Query(`
		SELECT i.id, i.kind, i.title, i.markdown, i.person, i.source, i.waiting_on, i.due_at
		FROM items i
		JOIN columns c ON c.id = i.column_id
		WHERE c.is_archive = 0
		  AND i.due_at != ''
		  AND i.due_at <= ?
		  AND i.reminded_at = ''
		ORDER BY i.due_at ASC`, nowStr)
	if err != nil {
		log.Printf("[scheduler] query due items error: %v", err)
		return
	}
	type dueRow struct {
		ID, Kind, Title, Markdown, Person, Source, WaitingOn, DueAt string
	}
	var due []dueRow
	for rows.Next() {
		var r dueRow
		if err := rows.Scan(&r.ID, &r.Kind, &r.Title, &r.Markdown, &r.Person, &r.Source, &r.WaitingOn, &r.DueAt); err == nil {
			due = append(due, r)
		}
	}
	_ = rows.Close()

	for _, it := range due {
		kindLabel := "琐事提醒"
		switch db.Kind(it.Kind) {
		case db.KindIssue:
			kindLabel = "现场问题"
		case db.KindProject:
			kindLabel = "项目节点"
		}
		var lines []string
		lines = append(lines, fmt.Sprintf("编号: %s | 计划时间: %s", it.ID, it.DueAt))
		if it.Person != "" {
			lines = append(lines, "对象: "+it.Person)
		}
		if it.Source != "" {
			lines = append(lines, "来源: "+it.Source)
		}
		if it.WaitingOn != "" {
			lines = append(lines, "等待: "+it.WaitingOn)
		}
		if strings.TrimSpace(it.Markdown) != "" {
			preview := strings.TrimSpace(it.Markdown)
			if len([]rune(preview)) > 240 {
				preview = string([]rune(preview)[:240]) + "…"
			}
			lines = append(lines, "正文预览:\n"+preview)
		}
		link := ""
		if cfg.BaseURL != "" {
			link = strings.TrimRight(cfg.BaseURL, "/") + "/?item=" + it.ID
		}
		msg := Message{
			Event:     "due_reminder",
			Title:     fmt.Sprintf("[%s] %s", kindLabel, it.Title),
			Text:      strings.Join(lines, "\n"),
			ItemID:    it.ID,
			URL:       link,
			Timestamp: nowStr,
		}
		results := disp.SendAll(ctx, cfg, msg)
		anyOK := false
		for _, res := range results {
			if res.OK {
				anyOK = true
			} else {
				log.Printf("[scheduler] notify %s failed for %s: %s", res.Channel, it.ID, res.Error)
			}
		}
		if anyOK {
			_, _ = s.DB.Exec("UPDATE items SET reminded_at = ? WHERE id = ?", nowStr, it.ID)
		}
	}
}

func (s *Scheduler) runDailyBriefing(ctx context.Context, cfg db.AppSettings, disp *Dispatcher, now time.Time) {
	if !cfg.BriefingEnabled {
		return
	}
	if cfg.BriefingWeekdaysOnly && (now.Weekday() == time.Saturday || now.Weekday() == time.Sunday) {
		return
	}
	if clock.FormatHM(now) < cfg.BriefingTime {
		return
	}
	today := clock.FormatDate(now)
	if last, ok, _ := db.GetSetting(s.DB, lastBriefingKey); ok && last == today {
		return
	}

	text, err := s.BuildBriefingText(cfg, now)
	if err != nil {
		log.Printf("[scheduler] build briefing error: %v", err)
		return
	}
	link := strings.TrimRight(cfg.BaseURL, "/")
	results := disp.SendAll(ctx, cfg, Message{
		Event:     "daily_briefing",
		Title:     fmt.Sprintf("Tally 每日早报 (%s)", today),
		Text:      text,
		URL:       link,
		Timestamp: clock.FormatTime(now),
	})
	anyOK := false
	for _, res := range results {
		if res.OK {
			anyOK = true
		} else {
			log.Printf("[scheduler] briefing %s failed: %s", res.Channel, res.Error)
		}
	}
	if anyOK {
		_ = db.SetSetting(s.DB, lastBriefingKey, today)
	}
}

func (s *Scheduler) runDailyBackup(now time.Time) {
	if strings.TrimSpace(s.BackupDir) == "" {
		return
	}
	if now.Hour() < 3 {
		return
	}
	today := clock.FormatDate(now)
	if last, ok, _ := db.GetSetting(s.DB, lastBackupKey); ok && last == today {
		return
	}
	name, err := db.RunHotBackup(s.DB, s.BackupDir, s.BackupKeep, now)
	if err != nil {
		log.Printf("[scheduler] backup failed: %v", err)
		return
	}
	log.Printf("[scheduler] hot backup completed: %s", name)
	_ = db.SetSetting(s.DB, lastBackupKey, today)
}

// BuildBriefingText generates a concise plain-text/markdown morning briefing matching GET /api/briefing.
func (s *Scheduler) BuildBriefingText(cfg db.AppSettings, now time.Time) (string, error) {
	rows, err := s.DB.Query(`
		SELECT i.id, i.kind, i.title, i.markdown, i.due, i.due_at, i.person, i.source, i.waiting_on, i.needs_review, i.updated_at
		FROM items i
		JOIN columns c ON c.id = i.column_id
		WHERE c.is_archive = 0 AND c.is_future = 0
		ORDER BY i.updated_at DESC`)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var chores, pings, issues, stale, syncs []string
	pendingReview := 0
	todayEnd := clock.FormatDate(now) + " 23:59"

	for rows.Next() {
		var id, kind, title, md, due, dueAt, person, source, waitingOn, updatedAt string
		var nr int
		if err := rows.Scan(&id, &kind, &title, &md, &due, &dueAt, &person, &source, &waitingOn, &nr, &updatedAt); err != nil {
			continue
		}
		if nr == 1 {
			pendingReview++
		}
		if kind == string(db.KindQuick) && (dueAt == "" || dueAt <= todayEnd) {
			suffix := due
			if dueAt != "" {
				suffix = dueAt
			}
			if suffix != "" {
				chores = append(chores, fmt.Sprintf("- [%s] %s (%s)", id, title, suffix))
			} else {
				chores = append(chores, fmt.Sprintf("- [%s] %s", id, title))
			}
		}
		if person != "" || waitingOn != "" {
			who := waitingOn
			if who == "" {
				who = person
			}
			pings = append(pings, fmt.Sprintf("- [%s] %s -> %s", id, title, who))
		}
		if kind == string(db.KindIssue) {
			src := source
			if src != "" {
				src = " [" + src + "]"
			}
			issues = append(issues, fmt.Sprintf("- [%s]%s %s", id, src, title))
		}

		// Stale check with future due_at suppression.
		hasFutureDue := false
		if dueAt != "" {
			if dt, err := clock.ParseLocal(dueAt, now.Location()); err == nil && dt.After(now) {
				hasFutureDue = true
			}
		}
		if !hasFutureDue {
			if upd, err := clock.ParseLocal(updatedAt, now.Location()); err == nil {
				days := int(now.Sub(upd).Hours() / 24)
				thresh := 0
				if waitingOn != "" && cfg.StaleDaysWaiting > 0 {
					thresh = cfg.StaleDaysWaiting
				}
				if kind == string(db.KindIssue) && cfg.StaleDaysIssue > 0 && (thresh == 0 || cfg.StaleDaysIssue < thresh) {
					thresh = cfg.StaleDaysIssue
				}
				if kind == string(db.KindProject) && cfg.StaleDaysProject > 0 && (thresh == 0 || cfg.StaleDaysProject < thresh) {
					thresh = cfg.StaleDaysProject
				}
				if thresh > 0 && days >= thresh {
					stale = append(stale, fmt.Sprintf("- [%s] %s (静置 %d 天)", id, title, days))
				}
			}
		}

		for _, line := range strings.Split(md, "\n") {
			if m := reQuickSync.FindStringSubmatch(line); len(m) == 2 {
				syncs = append(syncs, fmt.Sprintf("- [%s] %s", id, strings.TrimSpace(m[1])))
			}
		}
	}

	var sections []string
	if len(chores) > 0 {
		sections = append(sections, "今日/逾期琐事:\n"+strings.Join(chores, "\n"))
	}
	if len(issues) > 0 {
		sections = append(sections, "活跃现场问题:\n"+strings.Join(issues, "\n"))
	}
	if len(pings) > 0 {
		sections = append(sections, "待催办/等待同步:\n"+strings.Join(pings, "\n"))
	}
	if len(stale) > 0 {
		sections = append(sections, "未闭环静置警报:\n"+strings.Join(stale, "\n"))
	}
	if len(syncs) > 0 {
		sections = append(sections, "5分钟待讨论:\n"+strings.Join(syncs, "\n"))
	}
	if pendingReview > 0 {
		sections = append(sections, fmt.Sprintf("待确认 AI/转发草稿: %d 条", pendingReview))
	}
	if len(sections) == 0 {
		return "今日看板清爽，暂无到期琐事或静置未闭环事项。", nil
	}
	return strings.Join(sections, "\n\n"), nil
}

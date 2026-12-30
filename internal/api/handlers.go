package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"tally/internal/auth"
	"tally/internal/clock"
	"tally/internal/db"
	"tally/internal/notify"
	"tally/internal/update"
	"tally/internal/version"
)

var (
	reQuickSync = regexp.MustCompile(`^\s*-\s+\[\s\]\s+⚡\s*(.+)$`)
	reTrailingN = regexp.MustCompile(`(\d+)$`)
	reColID     = regexp.MustCompile(`^[a-zA-Z0-9_-]{2,32}$`)
)

type Server struct {
	DB            *sql.DB
	Loc           *time.Location
	Dispatcher    *notify.Dispatcher
	Updater       *update.Checker
	OnRestart     func()
	AuthCfg       AuthConfig
	BackupDir     string
	BackupKeep    int
	RateLimiter   *auth.RateLimiter
	NowFunc       func() time.Time
	LLMHTTPClient *http.Client
}

func (s *Server) loc() *time.Location {
	if s.Loc != nil {
		return s.Loc
	}
	return clock.LoadLocation("")
}

func (s *Server) now() time.Time {
	if s.NowFunc != nil {
		return s.NowFunc().In(s.loc())
	}
	return time.Now().In(s.loc())
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	// Health & Auth
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/auth/status", s.handleAuthStatus)
	mux.HandleFunc("POST /api/auth/login", s.handleAuthLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleAuthLogout)
	mux.HandleFunc("POST /api/auth/2fa/setup", s.handle2FASetup)
	mux.HandleFunc("POST /api/auth/2fa/confirm", s.handle2FAConfirm)
	mux.HandleFunc("POST /api/auth/2fa/disable", s.handle2FADisable)
	mux.HandleFunc("GET /api/auth/sessions", s.handleListSessions)
	mux.HandleFunc("DELETE /api/auth/sessions/{id}", s.handleRevokeSession)
	mux.HandleFunc("DELETE /api/auth/sessions", s.handleRevokeAllSessions)

	// Board & Briefing
	mux.HandleFunc("GET /api/board", s.handleGetBoard)
	mux.HandleFunc("GET /api/briefing", s.handleGetBriefing)

	// Columns
	mux.HandleFunc("GET /api/columns", s.handleListColumns)
	mux.HandleFunc("POST /api/columns", s.handleCreateColumn)
	mux.HandleFunc("PATCH /api/columns/{id}", s.handlePatchColumn)
	mux.HandleFunc("DELETE /api/columns/{id}", s.handleDeleteColumn)

	// Items
	mux.HandleFunc("GET /api/items", s.handleListItems)
	mux.HandleFunc("POST /api/items", s.handleCreateItem)
	mux.HandleFunc("POST /api/items/reorder", s.handleReorderItems)
	mux.HandleFunc("GET /api/items/{id}", s.handleGetItem)
	mux.HandleFunc("PATCH /api/items/{id}", s.handlePatchItem)
	mux.HandleFunc("POST /api/items/{id}/complete", s.handleCompleteItem)
	mux.HandleFunc("DELETE /api/items/{id}", s.handleDeleteItem)
	mux.HandleFunc("POST /api/items/{id}/logs", s.handleAppendLog)
	mux.HandleFunc("PATCH /api/items/{id}/logs/{logId}", s.handleUpdateLog)
	mux.HandleFunc("DELETE /api/items/{id}/logs/{logId}", s.handleDeleteLog)
	mux.HandleFunc("POST /api/items/{id}/refs", s.handleAppendRef)
	mux.HandleFunc("PATCH /api/items/{id}/refs/{index}", s.handleUpdateRef)
	mux.HandleFunc("DELETE /api/items/{id}/refs/{index}", s.handleDeleteRef)

	// Multi-message Staging Inbox
	mux.HandleFunc("POST /api/inbox/stage", s.handleInboxStage)
	mux.HandleFunc("GET /api/inbox/stage", s.handleInboxList)
	mux.HandleFunc("POST /api/inbox/stage/clear", s.handleInboxClear)
	mux.HandleFunc("DELETE /api/inbox/stage", s.handleInboxClear)
	mux.HandleFunc("POST /api/inbox/commit", s.handleInboxCommit)

	// AI Smart Paste & OpenAI-Compatible Endpoint Test
	mux.HandleFunc("POST /api/ai/parse-chat", s.handleAIParseChat)
	mux.HandleFunc("POST /api/ai/test", s.handleAITest)

	// Settings, Notify, Backups, Exports, OTA Update
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	mux.HandleFunc("POST /api/notify/test", s.handleTestNotify)
	mux.HandleFunc("GET /api/backup", s.handleListBackups)
	mux.HandleFunc("POST /api/backup", s.handleRunBackup)
	mux.HandleFunc("GET /api/export/json", s.handleExportJSON)
	mux.HandleFunc("GET /api/export/markdown", s.handleExportMarkdown)
	mux.HandleFunc("GET /api/update/check", s.handleUpdateCheck)
	mux.HandleFunc("POST /api/update/apply", s.handleUpdateApply)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"version": version.Version,
		"repo":    version.EffectiveRepo(),
		"time":    clock.FormatTime(s.now()),
	})
}

func (s *Server) handleGetBoard(w http.ResponseWriter, r *http.Request) {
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
	annotateItems(items, cols, cfg, s.now())

	var stagedCount int
	_ = s.DB.QueryRow("SELECT COUNT(*) FROM inbox_buffer").Scan(&stagedCount)

	writeJSON(w, http.StatusOK, map[string]any{
		"columns":            cols,
		"items":              items,
		"actor":              ActorFromContext(r.Context()),
		"now":                clock.FormatTime(s.now()),
		"timezone":           s.loc().String(),
		"staged_inbox_count": stagedCount,
		"custom_ref_rules":   cfg.CustomRefRules,
	})
}

func (s *Server) handleGetBriefing(w http.ResponseWriter, r *http.Request) {
	cols, err := s.listColumns()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	inactiveCols := map[string]bool{}
	for _, c := range cols {
		if c.IsArchive || c.IsFuture {
			inactiveCols[c.ID] = true
		}
	}

	items, err := s.listItems()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	now := s.now()
	cfg, _ := db.LoadAppSettings(s.DB)
	annotateItems(items, cols, cfg, now)

	todayEnd := clock.FormatDate(now) + " 23:59"
	br := db.Briefing{
		GeneratedAt:   clock.FormatTime(now),
		QuickChores:   []db.BriefingItem{},
		PeoplePings:   []db.BriefingItem{},
		ActiveIssues:  []db.BriefingItem{},
		StaleItems:    []db.BriefingItem{},
		QuickSync5Min: []db.BriefingQuickSync{},
	}

	for _, it := range items {
		if inactiveCols[it.ColumnID] {
			continue
		}
		if it.NeedsReview {
			br.PendingReviewCount++
		}
		entry := db.BriefingItem{
			ID:        it.ID,
			Kind:      it.Kind,
			Title:     it.Title,
			Due:       it.Due,
			DueAt:     it.DueAt,
			IsOverdue: it.IsOverdue,
			Person:    it.Person,
			Source:    it.Source,
			WaitingOn: it.WaitingOn,
			StaleDays: it.StaleDays,
			Reason:    it.StaleReason,
		}
		if it.Kind == db.KindQuick {
			if it.DueAt == "" || it.DueAt <= todayEnd {
				if it.Person != "" {
					br.PeoplePings = append(br.PeoplePings, entry)
				} else {
					br.QuickChores = append(br.QuickChores, entry)
				}
			}
		}
		if it.Kind == db.KindIssue {
			br.ActiveIssues = append(br.ActiveIssues, entry)
		}
		if it.WaitingOn != "" && !(it.Kind == db.KindQuick && it.Person != "") {
			br.PeoplePings = append(br.PeoplePings, entry)
		}
		if it.IsStale {
			br.StaleItems = append(br.StaleItems, entry)
		}
		for _, line := range strings.Split(it.Markdown, "\n") {
			if m := reQuickSync.FindStringSubmatch(line); len(m) == 2 {
				br.QuickSync5Min = append(br.QuickSync5Min, db.BriefingQuickSync{
					ItemID:  it.ID,
					Project: it.Title,
					Topic:   strings.TrimSpace(m[1]),
				})
			}
		}
	}
	_ = s.DB.QueryRow("SELECT COUNT(*) FROM inbox_buffer").Scan(&br.StagedInboxCount)
	writeJSON(w, http.StatusOK, br)
}

func (s *Server) handleListColumns(w http.ResponseWriter, r *http.Request) {
	cols, err := s.listColumns()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"columns": cols})
}

func (s *Server) handleCreateColumn(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		IsFuture bool   `json:"is_future"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "column name is required"})
		return
	}
	colID := strings.TrimSpace(body.ID)
	if colID == "" {
		colID = "col_" + randHex(3)
	}
	if !reColID.MatchString(colID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid column id (2-32 alphanumeric/_/-)"})
		return
	}

	var maxPos int
	_ = s.DB.QueryRow("SELECT COALESCE(MAX(position), 0) FROM columns WHERE is_archive = 0 AND is_future = 0").Scan(&maxPos)
	_, _ = s.DB.Exec("UPDATE columns SET position = position + 1 WHERE position > ?", maxPos)
	if _, err := s.DB.Exec(
		"INSERT INTO columns (id, name, position, is_archive, is_future) VALUES (?, ?, ?, 0, ?)",
		colID, truncate(name, 40), maxPos+1, db.BoolToInt(body.IsFuture),
	); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.normalizeColumnPositions()
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": colID, "name": truncate(name, 40)})
}

func (s *Server) handlePatchColumn(w http.ResponseWriter, r *http.Request) {
	colID := r.PathValue("id")
	cols, err := s.listColumns()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	idx := -1
	for i, c := range cols {
		if c.ID == colID {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "column not found"})
		return
	}

	var body struct {
		Name     *string `json:"name"`
		Position *int    `json:"position"`
		Move     string  `json:"move"` // "left" | "right"
		IsFuture *bool   `json:"is_future"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if body.Name != nil {
		n := strings.TrimSpace(*body.Name)
		if n == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "column name cannot be empty"})
			return
		}
		_, _ = s.DB.Exec("UPDATE columns SET name = ? WHERE id = ?", truncate(n, 40), colID)
	}
	if body.IsFuture != nil && !cols[idx].IsArchive {
		_, _ = s.DB.Exec("UPDATE columns SET is_future = ? WHERE id = ?", db.BoolToInt(*body.IsFuture), colID)
	}
	if body.Move == "left" && idx > 0 {
		// Swap with adjacent column of same active/folded group if possible.
		prev := cols[idx-1]
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", prev.Position, colID)
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", cols[idx].Position, prev.ID)
		s.normalizeColumnPositions()
	} else if body.Move == "right" && idx < len(cols)-1 {
		next := cols[idx+1]
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", next.Position, colID)
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", cols[idx].Position, next.ID)
		s.normalizeColumnPositions()
	} else if body.Position != nil {
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", *body.Position, colID)
		s.normalizeColumnPositions()
	}

	updated, _ := s.listColumns()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "columns": updated})
}

func (s *Server) handleDeleteColumn(w http.ResponseWriter, r *http.Request) {
	colID := r.PathValue("id")
	var isArchive int
	if err := s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", colID).Scan(&isArchive); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "column not found"})
		return
	}
	if isArchive == 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cannot delete archive column"})
		return
	}
	var fallbackID string
	if err := s.DB.QueryRow(
		"SELECT id FROM columns WHERE id != ? AND is_archive = 0 ORDER BY is_future ASC, position ASC LIMIT 1", colID,
	).Scan(&fallbackID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "at least one active column must remain"})
		return
	}
	_, _ = s.DB.Exec("UPDATE items SET column_id = ? WHERE column_id = ?", fallbackID, colID)
	_, _ = s.DB.Exec("DELETE FROM columns WHERE id = ?", colID)
	s.normalizeColumnPositions()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "moved_to": fallbackID})
}

func (s *Server) normalizeColumnPositions() {
	rows, err := s.DB.Query("SELECT id FROM columns ORDER BY position ASC, id ASC")
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()
	for i, id := range ids {
		_, _ = s.DB.Exec("UPDATE columns SET position = ? WHERE id = ?", i+1, id)
	}
}

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	kindFilter := strings.TrimSpace(r.URL.Query().Get("kind"))
	sourceFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("source")))
	parentFilter := strings.TrimSpace(r.URL.Query().Get("parent_id"))
	colFilter := strings.TrimSpace(r.URL.Query().Get("column_id"))
	reviewFilter := strings.TrimSpace(r.URL.Query().Get("needs_review"))
	incArchParam := strings.TrimSpace(r.URL.Query().Get("include_archived"))

	// Include archived items automatically when searching with q so historical resolutions are always surfaced.
	includeArchived := incArchParam == "1" || incArchParam == "true" || (incArchParam == "" && q != "")

	cols, err := s.listColumns()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	archCols := map[string]bool{}
	for _, c := range cols {
		if c.IsArchive {
			archCols[c.ID] = true
		}
	}

	items, err := s.listItems()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	cfg, _ := db.LoadAppSettings(s.DB)
	annotateItems(items, cols, cfg, s.now())

	filtered := []db.Item{}
	for _, it := range items {
		if !includeArchived && archCols[it.ColumnID] && colFilter == "" {
			continue
		}
		if kindFilter != "" && string(it.Kind) != kindFilter {
			continue
		}
		if sourceFilter != "" && !strings.Contains(strings.ToLower(it.Source), sourceFilter) {
			continue
		}
		if parentFilter != "" && it.ParentID != parentFilter {
			continue
		}
		if colFilter != "" && it.ColumnID != colFilter {
			continue
		}
		if reviewFilter == "1" || reviewFilter == "true" {
			if !it.NeedsReview {
				continue
			}
		}
		if q != "" && !itemMatchesQuery(it, q) {
			continue
		}
		filtered = append(filtered, it)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": filtered, "count": len(filtered)})
}

func itemMatchesQuery(it db.Item, q string) bool {
	haystack := strings.ToLower(strings.Join([]string{
		it.ID, it.Title, it.Markdown, it.Source, it.Resolution,
		it.Person, it.WaitingOn, strings.Join(it.Tags, " "),
	}, " "))
	if strings.Contains(haystack, q) {
		return true
	}
	for _, rf := range it.Refs {
		if strings.Contains(strings.ToLower(rf.Label+" "+rf.URI), q) {
			return true
		}
	}
	for _, l := range it.Logs {
		if strings.Contains(strings.ToLower(l.Text+" "+l.Evidence), q) {
			return true
		}
	}
	return false
}

func (s *Server) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	actor := ActorFromContext(r.Context())
	var body struct {
		ColumnID    string   `json:"column_id"`
		Kind        db.Kind  `json:"kind"`
		ParentID    string   `json:"parent_id"`
		Title       string   `json:"title"`
		Markdown    string   `json:"markdown"`
		Source      string   `json:"source"`
		Resolution  string   `json:"resolution"`
		Due         string   `json:"due"`
		DueAt       string   `json:"due_at"`
		Repeat      string   `json:"repeat"`
		Person      string   `json:"person"`
		WaitingOn   string   `json:"waiting_on"`
		Refs        []db.Ref `json:"refs"`
		Tags        []string `json:"tags"`
		Priority    int      `json:"priority"`
		NeedsReview *bool    `json:"needs_review"`
		Evidence    string   `json:"evidence"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	item, err := s.createItemInternal(actor, createItemInput{
		ColumnID:    body.ColumnID,
		Kind:        body.Kind,
		ParentID:    body.ParentID,
		Title:       body.Title,
		Markdown:    body.Markdown,
		Source:      body.Source,
		Resolution:  body.Resolution,
		Due:         body.Due,
		DueAt:       body.DueAt,
		Repeat:      body.Repeat,
		Person:      body.Person,
		WaitingOn:   body.WaitingOn,
		Refs:        body.Refs,
		Tags:        body.Tags,
		Priority:    body.Priority,
		NeedsReview: body.NeedsReview,
		Evidence:    body.Evidence,
		CreatedBy:   actor,
	})
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "AI guardrail:") {
			status = http.StatusForbidden
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": item.ID, "item": item})
}

type createItemInput struct {
	ColumnID    string
	Kind        db.Kind
	ParentID    string
	Title       string
	Markdown    string
	Source      string
	Resolution  string
	Due         string
	DueAt       string
	Repeat      string
	Person      string
	WaitingOn   string
	Refs        []db.Ref
	Tags        []string
	Priority    int
	NeedsReview *bool
	Evidence    string
	CreatedBy   db.Actor
}

func (s *Server) createItemInternal(actor db.Actor, in createItemInput) (db.Item, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return db.Item{}, fmt.Errorf("title is required")
	}
	if in.Kind == "" {
		in.Kind = db.KindQuick
	}
	if !db.ValidKind(in.Kind) {
		return db.Item{}, fmt.Errorf("kind must be 'quick', 'issue', or 'project'")
	}
	in.Repeat = strings.TrimSpace(in.Repeat)
	if !db.ValidRepeat(in.Repeat) {
		return db.Item{}, fmt.Errorf("invalid repeat rule")
	}
	if in.Repeat != "" && in.Kind != db.KindQuick {
		return db.Item{}, fmt.Errorf("repeat is only supported on quick items")
	}

	parentID := strings.TrimSpace(in.ParentID)
	if err := s.validateParentLink("", in.Kind, parentID); err != nil {
		return db.Item{}, err
	}

	colID := strings.TrimSpace(in.ColumnID)
	if colID == "" {
		colID = s.defaultColumnForKind(in.Kind)
	}
	var isArchive int
	if err := s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", colID).Scan(&isArchive); err != nil {
		return db.Item{}, fmt.Errorf("invalid column_id")
	}
	if actor == db.ActorAI && isArchive == 1 {
		return db.Item{}, fmt.Errorf("AI guardrail: AI cannot create items directly in archive")
	}

	dueAt, err := clock.NormalizeDueAt(in.DueAt, s.loc())
	if err != nil {
		return db.Item{}, fmt.Errorf("invalid due_at: %w", err)
	}
	dueText := strings.TrimSpace(in.Due)
	if dueText == "" && dueAt != "" {
		dueText = dueAt
	}

	needsReview := false
	if actor == db.ActorAI || in.CreatedBy == db.ActorInbox {
		needsReview = true
	} else if in.NeedsReview != nil {
		needsReview = *in.NeedsReview
	}

	if in.Refs == nil {
		in.Refs = []db.Ref{}
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}
	cleanRefs := make([]db.Ref, 0, len(in.Refs))
	for _, rf := range in.Refs {
		u := strings.TrimSpace(rf.URI)
		if u == "" {
			continue
		}
		typ := strings.TrimSpace(rf.Type)
		if typ == "" {
			typ = detectRefType(u)
		}
		lbl := strings.TrimSpace(rf.Label)
		if lbl == "" {
			lbl = u
		}
		cleanRefs = append(cleanRefs, db.Ref{Type: truncate(typ, 32), Label: truncate(lbl, 80), URI: truncate(u, 500)})
	}
	refsJSON, _ := json.Marshal(cleanRefs)
	tagsJSON, _ := json.Marshal(in.Tags)

	ts := clock.FormatTime(s.now())
	id := s.nextItemID()
	createdBy := in.CreatedBy
	if createdBy == "" {
		createdBy = actor
	}

	priority := in.Priority
	if priority < 0 {
		priority = 0
	} else if priority > 4 {
		priority = 4
	}
	var maxPos float64
	_ = s.DB.QueryRow("SELECT COALESCE(MAX(position), 0) FROM items WHERE column_id = ?", colID).Scan(&maxPos)
	pos := maxPos + 1000

	if _, err := s.DB.Exec(
		`INSERT INTO items (
			id, column_id, kind, parent_id, title, markdown, source, resolution,
			due, due_at, reminded_at, repeat, person, waiting_on, refs_json, tags_json,
			priority, position, created_by, needs_review, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, colID, string(in.Kind), parentID,
		truncate(title, 200), truncate(in.Markdown, 20000), truncate(strings.TrimSpace(in.Source), 100), truncate(strings.TrimSpace(in.Resolution), 2000),
		truncate(dueText, 60), dueAt, in.Repeat,
		truncate(strings.TrimSpace(in.Person), 60), truncate(strings.TrimSpace(in.WaitingOn), 80),
		string(refsJSON), string(tagsJSON),
		priority, pos, string(createdBy), db.BoolToInt(needsReview), ts, ts,
	); err != nil {
		return db.Item{}, err
	}

	if ev := strings.TrimSpace(in.Evidence); ev != "" {
		_, _ = s.DB.Exec(
			"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			"L-"+randHex(4), id, string(actor), "创建条目", truncate(ev, 200), ts,
		)
	}

	item, _ := s.loadItemByID(id)
	return item, nil
}

func (s *Server) validateParentLink(selfID string, kind db.Kind, parentID string) error {
	if parentID == "" {
		return nil
	}
	if kind == db.KindProject {
		return fmt.Errorf("strict 1-level linkage: project items cannot have a parent_id")
	}
	if selfID != "" && parentID == selfID {
		return fmt.Errorf("item cannot link to itself")
	}
	var parentKind string
	if err := s.DB.QueryRow("SELECT kind FROM items WHERE id = ?", parentID).Scan(&parentKind); err != nil {
		return fmt.Errorf("parent project %s not found", parentID)
	}
	if db.Kind(parentKind) != db.KindProject {
		return fmt.Errorf("strict 1-level linkage: parent_id must reference a project item")
	}
	return nil
}

func (s *Server) defaultColumnForKind(kind db.Kind) string {
	cols, err := s.listColumns()
	if err != nil || len(cols) == 0 {
		return "inbox"
	}
	preferred := "inbox"
	switch kind {
	case db.KindIssue:
		preferred = "issues"
	case db.KindProject:
		preferred = "doing"
	}
	for _, c := range cols {
		if c.ID == preferred && !c.IsArchive {
			return c.ID
		}
	}
	for _, c := range cols {
		if !c.IsArchive && !c.IsFuture {
			return c.ID
		}
	}
	return cols[0].ID
}

func (s *Server) handleGetItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.loadItemByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handlePatchItem(w http.ResponseWriter, r *http.Request) {
	actor := ActorFromContext(r.Context())
	id := r.PathValue("id")

	var curCol, curKind, curParent, curTitle, curRes, curDueAt string
	err := s.DB.QueryRow(
		"SELECT column_id, kind, parent_id, title, resolution, due_at FROM items WHERE id = ?",
		id,
	).Scan(&curCol, &curKind, &curParent, &curTitle, &curRes, &curDueAt)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}

	var body map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	// Hard AI guardrail: cannot overwrite human-authored core fields or confirm review flags.
	if actor == db.ActorAI {
		for _, forbidden := range []string{"title", "markdown", "kind", "resolution", "parent_id", "repeat", "needs_review", "priority", "position"} {
			if _, exists := body[forbidden]; exists {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": fmt.Sprintf("AI guardrail: cannot modify %s directly; use POST /api/items/{id}/logs instead", forbidden),
				})
				return
			}
		}
	}

	newKind := db.Kind(curKind)
	if v, ok := body["kind"].(string); ok {
		if !db.ValidKind(db.Kind(v)) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid kind"})
			return
		}
		newKind = db.Kind(v)
	}

	newParent := curParent
	if v, ok := body["parent_id"].(string); ok {
		newParent = strings.TrimSpace(v)
	}
	if _, hasKind := body["kind"]; hasKind || body["parent_id"] != nil {
		if err := s.validateParentLink(id, newKind, newParent); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}

	var sets []string
	var args []any

	var movingToArchive bool
	var wasArchived int
	_ = s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", curCol).Scan(&wasArchived)

	if v, ok := body["column_id"].(string); ok {
		var isArchive int
		if err := s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", v).Scan(&isArchive); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid column_id"})
			return
		}
		if actor == db.ActorAI && isArchive == 1 {
			if db.Kind(curKind) == db.KindQuick {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "AI guardrail: cannot auto-archive human quick items",
				})
				return
			}
			if db.Kind(curKind) == db.KindIssue && strings.TrimSpace(curRes) == "" {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "AI guardrail: cannot archive an issue without a human resolution",
				})
				return
			}
		}
		movingToArchive = wasArchived == 0 && isArchive == 1
		sets = append(sets, "column_id = ?")
		args = append(args, v)
	}

	if v, ok := body["priority"].(float64); ok {
		p := int(v)
		if p < 0 {
			p = 0
		} else if p > 4 {
			p = 4
		}
		sets = append(sets, "priority = ?")
		args = append(args, p)
	}
	if v, ok := body["position"].(float64); ok {
		sets = append(sets, "position = ?")
		args = append(args, v)
	}
	if _, hasKind := body["kind"]; hasKind {
		sets = append(sets, "kind = ?")
		args = append(args, string(newKind))
		if newKind != db.KindQuick {
			sets = append(sets, "repeat = ?")
			args = append(args, "")
		}
	}
	if body["parent_id"] != nil {
		sets = append(sets, "parent_id = ?")
		args = append(args, newParent)
	}

	strFields := map[string]int{
		"title":      200,
		"markdown":   20000,
		"source":     100,
		"resolution": 2000,
		"due":        60,
		"person":     60,
		"waiting_on": 80,
	}
	newRes := curRes
	newTitle := curTitle
	for k, maxLen := range strFields {
		if v, ok := body[k].(string); ok {
			val := truncate(v, maxLen)
			sets = append(sets, k+" = ?")
			args = append(args, val)
			if k == "resolution" {
				newRes = strings.TrimSpace(val)
			}
			if k == "title" {
				newTitle = strings.TrimSpace(val)
			}
		}
	}

	if v, ok := body["due_at"].(string); ok {
		norm, err := clock.NormalizeDueAt(v, s.loc())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid due_at"})
			return
		}
		sets = append(sets, "due_at = ?")
		args = append(args, norm)
		// Clear reminded_at whenever due_at changes so the new schedule notifies properly.
		if norm != curDueAt {
			sets = append(sets, "reminded_at = ''")
		}
	}

	if v, ok := body["repeat"].(string); ok {
		v = strings.TrimSpace(v)
		if !db.ValidRepeat(v) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid repeat rule"})
			return
		}
		if v != "" && newKind != db.KindQuick {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "repeat is only supported on quick items"})
			return
		}
		sets = append(sets, "repeat = ?")
		args = append(args, v)
	}

	if rawTags, ok := body["tags"].([]any); ok {
		tags := []string{}
		for _, t := range rawTags {
			if s, ok := t.(string); ok && strings.TrimSpace(s) != "" {
				tags = append(tags, truncate(strings.TrimSpace(s), 30))
			}
		}
		b, _ := json.Marshal(tags)
		sets = append(sets, "tags_json = ?")
		args = append(args, string(b))
	}

	if v, ok := body["needs_review"].(bool); ok && actor == db.ActorHuman {
		sets = append(sets, "needs_review = ?")
		args = append(args, db.BoolToInt(v))
	}

	if len(sets) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no valid fields to update"})
		return
	}

	ts := clock.FormatTime(s.now())
	sets = append(sets, "updated_at = ?")
	args = append(args, ts, id)

	if _, err := s.DB.Exec("UPDATE items SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Automatic parent sync log when a linked quick/issue item is archived.
	if movingToArchive && newParent != "" {
		kindName := "琐事"
		if newKind == db.KindIssue {
			kindName = "现场问题"
		}
		msg := fmt.Sprintf("关联项 %s（%s）已归档：%s", id, kindName, newTitle)
		if newRes != "" {
			msg += "｜解决方案：" + newRes
		}
		_, _ = s.DB.Exec(
			"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, 'system', ?, ?, ?)",
			"L-"+randHex(4), newParent, truncate(msg, 1000), "archive:"+id, ts,
		)
		_, _ = s.DB.Exec("UPDATE items SET updated_at = ? WHERE id = ?", ts, newParent)
	}

	item, _ := s.loadItemByID(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "updated_at": ts, "item": item})
}

func (s *Server) handleCompleteItem(w http.ResponseWriter, r *http.Request) {
	actor := ActorFromContext(r.Context())
	if actor == db.ActorAI {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "AI guardrail: AI cannot complete or archive human items",
		})
		return
	}
	id := r.PathValue("id")
	var kind, repeat, dueAt, parentID, title, curCol string
	err := s.DB.QueryRow(
		"SELECT kind, repeat, due_at, parent_id, title, column_id FROM items WHERE id = ?",
		id,
	).Scan(&kind, &repeat, &dueAt, &parentID, &title, &curCol)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}

	now := s.now()
	ts := clock.FormatTime(now)

	if db.Kind(kind) == db.KindQuick && repeat != "" {
		nextTime, label := clock.NextRecurrence(repeat, dueAt, now, s.loc())
		nextDueAt := clock.FormatTime(nextTime)
		_, err := s.DB.Exec(
			"UPDATE items SET due_at = ?, due = ?, reminded_at = '', updated_at = ? WHERE id = ?",
			nextDueAt, label+" · "+nextTime.Format("01-02"), ts, id,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		_, _ = s.DB.Exec(
			"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, 'human', ?, ?, ?)",
			"L-"+randHex(4), id, fmt.Sprintf("完成本期，已自动滚至下一周期：%s", nextDueAt), "repeat:"+repeat, ts,
		)
		item, _ := s.loadItemByID(id)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": "recurred", "next_due_at": nextDueAt, "item": item})
		return
	}

	var archID string
	if err := s.DB.QueryRow("SELECT id FROM columns WHERE is_archive = 1 ORDER BY position ASC LIMIT 1").Scan(&archID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no archive column found"})
		return
	}
	var wasArch int
	_ = s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", curCol).Scan(&wasArch)
	_, _ = s.DB.Exec("UPDATE items SET column_id = ?, updated_at = ? WHERE id = ?", archID, ts, id)
	if wasArch == 0 && parentID != "" {
		kindName := "琐事"
		if db.Kind(kind) == db.KindIssue {
			kindName = "现场问题"
		}
		_, _ = s.DB.Exec(
			"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, 'system', ?, ?, ?)",
			"L-"+randHex(4), parentID, truncate(fmt.Sprintf("关联项 %s（%s）已归档：%s", id, kindName, title), 1000), "archive:"+id, ts,
		)
		_, _ = s.DB.Exec("UPDATE items SET updated_at = ? WHERE id = ?", ts, parentID)
	}
	item, _ := s.loadItemByID(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": "archived", "previous_column_id": curCol, "item": item})
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	// Detach any child items before deleting a project.
	_, _ = s.DB.Exec("UPDATE items SET parent_id = '' WHERE parent_id = ?", id)
	res, err := s.DB.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAppendLog(w http.ResponseWriter, r *http.Request) {
	actor := ActorFromContext(r.Context())
	itemID := r.PathValue("id")
	var exists string
	if err := s.DB.QueryRow("SELECT id FROM items WHERE id = ?", itemID).Scan(&exists); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	var body struct {
		Text     string `json:"text"`
		Evidence string `json:"evidence"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "log text is required"})
		return
	}
	logActor := db.ActorHuman
	if actor == db.ActorAI {
		logActor = db.ActorAI
	}
	ts := clock.FormatTime(s.now())
	logID := "L-" + randHex(4)
	if _, err := s.DB.Exec(
		"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		logID, itemID, string(logActor), truncate(text, 1500), truncate(strings.TrimSpace(body.Evidence), 200), ts,
	); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_, _ = s.DB.Exec("UPDATE items SET updated_at = ? WHERE id = ?", ts, itemID)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": logID, "actor": logActor, "created_at": ts})
}

func (s *Server) handleUpdateLog(w http.ResponseWriter, r *http.Request) {
	if ActorFromContext(r.Context()) == db.ActorAI {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "AI tokens cannot edit logs"})
		return
	}
	itemID := r.PathValue("id")
	logID := r.PathValue("logId")
	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "log text is required"})
		return
	}
	res, err := s.DB.Exec("UPDATE logs SET text = ? WHERE id = ? AND item_id = ?", truncate(text, 1500), logID, itemID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "log not found"})
		return
	}
	ts := clock.FormatTime(s.now())
	_, _ = s.DB.Exec("UPDATE items SET updated_at = ? WHERE id = ?", ts, itemID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": logID, "text": truncate(text, 1500)})
}

func (s *Server) handleDeleteLog(w http.ResponseWriter, r *http.Request) {
	if ActorFromContext(r.Context()) == db.ActorAI {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "AI tokens cannot delete logs"})
		return
	}
	itemID := r.PathValue("id")
	logID := r.PathValue("logId")
	res, err := s.DB.Exec("DELETE FROM logs WHERE id = ? AND item_id = ?", logID, itemID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "log not found"})
		return
	}
	ts := clock.FormatTime(s.now())
	_, _ = s.DB.Exec("UPDATE items SET updated_at = ? WHERE id = ?", ts, itemID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": logID})
}

func (s *Server) handleAppendRef(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	var refsRaw string
	if err := s.DB.QueryRow("SELECT refs_json FROM items WHERE id = ?", itemID).Scan(&refsRaw); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	var ref db.Ref
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&ref); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	ref.URI = strings.TrimSpace(ref.URI)
	if ref.URI == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "uri is required"})
		return
	}
	if ref.Type == "" {
		ref.Type = detectRefType(ref.URI)
	}
	if ref.Label == "" {
		ref.Label = ref.URI
	}
	var refs []db.Ref
	_ = json.Unmarshal([]byte(refsRaw), &refs)
	refs = append(refs, db.Ref{
		Type:  truncate(ref.Type, 32),
		Label: truncate(strings.TrimSpace(ref.Label), 80),
		URI:   truncate(ref.URI, 500),
	})
	out, _ := json.Marshal(refs)
	ts := clock.FormatTime(s.now())
	_, _ = s.DB.Exec("UPDATE items SET refs_json = ?, updated_at = ? WHERE id = ?", string(out), ts, itemID)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "refs": refs})
}

func (s *Server) handleUpdateRef(w http.ResponseWriter, r *http.Request) {
	if ActorFromContext(r.Context()) == db.ActorAI {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "AI guardrail: AI tokens cannot overwrite existing refs"})
		return
	}
	itemID := r.PathValue("id")
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || idx < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid ref index"})
		return
	}
	var refsRaw string
	if err := s.DB.QueryRow("SELECT refs_json FROM items WHERE id = ?", itemID).Scan(&refsRaw); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	var refs []db.Ref
	_ = json.Unmarshal([]byte(refsRaw), &refs)
	if idx >= len(refs) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ref index out of range"})
		return
	}
	var patch db.Ref
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&patch); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	uri := strings.TrimSpace(patch.URI)
	if uri == "" {
		uri = refs[idx].URI
	}
	if uri == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "uri is required"})
		return
	}
	lbl := strings.TrimSpace(patch.Label)
	if lbl == "" {
		lbl = uri
	}
	typ := strings.TrimSpace(patch.Type)
	if typ == "" {
		typ = detectRefType(uri)
	}
	refs[idx] = db.Ref{
		Type:  truncate(typ, 32),
		Label: truncate(lbl, 80),
		URI:   truncate(uri, 500),
	}
	out, _ := json.Marshal(refs)
	ts := clock.FormatTime(s.now())
	_, _ = s.DB.Exec("UPDATE items SET refs_json = ?, updated_at = ? WHERE id = ?", string(out), ts, itemID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "refs": refs})
}

func (s *Server) handleDeleteRef(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || idx < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid ref index"})
		return
	}
	var refsRaw string
	if err := s.DB.QueryRow("SELECT refs_json FROM items WHERE id = ?", itemID).Scan(&refsRaw); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	var refs []db.Ref
	_ = json.Unmarshal([]byte(refsRaw), &refs)
	if idx >= len(refs) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ref index out of range"})
		return
	}
	refs = append(refs[:idx], refs[idx+1:]...)
	out, _ := json.Marshal(refs)
	ts := clock.FormatTime(s.now())
	_, _ = s.DB.Exec("UPDATE items SET refs_json = ?, updated_at = ? WHERE id = ?", string(out), ts, itemID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "refs": refs})
}

func (s *Server) listColumns() ([]db.Column, error) {
	rows, err := s.DB.Query("SELECT id, name, position, is_archive, is_future FROM columns ORDER BY position ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := []db.Column{}
	for rows.Next() {
		var c db.Column
		var isArch, isFut int
		if err := rows.Scan(&c.ID, &c.Name, &c.Position, &isArch, &isFut); err != nil {
			return nil, err
		}
		c.IsArchive = isArch == 1
		c.IsFuture = isFut == 1
		cols = append(cols, c)
	}
	return cols, nil
}

func (s *Server) handleReorderItems(w http.ResponseWriter, r *http.Request) {
	if ActorFromContext(r.Context()) == db.ActorAI {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "AI tokens cannot reorder items"})
		return
	}
	var body struct {
		ColumnID string   `json:"column_id"`
		ItemIDs  []string `json:"item_ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	colID := strings.TrimSpace(body.ColumnID)
	if colID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "column_id is required"})
		return
	}
	var isArchive int
	if err := s.DB.QueryRow("SELECT is_archive FROM columns WHERE id = ?", colID).Scan(&isArchive); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid column_id"})
		return
	}
	ts := clock.FormatTime(s.now())
	tx, err := s.DB.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer func() { _ = tx.Rollback() }()
	for i, itemID := range body.ItemIDs {
		pos := float64((i + 1) * 1000)
		var prevCol string
		if err := tx.QueryRow("SELECT column_id FROM items WHERE id = ?", itemID).Scan(&prevCol); err != nil {
			continue
		}
		if prevCol != colID {
			if _, err := tx.Exec("UPDATE items SET column_id = ?, position = ?, updated_at = ? WHERE id = ?", colID, pos, ts, itemID); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		} else {
			if _, err := tx.Exec("UPDATE items SET position = ? WHERE id = ?", pos, itemID); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
	}
	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "updated_at": ts})
}

func (s *Server) listItems() ([]db.Item, error) {
	logRows, err := s.DB.Query("SELECT id, item_id, actor, text, evidence, created_at FROM logs ORDER BY created_at DESC, rowid DESC")
	if err != nil {
		return nil, err
	}
	logsByItem := map[string][]db.LogEntry{}
	for logRows.Next() {
		var l db.LogEntry
		if err := logRows.Scan(&l.ID, &l.ItemID, &l.Actor, &l.Text, &l.Evidence, &l.CreatedAt); err != nil {
			_ = logRows.Close()
			return nil, err
		}
		logsByItem[l.ItemID] = append(logsByItem[l.ItemID], l)
	}
	_ = logRows.Close()

	rows, err := s.DB.Query(`
		SELECT id, column_id, kind, parent_id, title, markdown, source, resolution,
		       due, due_at, reminded_at, repeat, person, waiting_on, refs_json, tags_json,
		       priority, position, created_by, needs_review, created_at, updated_at
		FROM items ORDER BY position ASC, updated_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []db.Item{}
	for rows.Next() {
		var it db.Item
		var refsRaw, tagsRaw string
		var nr int
		if err := rows.Scan(
			&it.ID, &it.ColumnID, &it.Kind, &it.ParentID, &it.Title, &it.Markdown,
			&it.Source, &it.Resolution, &it.Due, &it.DueAt, &it.RemindedAt, &it.Repeat,
			&it.Person, &it.WaitingOn, &refsRaw, &tagsRaw,
			&it.Priority, &it.Position, &it.CreatedBy, &nr, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		it.NeedsReview = nr == 1
		it.Refs = []db.Ref{}
		it.Tags = []string{}
		_ = json.Unmarshal([]byte(refsRaw), &it.Refs)
		_ = json.Unmarshal([]byte(tagsRaw), &it.Tags)
		it.Logs = logsByItem[it.ID]
		if it.Logs == nil {
			it.Logs = []db.LogEntry{}
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *Server) loadItemByID(id string) (db.Item, error) {
	cols, err := s.listColumns()
	if err != nil {
		return db.Item{}, err
	}
	items, err := s.listItems()
	if err != nil {
		return db.Item{}, err
	}
	cfg, _ := db.LoadAppSettings(s.DB)
	annotateItems(items, cols, cfg, s.now())

	var found *db.Item
	for i := range items {
		if items[i].ID == id {
			found = &items[i]
			break
		}
	}
	if found == nil {
		return db.Item{}, sql.ErrNoRows
	}
	if found.Kind == db.KindProject {
		found.Children = []db.Item{}
		for _, ch := range items {
			if ch.ParentID == found.ID {
				found.Children = append(found.Children, ch)
			}
		}
	}
	return *found, nil
}

// annotateItems computes overdue status, stale alerts (suppressed by future due_at), parent titles, and child counts.
func annotateItems(items []db.Item, cols []db.Column, cfg db.AppSettings, now time.Time) {
	archCols := map[string]bool{}
	futCols := map[string]bool{}
	for _, c := range cols {
		if c.IsArchive {
			archCols[c.ID] = true
		}
		if c.IsFuture {
			futCols[c.ID] = true
		}
	}

	titles := map[string]string{}
	childTotal := map[string]int{}
	childOpen := map[string]int{}
	for i := range items {
		titles[items[i].ID] = items[i].Title
		if items[i].ParentID != "" {
			childTotal[items[i].ParentID]++
			if !archCols[items[i].ColumnID] {
				childOpen[items[i].ParentID]++
			}
		}
	}

	loc := now.Location()
	for i := range items {
		it := &items[i]
		it.ParentTitle = titles[it.ParentID]
		it.ChildCount = childTotal[it.ID]
		it.OpenChildCount = childOpen[it.ID]

		isInactive := archCols[it.ColumnID] || futCols[it.ColumnID]
		hasFutureDue := false
		if it.DueAt != "" && !archCols[it.ColumnID] {
			if dt, err := clock.ParseLocal(it.DueAt, loc); err == nil {
				if dt.After(now) {
					hasFutureDue = true
				} else {
					it.IsOverdue = true
				}
			}
		}

		// Stale detection only applies to active items with NO future scheduled due_at.
		if !isInactive && !hasFutureDue {
			if upd, err := clock.ParseLocal(it.UpdatedAt, loc); err == nil {
				days := int(now.Sub(upd).Hours() / 24)
				if days < 0 {
					days = 0
				}
				it.StaleDays = days
				thresh := 0
				reason := ""
				if it.WaitingOn != "" && cfg.StaleDaysWaiting > 0 {
					thresh = cfg.StaleDaysWaiting
					reason = "等待同步"
				}
				if it.Kind == db.KindIssue && cfg.StaleDaysIssue > 0 && (thresh == 0 || cfg.StaleDaysIssue < thresh) {
					thresh = cfg.StaleDaysIssue
					reason = "现场未闭环"
				}
				if it.Kind == db.KindProject && cfg.StaleDaysProject > 0 && (thresh == 0 || cfg.StaleDaysProject < thresh) {
					thresh = cfg.StaleDaysProject
					reason = "项目静置"
				}
				if thresh > 0 && days >= thresh {
					it.IsStale = true
					it.StaleReason = reason
				}
			}
		}
	}
}

func detectRefType(uri string) string {
	u := strings.ToLower(strings.TrimSpace(uri))
	switch {
	case strings.HasPrefix(u, "obsidian://"):
		return "obsidian"
	case strings.HasPrefix(u, "path:") || strings.HasPrefix(u, "~/") || strings.HasPrefix(u, "/") || (len(u) >= 3 && u[1] == ':' && (u[2] == '\\' || u[2] == '/')):
		return "path"
	case strings.Contains(u, "github.com"):
		return "github"
	case strings.Contains(u, "gitlab"):
		return "gitlab"
	case strings.Contains(u, "pingcode"):
		return "pingcode"
	case strings.Contains(u, "onedrive") || strings.Contains(u, "sharepoint"):
		return "onedrive"
	case strings.Contains(u, "docs.qq.com") || strings.Contains(u, "weiyun.com") || strings.Contains(u, "pan.qq.com"):
		return "tencent"
	case strings.Contains(u, "aliyundrive") || strings.Contains(u, "alipan.com"):
		return "aliyun"
	case strings.Contains(u, "pan.baidu.com"):
		return "baidu"
	case strings.Contains(u, "yuque.com"):
		return "yuque"
	case strings.Contains(u, "feishu.cn") || strings.Contains(u, "larksuite.com"):
		return "feishu"
	case strings.Contains(u, "dingtalk.com"):
		return "dingtalk"
	case strings.Contains(u, "notion.so") || strings.Contains(u, "notion.site"):
		return "notion"
	default:
		return "web"
	}
}

func (s *Server) nextItemID() string {
	rows, err := s.DB.Query("SELECT id FROM items")
	if err != nil {
		return "T-" + randHex(3)
	}
	defer rows.Close()
	maxNum := 100
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			if m := reTrailingN.FindStringSubmatch(id); len(m) == 2 {
				if n, err := strconv.Atoi(m[1]); err == nil && n > maxNum {
					maxNum = n
				}
			}
		}
	}
	return fmt.Sprintf("T-%d", maxNum+1)
}

func randHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes])
}

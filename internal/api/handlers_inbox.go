package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"tally/internal/clock"
	"tally/internal/db"
)

var reExtractLink = regexp.MustCompile(`(?i)(obsidian://[^\s<>")]+|https?://[^\s<>")]+|path:[^\s<>")]+)`)

func (s *Server) handleInboxStage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SessionKey string `json:"session_key"`
		Content    string `json:"content"`
		Sender     string `json:"sender"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	content := strings.TrimSpace(body.Content)
	if content == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "content is required"})
		return
	}
	sessionKey := strings.TrimSpace(body.SessionKey)
	if sessionKey == "" {
		sessionKey = "default"
	}
	id := "B-" + randHex(4)
	ts := clock.FormatTime(s.now())
	if _, err := s.DB.Exec(
		"INSERT INTO inbox_buffer (id, session_key, content, sender, created_at) VALUES (?, ?, ?, ?, ?)",
		id, truncate(sessionKey, 80), truncate(content, 8000), truncate(strings.TrimSpace(body.Sender), 60), ts,
	); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var count int
	_ = s.DB.QueryRow("SELECT COUNT(*) FROM inbox_buffer WHERE session_key = ?", sessionKey).Scan(&count)
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":          true,
		"id":          id,
		"session_key": sessionKey,
		"count":       count,
		"created_at":  ts,
	})
}

func (s *Server) handleInboxList(w http.ResponseWriter, r *http.Request) {
	sessionKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	query := "SELECT id, session_key, content, sender, created_at FROM inbox_buffer"
	var args []any
	if sessionKey != "" {
		query += " WHERE session_key = ?"
		args = append(args, sessionKey)
	}
	query += " ORDER BY created_at ASC, rowid ASC"

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	msgs := []db.InboxMessage{}
	sessions := map[string]int{}
	for rows.Next() {
		var m db.InboxMessage
		if err := rows.Scan(&m.ID, &m.SessionKey, &m.Content, &m.Sender, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, m)
		sessions[m.SessionKey]++
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": msgs,
		"count":    len(msgs),
		"sessions": sessions,
	})
}

func (s *Server) handleInboxClear(w http.ResponseWriter, r *http.Request) {
	sessionKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	if sessionKey == "" && r.Body != nil {
		var body struct {
			SessionKey string `json:"session_key"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body)
		sessionKey = strings.TrimSpace(body.SessionKey)
	}
	if sessionKey == "" {
		sessionKey = "default"
	}
	res, err := s.DB.Exec("DELETE FROM inbox_buffer WHERE session_key = ?", sessionKey)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "session_key": sessionKey, "cleared": n})
}

func (s *Server) handleInboxCommit(w http.ResponseWriter, r *http.Request) {
	actor := ActorFromContext(r.Context())
	var body struct {
		SessionKey     string  `json:"session_key"`
		Title          string  `json:"title"`
		Kind           db.Kind `json:"kind"`
		ColumnID       string  `json:"column_id"`
		Source         string  `json:"source"`
		ParentID       string  `json:"parent_id"`
		AppendToItemID string  `json:"append_to_item_id"`
		Person         string  `json:"person"`
		WaitingOn      string  `json:"waiting_on"`
		Due            string  `json:"due"`
		DueAt          string  `json:"due_at"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	sessionKey := strings.TrimSpace(body.SessionKey)
	if sessionKey == "" {
		sessionKey = "default"
	}

	rows, err := s.DB.Query(
		"SELECT id, content, sender, created_at FROM inbox_buffer WHERE session_key = ? ORDER BY created_at ASC, rowid ASC",
		sessionKey,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var msgs []db.InboxMessage
	for rows.Next() {
		var m db.InboxMessage
		if err := rows.Scan(&m.ID, &m.Content, &m.Sender, &m.CreatedAt); err == nil {
			m.SessionKey = sessionKey
			msgs = append(msgs, m)
		}
	}
	_ = rows.Close()

	if len(msgs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "staging buffer is empty for session_key: " + sessionKey})
		return
	}

	var parts []string
	var extractedRefs []db.Ref
	seenURI := map[string]bool{}
	for _, m := range msgs {
		header := m.CreatedAt
		if m.Sender != "" {
			header = m.Sender + " · " + m.CreatedAt
		}
		parts = append(parts, fmt.Sprintf("[%s] %s", header, m.Content))
		for _, match := range reExtractLink.FindAllString(m.Content, -1) {
			u := strings.TrimRight(match, ".,;:!?)]}，。；：！？")
			if !seenURI[u] {
				seenURI[u] = true
				extractedRefs = append(extractedRefs, db.Ref{
					Type:  detectRefType(u),
					Label: u,
					URI:   truncate(u, 500),
				})
			}
		}
	}
	combined := strings.Join(parts, "\n\n")

	// Branch 1: Append staged snippets as a log + extracted refs to an existing item.
	if targetID := strings.TrimSpace(body.AppendToItemID); targetID != "" {
		var refsRaw string
		if err := s.DB.QueryRow("SELECT refs_json FROM items WHERE id = ?", targetID).Scan(&refsRaw); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "target item not found: " + targetID})
			return
		}
		var existingRefs []db.Ref
		_ = json.Unmarshal([]byte(refsRaw), &existingRefs)
		existingSet := map[string]bool{}
		for _, rf := range existingRefs {
			existingSet[rf.URI] = true
		}
		for _, rf := range extractedRefs {
			if !existingSet[rf.URI] {
				existingRefs = append(existingRefs, rf)
			}
		}
		refsOut, _ := json.Marshal(existingRefs)
		ts := clock.FormatTime(s.now())
		logID := "L-" + randHex(4)
		logActor := db.ActorHuman
		if actor == db.ActorAI {
			logActor = db.ActorAI
		}
		_, _ = s.DB.Exec(
			"INSERT INTO logs (id, item_id, actor, text, evidence, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			logID, targetID, string(logActor), truncate(combined, 1500), fmt.Sprintf("inbox:%s(%d)", sessionKey, len(msgs)), ts,
		)
		_, _ = s.DB.Exec("UPDATE items SET refs_json = ?, updated_at = ? WHERE id = ?", string(refsOut), ts, targetID)
		_, _ = s.DB.Exec("DELETE FROM inbox_buffer WHERE session_key = ?", sessionKey)

		item, _ := s.loadItemByID(targetID)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":             true,
			"mode":           "appended",
			"item_id":        targetID,
			"log_id":         logID,
			"merged_count":   len(msgs),
			"extracted_refs": len(extractedRefs),
			"item":           item,
		})
		return
	}

	// Branch 2: Create a new needs_review draft item from the staged messages.
	title := strings.TrimSpace(body.Title)
	if title == "" {
		firstLine := strings.Split(strings.TrimSpace(msgs[0].Content), "\n")[0]
		title = truncate(firstLine, 80)
	}
	kind := body.Kind
	if kind == "" {
		if strings.TrimSpace(body.Source) != "" {
			kind = db.KindIssue
		} else {
			kind = db.KindQuick
		}
	}
	createdBy := db.ActorInbox
	if actor == db.ActorAI {
		createdBy = db.ActorAI
	}
	needsReview := true
	item, err := s.createItemInternal(actor, createItemInput{
		ColumnID:    body.ColumnID,
		Kind:        kind,
		ParentID:    body.ParentID,
		Title:       title,
		Markdown:    combined,
		Source:      body.Source,
		Person:      body.Person,
		WaitingOn:   body.WaitingOn,
		Due:         body.Due,
		DueAt:       body.DueAt,
		Refs:        extractedRefs,
		NeedsReview: &needsReview,
		Evidence:    fmt.Sprintf("inbox:%s(%d条)", sessionKey, len(msgs)),
		CreatedBy:   createdBy,
	})
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "AI guardrail:") {
			status = http.StatusForbidden
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	_, _ = s.DB.Exec("DELETE FROM inbox_buffer WHERE session_key = ?", sessionKey)
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":             true,
		"mode":           "created",
		"item_id":        item.ID,
		"merged_count":   len(msgs),
		"extracted_refs": len(extractedRefs),
		"item":           item,
	})
}

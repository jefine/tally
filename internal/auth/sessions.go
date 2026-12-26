package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"tally/internal/clock"
	"tally/internal/db"
)

const (
	SessionCookieName = "tally_session"
	SessionTTL        = 90 * 24 * time.Hour
)

// CreateSession generates a high-entropy random token and stores only its SHA-256 digest in SQLite.
func CreateSession(conn *sql.DB, label, ip string, now time.Time) (rawToken string, sess db.Session, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", db.Session{}, err
	}
	rawToken = hex.EncodeToString(buf)
	hash := hashToken(rawToken)

	idBuf := make([]byte, 4)
	_, _ = rand.Read(idBuf)
	id := "S-" + hex.EncodeToString(idBuf)

	created := now.UTC().Format(time.RFC3339)
	expires := now.UTC().Add(SessionTTL).Format(time.RFC3339)
	if label == "" {
		label = "浏览器设备"
	}
	if _, err := conn.Exec(
		`INSERT INTO sessions (id, token_hash, label, ip, created_at, last_seen_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, hash, truncateRunes(label, 80), truncateRunes(ip, 64), created, created, expires,
	); err != nil {
		return "", db.Session{}, err
	}

	sess = db.Session{
		ID:         id,
		Label:      truncateRunes(label, 80),
		IP:         truncateRunes(ip, 64),
		CreatedAt:  created,
		LastSeenAt: created,
		ExpiresAt:  expires,
		Current:    true,
	}
	return rawToken, sess, nil
}

// ValidateSession verifies a raw cookie token, checks expiration, and throttles last_seen_at updates.
func ValidateSession(conn *sql.DB, rawToken string, now time.Time) (sessionID string, valid bool) {
	if rawToken == "" {
		return "", false
	}
	hash := hashToken(rawToken)
	var id, lastSeenStr, expiresStr string
	err := conn.QueryRow(
		"SELECT id, last_seen_at, expires_at FROM sessions WHERE token_hash = ?",
		hash,
	).Scan(&id, &lastSeenStr, &expiresStr)
	if err != nil {
		return "", false
	}
	exp, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil || !exp.After(now.UTC()) {
		_, _ = conn.Exec("DELETE FROM sessions WHERE id = ?", id)
		return "", false
	}
	// Update last_seen_at at most once per hour to avoid needless write churn.
	if ls, err := time.Parse(time.RFC3339, lastSeenStr); err != nil || now.UTC().Sub(ls) > time.Hour {
		_, _ = conn.Exec("UPDATE sessions SET last_seen_at = ? WHERE id = ?", now.UTC().Format(time.RFC3339), id)
	}
	return id, true
}

// ListSessions returns active sessions formatted in loc.
func ListSessions(conn *sql.DB, currentID string, loc *time.Location, now time.Time) ([]db.Session, error) {
	PruneExpiredSessions(conn, now)
	rows, err := conn.Query("SELECT id, label, ip, created_at, last_seen_at, expires_at FROM sessions ORDER BY last_seen_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []db.Session{}
	for rows.Next() {
		var s db.Session
		var cr, ls, ex string
		if err := rows.Scan(&s.ID, &s.Label, &s.IP, &cr, &ls, &ex); err != nil {
			return nil, err
		}
		s.CreatedAt = fmtInLoc(cr, loc)
		s.LastSeenAt = fmtInLoc(ls, loc)
		s.ExpiresAt = fmtInLoc(ex, loc)
		s.Current = s.ID == currentID
		out = append(out, s)
	}
	return out, nil
}

func RevokeSession(conn *sql.DB, id string) error {
	res, err := conn.Exec("DELETE FROM sessions WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("session not found")
	}
	return nil
}

func RevokeAllSessions(conn *sql.DB, exceptID string) (int64, error) {
	var res sql.Result
	var err error
	if exceptID != "" {
		res, err = conn.Exec("DELETE FROM sessions WHERE id != ?", exceptID)
	} else {
		res, err = conn.Exec("DELETE FROM sessions")
	}
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func PruneExpiredSessions(conn *sql.DB, now time.Time) {
	_, _ = conn.Exec("DELETE FROM sessions WHERE expires_at <= ?", now.UTC().Format(time.RFC3339))
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func fmtInLoc(rfc string, loc *time.Location) string {
	t, err := time.Parse(time.RFC3339, rfc)
	if err != nil {
		return rfc
	}
	if loc != nil {
		t = t.In(loc)
	}
	return clock.FormatTime(t)
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

package clock

import (
	"fmt"
	"strings"
	"time"
)

const (
	TimeLayout = "2006-01-02 15:04"
	DateLayout = "2006-01-02"
	ClockOnly  = "15:04"
)

// LoadLocation resolves an IANA timezone name, defaulting to Asia/Shanghai.
func LoadLocation(tz string) *time.Location {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	if loc, err := time.LoadLocation(tz); err == nil {
		return loc
	}
	// Fallback fixed CST (+08:00) for Asia/Shanghai if tzdata is missing.
	if tz == "Asia/Shanghai" || tz == "Asia/Chongqing" || tz == "CST" {
		return time.FixedZone("CST", 8*3600)
	}
	return time.FixedZone("UTC", 0)
}

func FormatTime(t time.Time) string {
	return t.Format(TimeLayout)
}

func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

func FormatHM(t time.Time) string {
	return t.Format(ClockOnly)
}

// ParseLocal parses "YYYY-MM-DD HH:MM", "YYYY-MM-DDTHH:MM", "YYYY-MM-DD", or RFC3339 into loc.
func ParseLocal(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty time string")
	}
	if loc == nil {
		loc = time.UTC
	}
	if t, err := time.ParseInLocation(TimeLayout, s, loc); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04", s, loc); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(loc), nil
	}
	if t, err := time.ParseInLocation(DateLayout, s, loc); err == nil {
		return t.Add(9 * time.Hour), nil
	}
	return time.Time{}, fmt.Errorf("unsupported time format: %q", s)
}

// NormalizeDueAt validates and formats a user-supplied due_at value into "YYYY-MM-DD HH:MM".
// An empty string clears due_at.
func NormalizeDueAt(s string, loc *time.Location) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	t, err := ParseLocal(s, loc)
	if err != nil {
		return "", err
	}
	return FormatTime(t), nil
}

// NextRecurrence advances base (or now if zero/past) according to repeat rule.
func NextRecurrence(repeat string, dueAt string, now time.Time, loc *time.Location) (time.Time, string) {
	if loc == nil {
		loc = now.Location()
	}
	now = now.In(loc)

	base := now
	if t, err := ParseLocal(dueAt, loc); err == nil {
		base = t
	}
	// Preserve hour and minute from base when advancing past now.
	hour, min := base.Hour(), base.Minute()
	next := base

	switch repeat {
	case "daily":
		for !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		return next, "每天 " + FormatHM(next)
	case "weekdays":
		for !next.After(now) || next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
			next = next.AddDate(0, 0, 1)
		}
		return next, "工作日 " + FormatHM(next)
	case "weekly":
		for !next.After(now) {
			next = next.AddDate(0, 0, 7)
		}
		return next, fmt.Sprintf("每周 %s", FormatHM(next))
	case "monthly":
		targetDay := base.Day()
		for !next.After(now) {
			y, m, _ := next.Date()
			nm := m + 1
			ny := y
			if nm > 12 {
				nm = 1
				ny++
			}
			lastDay := time.Date(ny, nm+1, 0, 0, 0, 0, 0, loc).Day()
			d := targetDay
			if d > lastDay {
				d = lastDay
			}
			next = time.Date(ny, nm, d, hour, min, 0, 0, loc)
		}
		return next, fmt.Sprintf("每月%d日 %s", next.Day(), FormatHM(next))
	default:
		return now, ""
	}
}

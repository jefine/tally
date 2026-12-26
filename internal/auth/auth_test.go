package auth

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tally/internal/clock"
	"tally/internal/db"
)

func TestTOTPAndQRSVG(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	code, err := ComputeTOTP(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyTOTP(secret, code, now) {
		t.Fatalf("expected valid TOTP code")
	}
	// +/- 30s drift tolerance
	if !VerifyTOTP(secret, code, now.Add(25*time.Second)) {
		t.Fatalf("expected drift tolerance to accept code")
	}
	if VerifyTOTP(secret, "000000", now) && code != "000000" {
		t.Fatalf("expected invalid code to be rejected")
	}

	uri := BuildOTPAuthURI("Tally", "owner", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth URI: %s", uri)
	}
	svg, err := RenderQRSVG(uri)
	if err != nil {
		t.Fatalf("RenderQRSVG failed: %v", err)
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(svg, "</svg>") {
		t.Fatalf("unexpected SVG output")
	}
}

func TestSessionsAndRateLimiter(t *testing.T) {
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "tally.db"), clock.LoadLocation("Asia/Shanghai"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	tok1, sess1, err := CreateSession(conn, "Phone", "1.2.3.4", now)
	if err != nil {
		t.Fatal(err)
	}
	tok2, _, err := CreateSession(conn, "Laptop", "5.6.7.8", now)
	if err != nil {
		t.Fatal(err)
	}
	id, ok := ValidateSession(conn, tok1, now.Add(2*time.Hour))
	if !ok || id != sess1.ID {
		t.Fatalf("expected tok1 valid")
	}
	if _, ok := ValidateSession(conn, tok1, now.Add(SessionTTL+time.Hour)); ok {
		t.Fatalf("expected expired token rejected")
	}
	// tok2 should remain valid and revoking all except nothing cleans it
	if _, ok := ValidateSession(conn, tok2, now.Add(time.Minute)); !ok {
		t.Fatalf("expected tok2 valid")
	}
	if _, err := RevokeAllSessions(conn, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := ValidateSession(conn, tok2, now.Add(time.Minute)); ok {
		t.Fatalf("expected tok2 revoked")
	}

	rl := NewRateLimiter(5, 15*time.Minute)
	for i := 0; i < 5; i++ {
		if allow, _ := rl.Allow("9.9.9.9", now); !allow {
			t.Fatalf("unexpected block at attempt %d", i)
		}
		rl.RecordFailure("9.9.9.9", now.Add(time.Duration(i)*time.Second))
	}
	if allow, retry := rl.Allow("9.9.9.9", now.Add(10*time.Second)); allow || retry <= 0 {
		t.Fatalf("expected IP blocked after 5 failures")
	}
	if allow, _ := rl.Allow("9.9.9.9", now.Add(16*time.Minute)); !allow {
		t.Fatalf("expected IP unblocked after window")
	}
}

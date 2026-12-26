package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tally/internal/clock"
)

func TestOpenSeedAndHotBackup(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "tally.db")
	loc := clock.LoadLocation("Asia/Shanghai")

	conn, err := Open(dbPath, loc)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer conn.Close()

	var colCount, itemCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM columns").Scan(&colCount); err != nil {
		t.Fatal(err)
	}
	if colCount != 5 {
		t.Fatalf("expected 5 default columns, got %d", colCount)
	}
	if err := conn.QueryRow("SELECT COUNT(*) FROM items").Scan(&itemCount); err != nil {
		t.Fatal(err)
	}
	if itemCount != 4 {
		t.Fatalf("expected 4 seed items, got %d", itemCount)
	}
	var t103Md string
	if err := conn.QueryRow("SELECT markdown FROM items WHERE id = 'T-103'").Scan(&t103Md); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(t103Md, "\n- [ ] ⚡") || strings.Contains(t103Md, `\n`) {
		t.Fatalf("expected real newline before ⚡ task in T-103 markdown, got %q", t103Md)
	}

	// Verify VACUUM INTO hot backup and rotation keeping newest 2 files.
	backupDir := filepath.Join(dir, "backups")
	base := time.Date(2026, 12, 20, 3, 0, 0, 0, loc)
	for i := 0; i < 4; i++ {
		if _, err := RunHotBackup(conn, backupDir, 2, base.AddDate(0, 0, i)); err != nil {
			t.Fatalf("RunHotBackup day %d failed: %v", i, err)
		}
	}
	files, err := ListBackups(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 backups after rotation, got %d: %+v", len(files), files)
	}
	if files[0].Name != "tally-2026-12-23.db" || files[1].Name != "tally-2026-12-22.db" {
		t.Fatalf("unexpected backup files retained: %+v", files)
	}

	// Verify backup file is a readable valid SQLite DB.
	bconn, err := Open(filepath.Join(backupDir, files[0].Name), loc)
	if err != nil {
		t.Fatalf("failed opening backup db: %v", err)
	}
	defer bconn.Close()
	var bItems int
	if err := bconn.QueryRow("SELECT COUNT(*) FROM items").Scan(&bItems); err != nil {
		t.Fatal(err)
	}
	if bItems != 4 {
		t.Fatalf("expected 4 items in backup, got %d", bItems)
	}
	if _, err := os.Stat(filepath.Join(backupDir, files[0].Name+".tmp")); !os.IsNotExist(err) {
		t.Fatalf("temp backup file should not remain")
	}
}

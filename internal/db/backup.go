package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BackupFile struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"size_bytes"`
	CreatedAt string `json:"created_at"`
}

// RunHotBackup creates a consistent online snapshot via SQLite VACUUM INTO and prunes old backups.
func RunHotBackup(conn *sql.DB, backupDir string, keep int, now time.Time) (string, error) {
	backupDir = strings.TrimSpace(backupDir)
	if backupDir == "" {
		backupDir = "./backups"
	}
	if keep <= 0 {
		keep = 14
	}
	if err := os.MkdirAll(backupDir, 0o750); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}

	absDir, err := filepath.Abs(backupDir)
	if err != nil {
		return "", err
	}
	finalName := fmt.Sprintf("tally-%s.db", now.Format("2006-01-02"))
	finalPath := filepath.Join(absDir, finalName)
	tmpPath := finalPath + ".tmp"

	_ = os.Remove(tmpPath)
	// SQLite VACUUM INTO requires a literal single-quoted string rather than a bound parameter in some builds.
	escaped := strings.ReplaceAll(tmpPath, "'", "''")
	if _, err := conn.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("vacuum into backup: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		// Non-fatal on filesystems without chmod support.
		_ = err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("finalize backup: %w", err)
	}

	pruneOldBackups(absDir, keep)
	return finalName, nil
}

// ListBackups returns existing tally-*.db snapshots ordered newest first.
func ListBackups(backupDir string) ([]BackupFile, error) {
	entries, err := os.ReadDir(backupDir)
	if os.IsNotExist(err) {
		return []BackupFile{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []BackupFile{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "tally-") || !strings.HasSuffix(name, ".db") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupFile{
			Name:      name,
			SizeBytes: info.Size(),
			CreatedAt: info.ModTime().Format("2006-01-02 15:04"),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name > out[j].Name
	})
	return out, nil
}

func pruneOldBackups(dir string, keep int) {
	files, err := ListBackups(dir)
	if err != nil || len(files) <= keep {
		return
	}
	for _, f := range files[keep:] {
		_ = os.Remove(filepath.Join(dir, f.Name))
	}
}

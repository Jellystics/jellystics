package handler

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

// TestWriteBackupFile_FailureLeavesNoFile verifies an encoding failure leaves
// neither a truncated .json nor the temp file behind.
func TestWriteBackupFile_FailureLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup_x.json")
	// NaN cannot be JSON-encoded; the encoder fails part-way through.
	err := writeBackupFile(path, map[string]any{"source": "Jellystics", "data": []any{"ok", math.NaN()}})
	if err == nil {
		t.Fatal("writeBackupFile succeeded, want an encoding error")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("files left after failure: %v", entries)
	}
}

func TestWriteBackupFile_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup_x.json")
	if err := writeBackupFile(path, map[string]any{"source": "Jellystics"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("backup not written: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temp file left behind: %v", err)
	}
}

// TestCreateBackupFile_FailsOnReadError verifies a read error on any table
// fails the backup instead of silently dropping that table, and writes no
// backup file.
func TestCreateBackupFile_FailsOnReadError(t *testing.T) {
	t.Chdir(t.TempDir())
	db := testutil.NewDB(t)
	repos := repository.New(db)
	for _, table := range []string{
		"jf_libraries", "jf_library_items", "jf_library_seasons", "jf_library_episodes",
		"jf_item_info", "jf_users", "jf_playback_activity", "jf_playback_reporting_plugin_data",
		"jf_music_artists", "jf_music_tracks", "jf_library_events", "jf_user_data_events", "jf_user_logins",
	} {
		t.Run(table, func(t *testing.T) {
			if err := db.Exec(`ALTER TABLE ` + table + ` RENAME TO ` + table + `_gone`).Error; err != nil {
				t.Fatal(err)
			}
			defer db.Exec(`ALTER TABLE ` + table + `_gone RENAME TO ` + table)
			if _, err := createBackupFile(t.Context(), repos); err == nil {
				t.Fatal("createBackupFile succeeded, want an error")
			}
			entries, _ := os.ReadDir(backupDir)
			if len(entries) != 0 {
				t.Errorf("files left after failure: %v", entries)
			}
		})
	}
}

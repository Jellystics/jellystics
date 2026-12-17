package handler

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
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

type failingSeasons struct{ repository.SeasonRepository }

func (failingSeasons) ListBySeries(context.Context, string) ([]models.JFLibrarySeason, error) {
	return nil, errors.New("boom")
}

type failingEpisodes struct{ repository.EpisodeRepository }

func (failingEpisodes) ListBySeries(context.Context, string) ([]models.JFLibraryEpisode, error) {
	return nil, errors.New("boom")
}

// TestCreateBackupFile_FailsOnSeasonOrEpisodeError verifies a read error on a
// series' seasons or episodes fails the backup instead of silently dropping
// them, and writes no backup file.
func TestCreateBackupFile_FailsOnSeasonOrEpisodeError(t *testing.T) {
	t.Chdir(t.TempDir())
	db := testutil.NewDB(t)
	series := "Series"
	lib := "lib-1"
	if err := db.Create(&models.JFLibrary{Id: lib}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.JFLibraryItem{Id: "series-1", ParentId: &lib, Type: &series}).Error; err != nil {
		t.Fatal(err)
	}

	for name, swap := range map[string]func(*repository.Container){
		"seasons":  func(r *repository.Container) { r.Season = failingSeasons{r.Season} },
		"episodes": func(r *repository.Container) { r.Episode = failingEpisodes{r.Episode} },
	} {
		t.Run(name, func(t *testing.T) {
			repos := repository.New(db)
			swap(repos)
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

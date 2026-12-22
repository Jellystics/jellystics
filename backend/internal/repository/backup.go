package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"gorm.io/gorm"
)

// Transaction runs fn with a Container whose repositories all share one
// database transaction: everything fn writes is committed together, or rolled
// back entirely when fn returns an error. Backup restore uses it so a failing
// table cannot leave the previous ones half applied.
func (c *Container) Transaction(ctx context.Context, fn func(tx *Container) error) error {
	if c.db == nil {
		return errors.New("repository container has no database")
	}
	return c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(New(tx))
	})
}

// Snapshot runs fn against one consistent, read-only view of the database
// (REPEATABLE READ), so a backup taken while the tracker writes never mixes
// states of different tables.
func (c *Container) Snapshot(ctx context.Context, fn func(view *Container) error) error {
	if c.db == nil {
		return errors.New("repository container has no database")
	}
	return c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(New(tx))
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

// BackupCatalog is the media catalog and the plugin event history exactly as
// stored: archived rows and rows
// whose parent is missing included. The List* methods used by the UI hide
// those, a backup must not.
type BackupCatalog struct {
	Libraries []models.JFLibrary
	Items     []models.JFLibraryItem
	Seasons   []models.JFLibrarySeason
	Episodes  []models.JFLibraryEpisode
	ItemInfo  []models.JFItemInfo

	MusicArtists []models.JFMusicArtist
	MusicTracks  []models.JFMusicTrack

	LibraryEvents  []models.JFLibraryEvent
	UserDataEvents []models.JFUserDataEvent
	UserLogins     []models.JFUserLogin
}

// BackupCatalog reads every row of the catalog tables, unfiltered, ordered by
// Id so two backups of the same data are identical.
func (c *Container) BackupCatalog(ctx context.Context) (*BackupCatalog, error) {
	if c.db == nil {
		return nil, errors.New("repository container has no database")
	}
	out := &BackupCatalog{
		Libraries: []models.JFLibrary{},
		Items:     []models.JFLibraryItem{},
		Seasons:   []models.JFLibrarySeason{},
		Episodes:  []models.JFLibraryEpisode{},
		ItemInfo:  []models.JFItemInfo{},

		MusicArtists: []models.JFMusicArtist{},
		MusicTracks:  []models.JFMusicTrack{},

		LibraryEvents:  []models.JFLibraryEvent{},
		UserDataEvents: []models.JFUserDataEvent{},
		UserLogins:     []models.JFUserLogin{},
	}
	db := c.db.WithContext(ctx)
	for _, q := range []struct {
		name string
		dst  any
	}{
		{"jf_libraries", &out.Libraries},
		{"jf_library_items", &out.Items},
		{"jf_library_seasons", &out.Seasons},
		{"jf_library_episodes", &out.Episodes},
		{"jf_item_info", &out.ItemInfo},
		{"jf_music_artists", &out.MusicArtists},
		{"jf_music_tracks", &out.MusicTracks},
		{"jf_library_events", &out.LibraryEvents},
		{"jf_user_data_events", &out.UserDataEvents},
		{"jf_user_logins", &out.UserLogins},
	} {
		if err := db.Order(`"Id"`).Find(q.dst).Error; err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", q.name, err)
		}
	}
	return out, nil
}

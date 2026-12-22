package repository_test

import (
	"testing"

	"github.com/Jellystics/Jellystics/internal/migrations"
	"github.com/Jellystics/Jellystics/internal/testutil"
	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Migration 021 adds the catalog lookup indexes and takes them back.
func TestMigration021_UpDownUp(t *testing.T) {
	db := testutil.NewDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	src, err := iofs.New(migrations.SQL, "sql")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := migratepg.WithInstance(sqlDB, &migratepg.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		t.Fatal(err)
	}
	indexes := func() (n int) {
		db.Raw(`SELECT COUNT(*) FROM pg_indexes WHERE indexname IN
			('idx_music_tracks_album', 'idx_music_tracks_artist', 'idx_library_episodes_series')`).Scan(&n)
		return n
	}
	if got := indexes(); got != 3 {
		t.Fatalf("after up: %d indexes", got)
	}
	if err := m.Migrate(20); err != nil {
		t.Fatalf("down to 020: %v", err)
	}
	if got := indexes(); got != 0 {
		t.Fatalf("after down: %d indexes", got)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if got := indexes(); got != 3 {
		t.Fatalf("after up again: %d indexes", got)
	}
}

package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/testutil"
)

// BackupCatalog returns every row, archived and orphaned ones included, while
// the UI listings keep hiding them.
func TestBackupCatalog_IncludesArchivedAndOrphans(t *testing.T) {
	db := testutil.NewDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	p := func(s string) *string { return &s }
	db.Create(&models.JFLibrary{Id: "l1"})
	db.Create(&models.JFLibrary{Id: "l2", Archived: true})
	db.Create(&models.JFLibraryItem{Id: "i1", ParentId: p("l1"), Type: p("Series")})
	db.Create(&models.JFLibraryItem{Id: "i2", ParentId: p("l1"), Archived: true})
	db.Create(&models.JFLibraryItem{Id: "i3"}) // no parent
	db.Create(&models.JFLibrarySeason{Id: "s1", SeriesId: p("i1"), Archived: true})
	db.Create(&models.JFLibraryEpisode{Id: "e1", SeriesId: p("i3"), Archived: true})
	db.Create(&models.JFItemInfo{Id: "i1"})

	cat, err := repos.BackupCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Libraries) != 2 || len(cat.Items) != 3 || len(cat.Seasons) != 1 || len(cat.Episodes) != 1 || len(cat.ItemInfo) != 1 {
		t.Errorf("catalog = %d libs %d items %d seasons %d episodes %d info", len(cat.Libraries), len(cat.Items), len(cat.Seasons), len(cat.Episodes), len(cat.ItemInfo))
	}
	if libs, _ := repos.Library.List(ctx); len(libs) != 1 {
		t.Errorf("Library.List = %d, want only the non archived one", len(libs))
	}
	if items, _ := repos.Item.ListByParent(ctx, "l1"); len(items) != 1 {
		t.Errorf("ListByParent = %d, want 1", len(items))
	}
}

func TestTransaction_RollsBackOnError(t *testing.T) {
	db := testutil.NewDB(t)
	repos := repository.New(db)
	ctx := context.Background()
	boom := errors.New("boom")
	err := repos.Transaction(ctx, func(tx *repository.Container) error {
		if err := tx.User.Upsert(ctx, []models.JFUser{{Id: "u1"}}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if users, _ := repos.User.List(ctx); len(users) != 0 {
		t.Errorf("%d users survived a rolled back transaction", len(users))
	}
	if err := repos.Transaction(ctx, func(tx *repository.Container) error {
		return tx.User.Upsert(ctx, []models.JFUser{{Id: "u1"}})
	}); err != nil {
		t.Fatal(err)
	}
	if users, _ := repos.User.List(ctx); len(users) != 1 {
		t.Errorf("users = %d after a committed transaction", len(users))
	}
}

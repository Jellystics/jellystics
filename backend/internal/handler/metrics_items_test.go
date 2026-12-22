package handler_test

import (
	"testing"
	"time"

	"github.com/Jellystics/Jellystics/internal/testutil"
)

// Two titles sharing a name are two series, not one summed.
func TestMetrics_HomonymousTitles(t *testing.T) {
	db := testutil.NewDB(t)
	at := testutil.RecentDay(2).Add(12 * time.Hour)
	row := func(id, item, name string, offset int) {
		r := trackedRow(id, "u1", item, "Movie", at.Add(time.Duration(offset)*time.Hour), 600, 1200, nil)
		r.NowPlayingItemName = sp(name)
		insertRows(t, db, r)
	}
	row("1", "dune-1984-id", "Dune", 0)
	row("2", "dune-2021-id", "Dune", 1)
	row("3", "dune-2021-id", "Dune", 2)
	row("4", "alien", "Alien", 3)

	got := gatherMetrics(t, db)["jellyfin_item_play_count"]
	for _, want := range []string{
		"name=Alien,type=Movie 1",
		"name=Dune (dune-198),type=Movie 1",
		"name=Dune (dune-202),type=Movie 2",
	} {
		if !hasSample(got, want) {
			t.Errorf("item_play_count = %v, missing %q", got, want)
		}
	}
}

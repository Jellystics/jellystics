package sync

import (
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

func wdRow(id, mediaType string) models.JFActivityWatchdog {
	act := "act-" + id
	return models.JFActivityWatchdog{
		Id: id, ActivityId: &act, UserId: strPtr("u1"), UserName: strPtr("Alice"),
		MediaType: &mediaType, NowPlayingItemName: strPtr("Title " + id), DeviceName: strPtr("TV"),
	}
}

func TestPlaybackEvents_MoviesAndEpisodesOnly(t *testing.T) {
	season, ep, year := 2, 5, 2010
	stopped := wdRow("s", "Movie")
	stopped.WatchedMs = 90_000
	pos := int64(42)
	stopped.PlaybackDuration = &pos
	evs := playbackEvents(
		[]startedPlay{
			{wd: wdRow("e", "Episode"), item: &jellyfin.SessionItem{ParentIndexNumber: &season, IndexNumber: &ep, ProductionYear: &year}},
			{wd: wdRow("a", "Audio")},
		},
		[]closedPlay{{wd: stopped}, {wd: wdRow("m", "Audio")}, {wd: models.JFActivityWatchdog{Id: "legacy"}}},
	)
	if len(evs) != 2 {
		t.Fatalf("events = %+v", evs)
	}
	stop, start := evs[0], evs[1]
	if stop.Started || stop.PlayId != "act-s" || stop.WatchedMs != 90_000 || stop.PositionTicks == nil || *stop.PositionTicks != 42 {
		t.Errorf("stop = %+v", stop)
	}
	if !start.Started || start.PlayId != "act-e" || start.UserId != "u1" || start.Name != "Title e" || start.Device != "TV" ||
		start.Season == nil || *start.Season != 2 || start.Episode == nil || *start.Episode != 5 {
		t.Errorf("start = %+v", start)
	}
}

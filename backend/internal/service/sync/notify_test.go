package sync

import (
	"testing"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/service/push"
)

func wdRow(id, mediaType string) models.JFActivityWatchdog {
	act := "act-" + id
	return models.JFActivityWatchdog{
		Id: id, ActivityId: &act, UserId: strPtr("u1"), UserName: strPtr("Alice"),
		MediaType: &mediaType, NowPlayingItemName: strPtr("Title " + id),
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
	if !start.Started || start.PlayId != "act-e" || start.UserId != "u1" || start.Name != "Title e" ||
		start.Season == nil || *start.Season != 2 || start.Episode == nil || *start.Episode != 5 {
		t.Errorf("start = %+v", start)
	}
}

type recordingNotifier struct{ events []push.Event }

func (n *recordingNotifier) NotifyPlayback(evs []push.Event) { n.events = append(n.events, evs...) }

// A play recorded while the watchdog write fails is still notified as stopped
// (its row is deleted, a later poll would never notify it); a play started in
// that poll is not, since the next poll replays its start.
func TestTracker_StopNotifiedWhenWatchdogWriteFails(t *testing.T) {
	d := newDriver(t)
	n := &recordingNotifier{}
	d.svc.SetNotifier(n)
	d.tick(0, movieAt("s1", "m1", 0, false), movieAt("s2", "m2", 0, false))
	d.tick(5, movieAt("s1", "m1", 5000, false), movieAt("s2", "m2", 5000, false))
	n.events = nil
	rewindTick(t, d.db, "s1", 5)
	rewindTick(t, d.db, "s2", 5)
	// Every later watchdog insert / update fails; reads and deletes still work.
	if err := d.db.Exec(`ALTER TABLE jf_activity_watchdog ADD CONSTRAINT zz_fail CHECK ("WatchedMs" < 0) NOT VALID`).Error; err != nil {
		t.Fatal(err)
	}
	d.tick(0, movieAt("s2", "m2", 10000, false), movieAt("s3", "m3", 0, false)) // s1 stopped, s3 started
	if len(d.plays()) != 1 {
		t.Fatalf("plays = %d, want 1 (s1 recorded)", len(d.plays()))
	}
	if len(n.events) != 1 || n.events[0].Started || n.events[0].Name != "m1" {
		t.Fatalf("events = %+v, want only the stop of m1", n.events)
	}
}

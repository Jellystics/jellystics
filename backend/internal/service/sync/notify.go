package sync

import (
	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/service/push"
)

// notifiedTypes are the media types that trigger playback notifications.
var notifiedTypes = map[string]bool{"Movie": true, "Episode": true}

// startedPlay is a play that began during a poll, with the session item
// (episode numbers, year) the watchdog row does not keep.
type startedPlay struct {
	wd   models.JFActivityWatchdog
	item *jellyfin.SessionItem
}

func baseEvent(wd models.JFActivityWatchdog) (push.Event, bool) {
	if wd.MediaType == nil || !notifiedTypes[*wd.MediaType] || wd.ActivityId == nil {
		return push.Event{}, false
	}
	return push.Event{
		PlayId:       *wd.ActivityId,
		UserId:       deref(wd.UserId),
		UserName:     deref(wd.UserName),
		MediaType:    *wd.MediaType,
		Name:         deref(wd.NowPlayingItemName),
		SeriesName:   wd.SeriesName,
		Device:       deref(wd.DeviceName),
		RunTimeTicks: wd.RunTimeTicks,
	}, true
}

// playbackEvents turns the plays started and stopped during a poll into
// notification events (movies and episodes only). Stops come first so that
// an item switch reads « stopped A » then « watching B ».
func playbackEvents(started []startedPlay, closed []closedPlay) []push.Event {
	var out []push.Event
	for _, c := range closed {
		ev, ok := baseEvent(c.wd)
		if !ok {
			continue
		}
		ev.WatchedMs = c.wd.WatchedMs
		ev.PositionTicks = c.wd.PlaybackDuration
		out = append(out, ev)
	}
	for _, sp := range started {
		ev, ok := baseEvent(sp.wd)
		if !ok {
			continue
		}
		ev.Started = true
		if sp.item != nil {
			ev.Season, ev.Episode, ev.Year = sp.item.ParentIndexNumber, sp.item.IndexNumber, sp.item.ProductionYear
		}
		out = append(out, ev)
	}
	return out
}

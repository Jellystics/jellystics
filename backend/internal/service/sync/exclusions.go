package sync

import (
	"context"
	"log"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
)

// libraryCacheSize bounds the cached path lookups of the tracker.
const libraryCacheSize = 1000

// trackingExclusions are the "untracked users / libraries" settings with the
// libraries of everything playing or being tracked resolved. Call with tickMu
// held.
func (s *Service) trackingExclusions(ctx context.Context, cfg *models.AppConfig, sessions []jellyfin.SessionInfo, existing []models.JFActivityWatchdog) (*repository.Exclusions, error) {
	ex := repository.ParseExclusions(cfg.Settings)
	var ids []string
	for _, sess := range sessions {
		if o, ok := observe(sess); ok {
			ids = append(ids, o.itemId, o.parentId)
		}
	}
	for _, wd := range existing {
		ids = append(ids, watchdogItemIds(wd)...)
	}
	return ex, s.repos.LoadLibraries(ctx, ex, ids, s.lookupLibraries)
}

// lookupLibraries finds, by path, the library of items not synced yet. Answers
// are cached so a new item is not asked about at every poll. A Jellyfin error
// is logged and leaves the items tracked.
func (s *Service) lookupLibraries(ctx context.Context, ids []string) (map[string]string, error) {
	// Emptied before reading it, never between: a dropped answer would leave an
	// excluded item tracked.
	if s.pathLibraries == nil || len(s.pathLibraries) > libraryCacheSize {
		s.pathLibraries = map[string]string{}
	}
	var missing []string
	for _, id := range ids {
		if _, ok := s.pathLibraries[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		found, err := s.client().LibrariesOfItems(ctx, missing)
		if err != nil {
			log.Printf("[tracker] cannot find the library of %d item(s): %v", len(missing), err)
		} else {
			for _, id := range missing {
				s.pathLibraries[id] = found[id]
			}
		}
	}
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		out[id] = s.pathLibraries[id]
	}
	return out, nil
}

// watchdogItemIds are the item ids of a tracked play, most specific first.
func watchdogItemIds(wd models.JFActivityWatchdog) []string {
	return []string{deref(wd.ItemId), deref(wd.EpisodeId), deref(wd.NowPlayingItemId)}
}

// excludedPlay reports that a tracked play must not be recorded.
func excludedPlay(ex *repository.Exclusions, wd models.JFActivityWatchdog) bool {
	return ex.Excluded(deref(wd.UserId), watchdogItemIds(wd)...)
}

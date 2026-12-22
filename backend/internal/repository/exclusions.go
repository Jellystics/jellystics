package repository

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Jellystics/Jellystics/internal/database/models"
)

// Exclusions are the "untracked users / libraries" settings (app_config
// "ExcludedUsers" / "ExcludedLibraries"). Every live ingestion path (tracker,
// Jellystics plugin sync, Playback Reporting merge, TSV import) drops what they
// cover through it. History already recorded is never touched, and a backup
// restore is not filtered: it gives back what was saved.
type Exclusions struct {
	users, libraries map[string]bool   // by NormID
	itemLibrary      map[string]string // item id -> library id, filled by LoadLibraries
}

// LibraryLookup tells the library of items the catalog does not know yet.
type LibraryLookup func(ctx context.Context, itemIds []string) (map[string]string, error)

// ParseExclusions reads the settings JSON of app_config.
func ParseExclusions(settings []byte) *Exclusions {
	var st struct{ ExcludedUsers, ExcludedLibraries []any }
	if len(settings) > 0 {
		_ = json.Unmarshal(settings, &st)
	}
	set := func(values []any) map[string]bool {
		m := map[string]bool{}
		for _, v := range values {
			if id, ok := v.(string); ok && id != "" {
				m[NormID(id)] = true
			}
		}
		return m
	}
	return &Exclusions{users: set(st.ExcludedUsers), libraries: set(st.ExcludedLibraries), itemLibrary: map[string]string{}}
}

// Exclusions reads the current settings.
func (c *Container) Exclusions(ctx context.Context) (*Exclusions, error) {
	cfg, err := c.Config.Get(ctx)
	if err != nil {
		return nil, err
	}
	return ParseExclusions(cfg.Settings), nil
}

// Empty reports that nothing is excluded.
func (e *Exclusions) Empty() bool { return len(e.users) == 0 && len(e.libraries) == 0 }

// User reports that this user is not tracked.
func (e *Exclusions) User(id string) bool { return e.users[NormID(id)] }

// LoadLibraries resolves the libraries of itemIds, from the catalog and then,
// for the unknown ones, from lookup (may be nil). Items of unknown library are
// tracked. It does nothing when no library is excluded.
func (c *Container) LoadLibraries(ctx context.Context, e *Exclusions, itemIds []string, lookup LibraryLookup) error {
	if len(e.libraries) == 0 {
		return nil
	}
	var ids []string
	seen := map[string]bool{}
	for _, id := range itemIds {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	known, err := c.ItemLibraries(ctx, ids)
	if err != nil {
		return err
	}
	var unknown []string
	for _, id := range ids {
		if lib := known[id]; lib != "" {
			e.itemLibrary[id] = lib
		} else {
			unknown = append(unknown, id)
		}
	}
	if lookup == nil || len(unknown) == 0 {
		return nil
	}
	found, err := lookup(ctx, unknown)
	if err != nil {
		return err
	}
	for id, lib := range found {
		if lib != "" {
			e.itemLibrary[id] = lib
		}
	}
	return nil
}

// Excluded reports that a play by userId must not be recorded. itemIds are the
// ids of what is played, most specific first (item, then series or album): the
// first one of known library decides.
func (e *Exclusions) Excluded(userId string, itemIds ...string) bool {
	if e.User(userId) {
		return true
	}
	for _, id := range itemIds {
		if lib := e.itemLibrary[id]; lib != "" {
			return e.libraries[NormID(lib)]
		}
	}
	return false
}

// playItemIds are the item ids of a playback row, most specific first.
func playItemIds(a *models.JFPlaybackActivity) []string {
	var ids []string
	for _, p := range []*string{a.ItemId, a.EpisodeId, a.NowPlayingItemId} {
		if p != nil && strings.TrimSpace(*p) != "" {
			ids = append(ids, *p)
		}
	}
	return ids
}

// TrackedPlays returns the plays the settings allow to record.
func (c *Container) TrackedPlays(ctx context.Context, acts []models.JFPlaybackActivity, lookup LibraryLookup) ([]models.JFPlaybackActivity, error) {
	e, err := c.Exclusions(ctx)
	if err != nil || e.Empty() {
		return acts, err
	}
	var ids []string
	for i := range acts {
		ids = append(ids, playItemIds(&acts[i])...)
	}
	if err := c.LoadLibraries(ctx, e, ids, lookup); err != nil {
		return nil, err
	}
	out := make([]models.JFPlaybackActivity, 0, len(acts))
	for i := range acts {
		user := ""
		if acts[i].UserId != nil {
			user = *acts[i].UserId
		}
		if !e.Excluded(user, playItemIds(&acts[i])...) {
			out = append(out, acts[i])
		}
	}
	return out, nil
}

// excludedStagedRows is the JSON array of the staged Playback Reporting rowids
// the settings keep out of the playback history.
func excludedStagedRows(ctx context.Context, c *Container) (string, error) {
	e, err := c.Exclusions(ctx)
	if err != nil || e.Empty() {
		return "[]", err
	}
	var rows []struct{ Rowid, UserId, ItemId string }
	if err := c.db.WithContext(ctx).Raw(`
		SELECT "rowid" AS rowid, COALESCE("UserId", '') AS user_id, COALESCE("ItemId", '') AS item_id
		FROM jf_playback_reporting_plugin_data`).Scan(&rows).Error; err != nil {
		return "", err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ItemId
	}
	if err := c.LoadLibraries(ctx, e, ids, nil); err != nil {
		return "", err
	}
	skip := []string{}
	for _, r := range rows {
		if e.Excluded(r.UserId, r.ItemId) {
			skip = append(skip, r.Rowid)
		}
	}
	b, err := json.Marshal(skip)
	return string(b), err
}

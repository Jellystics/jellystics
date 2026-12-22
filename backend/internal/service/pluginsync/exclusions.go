package pluginsync

import (
	"context"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
)

// trackedPlays drops the new plays of untracked users and libraries. A play
// already stored is let through: its later versions only complete it.
func (s *Service) trackedPlays(ctx context.Context, jf *jellyfin.Client, acts []models.JFPlaybackActivity) ([]models.JFPlaybackActivity, error) {
	kept, err := s.repos.TrackedPlays(ctx, acts, jf.LibrariesOfItems)
	if err != nil || len(kept) == len(acts) {
		return kept, err
	}
	isKept := make(map[string]bool, len(kept))
	for _, a := range kept {
		isKept[a.Id] = true
	}
	var dropped []string
	for _, a := range acts {
		if !isKept[a.Id] {
			dropped = append(dropped, a.Id)
		}
	}
	stored, err := s.repos.PluginSync.StoredPlayIds(ctx, dropped)
	if err != nil {
		return nil, err
	}
	out := acts[:0:0]
	for _, a := range acts {
		if isKept[a.Id] || stored[a.Id] {
			out = append(out, a)
		}
	}
	return out, nil
}

// trackedUserData drops the played / favorite events of untracked users and
// libraries.
func (s *Service) trackedUserData(ctx context.Context, jf *jellyfin.Client, rows []models.JFUserDataEvent) ([]models.JFUserDataEvent, error) {
	ex, err := s.repos.Exclusions(ctx)
	if err != nil || ex.Empty() {
		return rows, err
	}
	var ids []string
	for _, r := range rows {
		ids = append(ids, str(r.ItemId))
	}
	if err := s.repos.LoadLibraries(ctx, ex, ids, jf.LibrariesOfItems); err != nil {
		return nil, err
	}
	out := rows[:0:0]
	for _, r := range rows {
		if !ex.Excluded(str(r.UserId), str(r.ItemId)) {
			out = append(out, r)
		}
	}
	return out, nil
}

// trackedLogins drops the logins of untracked users.
func (s *Service) trackedLogins(ctx context.Context, rows []models.JFUserLogin) ([]models.JFUserLogin, error) {
	ex, err := s.repos.Exclusions(ctx)
	if err != nil || ex.Empty() {
		return rows, err
	}
	out := rows[:0:0]
	for _, r := range rows {
		if !ex.User(str(r.UserId)) {
			out = append(out, r)
		}
	}
	return out, nil
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

package repository

import (
	"context"
	"encoding/json"

	"github.com/Jellystics/Jellystics/internal/textutil"
)

// ItemLibraries returns the library of every catalog item among ids (movie,
// series, album, artist, episode or track), keyed by the given id. Items the
// catalog does not know, or not attached to a library, are left out.
func (c *Container) ItemLibraries(ctx context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if len(ids) == 0 {
		return out, nil
	}
	wanted := make([]string, len(ids))
	copy(wanted, ids)
	textutil.Sanitize(&wanted)
	b, err := json.Marshal(wanted)
	if err != nil {
		return nil, err
	}
	var rows []struct{ Id, Library string }
	err = c.db.WithContext(ctx).Raw(`
		WITH wanted AS (SELECT DISTINCT jsonb_array_elements_text(?::jsonb) AS id)
		SELECT x.id, x.library FROM (
			SELECT w.id, i."ParentId" AS library FROM wanted w JOIN jf_library_items i ON i."Id" = w.id
			UNION ALL
			SELECT w.id, s."ParentId" FROM wanted w
				JOIN jf_library_episodes e ON e."Id" = w.id JOIN jf_library_items s ON s."Id" = e."SeriesId"
			UNION ALL
			SELECT w.id, t."LibraryId" FROM wanted w JOIN jf_music_tracks t ON t."Id" = w.id
			UNION ALL
			SELECT w.id, a."LibraryId" FROM wanted w JOIN jf_music_artists a ON a."Id" = w.id
		) x
		WHERE EXISTS (SELECT 1 FROM jf_libraries l WHERE l."Id" = x.library)`, string(b)).Scan(&rows).Error
	for _, r := range rows {
		out[r.Id] = r.Library
	}
	return out, err
}

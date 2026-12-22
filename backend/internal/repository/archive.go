package repository

import (
	"context"
	"encoding/json"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/textutil"
	"gorm.io/gorm"
)

// archiveNotIn archives the rows of model that match scope and whose "Id" is not
// in ids. The ids travel as ONE parameter (a JSON array): bound one by one they
// fail over PostgreSQL's limit of 65535 parameters, which a large music library
// exceeds.
//
// An empty list archives the whole scope: pass a complete listing only.
func archiveNotIn(ctx context.Context, db *gorm.DB, model any, table string, ids []string, scope string, args ...any) error {
	listed := make([]string, len(ids))
	copy(listed, ids)
	textutil.Sanitize(&listed)
	b, err := json.Marshal(listed)
	if err != nil {
		return err
	}
	q := db.WithContext(ctx).Model(model).
		Where(`NOT EXISTS (SELECT 1 FROM jsonb_array_elements_text(?::jsonb) AS k(id) WHERE k.id = `+table+`."Id")`, string(b))
	if scope != "" {
		q = q.Where(scope, args...)
	}
	return q.Update("archived", true).Error
}

// seriesOfLibrary scopes seasons / episodes to the series of one library,
// archived series included.
const seriesOfLibrary = `"SeriesId" IN (SELECT s."Id" FROM jf_library_items s WHERE s."ParentId" = ? AND s."Type" = 'Series')`

func (r *seasonRepo) ArchiveNotInLibrary(ctx context.Context, libraryId string, ids []string) error {
	return archiveNotIn(ctx, r.db, &models.JFLibrarySeason{}, "jf_library_seasons", ids, seriesOfLibrary, libraryId)
}

func (r *episodeRepo) ArchiveNotInLibrary(ctx context.Context, libraryId string, ids []string) error {
	return archiveNotIn(ctx, r.db, &models.JFLibraryEpisode{}, "jf_library_episodes", ids, seriesOfLibrary, libraryId)
}

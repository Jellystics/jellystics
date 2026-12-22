package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// backupTableDef mirrors the hardcoded list from backend/global/backup_tables.js.
type backupTableDef struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

var backupTables = []backupTableDef{
	{Value: "jf_libraries", Name: "Libraries"},
	{Value: "jf_library_items", Name: "Library Items"},
	{Value: "jf_library_seasons", Name: "Seasons"},
	{Value: "jf_library_episodes", Name: "Episodes"},
	{Value: "jf_users", Name: "Users"},
	{Value: "jf_playback_activity", Name: "Activity"},
	{Value: "jf_playback_reporting_plugin_data", Name: "Playback Reporting Plugin Data"},
	{Value: "jf_item_info", Name: "Item Info"},
	{Value: "jf_music_artists", Name: "Music Artists"},
	{Value: "jf_music_tracks", Name: "Music Tracks"},
	{Value: "jf_library_events", Name: "Library Events"},
	{Value: "jf_user_data_events", Name: "Played and Favorite Marks"},
	{Value: "jf_user_logins", Name: "User Logins"},
}

// AdminApiHandler handles admin-level purge, activity deletion and backup-table endpoints.
type AdminApiHandler struct {
	repos *repository.Container
	db    *gorm.DB
}

// NewAdminApiHandler constructs an AdminApiHandler.
func NewAdminApiHandler(repos *repository.Container, db *gorm.DB) *AdminApiHandler {
	return &AdminApiHandler{repos: repos, db: db}
}

// ---------------------------------------------------------------------------
// Purge endpoints
// ---------------------------------------------------------------------------

// DELETE /api/item/purge
// Body: { "id": "<uuid>", "withActivity": true|false }
func (h *AdminApiHandler) PurgeItem(c *gin.Context) {
	h.purge(c, "item purged successfully", purgeItem)
}

// DELETE /api/library/purge
// Body: { "id": "<uuid>", "withActivity": true|false }
func (h *AdminApiHandler) PurgeLibrary(c *gin.Context) {
	h.purge(c, "library purged successfully", func(tx *gorm.DB, id string, withActivity bool) error {
		if err := purgeLibraryItems(tx, id, withActivity, true); err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM jf_libraries WHERE "Id" = ?`, id).Error
	})
}

// DELETE /api/libraryItems/purge
// Body: { "id": "<uuid>", "withActivity": true|false }
func (h *AdminApiHandler) PurgeLibraryItems(c *gin.Context) {
	h.purge(c, "library items purged successfully", func(tx *gorm.DB, id string, withActivity bool) error {
		return purgeLibraryItems(tx, id, withActivity, false)
	})
}

// purge runs one of the purges above in a transaction: all of it or nothing.
func (h *AdminApiHandler) purge(c *gin.Context, done string, run func(tx *gorm.DB, id string, withActivity bool) error) {
	var body struct {
		Id           string `json:"id"`
		WithActivity bool   `json:"withActivity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		return run(tx, body.Id, body.WithActivity)
	})
	if err != nil {
		log.Printf("purge %s %q: %v", c.FullPath(), body.Id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "purge failed, nothing was deleted"})
		return
	}
	if body.WithActivity {
		ResetStatsCaches()
	}
	// Refresh materialized views.
	_ = repository.RefreshStatsViews(h.db)
	c.JSON(http.StatusOK, gin.H{"message": done})
}

type purgeRow struct {
	Id       string
	Archived bool
}

// purgeItem removes the archived parts of a series, season, movie or episode.
func purgeItem(tx *gorm.DB, id string, withActivity bool) error {
	var libItems []purgeRow
	if err := tx.Raw(`SELECT "Id", archived FROM jf_library_items WHERE "Id" = ?`, id).Scan(&libItems).Error; err != nil {
		return err
	}
	itemArchived := len(libItems) == 0 || libItems[0].Archived

	// Get seasons associated with this id (as series or directly).
	var seasons []purgeRow
	if err := tx.Raw(`SELECT "Id", archived FROM jf_library_seasons WHERE "SeriesId" = ? OR "Id" = ?`, id, id).Scan(&seasons).Error; err != nil {
		return err
	}
	var seasonIds []string
	for _, s := range seasons {
		seasonIds = append(seasonIds, s.Id)
	}
	// Collected before the catalog rows go; id itself may be an episode.
	episodeIds := []string{id}
	if len(seasonIds) > 0 {
		var ids []string
		if err := tx.Raw(`SELECT "Id" FROM jf_library_episodes WHERE "SeasonId" IN ?`, seasonIds).Scan(&ids).Error; err != nil {
			return err
		}
		episodeIds = append(episodeIds, ids...)
	}

	var stmts []string
	for _, season := range seasons {
		// Delete archived episodes for each season (or all if season/item is archived).
		all := season.Archived || itemArchived
		q := `DELETE FROM jf_library_episodes WHERE "SeasonId" = ?`
		if !all {
			q += ` AND archived = true`
		}
		if err := tx.Exec(q, season.Id).Error; err != nil {
			return err
		}
		if all {
			if err := tx.Exec(`DELETE FROM jf_library_seasons WHERE "Id" = ?`, season.Id).Error; err != nil {
				return err
			}
		}
	}
	if len(seasons) == 0 {
		// Try as episode.
		stmts = append(stmts, `DELETE FROM jf_library_episodes WHERE ("Id" = @id OR "EpisodeId" = @id) AND archived = true`)
	}
	if itemArchived && len(libItems) > 0 {
		stmts = append(stmts,
			`DELETE FROM jf_library_episodes WHERE "SeriesId" = @id`,
			`DELETE FROM jf_library_seasons WHERE "SeriesId" = @id`,
			`DELETE FROM jf_library_items WHERE "Id" = @id`)
	}
	for _, q := range stmts {
		if err := tx.Exec(q, sql.Named("id", id)).Error; err != nil {
			return err
		}
	}

	if !withActivity {
		return nil
	}
	return deletePlayback(tx, []string{id}, episodeIds, seasonIds)
}

// purgeLibraryItems replicates the Node.js purgeLibraryItems() helper.
// purgeAll=true deletes all items; purgeAll=false deletes only archived ones.
func purgeLibraryItems(tx *gorm.DB, libraryId string, withActivity bool, purgeAll bool) error {
	var items []purgeRow
	if err := tx.Raw(`SELECT "Id", archived FROM jf_library_items WHERE "ParentId" = ?`, libraryId).Scan(&items).Error; err != nil {
		return err
	}

	var deletedItemIds, allSeasonIds, allEpisodeIds []string

	for _, item := range items {
		if purgeAll || item.Archived {
			deletedItemIds = append(deletedItemIds, item.Id)
		}

		var seasons []purgeRow
		seasonQuery := `SELECT "Id", archived FROM jf_library_seasons WHERE "SeriesId" = ?`
		if !item.Archived && !purgeAll {
			seasonQuery += ` AND archived = true`
		}
		if err := tx.Raw(seasonQuery, item.Id).Scan(&seasons).Error; err != nil {
			return err
		}

		for _, season := range seasons {
			allSeasonIds = append(allSeasonIds, season.Id)

			var episodeIds []string
			epQuery := `SELECT "Id" FROM jf_library_episodes WHERE "SeasonId" = ?`
			if !item.Archived && !season.Archived && !purgeAll {
				epQuery += ` AND archived = true`
			}
			if err := tx.Raw(epQuery, season.Id).Scan(&episodeIds).Error; err != nil {
				return err
			}
			allEpisodeIds = append(allEpisodeIds, episodeIds...)
		}

		if len(seasons) == 0 {
			// No seasons — try episodes directly under series.
			var episodeIds []string
			epQuery := `SELECT "Id" FROM jf_library_episodes WHERE "SeriesId" = ?`
			if !item.Archived && !purgeAll {
				epQuery += ` AND archived = true`
			}
			if err := tx.Raw(epQuery, item.Id).Scan(&episodeIds).Error; err != nil {
				return err
			}
			allEpisodeIds = append(allEpisodeIds, episodeIds...)
		}
	}

	if err := execIn(tx, `DELETE FROM jf_library_episodes WHERE "Id" IN ?`, allEpisodeIds); err != nil {
		return err
	}
	if err := execIn(tx, `DELETE FROM jf_library_seasons WHERE "Id" IN ?`, allSeasonIds); err != nil {
		return err
	}
	// Delete library items.
	itemsQuery := `DELETE FROM jf_library_items WHERE "ParentId" = ?`
	if !purgeAll {
		itemsQuery += ` AND archived = true`
	}
	if err := tx.Exec(itemsQuery, libraryId).Error; err != nil {
		return err
	}

	if !withActivity {
		return nil
	}
	if purgeAll {
		// Tracks are not library items: their plays go by track id.
		if err := tx.Exec(`DELETE FROM jf_playback_activity WHERE "ItemId" IN
			(SELECT "Id" FROM jf_music_tracks WHERE "LibraryId" = ?)`, libraryId).Error; err != nil {
			return err
		}
	}
	return deletePlayback(tx, deletedItemIds, allEpisodeIds, allSeasonIds)
}

// execIn runs query once per batch of ids, within PostgreSQL's parameter limit.
func execIn(tx *gorm.DB, query string, ids []string) error {
	for batch := range slices.Chunk(ids, 10_000) {
		if err := tx.Exec(query, batch).Error; err != nil {
			return err
		}
	}
	return nil
}

// deletePlayback removes the plays of purged items (movie, series or album),
// episodes and seasons.
func deletePlayback(tx *gorm.DB, itemIds, episodeIds, seasonIds []string) error {
	for _, d := range []struct {
		column string
		ids    []string
	}{{"NowPlayingItemId", itemIds}, {"EpisodeId", episodeIds}, {"SeasonId", seasonIds}} {
		if err := execIn(tx, `DELETE FROM jf_playback_activity WHERE "`+d.column+`" IN ?`, d.ids); err != nil {
			return err
		}
	}
	return nil
}

// POST /api/deletePlaybackActivity
// Body: { "ids": ["id1","id2",...] }
func (h *AdminApiHandler) DeletePlaybackActivity(c *gin.Context) {
	var body struct {
		Ids []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a non-empty list of ids is required"})
		return
	}
	if err := h.db.Exec(`DELETE FROM jf_playback_activity WHERE "Id" IN ?`, body.Ids).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ResetStatsCaches()
	// Refresh materialized views.
	_ = repository.RefreshStatsViews(h.db)
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("%d records deleted", len(body.Ids))})
}

// ---------------------------------------------------------------------------
// Backup table endpoints
// ---------------------------------------------------------------------------

// getExcludedTables reads the ExcludedTables list from app_config settings JSON.
func (h *AdminApiHandler) getExcludedTables(c *gin.Context) ([]string, error) {
	cfg, err := h.repos.Config.Get(c.Request.Context())
	if err != nil {
		return nil, err
	}
	var settings map[string]interface{}
	if err := json.Unmarshal(cfg.Settings, &settings); err != nil {
		return []string{}, nil
	}
	raw, ok := settings["ExcludedTables"]
	if !ok {
		return []string{}, nil
	}
	iface, ok := raw.([]interface{})
	if !ok {
		return []string{}, nil
	}
	out := make([]string, 0, len(iface))
	for _, v := range iface {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out, nil
}

// setExcludedTables persists the ExcludedTables list back to app_config.
func (h *AdminApiHandler) setExcludedTables(c *gin.Context, excluded []string) error {
	cfg, err := h.repos.Config.Get(c.Request.Context())
	if err != nil {
		return err
	}
	var settings map[string]interface{}
	if err := json.Unmarshal(cfg.Settings, &settings); err != nil {
		settings = map[string]interface{}{}
	}
	settings["ExcludedTables"] = excluded
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	cfg.Settings = raw
	return h.repos.Config.Save(c.Request.Context(), cfg)
}

// GET /api/getBackupTables
func (h *AdminApiHandler) GetBackupTables(c *gin.Context) {
	excluded, err := h.getExcludedTables(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	excludedSet := make(map[string]bool, len(excluded))
	for _, t := range excluded {
		excludedSet[t] = true
	}

	type tableEntry struct {
		Value    string `json:"value"`
		Name     string `json:"name"`
		Excluded bool   `json:"Excluded"`
	}
	result := make([]tableEntry, len(backupTables))
	for i, t := range backupTables {
		result[i] = tableEntry{
			Value:    t.Value,
			Name:     t.Name,
			Excluded: excludedSet[t.Value],
		}
	}
	c.JSON(http.StatusOK, result)
}

// POST /api/setExcludedBackupTable
// Body: { "table": "<tableName>" }
// Toggles the table in/out of the excluded list.
func (h *AdminApiHandler) SetExcludedBackupTable(c *gin.Context) {
	var body struct {
		Table string `json:"table"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Table == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "table is required"})
		return
	}

	// Validate table name against known list.
	valid := false
	for _, t := range backupTables {
		if t.Value == body.Table {
			valid = true
			break
		}
	}
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid table provided"})
		return
	}

	excluded, err := h.getExcludedTables(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Toggle.
	found := false
	newExcluded := make([]string, 0, len(excluded))
	for _, t := range excluded {
		if t == body.Table {
			found = true
		} else {
			newExcluded = append(newExcluded, t)
		}
	}
	if !found {
		newExcluded = append(newExcluded, body.Table)
	}

	if err := h.setExcludedTables(c, newExcluded); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	excludedSet := make(map[string]bool, len(newExcluded))
	for _, t := range newExcluded {
		excludedSet[t] = true
	}

	type tableEntry struct {
		Value    string `json:"value"`
		Name     string `json:"name"`
		Excluded bool   `json:"Excluded"`
	}
	result := make([]tableEntry, len(backupTables))
	for i, t := range backupTables {
		result[i] = tableEntry{
			Value:    t.Value,
			Name:     t.Name,
			Excluded: excludedSet[t.Value],
		}
	}
	c.JSON(http.StatusOK, result)
}

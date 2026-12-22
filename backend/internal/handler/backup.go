package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	"github.com/Jellystics/Jellystics/internal/ws"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const backupDir = "./data/backups"
const importDir = "./data/imports"

// backupFormatVersion is written in every backup. Version 1 (no "version"
// key) lacked archived rows, orphan catalog rows and jf_item_info; all of
// those files are still restorable. A file announcing a newer version is
// refused rather than half understood.
const backupFormatVersion = 2

// restoreTimeout bounds a restore, which runs detached from the request so a
// browser disconnect cannot stop it halfway.
const restoreTimeout = 2 * time.Hour

// BackupHandler manages database backup files.
type BackupHandler struct {
	repos *repository.Container
	hub   *ws.Hub
	svcs  *service.Container
}

func NewBackupHandler(repos *repository.Container, hub *ws.Hub, svcs *service.Container) *BackupHandler {
	_ = os.MkdirAll(backupDir, 0755)
	return &BackupHandler{repos: repos, hub: hub, svcs: svcs}
}

func (h *BackupHandler) emitLog(msg string) {
	log.Printf("[restore] %s", msg)
	if h.hub != nil {
		h.hub.Emit("TaskLog", msg)
	}
}

func ptrStr(s string) *string { return &s }
func ptrInt(i int64) *int64   { return &i }

// startLogEntry inserts a "running" entry into jf_logging and returns logID + startTime for finishLogEntry.
func (h *BackupHandler) startLogEntry(ctx context.Context, name string) (logID string, startTime string) {
	logID = uuid.New().String()
	startTime = time.Now().UTC().Format(time.RFC3339)
	_ = h.repos.Log.Insert(ctx, &models.JFLogging{
		Id:            logID,
		Name:          ptrStr(name),
		Type:          ptrStr("Task"),
		ExecutionType: ptrStr("Manual"),
		Duration:      ptrInt(0),
		TimeRun:       ptrStr(startTime),
		Log:           ptrStr(`[{}]`),
		Result:        ptrStr("running"),
	})
	return
}

// finishLogEntry upserts the final result into jf_logging.
func (h *BackupHandler) finishLogEntry(ctx context.Context, name, logID, startTime string, elapsed time.Duration, err error) {
	result := "success"
	msg := fmt.Sprintf(`[{"color":"lawngreen","Message":"Task completed in %dms"}]`, elapsed.Milliseconds())
	if err != nil {
		result = "failed"
		msg = fmt.Sprintf(`[{"color":"red","Message":"Task failed after %dms: %s"}]`, elapsed.Milliseconds(), err.Error())
	}
	// Record the result even when the caller's context is already done, or the
	// entry would stay "running" forever.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	_ = h.repos.Log.Upsert(ctx, &models.JFLogging{
		Id:            logID,
		Name:          ptrStr(name),
		Type:          ptrStr("Task"),
		ExecutionType: ptrStr("Manual"),
		Duration:      ptrInt(int64(elapsed.Seconds())),
		TimeRun:       ptrStr(startTime),
		Log:           ptrStr(msg),
		Result:        ptrStr(result),
	})
}

// GET /backup/files
func (h *BackupHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, listBackupFiles())
}

// GET /backup/beginBackup
func (h *BackupHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	logID, startTime := h.startLogEntry(ctx, "Backup")
	start := time.Now()
	name, err := createBackupFile(ctx, h.repos)
	h.finishLogEntry(ctx, "Backup", logID, startTime, time.Since(start), err)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.svcs.Webhook.Fire(context.Background(), "backup_complete", map[string]any{"file": name})
	c.JSON(http.StatusOK, gin.H{"name": name, "message": "Backup completed successfully"})
}

// createBackupFile writes a backup JSON file in the same format as the old Node.js backend:
//
//	[ {"tableName": [rows...]}, ... ]
//
// It is called both by the HTTP handler and by the task runner.
func createBackupFile(ctx context.Context, repos *repository.Container) (string, error) {
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	// One consistent read-only snapshot: tables written by the tracker while
	// the backup runs cannot disagree with each other.
	//
	// The backup is faithful: archived rows (media removed from Jellyfin but
	// still referenced by the history) and catalog rows whose parent is
	// missing are exported too, with their archived flag unchanged, so
	// backup + restore on an empty database gives back the same rows. The UI
	// List* methods hide those rows, hence the dedicated BackupCatalog.
	// The tables of the "ExcludedTables" setting are left out.
	backupData := []map[string]any{}
	var excluded map[string]bool
	err := repos.Snapshot(ctx, func(view *repository.Container) error {
		var err error
		if excluded, err = excludedBackupTables(ctx, view); err != nil {
			return err
		}
		cat, err := view.BackupCatalog(ctx)
		if err != nil {
			return err
		}
		users, err := view.User.List(ctx)
		if err != nil {
			return fmt.Errorf("failed to read jf_users: %w", err)
		}
		activities, err := view.Playback.List(ctx, 0)
		if err != nil {
			return fmt.Errorf("failed to read jf_playback_activity: %w", err)
		}
		// Only plugin rows not yet merged into jf_playback_activity are
		// kept: merged ones already live in the plays.
		pluginData, err := view.PluginData.ListUnimported(ctx)
		if err != nil {
			return fmt.Errorf("failed to read jf_playback_reporting_plugin_data: %w", err)
		}
		if pluginData == nil {
			pluginData = []models.JFPluginData{}
		}
		if users == nil {
			users = []models.JFUser{}
		}
		if activities == nil {
			activities = []models.JFPlaybackActivity{}
		}
		backupData = append(backupData,
			map[string]any{"jf_libraries": cat.Libraries},
			map[string]any{"jf_library_items": cat.Items},
			map[string]any{"jf_library_seasons": cat.Seasons},
			map[string]any{"jf_library_episodes": cat.Episodes},
			map[string]any{"jf_music_artists": cat.MusicArtists},
			map[string]any{"jf_music_tracks": cat.MusicTracks},
			map[string]any{"jf_library_events": cat.LibraryEvents},
			map[string]any{"jf_user_data_events": cat.UserDataEvents},
			map[string]any{"jf_user_logins": cat.UserLogins},
			map[string]any{"jf_users": users},
			map[string]any{"jf_playback_activity": activities},
			map[string]any{"jf_playback_reporting_plugin_data": pluginData},
			map[string]any{"jf_item_info": cat.ItemInfo},
		)
		return nil
	})
	if err != nil {
		return "", err
	}

	backupData = slices.DeleteFunc(backupData, func(table map[string]any) bool {
		for name := range table {
			return excluded[name]
		}
		return false
	})
	if len(backupData) == 0 {
		return "", errors.New("every table is excluded from backups")
	}

	backupNameMu.Lock()
	defer backupNameMu.Unlock()
	// Build file name matching old backend format: "backup_YYYY-MM-DD HH-mm-ss.json"
	name := freeBackupName(fmt.Sprintf("backup_%s.json", time.Now().Local().Format("2006-01-02 15-04-05")))
	path := filepath.Join(backupDir, name)

	envelope := map[string]any{
		"source": "Jellystics",
		"data":   backupData,
	}
	if err := writeBackupFile(path, envelope); err != nil {
		return "", err
	}

	// Keep only the 5 most recent backups.
	pruneOldBackups()

	return name, nil
}

// excludedBackupTables is the "ExcludedTables" setting.
func excludedBackupTables(ctx context.Context, repos *repository.Container) (map[string]bool, error) {
	cfg, err := repos.Config.Get(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the settings: %w", err)
	}
	var st struct{ ExcludedTables []any }
	if len(cfg.Settings) > 0 {
		_ = json.Unmarshal(cfg.Settings, &st)
	}
	out := map[string]bool{}
	for _, v := range st.ExcludedTables {
		if name, ok := v.(string); ok {
			out[name] = true
		}
	}
	return out, nil
}

// writeBackupFile encodes v to path+".tmp" and renames it into place only once
// it is fully written, so a failed backup never leaves a truncated .json that
// would be listed, restored or counted by the rotation.
func writeBackupFile(path string, v any) (err error) {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("failed to finalize backup: %w", err)
	}
	return nil
}

// pruneOldBackups removes backup files beyond the 5 most recent.
func pruneOldBackups() {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return
	}

	type bf struct {
		name    string
		modTime time.Time
	}
	var files []bf
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, bf{name: e.Name(), modTime: info.ModTime()})
	}

	// Sort newest first (simple bubble sort – there will rarely be >10 files).
	for i := 0; i < len(files)-1; i++ {
		for j := i + 1; j < len(files); j++ {
			if files[j].modTime.After(files[i].modTime) {
				files[i], files[j] = files[j], files[i]
			}
		}
	}

	// Delete files beyond the 5th.
	for i := 5; i < len(files); i++ {
		_ = os.Remove(filepath.Join(backupDir, files[i].name))
	}
}

// restorePlan is a backup file fully decoded and validated in memory, before
// anything is written to the database.
type restorePlan struct {
	users    []models.JFUser
	libs     []models.JFLibrary
	items    []models.JFLibraryItem
	seasons  []models.JFLibrarySeason
	episodes []models.JFLibraryEpisode
	itemInfo []models.JFItemInfo
	plugin   []models.JFPluginData
	plays    []models.JFPlaybackActivity
	// stopDated names the plays dated from their stop time (Jellystat backups).
	stopDated      []string
	artists        []models.JFMusicArtist
	tracks         []models.JFMusicTrack
	libraryEvents  []models.JFLibraryEvent
	userDataEvents []models.JFUserDataEvent
	logins         []models.JFUserLogin
	// unknown counts rows of tables this version does not restore (legacy
	// tables); they are reported but not inserted.
	unknown map[string]int
	// known lists the supported tables present in the file.
	known map[string]bool
}

// errInvalidBackup marks a file that is not a usable backup (HTTP 400).
type errInvalidBackup struct{ msg string }

func (e errInvalidBackup) Error() string { return e.msg }

func invalidf(format string, a ...any) error {
	return errInvalidBackup{fmt.Sprintf(format, a...)}
}

// decodeRows decodes the rows of one table. A missing or null list is an
// empty table; anything but a list of objects is an invalid backup.
func decodeRows[T any](table string, raw json.RawMessage) ([]T, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	var rows []T
	if err := unmarshalBackupRows(raw, &rows); err != nil {
		return nil, invalidf("invalid rows for table %s: %v", table, err)
	}
	return rows, nil
}

// lastWins removes duplicated keys (the last row wins): one INSERT ... ON
// CONFLICT cannot touch the same row twice.
func lastWins[T any](rows []T, key func(T) string) []T {
	if len(rows) < 2 {
		return rows
	}
	pos := make(map[string]int, len(rows))
	out := make([]T, 0, len(rows))
	for _, r := range rows {
		k := key(r)
		if i, ok := pos[k]; ok {
			out[i] = r
			continue
		}
		pos[k] = len(out)
		out = append(out, r)
	}
	return out
}

func (p *restorePlan) add(table string, raw json.RawMessage) error {
	var err error
	appendRows := func(known bool) {
		if known {
			p.known[table] = true
		}
	}
	switch table {
	case "jf_users":
		var rows []models.JFUser
		rows, err = decodeRows[models.JFUser](table, raw)
		p.users = append(p.users, rows...)
		appendRows(true)
	case "jf_libraries":
		var rows []models.JFLibrary
		rows, err = decodeRows[models.JFLibrary](table, raw)
		p.libs = append(p.libs, rows...)
		appendRows(true)
	case "jf_library_items":
		var rows []models.JFLibraryItem
		rows, err = decodeRows[models.JFLibraryItem](table, raw)
		p.items = append(p.items, rows...)
		appendRows(true)
	case "jf_library_seasons":
		var rows []models.JFLibrarySeason
		rows, err = decodeRows[models.JFLibrarySeason](table, raw)
		p.seasons = append(p.seasons, rows...)
		appendRows(true)
	case "jf_library_episodes":
		var rows []models.JFLibraryEpisode
		rows, err = decodeRows[models.JFLibraryEpisode](table, raw)
		p.episodes = append(p.episodes, rows...)
		appendRows(true)
	case "jf_music_artists":
		var rows []models.JFMusicArtist
		rows, err = decodeRows[models.JFMusicArtist](table, raw)
		p.artists = append(p.artists, rows...)
		appendRows(true)
	case "jf_music_tracks":
		var rows []models.JFMusicTrack
		rows, err = decodeRows[models.JFMusicTrack](table, raw)
		p.tracks = append(p.tracks, rows...)
		appendRows(true)
	case "jf_library_events":
		var rows []models.JFLibraryEvent
		rows, err = decodeRows[models.JFLibraryEvent](table, raw)
		p.libraryEvents = append(p.libraryEvents, rows...)
		appendRows(true)
	case "jf_user_data_events":
		var rows []models.JFUserDataEvent
		rows, err = decodeRows[models.JFUserDataEvent](table, raw)
		p.userDataEvents = append(p.userDataEvents, rows...)
		appendRows(true)
	case "jf_user_logins":
		var rows []models.JFUserLogin
		rows, err = decodeRows[models.JFUserLogin](table, raw)
		p.logins = append(p.logins, rows...)
		appendRows(true)
	case "jf_item_info":
		var rows []models.JFItemInfo
		rows, err = decodeRows[models.JFItemInfo](table, raw)
		p.itemInfo = append(p.itemInfo, rows...)
		appendRows(true)
	case "jf_playback_reporting_plugin_data":
		var rows []models.JFPluginData
		rows, err = decodeRows[models.JFPluginData](table, raw)
		p.plugin = append(p.plugin, rows...)
		appendRows(true)
	case "jf_playback_activity":
		var rows []models.JFPlaybackActivity
		rows, err = decodeRows[models.JFPlaybackActivity](table, raw)
		p.plays = append(p.plays, rows...)
		appendRows(true)
	default:
		var rows []json.RawMessage
		if json.Unmarshal(raw, &rows) == nil {
			p.unknown[table] += len(rows)
		} else {
			p.unknown[table] += 0
		}
	}
	return err
}

// parseBackup recognises the three supported formats, validates the file and
// decodes every supported table. It never touches the database, so a bad
// file is rejected before the first write.
//
//	Jellystics:         {"source":"Jellystics","version":2,"data":[{"jf_table":[rows...]},...]}
//	Old Jellystics:     [{"jf_table":[rows...]},...]
//	Jellystat:          [{"tableName":"jf_table","rows":[rows...]},...]
func parseBackup(data []byte) (*restorePlan, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))) // editors may add a UTF-8 BOM
	if len(trimmed) == 0 {
		return nil, invalidf("backup file is empty")
	}
	var tables []map[string]json.RawMessage
	nodeFormat := trimmed[0] == '[' // Jellystat and early Jellystics backups
	switch trimmed[0] {
	case '{':
		var envelope struct {
			Source  string          `json:"source"`
			Version *int            `json:"version"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(trimmed, &envelope); err != nil {
			return nil, invalidf("invalid backup format: %v", err)
		}
		if envelope.Source != "Jellystics" {
			return nil, invalidf("not a Jellystics backup (missing \"source\":\"Jellystics\")")
		}
		if envelope.Version != nil && *envelope.Version > backupFormatVersion {
			return nil, invalidf("backup format version %d is newer than the supported version %d", *envelope.Version, backupFormatVersion)
		}
		if d := bytes.TrimSpace(envelope.Data); len(d) == 0 || string(d) == "null" {
			return nil, invalidf("invalid Jellystics backup: no data")
		}
		if err := json.Unmarshal(envelope.Data, &tables); err != nil {
			return nil, invalidf("invalid Jellystics backup data: %v", err)
		}
	case '[':
		var rawArray []json.RawMessage
		if err := json.Unmarshal(trimmed, &rawArray); err != nil {
			return nil, invalidf("invalid backup format: %v", err)
		}
		entries := make([]map[string]json.RawMessage, len(rawArray))
		isJellystat := false
		for i, raw := range rawArray {
			if err := json.Unmarshal(raw, &entries[i]); err != nil || entries[i] == nil {
				return nil, invalidf("invalid backup format: entry %d is not an object", i)
			}
			if i == 0 {
				_, isJellystat = entries[i]["tableName"]
			}
		}
		if !isJellystat {
			tables = entries
			break
		}
		for _, entry := range entries {
			var name string
			if json.Unmarshal(entry["tableName"], &name) != nil || name == "" {
				continue
			}
			rows := entry["rows"]
			if rows == nil {
				rows = entry["data"]
			}
			tables = append(tables, map[string]json.RawMessage{name: rows})
		}
	default:
		return nil, invalidf("invalid backup format: not a JSON object or array")
	}

	plan := &restorePlan{unknown: map[string]int{}, known: map[string]bool{}}
	for _, entry := range tables {
		for name, raw := range entry {
			if err := plan.add(name, raw); err != nil {
				return nil, err
			}
			if nodeFormat && name == "jf_playback_activity" {
				rows, err := decodeRows[models.JFPlaybackActivity](name, raw)
				if err != nil {
					return nil, err
				}
				first := len(plan.plays) - len(rows)
				plan.stopDated = append(plan.stopDated, dateFromStopTime(raw, plan.plays[first:])...)
			}
		}
	}
	if len(plan.known) == 0 {
		return nil, invalidf("invalid backup: it contains none of the tables Jellystics can restore")
	}
	plan.users = lastWins(plan.users, func(r models.JFUser) string { return r.Id })
	plan.libs = lastWins(plan.libs, func(r models.JFLibrary) string { return r.Id })
	plan.items = lastWins(plan.items, func(r models.JFLibraryItem) string { return r.Id })
	plan.seasons = lastWins(plan.seasons, func(r models.JFLibrarySeason) string { return r.Id })
	plan.episodes = lastWins(plan.episodes, func(r models.JFLibraryEpisode) string { return r.Id })
	plan.itemInfo = lastWins(plan.itemInfo, func(r models.JFItemInfo) string { return r.Id })
	plan.plugin = lastWins(plan.plugin, func(r models.JFPluginData) string { return r.RowId })
	plan.artists = lastWins(plan.artists, func(r models.JFMusicArtist) string { return r.Id })
	plan.tracks = lastWins(plan.tracks, func(r models.JFMusicTrack) string { return r.Id })
	plan.libraryEvents = lastWins(plan.libraryEvents, func(r models.JFLibraryEvent) string { return r.Id })
	plan.userDataEvents = lastWins(plan.userDataEvents, func(r models.JFUserDataEvent) string { return r.Id })
	plan.logins = lastWins(plan.logins, func(r models.JFUserLogin) string { return r.Id })
	for i := range plan.plays {
		if plan.plays[i].Source == "" {
			plan.plays[i].Source = "restore"
		}
	}
	return plan, nil
}

// apply writes the whole plan in ONE transaction: on any error nothing is
// kept. It returns the restored row count per table.
func (p *restorePlan) apply(ctx context.Context, repos *repository.Container, logf func(string)) (map[string]int, error) {
	// A restore is all or nothing: a row PostgreSQL refuses fails the whole
	// transaction instead of being skipped like during a sync.
	ctx = repository.StrictWrites(ctx)
	restored := map[string]int{}
	err := repos.Transaction(ctx, func(tx *repository.Container) error {
		step := func(table string, n int, fn func() error) error {
			if !p.known[table] {
				return nil
			}
			if n > 0 {
				if err := fn(); err != nil {
					return fmt.Errorf("failed to restore table %s: %w", table, err)
				}
			}
			restored[table] = n
			logf(fmt.Sprintf("Restored %s: %d rows", table, n))
			return nil
		}
		if err := step("jf_users", len(p.users), func() error { return tx.User.Upsert(ctx, p.users) }); err != nil {
			return err
		}
		if err := step("jf_libraries", len(p.libs), func() error { return tx.Library.Upsert(ctx, p.libs) }); err != nil {
			return err
		}
		if err := step("jf_library_items", len(p.items), func() error { return tx.Item.Upsert(ctx, p.items) }); err != nil {
			return err
		}
		if err := step("jf_library_seasons", len(p.seasons), func() error { return tx.Season.Upsert(ctx, p.seasons) }); err != nil {
			return err
		}
		if err := step("jf_library_episodes", len(p.episodes), func() error { return tx.Episode.Upsert(ctx, p.episodes) }); err != nil {
			return err
		}
		if err := step("jf_music_artists", len(p.artists), func() error { return tx.MusicArtist.Upsert(ctx, p.artists) }); err != nil {
			return err
		}
		if err := step("jf_music_tracks", len(p.tracks), func() error { return tx.MusicTrack.Upsert(ctx, p.tracks) }); err != nil {
			return err
		}
		if err := step("jf_item_info", len(p.itemInfo), func() error { return tx.ItemInfo.Upsert(ctx, p.itemInfo) }); err != nil {
			return err
		}
		if err := step("jf_playback_reporting_plugin_data", len(p.plugin), func() error { return tx.PluginData.Upsert(ctx, p.plugin) }); err != nil {
			return err
		}
		if err := step("jf_library_events", len(p.libraryEvents), func() error { return tx.PluginSync.UpsertLibraryEvents(ctx, p.libraryEvents) }); err != nil {
			return err
		}
		if err := step("jf_user_data_events", len(p.userDataEvents), func() error { return tx.PluginSync.UpsertUserDataEvents(ctx, p.userDataEvents) }); err != nil {
			return err
		}
		if err := step("jf_user_logins", len(p.logins), func() error { return tx.PluginSync.UpsertLogins(ctx, p.logins) }); err != nil {
			return err
		}
		if !p.known["jf_playback_activity"] {
			return nil
		}
		n, skipped, err := tx.Playback.RestorePlays(ctx, p.plays, p.stopDated...)
		if err != nil {
			return fmt.Errorf("failed to restore table jf_playback_activity: %w", err)
		}
		restored["jf_playback_activity"] = n
		if skipped > 0 {
			restored["jf_playback_activity_skipped"] = skipped
			logf(fmt.Sprintf("Skipped %d jf_playback_activity rows: the same plays are already recorded by another source", skipped))
		}
		logf(fmt.Sprintf("Restored jf_playback_activity: %d rows", n))
		return nil
	})
	if err != nil {
		return nil, err
	}
	for name, n := range p.unknown {
		restored[name] = n
	}
	return restored, nil
}

// restoreErrorStatus: a row the database refuses (data exception 22xxx,
// integrity violation 23xxx, cardinality 21xxx) is the file's fault (422);
// anything else is a server error.
func restoreErrorStatus(err error) int {
	var inv errInvalidBackup
	if errors.As(err, &inv) {
		return http.StatusBadRequest
	}
	var sqlState interface{ SQLState() string }
	if errors.As(err, &sqlState) {
		switch code := sqlState.SQLState(); {
		case strings.HasPrefix(code, "22"), strings.HasPrefix(code, "23"), strings.HasPrefix(code, "21"):
			return http.StatusUnprocessableEntity
		}
	}
	return http.StatusInternalServerError
}

// GET /backup/restore/:filename
// Restores supported tables from a backup JSON file. The file is fully
// validated and decoded first, then written in a single transaction: a failed
// restore leaves the database exactly as it was.
func (h *BackupHandler) Restore(c *gin.Context) {
	filename, ok := backupName(c.Param("filename"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file name"})
		return
	}
	path, ok := findBackupFile(filename)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "backup file not found"})
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read the backup file"})
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), restoreTimeout)
	defer cancel()
	logID, startTime := h.startLogEntry(ctx, "Import JSON Backup")
	restoreStart := time.Now()
	fail := func(err error) {
		h.emitLog("ERROR: " + err.Error())
		h.finishLogEntry(ctx, "Import JSON Backup", logID, startTime, time.Since(restoreStart), err)
		c.JSON(restoreErrorStatus(err), gin.H{"error": err.Error()})
	}

	plan, err := parseBackup(data)
	data = nil // let the raw file go before the (large) write phase
	if err != nil {
		fail(err)
		return
	}

	h.emitLog("Starting restore...")
	restored, err := plan.apply(ctx, h.repos, h.emitLog)
	if err != nil {
		fail(err)
		return
	}

	// Run post-restore tasks in background to avoid blocking the HTTP response.
	pluginDataCount := restored["jf_playback_reporting_plugin_data"]
	total := 0
	for _, n := range restored {
		total += n
	}
	h.emitLog(fmt.Sprintf("Successfully restored %d rows", total))
	ResetStatsCaches()
	// Restored rows replace local plays: re-pull everything from the
	// Jellystics plugin (idempotent upserts, dedupe runs again).
	if h.repos.PluginSync != nil {
		if err := h.repos.PluginSync.ResetCursors(ctx); err != nil {
			h.emitLog("WARNING: reset plugin sync cursors: " + err.Error())
		}
	}

	go func() {
		bgCtx := context.Background()
		// BackfillTracking only fills the accurate-tracking columns (ItemId,
		// StartedAt, ...) that rows from older backups lack: it touches only
		// rows where ItemId or StartedAt is NULL and never overwrites values
		// the backup carried. It therefore runs after the restore commit,
		// outside the restore transaction: if it fails the restore stays
		// valid and it will simply be retried by the next restore or sync.
		if err := h.repos.Playback.BackfillTracking(bgCtx); err != nil {
			h.emitLog("WARNING: backfill tracking columns: " + err.Error())
		}
		if pluginDataCount > 0 {
			h.emitLog("Merging plugin data into playback activity...")
			_ = h.repos.PluginData.MergeIntoPlaybackActivity(bgCtx)
		}
		ResetStatsCaches()
		h.emitLog("Refreshing stats views...")
		_ = h.repos.Stats.RefreshViews(bgCtx)
		h.finishLogEntry(bgCtx, "Import JSON Backup", logID, startTime, time.Since(restoreStart), nil)
		h.emitLog("Restore complete.")
	}()

	c.JSON(http.StatusOK, gin.H{"message": "Restore completed successfully", "restored": restored})
}

var backupIntegerFields = map[string]struct{}{
	"RunTimeTicks":      {},
	"ProductionYear":    {},
	"IndexNumber":       {},
	"ParentIndexNumber": {},
	"Size":              {},
	"Bitrate":           {},
	"PlaybackDuration":  {},
	"PlayDuration":      {},
	"total_play_time":   {},
	"item_count":        {},
	"season_count":      {},
	"episode_count":     {},
}

var backupFloatFields = map[string]struct{}{
	"CommunityRating": {},
}

func unmarshalBackupRows(rawRows json.RawMessage, target any) error {
	// Fast path: well-typed rows decode directly into the model, without the
	// intermediate generic copy (which costs several times the file size in
	// memory on a large backup). Only rows carrying numbers as strings (older
	// exports) fall back to the normalizing path below.
	if err := json.Unmarshal(rawRows, target); err == nil {
		return nil
	}
	reflect.ValueOf(target).Elem().SetZero() // drop what the failed attempt half decoded
	var rows []map[string]any
	// UseNumber keeps integers above 2^53 (ticks) exact instead of rounding
	// them through float64.
	dec := json.NewDecoder(bytes.NewReader(rawRows))
	dec.UseNumber()
	if err := dec.Decode(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		for key, value := range row {
			s, ok := value.(string)
			if !ok || strings.TrimSpace(s) == "" {
				continue
			}
			if _, ok := backupIntegerFields[key]; ok {
				if parsed, err := strconv.ParseInt(s, 10, 64); err == nil {
					row[key] = parsed
				}
				continue
			}
			if _, ok := backupFloatFields[key]; ok {
				if parsed, err := strconv.ParseFloat(s, 64); err == nil {
					row[key] = parsed
				}
			}
		}
	}
	normalized, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, target)
}

// DELETE /backup/files/:name
func (h *BackupHandler) Delete(c *gin.Context) {
	name, ok := backupName(c.Param("name"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file name"})
		return
	}
	path, ok := findBackupFile(name)
	if !ok || os.Remove(path) != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /backup/files/:name  (public – download link from browser)
func (h *BackupHandler) Download(c *gin.Context) {
	name, ok := backupName(c.Param("name"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file name"})
		return
	}
	path, ok := findBackupFile(name)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.File(path)
}

// POST /backup/upload
// Accepts a multipart file upload and saves it to the import directory. An
// upload never replaces an existing file: it is renamed "name (n).json".
func (h *BackupHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	filename, ok := backupName(file.Filename)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only .json files are accepted"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer src.Close()

	name, err := saveUpload(src, filename)
	if err != nil {
		log.Printf("[backup] upload %q: %v", filename, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"fileName": name,
		"filePath": filepath.Join(importDir, name),
	})
}

// saveUpload stores src in the import directory under a free name, listed only
// once fully written.
func saveUpload(src io.Reader, filename string) (name string, err error) {
	if err := os.MkdirAll(importDir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(importDir, "upload-*.tmp")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	_, err = io.Copy(tmp, src)
	if err = errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		return "", err
	}
	backupNameMu.Lock()
	defer backupNameMu.Unlock()
	name = freeBackupName(filename)
	return name, os.Rename(tmp.Name(), filepath.Join(importDir, name))
}

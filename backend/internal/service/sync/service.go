package sync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	gosync "sync"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/jellyfin"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/push"
	"github.com/Jellystics/Jellystics/internal/ws"
	"gorm.io/datatypes"
)

type Service struct {
	repos *repository.Container
	hub   *ws.Hub

	// jf is swapped by refreshClient from several goroutines (session
	// ticker, sync tasks): always read it through client().
	jfMu          gosync.RWMutex
	jf            *jellyfin.Client
	jfHost, jfKey string // credentials jf was built with by refreshClient

	tickMu   gosync.Mutex // serialises SessionTick (ticker + manual task)
	notifier Notifier     // optional: playback start/stop notifications
}

// Notifier receives the movie / episode plays that started or stopped during
// a tracking poll. It must not block.
type Notifier interface {
	NotifyPlayback(events []push.Event)
}

// SetNotifier plugs the playback notifier (nil disables notifications).
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

func New(repos *repository.Container, jf *jellyfin.Client, hub *ws.Hub) *Service {
	return &Service{repos: repos, jf: jf, hub: hub}
}

func (s *Service) log(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[sync] %s", msg)
	s.hub.Emit("TaskLog", msg)
}

// client returns the current Jellyfin client.
func (s *Service) client() *jellyfin.Client {
	s.jfMu.RLock()
	defer s.jfMu.RUnlock()
	return s.jf
}

// refreshClient reads JF host/apikey from the DB and updates s.jf when they
// changed.
// Must be called at the start of every top-level sync operation so that
// credentials stored via configSetup (DB) are always used, regardless of
// whether JF_HOST/JF_API_KEY env vars are set.
func (s *Service) refreshClient(ctx context.Context) error {
	_, err := s.refreshClientConfig(ctx)
	return err
}

// refreshClientConfig is refreshClient, also returning the app config it read.
func (s *Service) refreshClientConfig(ctx context.Context) (*models.AppConfig, error) {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil {
		log.Printf("[sync] refreshClient: cannot read app config: %v", err)
		return nil, fmt.Errorf("cannot read app config: %w", err)
	}
	if cfg.JFHost == nil || *cfg.JFHost == "" {
		log.Printf("[sync] refreshClient: Jellyfin host not configured in DB")
		return nil, fmt.Errorf("Jellyfin host not configured")
	}
	apiKey := ""
	if cfg.JFApiKey != nil {
		apiKey = *cfg.JFApiKey
	}
	s.jfMu.Lock()
	defer s.jfMu.Unlock()
	if s.jf != nil && s.jfHost == *cfg.JFHost && s.jfKey == apiKey {
		return cfg, nil
	}
	log.Printf("[sync] refreshClient: using host=%s", *cfg.JFHost)
	s.jf = jellyfin.NewClient(*cfg.JFHost, apiKey)
	s.jfHost, s.jfKey = *cfg.JFHost, apiKey
	return cfg, nil
}

// BroadcastSessions fetches live Jellyfin sessions and emits them to all WS clients.
// Kept for backward-compatibility with callers; production uses SessionTick.
func (s *Service) BroadcastSessions(ctx context.Context) {
	if err := s.refreshClient(ctx); err != nil {
		return
	}
	sessions, err := s.client().GetSessions(ctx)
	if err != nil {
		return
	}
	s.hub.Emit("sessions", sessions)
}

// FullSync runs a complete sync of all libraries, items, episodes, and music.
func (s *Service) FullSync(ctx context.Context) error {
	if err := s.refreshClient(ctx); err != nil {
		return err
	}
	s.log("[0%%] Starting full Jellyfin sync...")
	start := time.Now()

	s.log("[5%%] Syncing users...")
	if err := s.SyncUsers(ctx); err != nil {
		s.log("ERROR syncing users: %s", err.Error())
		return fmt.Errorf("sync users: %w", err)
	}
	s.log("[10%%] Users synced.")

	s.log("[12%%] Syncing libraries...")
	libs, err := s.SyncLibraries(ctx)
	if err != nil {
		s.log("ERROR syncing libraries: %s", err.Error())
		return fmt.Errorf("sync libraries: %w", err)
	}
	s.log("[15%%] Found %d libraries.", len(libs))

	n := len(libs)
	for i, lib := range libs {
		libId := lib.Id
		collType := ""
		if lib.CollectionType != nil {
			collType = *lib.CollectionType
		}

		pctStart := 15 + i*75/max(n, 1)
		pctEnd := 15 + (i+1)*75/max(n, 1)
		s.log("[%d%%] Syncing library: %s (%s)...", pctStart, deref(lib.Name), collType)

		var syncErr error
		switch collType {
		case "tvshows":
			syncErr = s.SyncTVLibrary(ctx, libId)
		case "movies":
			syncErr = s.SyncMovieLibrary(ctx, libId)
		case "music":
			syncErr = s.SyncMusicLibrary(ctx, libId)
		default:
			// Only movies, TV shows and music are tracked.
			s.log("[%d%%] Skipping library %s (type %q not tracked).", pctEnd, deref(lib.Name), collType)
			continue
		}

		if syncErr != nil {
			s.log("[%d%%] ERROR syncing library %s: %s", pctEnd, deref(lib.Name), syncErr.Error())
			// Continue with other libraries
		} else {
			s.log("[%d%%] Library %s synced.", pctEnd, deref(lib.Name))
		}
	}

	// Refresh materialized views
	s.log("[92%%] Refreshing statistics views...")
	if err := s.repos.Stats.RefreshViews(ctx); err != nil {
		s.log("WARNING: view refresh failed: %s", err.Error())
	}

	s.log("[100%%] Full sync complete in %dms.", time.Since(start).Milliseconds())
	return nil
}

// SyncUsers syncs all Jellyfin users.
func (s *Service) SyncUsers(ctx context.Context) error {
	users, err := s.client().GetUsers(ctx)
	if err != nil {
		return err
	}
	mapped := make([]models.JFUser, len(users))
	for i, u := range users {
		mapped[i] = models.JFUser{
			Id:               u.Id,
			Name:             &u.Name,
			PrimaryImageTag:  u.PrimaryImageTag,
			LastLoginDate:    u.LastLoginDate,
			LastActivityDate: u.LastActivityDate,
			IsAdministrator:  u.Policy.IsAdministrator,
		}
	}
	return s.repos.User.Upsert(ctx, mapped)
}

// SyncLibraries fetches libraries from Jellyfin, upserts them, archives removed ones.
// Returns the list of active libraries for further item sync.
//
// The libraries are the server's virtual folders, not an administrator's home
// screen: hiding or grouping a library there never archives it.
func (s *Service) SyncLibraries(ctx context.Context) ([]models.JFLibrary, error) {
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil || cfg.JFHost == nil {
		return nil, fmt.Errorf("jellyfin host not configured")
	}

	folders, err := s.client().GetVirtualFolders(ctx)
	if err != nil {
		return nil, err
	}
	stored, err := s.repos.Library.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[string]models.JFLibrary, len(stored))
	for _, l := range stored {
		known[repository.NormID(l.Id)] = l
	}

	mapped := make([]models.JFLibrary, 0, len(folders))
	ids := make([]string, 0, len(folders))
	for _, f := range folders {
		if f.ItemId == "" {
			continue
		}
		// An existing row keeps its id and the fields a virtual folder does
		// not carry (server, image).
		lib, ok := known[repository.NormID(f.ItemId)]
		if !ok {
			folder, typ := true, "CollectionFolder"
			lib = models.JFLibrary{Id: f.ItemId, IsFolder: &folder, Type: &typ}
		}
		name, collectionType := f.Name, f.CollectionType
		if collectionType == "mixed" {
			collectionType = ""
		}
		lib.Name, lib.CollectionType, lib.Archived = &name, &collectionType, false
		mapped = append(mapped, lib)
		ids = append(ids, lib.Id)
	}
	if len(mapped) == 0 {
		s.log("WARNING: Jellyfin returned no library: nothing is archived.")
		return mapped, nil
	}

	if err := s.repos.Library.Upsert(ctx, mapped); err != nil {
		return nil, err
	}
	// Live TV and playlists are user views, never virtual folders: rows stored
	// for them by earlier versions are left as they are.
	for _, l := range stored {
		if t := deref(l.CollectionType); t == "livetv" || t == "playlists" {
			ids = append(ids, l.Id)
		}
	}
	if err := s.repos.Library.ArchiveNotIn(ctx, ids); err != nil {
		return nil, err
	}
	return mapped, nil
}

// fetchAll lists every item of the given types in a library. complete is false
// when the listing cannot be trusted: its items are stored, but nothing may be
// archived from it.
func (s *Service) fetchAll(ctx context.Context, libraryId string, types []string) (items []jellyfin.Item, complete bool, err error) {
	items, err = s.client().GetAllItems(ctx, libraryId, types, jellyfin.StandardFields)
	if errors.Is(err, jellyfin.ErrPartialList) {
		s.log("WARNING: library %s: %s: nothing is archived.", libraryId, err.Error())
		return items, false, nil
	}
	return items, err == nil, err
}

// SyncMovieLibrary syncs Movie items for a library.
func (s *Service) SyncMovieLibrary(ctx context.Context, libraryId string) error {
	items, complete, err := s.fetchAll(ctx, libraryId, []string{"Movie"})
	if err != nil {
		return err
	}

	mapped := make([]models.JFLibraryItem, 0, len(items))
	infos := make([]models.JFItemInfo, 0, len(items))
	ids := make([]string, 0, len(items))

	for _, item := range items {
		mapped = append(mapped, mapLibraryItem(item, libraryId))
		ids = append(ids, item.Id)
		if len(item.MediaSources) > 0 {
			infos = append(infos, mapItemInfo(item, item.MediaSources[0], "Movie"))
		}
	}

	if err := s.repos.Item.Upsert(ctx, mapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.Item.ArchiveNotIn(ctx, libraryId, ids); err != nil {
			return err
		}
	}
	if err := s.repos.ItemInfo.Upsert(ctx, infos); err != nil {
		return err
	}
	return s.repos.ItemInfo.RemoveOrphaned(ctx)
}

// SyncTVLibrary syncs Series + Seasons + Episodes for a library.
func (s *Service) SyncTVLibrary(ctx context.Context, libraryId string) error {
	// Sync series
	series, complete, err := s.fetchAll(ctx, libraryId, []string{"Series"})
	if err != nil {
		return err
	}

	seriesMapped := make([]models.JFLibraryItem, 0, len(series))
	seriesIds := make([]string, 0, len(series))
	for _, item := range series {
		seriesMapped = append(seriesMapped, mapLibraryItem(item, libraryId))
		seriesIds = append(seriesIds, item.Id)
	}
	if err := s.repos.Item.Upsert(ctx, seriesMapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.Item.ArchiveNotIn(ctx, libraryId, seriesIds); err != nil {
			return err
		}
	}

	// Sync seasons
	seasons, complete, err := s.fetchAll(ctx, libraryId, []string{"Season"})
	if err != nil {
		return err
	}
	seasonMapped := make([]models.JFLibrarySeason, 0, len(seasons))
	seasonIds := make([]string, 0, len(seasons))
	for _, item := range seasons {
		backdrop := item.Backdrop()
		seasonMapped = append(seasonMapped, models.JFLibrarySeason{
			Id:                      item.Id,
			Name:                    &item.Name,
			ServerId:                &item.ServerId,
			IndexNumber:             item.IndexNumber,
			Type:                    &item.Type,
			ParentLogoItemId:        item.ParentLogoItemId,
			ParentBackdropItemId:    item.ParentBackdropItemId,
			ParentBackdropImageTags: backdrop,
			SeriesName:              item.SeriesName,
			SeriesId:                item.SeriesId,
			SeriesPrimaryImageTag:   item.SeriesPrimaryImageTag,
		})
		seasonIds = append(seasonIds, item.Id)
	}
	if err := s.repos.Season.Upsert(ctx, seasonMapped); err != nil {
		return err
	}
	// Library-wide, so the seasons and episodes of a removed series go too.
	if complete {
		if err := s.repos.Season.ArchiveNotInLibrary(ctx, libraryId, seasonIds); err != nil {
			return err
		}
	}

	// Sync episodes
	episodes, complete, err := s.fetchAll(ctx, libraryId, []string{"Episode"})
	if err != nil {
		return err
	}
	epMapped := make([]models.JFLibraryEpisode, 0, len(episodes))
	epInfos := make([]models.JFItemInfo, 0)
	episodeIds := make([]string, 0, len(episodes))
	for _, item := range episodes {
		ep, info := mapEpisode(item)
		epMapped = append(epMapped, ep)
		episodeIds = append(episodeIds, ep.Id)
		if info != nil {
			epInfos = append(epInfos, *info)
		}
	}
	if err := s.repos.Episode.Upsert(ctx, epMapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.Episode.ArchiveNotInLibrary(ctx, libraryId, episodeIds); err != nil {
			return err
		}
	}
	return s.repos.ItemInfo.Upsert(ctx, epInfos)
}

// SyncMusicLibrary syncs MusicArtist + MusicAlbum + Audio items.
func (s *Service) SyncMusicLibrary(ctx context.Context, libraryId string) error {
	// Artists
	artists, complete, err := s.fetchAll(ctx, libraryId, []string{"MusicArtist"})
	if err != nil {
		return err
	}
	artistMapped := make([]models.JFMusicArtist, 0, len(artists))
	artistIds := make([]string, 0, len(artists))
	for _, a := range artists {
		artistMapped = append(artistMapped, mapArtist(a, libraryId))
		artistIds = append(artistIds, a.Id)
	}
	if err := s.repos.MusicArtist.Upsert(ctx, artistMapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.MusicArtist.ArchiveNotIn(ctx, libraryId, artistIds); err != nil {
			return err
		}
	}

	// Albums (MusicAlbum → jf_library_items)
	albums, complete, err := s.fetchAll(ctx, libraryId, []string{"MusicAlbum"})
	if err != nil {
		return err
	}
	albumMapped := make([]models.JFLibraryItem, 0, len(albums))
	albumIds := make([]string, 0, len(albums))
	for _, a := range albums {
		albumMapped = append(albumMapped, mapLibraryItem(a, libraryId))
		albumIds = append(albumIds, a.Id)
	}
	if err := s.repos.Item.Upsert(ctx, albumMapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.Item.ArchiveNotIn(ctx, libraryId, albumIds); err != nil {
			return err
		}
	}

	// Tracks (Audio → jf_music_tracks + jf_item_info for file size)
	tracks, complete, err := s.fetchAll(ctx, libraryId, []string{"Audio"})
	if err != nil {
		return err
	}
	trackMapped := make([]models.JFMusicTrack, 0, len(tracks))
	trackInfos := make([]models.JFItemInfo, 0, len(tracks))
	trackIds := make([]string, 0, len(tracks))
	for _, t := range tracks {
		trackMapped = append(trackMapped, mapTrack(t, libraryId))
		trackIds = append(trackIds, t.Id)
		if len(t.MediaSources) > 0 {
			trackInfos = append(trackInfos, mapItemInfo(t, t.MediaSources[0], "Audio"))
		}
	}
	if err := s.repos.MusicTrack.Upsert(ctx, trackMapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.MusicTrack.ArchiveNotIn(ctx, libraryId, trackIds); err != nil {
			return err
		}
	}
	if err := s.repos.ItemInfo.Upsert(ctx, trackInfos); err != nil {
		return err
	}
	return s.repos.ItemInfo.RemoveOrphaned(ctx)
}

// SyncGenericLibrary syncs a library with no special handling.
func (s *Service) SyncGenericLibrary(ctx context.Context, libraryId string) error {
	items, complete, err := s.fetchAll(ctx, libraryId, nil)
	if err != nil {
		return err
	}
	mapped := make([]models.JFLibraryItem, 0, len(items))
	infos := make([]models.JFItemInfo, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, mapLibraryItem(item, libraryId))
		ids = append(ids, item.Id)
		if len(item.MediaSources) > 0 {
			infos = append(infos, mapItemInfo(item, item.MediaSources[0], item.Type))
		}
	}
	if err := s.repos.Item.Upsert(ctx, mapped); err != nil {
		return err
	}
	if complete {
		if err := s.repos.Item.ArchiveNotIn(ctx, libraryId, ids); err != nil {
			return err
		}
	}
	return s.repos.ItemInfo.Upsert(ctx, infos)
}

// SyncRecentlyAdded syncs only recently added items (partial sync equivalent).
// It fetches the latest items per library for an admin user and upserts them.
func (s *Service) SyncRecentlyAdded(ctx context.Context) error {
	if err := s.refreshClient(ctx); err != nil {
		return err
	}
	s.log("Starting recently-added sync...")

	if err := s.SyncUsers(ctx); err != nil {
		s.log("ERROR syncing users: %s", err.Error())
		return fmt.Errorf("sync users: %w", err)
	}

	libs, err := s.SyncLibraries(ctx)
	if err != nil {
		s.log("ERROR syncing libraries: %s", err.Error())
		return fmt.Errorf("sync libraries: %w", err)
	}

	// Find an admin user for the /Users/{id}/Items/Latest endpoint
	users, err := s.client().GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("get users: %w", err)
	}
	var adminId string
	for _, u := range users {
		if u.Policy.IsAdministrator {
			adminId = u.Id
			break
		}
	}
	if adminId == "" && len(users) > 0 {
		adminId = users[0].Id
	}
	if adminId == "" {
		return fmt.Errorf("no users found")
	}

	const recentLimit = 100

	for _, lib := range libs {
		libId := lib.Id
		collType := ""
		if lib.CollectionType != nil {
			collType = *lib.CollectionType
		}

		if !trackedCollection(collType) {
			continue
		}
		s.log("Syncing recently added for library: %s (%s)...", deref(lib.Name), collType)

		items, err := s.client().GetRecentlyAdded(ctx, adminId, libId, recentLimit, jellyfin.StandardFields)
		if err != nil {
			s.log("WARNING: failed to get recently added for library %s: %s", deref(lib.Name), err.Error())
			continue
		}

		movies := make([]models.JFLibraryItem, 0)
		series := make([]models.JFLibraryItem, 0)
		albums := make([]models.JFLibraryItem, 0)
		episodes := make([]models.JFLibraryEpisode, 0)
		seasons := make([]models.JFLibrarySeason, 0)
		infos := make([]models.JFItemInfo, 0)

		for _, item := range items {
			switch item.Type {
			case "Movie":
				movies = append(movies, mapLibraryItem(item, libId))
				if len(item.MediaSources) > 0 {
					ms := item.MediaSources[0]
					infos = append(infos, mapItemInfo(item, ms, "Movie"))
				}
			case "Series":
				series = append(series, mapLibraryItem(item, libId))
			case "MusicAlbum":
				albums = append(albums, mapLibraryItem(item, libId))
			case "Episode":
				ep, info := mapEpisode(item)
				episodes = append(episodes, ep)
				if info != nil {
					infos = append(infos, *info)
				}
			case "Season":
				seasons = append(seasons, mapSeason(item))
			}
		}

		allItems := append(movies, append(series, albums...)...)
		if len(allItems) > 0 {
			if err := s.repos.Item.Upsert(ctx, allItems); err != nil {
				s.log("WARNING: upsert items for library %s: %s", deref(lib.Name), err.Error())
			}
		}
		if len(seasons) > 0 {
			if err := s.repos.Season.Upsert(ctx, seasons); err != nil {
				s.log("WARNING: upsert seasons for library %s: %s", deref(lib.Name), err.Error())
			}
		}
		if len(episodes) > 0 {
			if err := s.repos.Episode.Upsert(ctx, episodes); err != nil {
				s.log("WARNING: upsert episodes for library %s: %s", deref(lib.Name), err.Error())
			}
		}
		if len(infos) > 0 {
			if err := s.repos.ItemInfo.Upsert(ctx, infos); err != nil {
				s.log("WARNING: upsert item info for library %s: %s", deref(lib.Name), err.Error())
			}
		}
	}

	// Refresh materialized views
	if err := s.repos.Stats.RefreshViews(ctx); err != nil {
		s.log("WARNING: view refresh failed: %s", err.Error())
	}

	s.log("Recently-added sync complete.")
	return nil
}

// FetchItem fetches a single Jellyfin item by ID and upserts it into the appropriate table.
// It returns the number of records updated (always 1 on success).
func (s *Service) FetchItem(ctx context.Context, itemId string) (int, error) {
	if err := s.refreshClient(ctx); err != nil {
		return 0, err
	}
	item, err := s.client().GetItem(ctx, itemId, jellyfin.StandardFields)
	if err != nil {
		return 0, fmt.Errorf("fetch item %s: %w", itemId, err)
	}

	switch item.Type {
	case "Episode":
		ep, info := mapEpisode(*item)
		if err := s.repos.Episode.Upsert(ctx, []models.JFLibraryEpisode{ep}); err != nil {
			return 0, err
		}
		if info != nil {
			if err := s.repos.ItemInfo.Upsert(ctx, []models.JFItemInfo{*info}); err != nil {
				return 0, err
			}
		}
	case "Season":
		season := mapSeason(*item)
		if err := s.repos.Season.Upsert(ctx, []models.JFLibrarySeason{season}); err != nil {
			return 0, err
		}
	default:
		// Determine parent ID: use ParentId from the item itself if available.
		parentId := ""
		if item.ParentId != nil {
			parentId = *item.ParentId
		}
		mapped := mapLibraryItem(*item, parentId)
		if err := s.repos.Item.Upsert(ctx, []models.JFLibraryItem{mapped}); err != nil {
			return 0, err
		}
		if len(item.MediaSources) > 0 {
			info := mapItemInfo(*item, item.MediaSources[0], item.Type)
			if err := s.repos.ItemInfo.Upsert(ctx, []models.JFItemInfo{info}); err != nil {
				return 0, err
			}
		}
	}
	return 1, nil
}

// SyncPlaybackPlugin fetches data from the PlaybackReporting plugin and imports it
// into jf_playback_reporting_plugin_data, then merges to jf_playback_activity.
func (s *Service) SyncPlaybackPlugin(ctx context.Context) error {
	if err := s.refreshClient(ctx); err != nil {
		return err
	}
	s.log("Starting PlaybackReporting plugin sync...")

	// The Jellystics plugin imports the Playback Reporting history itself
	// (repaired durations, exact times) and its plays are synced every 30 s:
	// importing it here as well would create duplicates.
	if s.jellysticsPluginDetected(ctx) {
		s.log("Jellystics plugin detected: skipping the Playback Reporting sync (its history is imported by the Jellystics plugin).")
		return nil
	}

	// Check if plugin is installed
	plugins, err := s.client().GetInstalledPlugins(ctx)
	if err != nil {
		return fmt.Errorf("get installed plugins: %w", err)
	}

	hasPlugin := false
	for _, p := range plugins {
		if p.ConfigurationFileName != nil &&
			(*p.ConfigurationFileName == "playback_reporting.xml" ||
				*p.ConfigurationFileName == "Jellyfin.Plugin.PlaybackReporting.xml") {
			hasPlugin = true
			break
		}
	}

	if !hasPlugin {
		s.log("PlaybackReporting plugin not detected. Skipping.")
		return nil
	}

	s.log("PlaybackReporting plugin detected. Fetching data...")

	// Find the highest rowid already staged
	rows, err := s.repos.PluginData.GetMaxRowId(ctx)
	if err != nil {
		return fmt.Errorf("get max rowid: %w", err)
	}

	// Durations used to be read as 0 (the plugin returns text cells): when no
	// staged row has one, re-read the whole history so the plays already
	// merged get their real duration.
	if rows > 0 {
		hasDur, err := s.repos.PluginData.HasDurations(ctx)
		if err != nil {
			return fmt.Errorf("check staged durations: %w", err)
		}
		if !hasDur {
			s.log("Staged plugin rows have no durations: re-reading the whole history.")
			rows = 0
		}
	}

	query := "SELECT rowid, * FROM PlaybackActivity"
	if rows > 0 {
		// Also re-read the last 2 days: the plugin keeps updating PlayDuration
		// of rows while the playback goes on, so freshly staged rows may be
		// truncated. (Rows younger than a day are not merged yet.)
		query += fmt.Sprintf(" WHERE rowid > %d OR DateCreated >= datetime('now', 'localtime', '-2 days')", rows)
	}
	query += " ORDER BY rowid"

	s.log("Plugin query: %s", query)

	results, err := s.client().SubmitCustomQuery(ctx, query)
	if err != nil {
		return fmt.Errorf("submit custom query: %w", err)
	}

	s.log("Plugin returned %d rows.", len(results))

	if len(results) > 0 {
		mapped := make([]models.JFPluginData, 0, len(results))
		for _, row := range results {
			pd := mapPluginRow(row)
			if pd != nil {
				mapped = append(mapped, *pd)
			}
		}
		if len(mapped) > 0 {
			if err := s.repos.PluginData.Upsert(ctx, mapped); err != nil {
				return fmt.Errorf("upsert plugin data: %w", err)
			}
			s.log("Inserted %d plugin rows.", len(mapped))
		}
	}

	// Merge plugin data into jf_playback_activity
	if err := s.repos.PluginData.MergeIntoPlaybackActivity(ctx); err != nil {
		return fmt.Errorf("merge into playback activity: %w", err)
	}
	// Caps overflowed or days-long plugin durations like every import.
	if err := s.repos.Playback.BackfillTracking(ctx); err != nil {
		return fmt.Errorf("sanitize imported durations: %w", err)
	}

	// Refresh stats views
	if err := s.repos.Stats.RefreshViews(ctx); err != nil {
		s.log("WARNING: view refresh failed: %s", err.Error())
	}

	s.log("PlaybackReporting plugin sync complete.")
	return nil
}

// jellysticsPluginDetected asks Jellyfin whether a compatible Jellystics
// plugin is installed (an incompatible one is ignored by the plugin sync, so
// the legacy import must keep running); if Jellyfin cannot tell (error), the last plugin sync state
// decides.
func (s *Service) jellysticsPluginDetected(ctx context.Context) bool {
	info, err := s.client().GetJellysticsInfo(ctx)
	if err == nil {
		return info != nil && info.SchemaVersion == jellyfin.JellysticsSchemaVersion
	}
	if s.repos.PluginSync == nil {
		return false
	}
	st, serr := s.repos.PluginSync.GetState(ctx)
	return serr == nil && st.Detected && st.SchemaVersion != nil && *st.SchemaVersion == jellyfin.JellysticsSchemaVersion
}

// --- helpers ---

func mapLibraryItem(item jellyfin.Item, parentId string) models.JFLibraryItem {
	primary := item.ImageTags["Primary"]
	banner := item.ImageTags["Banner"]
	logo := item.ImageTags["Logo"]
	thumb := item.ImageTags["Thumb"]
	genres := genresJSON(item.Genres)

	return models.JFLibraryItem{
		Id:                item.Id,
		Name:              &item.Name,
		ServerId:          &item.ServerId,
		PremiereDate:      item.PremiereDate,
		DateCreated:       item.DateCreated,
		EndDate:           item.EndDate,
		CommunityRating:   item.CommunityRating,
		RunTimeTicks:      item.RunTimeTicks,
		ProductionYear:    item.ProductionYear,
		IsFolder:          &item.IsFolder,
		Type:              &item.Type,
		Status:            item.Status,
		ImageTagsPrimary:  strPtr(primary),
		ImageTagsBanner:   strPtr(banner),
		ImageTagsLogo:     strPtr(logo),
		ImageTagsThumb:    strPtr(thumb),
		BackdropImageTags: item.Backdrop(),
		ParentId:          &parentId,
		PrimaryImageHash:  item.PrimaryHash(),
		Genres:            genres,
		AlbumArtist:       item.AlbumArtist,
		ArtistId:          item.FirstAlbumArtistId(),
	}
}

func genresJSON(genres []string) datatypes.JSON {
	normalized := make([]string, len(genres))
	for i, g := range genres {
		normalized[i] = titleCase(g)
	}
	b, _ := json.Marshal(normalized)
	return datatypes.JSON(b)
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		if len(r) > 0 {
			words[i] = strings.ToUpper(string(r[0])) + strings.ToLower(string(r[1:]))
		}
	}
	return strings.Join(words, " ")
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// mapEpisode converts a jellyfin.Item of type Episode into a JFLibraryEpisode and optional JFItemInfo.
func mapEpisode(item jellyfin.Item) (models.JFLibraryEpisode, *models.JFItemInfo) {
	backdrop := item.ParentBackdrop()
	primary := item.PrimaryHash()
	ep := models.JFLibraryEpisode{
		Id:                      item.Id,
		Name:                    &item.Name,
		ServerId:                &item.ServerId,
		PremiereDate:            item.PremiereDate,
		DateCreated:             item.DateCreated,
		OfficialRating:          item.OfficialRating,
		CommunityRating:         item.CommunityRating,
		RunTimeTicks:            item.RunTimeTicks,
		ProductionYear:          item.ProductionYear,
		IndexNumber:             item.IndexNumber,
		ParentIndexNumber:       item.ParentIndexNumber,
		Type:                    &item.Type,
		ParentLogoItemId:        item.ParentLogoItemId,
		ParentBackdropItemId:    item.ParentBackdropItemId,
		ParentBackdropImageTags: backdrop,
		SeriesId:                item.SeriesId,
		SeasonId:                item.SeasonId,
		SeasonName:              item.SeasonName,
		SeriesName:              item.SeriesName,
		PrimaryImageHash:        primary,
	}
	var info *models.JFItemInfo
	if len(item.MediaSources) > 0 {
		ms := item.MediaSources[0]
		i := mapItemInfo(item, ms, "Episode")
		info = &i
	}
	return ep, info
}

// mapArtist converts a jellyfin.Item of type MusicArtist.
func mapArtist(a jellyfin.Item, libraryId string) models.JFMusicArtist {
	return models.JFMusicArtist{
		Id:               a.Id,
		LibraryId:        &libraryId,
		Name:             &a.Name,
		Overview:         a.Overview,
		ImageTagsPrimary: strPtr(a.ImageTags["Primary"]),
		Genres:           genresJSON(a.Genres),
	}
}

// mapTrack converts a jellyfin.Item of type Audio.
func mapTrack(t jellyfin.Item, libraryId string) models.JFMusicTrack {
	return models.JFMusicTrack{
		Id:               t.Id,
		LibraryId:        &libraryId,
		AlbumId:          t.AlbumId,
		ArtistId:         t.FirstAlbumArtistId(),
		Name:             &t.Name,
		AlbumName:        t.Album,
		AlbumArtist:      t.AlbumArtist,
		IndexNumber:      t.IndexNumber,
		DiscNumber:       t.ParentIndexNumber, // ParentIndexNumber = disc number for tracks
		RunTimeTicks:     t.RunTimeTicks,
		DateCreated:      t.DateCreated,
		ProductionYear:   t.ProductionYear,
		ImageTagsPrimary: strPtr(t.ImageTags["Primary"]),
		Genres:           genresJSON(t.Genres),
	}
}

// mapSeason converts a jellyfin.Item of type Season into a JFLibrarySeason.
func mapSeason(item jellyfin.Item) models.JFLibrarySeason {
	backdrop := item.ParentBackdrop()
	return models.JFLibrarySeason{
		Id:                      item.Id,
		Name:                    &item.Name,
		ServerId:                &item.ServerId,
		IndexNumber:             item.IndexNumber,
		Type:                    &item.Type,
		ParentLogoItemId:        item.ParentLogoItemId,
		ParentBackdropItemId:    item.ParentBackdropItemId,
		ParentBackdropImageTags: backdrop,
		SeriesName:              item.SeriesName,
		SeriesId:                item.SeriesId,
		SeriesPrimaryImageTag:   item.SeriesPrimaryImageTag,
	}
}

// mapItemInfo creates a JFItemInfo from a MediaSource plus the parent item.
func mapItemInfo(item jellyfin.Item, ms jellyfin.MediaSource, typeOverride string) models.JFItemInfo {
	var streamsJSON datatypes.JSON
	if len(ms.MediaStreams) > 0 {
		if b, err := json.Marshal(ms.MediaStreams); err == nil {
			streamsJSON = datatypes.JSON(b)
		}
	} else if len(item.MediaStreams) > 0 {
		if b, err := json.Marshal(item.MediaStreams); err == nil {
			streamsJSON = datatypes.JSON(b)
		}
	}
	t := typeOverride
	if t == "" {
		t = item.Type
	}
	return models.JFItemInfo{
		Id:           item.Id,
		Path:         strPtr(ms.Path),
		Name:         &item.Name,
		Size:         ms.Size,
		Bitrate:      ms.Bitrate,
		MediaStreams: streamsJSON,
		Type:         &t,
	}
}

// mapPluginRow converts a raw PlaybackReporting plugin result row into a JFPluginData.
// Row order: [0]=rowid [1]=DateCreated [2]=UserId [3]=ItemId [4]=ItemType
//
//	[5]=ItemName [6]=PlaybackMethod [7]=ClientName [8]=DeviceName [9]=PlayDuration
func mapPluginRow(row jellyfin.PlaybackReportingRow) *models.JFPluginData {
	if len(row) < 10 {
		return nil
	}

	getString := func(v interface{}) *string {
		if v == nil {
			return nil
		}
		s := fmt.Sprintf("%v", v)
		if s == "<nil>" || s == "" {
			return nil
		}
		return &s
	}

	getInt64 := func(v interface{}) *int64 {
		if v == nil {
			return nil
		}
		switch val := v.(type) {
		case float64:
			i := int64(val)
			return &i
		case int64:
			return &val
		case int:
			i := int64(val)
			return &i
		case string:
			// The plugin's custom query returns every cell as text ("3600").
			if f, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
				i := int64(f)
				return &i
			}
		}
		return nil
	}

	rowId := ""
	if row[0] != nil {
		rowId = fmt.Sprintf("%v", row[0])
	}
	if rowId == "" {
		return nil
	}

	var duration int64
	if d := getInt64(row[9]); d != nil && *d >= 0 {
		duration = *d
	}

	return &models.JFPluginData{
		RowId:          rowId,
		DateCreated:    getString(row[1]),
		UserId:         getString(row[2]),
		ItemId:         getString(row[3]),
		ItemType:       getString(row[4]),
		ItemName:       getString(row[5]),
		PlaybackMethod: getString(row[6]),
		ClientName:     getString(row[7]),
		DeviceName:     getString(row[8]),
		PlayDuration:   &duration,
	}
}

// trackedCollection reports whether a library type is synced and tracked.
func trackedCollection(collectionType string) bool {
	switch collectionType {
	case "movies", "tvshows", "music":
		return true
	}
	return false
}

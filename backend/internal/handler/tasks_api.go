package handler

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Task names match the old Node.js backend task names exactly.
const (
	taskNameFullSync    = "Full Jellyfin Sync"
	taskNamePartialSync = "Recently Added Sync"
	taskNameBackup      = "Backup"
	taskNameImport      = "Jellyfin Playback Reporting Plugin Sync"
)

type TasksApiHandler struct {
	svcs  *service.Container
	repos *repository.Container
	db    *gorm.DB
}

func NewTasksApiHandler(svcs *service.Container, repos *repository.Container, db *gorm.DB) *TasksApiHandler {
	return &TasksApiHandler{svcs: svcs, repos: repos, db: db}
}

// GET /api/getTasks
// Returns the same task list as the old Node.js backend (same names).
func (h *TasksApiHandler) List(c *gin.Context) {
	ctx := c.Request.Context()

	// Fetch last run info from jf_logging for each task.
	type taskLastRun struct {
		Name    string  `json:"Name"`
		Result  *string `json:"Result"`
		TimeRun *string `json:"TimeRun"`
	}

	// Build a map of task name -> last log entry.
	lastRunMap := map[string]*models.JFLogging{}
	logs, err := h.repos.Log.List(ctx, 200)
	if err == nil {
		for i := range logs {
			l := &logs[i]
			name := ""
			if l.Name != nil {
				name = *l.Name
			}
			if _, already := lastRunMap[name]; !already {
				lastRunMap[name] = l
			}
		}
	}

	isRunning := h.svcs.Task.Status() == "running"

	buildTask := func(key, displayName string) gin.H {
		last := lastRunMap[key]
		var lastRunTime *string
		var lastResult *string
		if last != nil {
			lastRunTime = last.TimeRun
			lastResult = last.Result
		}
		return gin.H{
			"name":        key,
			"displayName": displayName,
			"running":     isRunning,
			"lastRun":     lastRunTime,
			"lastResult":  lastResult,
		}
	}

	tasks := []gin.H{
		buildTask(taskNameFullSync, "Full Jellyfin Sync"),
		buildTask(taskNamePartialSync, "Recently Added Sync"),
		buildTask(taskNameBackup, "Backup"),
		buildTask(taskNameImport, "Jellyfin Playback Reporting Plugin Sync"),
	}
	c.JSON(http.StatusOK, tasks)
}

// POST /api/runTask/:name
func (h *TasksApiHandler) Run(c *gin.Context) {
	name := c.Param("name")

	switch name {
	case taskNameFullSync, "JellyfinSync":
		go func() {
			_ = h.svcs.Task.Run(context.Background(), taskNameFullSync, func(ctx context.Context) error {
				return h.svcs.Sync.FullSync(ctx)
			})
		}()
		c.JSON(http.StatusOK, gin.H{"message": "task started", "name": taskNameFullSync})

	case taskNamePartialSync, "PartialJellyfinSync":
		go func() {
			_ = h.svcs.Task.Run(context.Background(), taskNamePartialSync, func(ctx context.Context) error {
				return h.svcs.Sync.SyncRecentlyAdded(ctx)
			})
		}()
		c.JSON(http.StatusOK, gin.H{"message": "task started", "name": taskNamePartialSync})

	case taskNameBackup, "BackupTask":
		go func() {
			_ = h.svcs.Task.Run(context.Background(), taskNameBackup, func(ctx context.Context) error {
				return runBackupTask(ctx, h.repos)
			})
		}()
		c.JSON(http.StatusOK, gin.H{"message": "task started", "name": taskNameBackup})

	case taskNameImport, "PlaybackReportingPluginSync":
		go func() {
			_ = h.svcs.Task.Run(context.Background(), taskNameImport, func(ctx context.Context) error {
				return h.svcs.Sync.SyncPlaybackPlugin(ctx)
			})
		}()
		c.JSON(http.StatusOK, gin.H{"message": "task started", "name": taskNameImport})

	case "SessionSync":
		go func() {
			_ = h.svcs.Task.Run(context.Background(), "SessionSync", func(ctx context.Context) error {
				return h.svcs.Sync.SyncSessions(ctx)
			})
		}()
		c.JSON(http.StatusOK, gin.H{"message": "task started", "name": "SessionSync"})

	default:
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown task: " + name})
	}
}

// runBackupTask performs a JSON backup of all tables (same tables as old backend).
// This delegates to the same logic used by BackupHandler.Create so task logging works.
func runBackupTask(ctx context.Context, repos *repository.Container) error {
	_, err := createBackupFile(ctx, repos)
	return err
}

// RunBackupTask is an exported version of runBackupTask for use outside the handler package.
func RunBackupTask(ctx context.Context, repos *repository.Container) error {
	return runBackupTask(ctx, repos)
}

// maxTSVLine bounds one line of an imported Playback Reporting file.
const maxTSVLine = 8 << 20

// POST /sync/importPlaybackBackup
func (h *TasksApiHandler) ImportBackup(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, maxTSVLine)
	var activities []models.JFPlaybackActivity
	lineNum := 0
	imported, skipped, excluded := 0, 0, 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if lineNum == 1 && strings.Contains(line, "DateCreated") {
			continue // skip header
		}
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) < 9 {
			continue
		}

		dateCreated := strings.TrimSpace(parts[0])
		userId := strings.TrimSpace(parts[1])
		itemId := strings.TrimSpace(parts[2])
		itemName := strings.TrimSpace(parts[4])
		playbackMethod := strings.TrimSpace(parts[5])
		clientName := strings.TrimSpace(parts[6])
		deviceName := strings.TrimSpace(parts[7])
		playDurationStr := strings.TrimSpace(parts[8])

		// PlaybackReporting plugin PlayDuration is already in seconds.
		// Negative values (an int32 overflow in the plugin) become 0; overlong
		// ones are capped against the runtime by BackfillTracking below.
		playDurationSecs, _ := strconv.ParseInt(playDurationStr, 10, 64)
		repaired := false
		if playDurationSecs < 0 {
			playDurationSecs, repaired = 0, true
		}

		// Generate an ID based on content
		id := fmt.Sprintf("import-%s-%s-%s", userId, itemId, dateCreated)

		activity := models.JFPlaybackActivity{
			Id:                   id,
			UserId:               &userId,
			NowPlayingItemId:     &itemId,
			NowPlayingItemName:   &itemName,
			PlayMethod:           &playbackMethod,
			Client:               &clientName,
			DeviceName:           &deviceName,
			PlaybackDuration:     &playDurationSecs,
			ActivityDateInserted: &dateCreated,
			Imported:             true,
			Source:               "import",
			DurationRepaired:     repaired,
		}
		// The file says what was played even when the catalog no longer does:
		// BackfillTracking would otherwise call any unknown item a movie.
		if itemType := strings.TrimSpace(parts[3]); itemType != "" {
			mediaType := "Other" // kept, but not counted
			switch itemType {
			case "Movie", "Episode", "Audio":
				mediaType = itemType
			}
			activity.MediaType = &mediaType
		}
		activities = append(activities, activity)
		imported++
	}

	// Nothing is imported from a file that could not be read to its end.
	if err := scanner.Err(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to read line %d: %v", lineNum+1, err)})
		return
	}

	if len(activities) > 0 {
		// Deduplicate by generated ID before upserting (duplicate rows in file
		// would cause "ON CONFLICT DO UPDATE command cannot affect row a second time").
		seen := make(map[string]struct{}, len(activities))
		deduped := activities[:0]
		for _, a := range activities {
			if _, dup := seen[a.Id]; !dup {
				seen[a.Id] = struct{}{}
				deduped = append(deduped, a)
			}
		}
		// Untracked users and libraries are left out.
		kept, err := h.repos.TrackedPlays(c.Request.Context(), deduped, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to apply the tracking settings: " + err.Error()})
			return
		}
		excluded = len(deduped) - len(kept)
		deduped = kept
		if err := h.repos.Playback.Upsert(c.Request.Context(), deduped); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to import: " + err.Error()})
			return
		}
		if err := h.repos.Playback.BackfillTracking(c.Request.Context()); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to backfill imported rows: " + err.Error()})
			return
		}
		// One play = one row: plays already recorded by another source
		// (tracker, Jellystics plugin, plugin PBR import...) are dropped.
		ids := make([]string, len(deduped))
		for i, a := range deduped {
			ids[i] = a.Id
		}
		n, err := h.repos.Playback.DeleteCoveredTSVImports(c.Request.Context(), ids)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to drop already recorded plays: " + err.Error()})
			return
		}
		skipped = int(n)
		imported = len(deduped) - skipped
		ResetStatsCaches()
	}

	c.JSON(http.StatusOK, gin.H{"imported": imported, "skipped": skipped, "excluded": excluded, "total": lineNum})
}

// ptr returns a pointer to a string literal.
func taskPtr(s string) *string { return &s }

// nowStr returns the current time as RFC3339 string.
func nowStr() string { return time.Now().UTC().Format(time.RFC3339) }

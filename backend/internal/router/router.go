package router

import (
	"context"
	"encoding/json"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/handler"
	"github.com/Jellystics/Jellystics/internal/middleware"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service"
	authsvc "github.com/Jellystics/Jellystics/internal/service/auth"
	"github.com/Jellystics/Jellystics/internal/service/scheduler"
	tasksvc "github.com/Jellystics/Jellystics/internal/service/task"
	"github.com/Jellystics/Jellystics/internal/ws"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

// Request body limits; the upload routes are exempt.
const (
	maxBodyBytes    = 2 << 20
	bodyReadTimeout = 30 * time.Second
)

var uploadRoutes = []string{"/backup/upload", "/sync/importPlaybackBackup"}

func New(svcs *service.Container, repos *repository.Container, hub *ws.Hub, db *gorm.DB, cfg *config.Config, sched *scheduler.Scheduler) *gin.Engine {
	r := gin.Default()

	// Client IPs (login throttling) come from the TCP peer unless the peer is
	// a declared reverse proxy: an arbitrary X-Forwarded-For is never trusted.
	// JELLYSTICS_TRUSTED_PROXIES is a comma-separated list of IPs/CIDRs.
	applyTrustedProxies(r, os.Getenv("JELLYSTICS_TRUSTED_PROXIES"))

	// Security headers first (covers errors, 404, CORS preflight, proxy and
	// the embedded frontend), then reject NUL / invalid UTF-8 before handlers.
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RejectBadEncoding())

	r.Use(middleware.LimitBody(maxBodyBytes, bodyReadTimeout, uploadRoutes...))

	// CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// ── Handlers ──────────────────────────────────────────────────────────────
	frontAuthH := handler.NewFrontendAuthHandler(repos, cfg, svcs.Auth)
	configH    := handler.NewConfigApiHandler(repos, svcs)
	configH.SetScheduler(sched)
	sessionsH  := handler.NewSessionsApiHandler(repos)
	tasksH     := handler.NewTasksApiHandler(svcs, repos, db)
	proxyH     := handler.NewProxyApiHandler(repos)
	webhookH   := handler.NewWebhookHandler(svcs)
	syncH      := handler.NewSyncHandler(svcs)
	userH      := handler.NewUserHandler(repos)
	backupH    := handler.NewBackupHandler(repos, hub, svcs)
	logsH      := handler.NewLogsHandler(repos)
	adminH     := handler.NewAdminApiHandler(repos, db)

	// Every route that writes app_config goes through this one lock.
	configWrite := serialised()

	// ── Socket.IO (public) ────────────────────────────────────────────────────
	// Must be registered before NoRoute SPA fallback.
	// Only clients presenting a valid session token receive events.
	// A session that cannot be checked right now (database down) keeps its
	// socket: the signature was verified and the next check retries.
	hub.SetAuthorizer(func(token string) bool {
		_, err := svcs.Auth.Authenticate(context.Background(), token)
		return err == nil || errors.Is(err, authsvc.ErrAuthUnavailable)
	})
	r.Any("/socket.io/*path", func(c *gin.Context) {
		hub.ServeHTTP(c.Writer, c.Request)
	})

	// ── Prometheus metrics ────────────────────────────────────────────────────
	// Requires a valid Jellystics API key (Authorization: Bearer <key>).
	// Keys are managed via Settings → API Keys in the dashboard.
	reg := prometheus.NewRegistry()
	reg.MustRegister(handler.NewMetricsCollector(repos, db))
	metricsHandler := gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	r.GET("/metrics", metricsAuth(repos), metricsHandler)

	// ── Image proxy (public, no auth) ─────────────────────────────────────────
	// Image paths are public (used by <img> tags) and strictly whitelisted;
	// getSessions/getAdminUsers/getRecentlyAdded require a valid session.
	r.GET("/proxy/*path", proxyH.Proxy(middleware.Auth(svcs.Auth)))
	r.POST("/proxy/validateSettings", middleware.SetupOrAdmin(svcs.Auth), proxyH.ValidateSettings)

	// ── Auth routes (public) ─────────────────────────────────────────────────
	auth := r.Group("/auth")
	{
		auth.GET("/isConfigured", frontAuthH.IsConfigured)
		auth.POST("/configSetup", middleware.SetupOrAdmin(svcs.Auth), configWrite, frontAuthH.ConfigSetup)
		auth.POST("/check-server", frontAuthH.CheckServer)
		auth.POST("/jellyfin-login", frontAuthH.JellyfinLogin)
	}
	r.POST("/auth/logout", middleware.Auth(svcs.Auth), frontAuthH.Logout)
	r.GET("/auth/me", middleware.Auth(svcs.Auth), frontAuthH.Me)
	r.GET("/auth/session", frontAuthH.Session)

	// ── « Mes statistiques » (plugin relay) ───────────────────────────────────
	// Plugin shared secret + forwarded Jellyfin user; no session auth.
	RegisterMe(r, repos, db)

	// ── Authenticated routes ──────────────────────────────────────────────────
	authed := r.Group("", middleware.Auth(svcs.Auth))

	// Sessions
	authed.GET("/sessions/current", sessionsH.Current)

	// Web Push playback notifications (installed PWA, Settings → Notifications)
	if svcs.Push != nil {
		pushH := handler.NewPushHandler(svcs.Push)
		pushG := authed.Group("/push")
		pushG.GET("/vapid-key", pushH.VapidKey)
		pushG.POST("/subscribe", pushH.Subscribe)
		pushG.DELETE("/subscribe", pushH.Unsubscribe)
		pushG.POST("/test", pushH.Test)
	}

	// Webhooks – note: fixed paths (/event-status, /toggle-event/:eventType)
	// must be registered before the /:id wildcard.
	webhooks := authed.Group("/webhooks")
	{
		webhooks.GET("/", webhookH.List)
		webhooks.GET("/event-status", webhookH.EventStatus)
		webhooks.POST("/toggle-event/:eventType", webhookH.ToggleEvent)
		webhooks.GET("/:id", webhookH.Get)
		webhooks.POST("/", webhookH.Create)
		webhooks.PUT("/:id", webhookH.Update)
		webhooks.DELETE("/:id", webhookH.Delete)
		webhooks.POST("/:id/test", webhookH.Test)
		webhooks.POST("/:id/trigger-monthly", webhookH.TriggerMonthly)
	}

	// Sync
	sync := authed.Group("/sync")
	{
		sync.POST("/full", rejectWhenBusy(svcs.Task), syncH.FullSync)
		sync.POST("/libraries", rejectWhenBusy(svcs.Task), syncH.SyncLibraries)
		sync.POST("/users", syncH.SyncUsers)
		sync.GET("/status", syncH.Status)
		sync.POST("/importPlaybackBackup", middleware.AllowSlowUpload(), tasksH.ImportBackup)
		sync.POST("/fetchItem", syncH.FetchItem)
	}

	// Backup (all routes require a session: backups contain the Jellyfin API key)
	backup := authed.Group("/backup")
	{
		backup.GET("/files", backupH.List)
		backup.GET("/files/:name", backupH.Download)
		backup.GET("/beginBackup", backupH.Create)
		backup.DELETE("/files/:name", backupH.Delete)
		backup.GET("/restore/:filename", backupH.Restore)
		backup.POST("/upload", middleware.AllowSlowUpload(), backupH.Upload)
	}

	// Logs
	logs := authed.Group("/logs")
	{
		logs.GET("/getLogs", logsH.GetLogs)
	}

	// API
	api := authed.Group("/api")
	{
		// Config
		api.GET("/getconfig", configH.GetConfig)
		api.POST("/setconfig", configWrite, configH.SetConfig)
		api.GET("/keys", configH.GetKeys)
		api.POST("/keys", configWrite, configH.CreateKey)
		api.DELETE("/keys", configWrite, configH.DeleteKey)
		// Config settings
		api.POST("/setExternalUrl", configWrite, configH.SetExternalUrl)
		api.POST("/setPreferredAdmin", configWrite, configH.SetPreferredAdmin)
		api.POST("/setRequireLogin", configWrite, configH.SetRequireLogin)
		api.POST("/updateCredentials", configWrite, configH.UpdateCredentials)
		api.GET("/TrackedLibraries", configH.TrackedLibraries)
		api.POST("/setExcludedLibraries", configWrite, configH.SetExcludedLibraries)
		api.GET("/UntrackedUsers", configH.UntrackedUsers)
		api.POST("/setUntrackedUsers", configWrite, configH.SetUntrackedUsers)
		api.GET("/getTaskSettings", configH.GetTaskSettings)
		api.POST("/setTaskSettings", configWrite, configH.SetTaskSettings)
		api.GET("/isFirstRun", configH.IsFirstRun)
		api.GET("/getActivityMonitorSettings", configH.GetActivityMonitorSettings)
		api.POST("/setActivityMonitorSettings", configWrite, configH.SetActivityMonitorSettings)
		api.GET("/CheckForUpdates", configH.CheckForUpdates)
		// Jellystics plugin sync
		if svcs.PluginSync != nil {
			api.GET("/plugin/status", middleware.AdminOnly(), handler.PluginStatus(svcs.PluginSync))
			api.POST("/plugin/push-history", middleware.AdminOnly(), handler.PluginPushHistory(svcs.PluginSync))
			api.GET("/plugin/push-history/status", middleware.AdminOnly(), handler.PluginPushStatus(svcs.PluginSync))
			api.POST("/plugin/resync", middleware.AdminOnly(), handler.PluginResync(svcs.PluginSync))
		}
		// Tasks
		api.GET("/getTasks", tasksH.List)
		api.POST("/runTask/:name", rejectWhenBusy(svcs.Task), tasksH.Run)
		api.GET("/stopTask", configH.StopTask)
		// Purge
		api.DELETE("/item/purge", adminH.PurgeItem)
		api.DELETE("/library/purge", adminH.PurgeLibrary)
		api.DELETE("/libraryItems/purge", adminH.PurgeLibraryItems)
		// Activity
		api.POST("/deletePlaybackActivity", adminH.DeletePlaybackActivity)
		// Backup table config
		api.GET("/getBackupTables", adminH.GetBackupTables)
		api.POST("/setExcludedBackupTable", configWrite, adminH.SetExcludedBackupTable)
	}

	handler.NewV2Handler(db).Register(authed)

	// Users
	users := authed.Group("/api/users")
	{
		users.GET("", userH.List)
		users.GET("/:id", userH.Get)
	}

	return r
}

// serialised runs the handlers it wraps one at a time. Each of them reads the
// app_config row, changes it and saves it whole: concurrent writes would undo
// each other (a deleted API key coming back, for one).
func serialised() gin.HandlerFunc {
	var mu sync.Mutex
	return func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.Next()
	}
}

// rejectWhenBusy answers 409 to a manual task trigger while another task runs
// or waits: only scheduled tasks queue up.
func rejectWhenBusy(tasks *tasksvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if tasks.Busy() {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "another task is already running, try again when it is finished"})
			return
		}
		c.Next()
	}
}

// metricsAuth enforces bearer-token auth on /metrics using the app's API keys.
// The caller must send: Authorization: Bearer <api-key>
// Without any configured key every request is refused.
func metricsAuth(repos *repository.Container) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cfg, err := repos.Config.Get(ctx)
		if err != nil {
			c.AbortWithStatus(503)
			return
		}

		var keys []map[string]string
		if len(cfg.ApiKeys) > 0 {
			_ = json.Unmarshal(cfg.ApiKeys, &keys)
		}

		auth := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if len(auth) <= len(prefix) || auth[:len(prefix)] != prefix {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatus(401)
			return
		}
		// Hash both sides so the comparison time depends neither on the
		// content nor on the length of the supplied key; visit every key.
		tokenSum := sha256.Sum256([]byte(auth[len(prefix):]))
		ok := false
		for _, k := range keys {
			keySum := sha256.Sum256([]byte(k["key"]))
			if subtle.ConstantTimeCompare(tokenSum[:], keySum[:]) == 1 && k["key"] != "" {
				ok = true
			}
		}
		if ok {
			c.Next()
			return
		}
		c.Header("WWW-Authenticate", "Bearer")
		c.AbortWithStatus(401)
	}
}

// trustedProxies parses a comma-separated list of proxy IPs/CIDRs; empty
// means no proxy is trusted (gin then ignores X-Forwarded-For).
func trustedProxies(v string) []string {
	out := []string{}
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// RegisterMe mounts /api/me: health needs the plugin secret, every other
// endpoint also the X-Jellystics-User of a known Jellyfin user.
func RegisterMe(r gin.IRouter, repos *repository.Container, db *gorm.DB) {
	secret := repos.MeLink.Secret
	userExists := func(ctx context.Context, id string) (bool, error) {
		_, err := repos.User.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return err == nil, err
	}
	meH := handler.NewMeHandler(db)
	me := r.Group("/api/me")
	me.GET("/health", middleware.PluginMe(secret, userExists, false), meH.Health)
	meH.Register(me.Group("", middleware.PluginMe(secret, userExists, true)))
}

// applyTrustedProxies declares the reverse proxies whose X-Forwarded-For is
// believed. A value gin cannot parse leaves NO proxy trusted (the safe side),
// and is logged so the admin notices the typo.
func applyTrustedProxies(r *gin.Engine, v string) {
	if err := r.SetTrustedProxies(trustedProxies(v)); err != nil {
		log.Printf("[router] JELLYSTICS_TRUSTED_PROXIES=%q is invalid, no proxy is trusted: %v", v, err)
		_ = r.SetTrustedProxies([]string{})
	}
}

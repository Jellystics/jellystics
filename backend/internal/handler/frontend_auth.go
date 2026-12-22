package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/config"
	"github.com/Jellystics/Jellystics/internal/middleware"
	"github.com/Jellystics/Jellystics/internal/repository"
	"github.com/Jellystics/Jellystics/internal/service/auth"
	"github.com/Jellystics/Jellystics/internal/statsql"
	"github.com/gin-gonic/gin"
)

type FrontendAuthHandler struct {
	repos *repository.Container
	cfg   *config.Config
	auth  *auth.Service
	// limiter throttles failed logins per IP and per username.
	limiter *middleware.LoginLimiter
}

func NewFrontendAuthHandler(repos *repository.Container, cfg *config.Config, authSvc *auth.Service) *FrontendAuthHandler {
	return &FrontendAuthHandler{repos: repos, cfg: cfg, auth: authSvc,
		limiter: middleware.NewLoginLimiter(middleware.LoginLimiterConfig{})}
}

// GET /auth/isConfigured
func (h *FrontendAuthHandler) IsConfigured(c *gin.Context) {
	tz, _ := statsql.Timezone()
	cfg, err := h.repos.Config.Get(c.Request.Context())
	if err != nil {
		// Not "unconfigured": the frontend caches this and would send the
		// user to the login page until a reload.
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unavailable"})
		return
	}
	if cfg.JFHost == nil || *cfg.JFHost == "" {
		c.JSON(http.StatusOK, gin.H{"state": 0, "timezone": tz})
		return
	}
	c.JSON(http.StatusOK, gin.H{"state": 1, "jellyfinUrl": *cfg.JFHost, "timezone": tz})
}

// POST /auth/configSetup — protected by middleware.SetupOrAdmin.
func (h *FrontendAuthHandler) ConfigSetup(c *gin.Context) {
	var body struct {
		JFHost   string `json:"JF_HOST"`
		JFApiKey string `json:"JF_API_KEY"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errorMessage": err.Error()})
		return
	}
	if body.JFHost == "" {
		c.JSON(http.StatusBadRequest, gin.H{"errorMessage": "JF_HOST is required"})
		return
	}

	cfg, err := h.repos.Config.Get(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"errorMessage": "Failed to load config"})
		return
	}

	host := strings.TrimRight(body.JFHost, "/")
	cfg.JFHost = &host
	if body.JFApiKey != "" {
		cfg.JFApiKey = &body.JFApiKey
	}

	if err := h.repos.Config.Save(c.Request.Context(), cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"errorMessage": "Failed to save config"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// POST /auth/check-server
// Before setup it pings the URL given in the body; once configured it only
// ever pings the configured Jellyfin host (no arbitrary outbound requests).
func (h *FrontendAuthHandler) CheckServer(c *gin.Context) {
	var body struct {
		URL string `json:"url"`
	}
	_ = c.ShouldBindJSON(&body)

	ctx := c.Request.Context()
	cfg, err := h.repos.Config.Get(ctx)
	if err != nil {
		// Fail closed: without the config we cannot tell whether setup is done,
		// and falling back to the caller's URL would be an open SSRF. A client
		// can provoke this error just by closing its side of the connection.
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unavailable"})
		return
	}
	target := body.URL
	if cfg.JFHost != nil && *cfg.JFHost != "" {
		target = *cfg.JFHost
	}
	if target == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	reqURL := strings.TrimRight(target, "/") + "/System/Info/Public"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Cannot reach Jellyfin server"})
		return
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Cannot reach Jellyfin server"})
		return
	}
	defer resp.Body.Close()

	var info struct {
		ServerName string `json:"ServerName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil || info.ServerName == "" {
		info.ServerName = target
	}
	c.JSON(http.StatusOK, gin.H{"serverName": info.ServerName, "url": target})
}

// POST /auth/jellyfin-login
// Body: {username, password, deviceId?, deviceName?}. deviceId should be a
// random id persisted by the browser so each browser gets its own Jellyfin
// token (Jellyfin revokes the previous token of the same user+device).
func (h *FrontendAuthHandler) JellyfinLogin(c *gin.Context) {
	var body struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		DeviceId   string `json:"deviceId"`
		DeviceName string `json:"deviceName"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	ip := c.ClientIP()
	// Acquire records the attempt as a failure up front so that parallel
	// requests cannot all slip under the threshold during the upstream call.
	if wait := h.limiter.Acquire(ip, body.Username); wait > 0 {
		c.Header("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed login attempts, try again later"})
		return
	}

	token, err := h.auth.Login(c.Request.Context(), body.Username, body.Password, body.DeviceId, body.DeviceName)
	switch {
	case err == nil, errors.Is(err, auth.ErrNotAdmin): // password was right
		h.limiter.Success(ip, body.Username)
	case errors.Is(err, auth.ErrInvalidCredentials):
		// stays counted as a failure
	default: // Jellyfin down / not configured: not a guess
		h.limiter.Release(ip, body.Username)
	}
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
	case errors.Is(err, auth.ErrNotAdmin):
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
	case errors.Is(err, auth.ErrNotConfigured):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Jellyfin not configured"})
	case err != nil:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Jellyfin unreachable"})
	default:
		setSessionCookie(c, token)
		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}

// sessionCookie keeps a copy of the session token outside localStorage, which
// Safari wipes after 7 days without a visit. It is HttpOnly and scoped to
// /auth, so it only ever authenticates GET /auth/session (and logout): every
// other route still needs the Authorization header, so the cookie adds no CSRF
// surface.
const (
	sessionCookie       = "jellystics_session"
	sessionCookiePath   = "/auth"
	sessionCookieMaxAge = int(auth.SessionMaxIdle / time.Second)
)

func secureRequest(c *gin.Context) bool {
	return c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}

func setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, token, sessionCookieMaxAge, sessionCookiePath, "", secureRequest(c), true)
}

func clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, "", -1, sessionCookiePath, "", secureRequest(c), true)
}

// GET /auth/session — returns the session token from the Authorization header
// or, when the browser lost it, from the session cookie, and renews the
// cookie. Called by the frontend on load, so a session lasts until logout or
// until Jellyfin revokes its token, like in Jellyfin itself.
func (h *FrontendAuthHandler) Session(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	if token == "" || token == c.GetHeader("Authorization") {
		token, _ = c.Cookie(sessionCookie)
	}
	if token == "" {
		middleware.Unauthorized(c, "no session")
		return
	}
	claims, err := h.auth.Authenticate(c.Request.Context(), token)
	if errors.Is(err, auth.ErrAuthUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session check unavailable, retry later"})
		return
	}
	if err != nil {
		clearSessionCookie(c)
		middleware.Unauthorized(c, "invalid token")
		return
	}
	setSessionCookie(c, token)
	c.JSON(http.StatusOK, gin.H{"token": token, "userId": claims.UserId, "userName": claims.UserName})
}

// POST /auth/logout — revokes the Jellyfin token and deletes the session.
func (h *FrontendAuthHandler) Logout(c *gin.Context) {
	_ = h.auth.Logout(c.Request.Context(), middleware.GetClaims(c))
	clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

// GET /auth/me — returns the current user (also used to check the session).
func (h *FrontendAuthHandler) Me(c *gin.Context) {
	cl := middleware.GetClaims(c)
	c.JSON(http.StatusOK, gin.H{"userId": cl.UserId, "userName": cl.UserName, "isAdmin": cl.IsAdmin})
}

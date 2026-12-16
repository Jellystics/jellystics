package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Jellystics/Jellystics/internal/service/auth"
	"github.com/gin-gonic/gin"
)

const claimsKey = "claims"

// AuthHeader marks the 401s that mean "this session is over": the frontend
// logs out only on those, not on a 401 from a reverse proxy or SSO portal in
// front of Jellystics.
const AuthHeader = "X-Jellystics-Auth"

// Unauthorized aborts with a 401 that ends the browser session.
func Unauthorized(c *gin.Context, msg string) {
	c.Header(AuthHeader, "invalid")
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": msg})
}

// Auth validates the Bearer JWT and its Jellyfin-backed session, then attaches
// the claims to the context.
func Auth(svc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			Unauthorized(c, "missing token")
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := svc.Authenticate(c.Request.Context(), token)
		if errors.Is(err, auth.ErrAuthUnavailable) {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "session check unavailable, retry later"})
			return
		}
		if err != nil {
			Unauthorized(c, "invalid token")
			return
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

// AdminOnly rejects non-admin users.
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := c.Get(claimsKey)
		if !ok {
			Unauthorized(c, "unauthenticated")
			return
		}
		if !claims.(*auth.Claims).IsAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin only"})
			return
		}
		c.Next()
	}
}

// SetupOrAdmin lets a request through unauthenticated only while the initial
// setup is not done (no Jellyfin host configured). Afterwards it requires an
// authenticated admin — otherwise anyone could re-point Jellystics to a rogue
// "Jellyfin" server that accepts any admin login.
func SetupOrAdmin(svc *auth.Service) gin.HandlerFunc {
	authMW := Auth(svc)
	adminMW := AdminOnly()
	return func(c *gin.Context) {
		if !svc.IsConfigured(c.Request.Context()) {
			c.Next()
			return
		}
		authMW(c)
		if c.IsAborted() {
			return
		}
		adminMW(c)
	}
}

// GetClaims extracts the claims from a gin context (set by Auth middleware).
func GetClaims(c *gin.Context) *auth.Claims {
	v, _ := c.Get(claimsKey)
	if v == nil {
		return nil
	}
	return v.(*auth.Claims)
}

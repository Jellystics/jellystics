package handler

import (
	"errors"
	"net/http"

	"github.com/Jellystics/Jellystics/internal/middleware"
	"github.com/Jellystics/Jellystics/internal/service/push"
	"github.com/gin-gonic/gin"
)

// PushHandler serves the Web Push subscription API of the installed PWA.
type PushHandler struct{ svc *push.Service }

func NewPushHandler(svc *push.Service) *PushHandler { return &PushHandler{svc} }

// sessionOf returns the login session of the caller: subscriptions are tied to
// it (logging out removes them).
func sessionOf(c *gin.Context) (sessionId, userId string, ok bool) {
	cl := middleware.GetClaims(c)
	if cl == nil || cl.SessionId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a login session is required"})
		return "", "", false
	}
	return cl.SessionId, cl.UserId, true
}

// GET /push/vapid-key
func (h *PushHandler) VapidKey(c *gin.Context) {
	key, err := h.svc.PublicKey(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"publicKey": key})
}

// POST /push/subscribe  {endpoint, keys:{p256dh, auth}, lang}
func (h *PushHandler) Subscribe(c *gin.Context) {
	sid, uid, ok := sessionOf(c)
	if !ok {
		return
	}
	var in push.SubscriptionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.Subscribe(c.Request.Context(), sid, uid, in); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, push.ErrInvalidSubscription) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /push/subscribe  {endpoint}
func (h *PushHandler) Unsubscribe(c *gin.Context) {
	sid, _, ok := sessionOf(c)
	if !ok {
		return
	}
	var in struct {
		Endpoint string `json:"endpoint" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.Unsubscribe(c.Request.Context(), sid, in.Endpoint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /push/test — sends a test notification to the caller's devices.
func (h *PushHandler) Test(c *gin.Context) {
	sid, _, ok := sessionOf(c)
	if !ok {
		return
	}
	n, err := h.svc.Test(c.Request.Context(), sid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": n})
}

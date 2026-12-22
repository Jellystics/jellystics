package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/service"
	webhooksvc "github.com/Jellystics/Jellystics/internal/service/webhook"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WebhookHandler struct{ svcs *service.Container }

func NewWebhookHandler(svcs *service.Container) *WebhookHandler { return &WebhookHandler{svcs} }

// parseWebhookID parses the :id path parameter; when it is not a positive
// 32-bit integer a 400 is written and ok is false.
func parseWebhookID(c *gin.Context) (int, bool) {
	raw := c.Param("id")
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id <= 0 || raw[0] < '0' || raw[0] > '9' {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid webhook id"})
		return 0, false
	}
	return int(id), true
}

// internalError logs the real cause and answers with a generic message, so
// database errors (SQLSTATE, column names) never reach the client.
func internalError(c *gin.Context, what string, err error) {
	log.Printf("webhook: %s: %v", what, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

// writeInvalid answers 400 for validation failures and 500 otherwise.
func writeInvalid(c *gin.Context, what string, err error) {
	if webhooksvc.IsValidationError(err) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	internalError(c, what, err)
}

// GET /webhooks/
func (h *WebhookHandler) List(c *gin.Context) {
	hooks, err := h.svcs.Webhook.List(c.Request.Context())
	if err != nil {
		internalError(c, "list", err)
		return
	}
	c.JSON(http.StatusOK, hooks)
}

// GET /webhooks/:id
func (h *WebhookHandler) Get(c *gin.Context) {
	id, ok := parseWebhookID(c)
	if !ok {
		return
	}
	wh, err := h.svcs.Webhook.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		internalError(c, "get", err)
		return
	}
	c.JSON(http.StatusOK, wh)
}

// POST /webhooks/
func (h *WebhookHandler) Create(c *gin.Context) {
	var wh models.Webhook
	if err := c.ShouldBindJSON(&wh); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	wh.Id = 0
	if err := h.svcs.Webhook.Validate(c.Request.Context(), &wh); err != nil {
		writeInvalid(c, "validate", err)
		return
	}
	if err := h.svcs.Webhook.Create(c.Request.Context(), &wh); err != nil {
		internalError(c, "create", err)
		return
	}
	c.JSON(http.StatusCreated, wh)
}

// nullOrEmpty reports whether a JSON column value is absent or JSON null.
func nullOrEmpty(b []byte) bool {
	v := strings.TrimSpace(string(b))
	return len(v) == 0 || v == "null"
}

// PUT /webhooks/:id
// Partial update: only the fields present in the JSON object are changed.
func (h *WebhookHandler) Update(c *gin.Context) {
	id, ok := parseWebhookID(c)
	if !ok {
		return
	}
	raw, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body must be a JSON object"})
		return
	}
	if len(fields) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
		return
	}
	ctx := c.Request.Context()
	// Save would INSERT when the row is missing; refuse to resurrect it.
	cur, err := h.svcs.Webhook.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		internalError(c, "update lookup", err)
		return
	}
	merged := *cur
	if err := json.Unmarshal(raw, &merged); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid field value"})
		return
	}
	// Server-owned fields, and JSON columns set to null, keep their value.
	merged.Id, merged.CreatedAt, merged.LastTriggered = cur.Id, cur.CreatedAt, cur.LastTriggered
	if nullOrEmpty(merged.Headers) {
		merged.Headers = cur.Headers
	}
	if nullOrEmpty(merged.Payload) {
		merged.Payload = cur.Payload
	}
	if nullOrEmpty(merged.DiscordEvents) {
		merged.DiscordEvents = cur.DiscordEvents
	}
	if err := h.svcs.Webhook.Validate(ctx, &merged); err != nil {
		// A legacy row with a now-forbidden URL can still be toggled/renamed
		// as long as the URL itself is not part of the update.
		if _, urlSent := fields["url"]; urlSent || !webhooksvc.IsValidationError(err) {
			writeInvalid(c, "validate", err)
			return
		}
		tmp := merged
		tmp.Url = "http://placeholder.invalid/"
		if err2 := h.svcs.Webhook.Validate(ctx, &tmp); err2 != nil {
			writeInvalid(c, "validate", err2)
			return
		}
	}
	if err := h.svcs.Webhook.Update(ctx, &merged); err != nil {
		internalError(c, "update", err)
		return
	}
	c.JSON(http.StatusOK, merged)
}

// DELETE /webhooks/:id
func (h *WebhookHandler) Delete(c *gin.Context) {
	id, ok := parseWebhookID(c)
	if !ok {
		return
	}
	if err := h.svcs.Webhook.Delete(c.Request.Context(), id); err != nil {
		internalError(c, "delete", err)
		return
	}
	c.Status(http.StatusNoContent)
}

// sendHook fires wh with payload; on failure it writes the response itself
// (under msgKey) and returns false. Forbidden/invalid targets are 400; a
// target that fails or answers >= 400 is 502 with its status and a truncated
// body snippet, never the raw upstream error.
func (h *WebhookHandler) sendHook(c *gin.Context, wh *models.Webhook, payload any, msgKey string) bool {
	res, err := h.svcs.Webhook.Deliver(c.Request.Context(), wh, payload)
	if err == nil {
		return true
	}
	out := gin.H{msgKey: "Error while executing webhook: " + err.Error()}
	code := http.StatusBadGateway
	if webhooksvc.IsValidationError(err) {
		code = http.StatusBadRequest
	}
	if res != nil {
		out["status"] = res.Status
		out["response"] = res.Snippet
	}
	c.JSON(code, out)
	return false
}

// POST /webhooks/:id/test
// Fires the webhook with a test payload (matches old Node.js behaviour).
func (h *WebhookHandler) Test(c *gin.Context) {
	id, ok := parseWebhookID(c)
	if !ok {
		return
	}
	wh, err := h.svcs.Webhook.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "webhook not found"})
		return
	}

	payload := h.svcs.Webhook.BuildTestPayload(c.Request.Context(), wh)
	if !h.sendHook(c, wh, payload, "error") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Webhook executed successfully"})
}

// POST /webhooks/:id/trigger-monthly
// Sends the monthly summary Discord embed for this webhook (Discord-specific).
func (h *WebhookHandler) TriggerMonthly(c *gin.Context) {
	id, ok := parseWebhookID(c)
	if !ok {
		return
	}
	wh, err := h.svcs.Webhook.GetByID(c.Request.Context(), id)
	if err != nil || !wh.Enabled {
		c.JSON(http.StatusNotFound, gin.H{"message": "Webhook not found or disabled"})
		return
	}

	// Build a simple monthly summary payload (Discord embed format).
	firstDay, lastDay := previousMonth(time.Now())
	monthName := firstDay.Format("January 2006")

	payload := map[string]any{
		"content": "📊 **Monthly Report - " + monthName + "**",
		"embeds": []any{map[string]any{
			"title":       "📈 General Statistics",
			"color":       5763719,
			"description": "Monthly report generated by Jellystics",
			"footer": map[string]any{
				"text": "Period: " + firstDay.Format("01/02/2006") + " to " + lastDay.Format("01/02/2006"),
			},
		}},
	}

	if !h.sendHook(c, wh, payload, "message") {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Monthly report sent successfully"})
}

// previousMonth returns the first and last day of the month before now's.
// (now.AddDate(0, -1, 0) would not do: 31 March minus a month is 3 March.)
func previousMonth(now time.Time) (first, last time.Time) {
	thisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return thisMonth.AddDate(0, -1, 0), thisMonth.AddDate(0, 0, -1)
}

// GET /webhooks/event-status
// Returns whether event webhooks exist and are enabled for each event type.
func (h *WebhookHandler) EventStatus(c *gin.Context) {
	ctx := c.Request.Context()
	hooks, err := h.svcs.Webhook.List(ctx)
	if err != nil {
		internalError(c, "event-status", err)
		return
	}

	eventTypes := webhooksvc.AllEventTypes
	result := map[string]any{}

	for _, et := range eventTypes {
		var matching []map[string]any
		anyEnabled := false
		for _, hook := range hooks {
			if hook.TriggerType == "event" && hook.EventType != nil && *hook.EventType == et {
				matching = append(matching, map[string]any{
					"id":      hook.Id,
					"name":    hook.Name,
					"enabled": hook.Enabled,
				})
				if hook.Enabled {
					anyEnabled = true
				}
			}
		}
		if matching == nil {
			matching = []map[string]any{}
		}
		result[et] = map[string]any{
			"exists":   len(matching) > 0,
			"enabled":  anyEnabled,
			"webhooks": matching,
		}
	}
	c.JSON(http.StatusOK, result)
}

// POST /webhooks/toggle-event/:eventType
// Enables or disables all webhooks of a specific event type.
func (h *WebhookHandler) ToggleEvent(c *gin.Context) {
	eventType := c.Param("eventType")
	validTypes := make(map[string]bool, len(webhooksvc.AllEventTypes))
	for _, t := range webhooksvc.AllEventTypes {
		validTypes[t] = true
	}
	if !validTypes[eventType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event type"})
		return
	}

	var body struct {
		Enabled bool   `json:"enabled"`
		URL     string `json:"url"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enabled parameter is required"})
		return
	}

	ctx := c.Request.Context()
	hooks, err := h.svcs.Webhook.List(ctx)
	if err != nil {
		internalError(c, "toggle list", err)
		return
	}

	affected := 0
	for _, hook := range hooks {
		if hook.TriggerType == "event" && hook.EventType != nil && *hook.EventType == eventType {
			hook.Enabled = body.Enabled
			if err := h.svcs.Webhook.Update(ctx, &hook); err != nil {
				internalError(c, "toggle update", err)
				return
			}
			affected++
		}
	}

	// If no webhook existed and we want to enable, create a default one if URL provided.
	if affected == 0 && body.Enabled {
		if body.URL == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":    "URL parameter is required when creating a new webhook",
				"needsUrl": true,
			})
			return
		}
		et := eventType
		newHook := &models.Webhook{
			Name:        "Webhook pour " + eventType,
			Url:         body.URL,
			Method:      "POST",
			TriggerType: "event",
			EventType:   &et,
			Enabled:     true,
		}
		if err := h.svcs.Webhook.Validate(ctx, newHook); err != nil {
			writeInvalid(c, "toggle validate", err)
			return
		}
		if err := h.svcs.Webhook.Create(ctx, newHook); err != nil {
			internalError(c, "toggle create", err)
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Webhooks for " + eventType + " updated",
		"affectedCount": affected,
	})
}

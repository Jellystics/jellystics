package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"github.com/Jellystics/Jellystics/internal/repository"
)

type Service struct {
	repos    *repository.Container
	resolver Resolver
}

func New(repos *repository.Container) *Service {
	return &Service{repos: repos, resolver: net.DefaultResolver}
}

func (s *Service) List(ctx context.Context) ([]models.Webhook, error) {
	return s.repos.Webhook.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id int) (*models.Webhook, error) {
	return s.repos.Webhook.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, wh *models.Webhook) error {
	if wh.BotUsername == "" {
		wh.BotUsername = "jellystics_bot"
	}
	if wh.Method == "" {
		wh.Method = "POST"
	}
	return s.repos.Webhook.Create(ctx, wh)
}

func (s *Service) Update(ctx context.Context, wh *models.Webhook) error {
	if wh.BotUsername == "" {
		wh.BotUsername = "jellystics_bot"
	}
	return s.repos.Webhook.Update(ctx, wh)
}

func (s *Service) Delete(ctx context.Context, id int) error {
	return s.repos.Webhook.Delete(ctx, id)
}

// ─── Event definitions ────────────────────────────────────────────────────────

type eventMeta struct {
	Title string
	Emoji string
	Color int
}

// AllEventTypes is the authoritative list of supported Discord notification events.
var AllEventTypes = []string{
	"task_start",
	"task_complete",
	"task_failed",
	"backup_complete",
	"api_key_created",
	"api_key_deleted",
}

var eventDefs = map[string]eventMeta{
	"task_start":      {"Task Started", "▶️", 3447003},
	"task_complete":   {"Task Completed", "✅", 5763719},
	"task_failed":     {"Task Failed", "❌", 15158332},
	"backup_complete": {"Backup Completed", "💾", 1752220},
	"api_key_created": {"API Key Created", "🔑", 16705372},
	"api_key_deleted": {"API Key Deleted", "🗑️", 15105570},
}

// ─── Fire ─────────────────────────────────────────────────────────────────────

// Fire notifies every enabled webhook subscribed to eventType. Failures are
// logged (callers run in the background) and returned.
func (s *Service) Fire(ctx context.Context, eventType string, data map[string]any) []error {
	hooks, err := s.repos.Webhook.List(ctx)
	if err != nil {
		return []error{err}
	}

	var errs []error
	for i := range hooks {
		hook := &hooks[i]
		if !hook.Enabled {
			continue
		}
		if !isSubscribed(hook, eventType) {
			continue
		}
		if _, err := s.Deliver(ctx, hook, s.eventPayload(ctx, hook, eventType, data)); err != nil {
			log.Printf("[webhook] %q (id %d): %s not delivered: %v", hook.Name, hook.Id, eventType, err)
			errs = append(errs, fmt.Errorf("webhook %d: %w", hook.Id, err))
		} else {
			// Touch only last_triggered: a full Save of the row read before the
			// HTTP call would revert concurrent edits and re-insert a webhook
			// deleted in the meantime.
			_ = s.repos.Webhook.SetLastTriggered(ctx, hook.Id, time.Now())
		}
	}
	return errs
}

// isSubscribed checks if the webhook is subscribed to the given event type.
// Prefers discord_events jsonb array; falls back to legacy event_type.
func isSubscribed(hook *models.Webhook, eventType string) bool {
	if len(hook.DiscordEvents) > 2 {
		var events []string
		if err := json.Unmarshal(hook.DiscordEvents, &events); err == nil {
			for _, e := range events {
				if e == eventType {
					return true
				}
			}
			return false
		}
	}
	return hook.TriggerType == "event" && hook.EventType != nil && *hook.EventType == eventType
}

// ─── Discord payload builder ──────────────────────────────────────────────────

func (s *Service) resolveAvatarUrl(ctx context.Context, hook *models.Webhook) string {
	if hook.BotAvatarUrl != "" {
		return hook.BotAvatarUrl
	}
	cfg, err := s.repos.Config.Get(ctx)
	if err != nil || cfg.AppUrl == "" {
		return ""
	}
	return strings.TrimRight(cfg.AppUrl, "/") + "/logo.png"
}

func (s *Service) buildDiscordPayload(ctx context.Context, hook *models.Webhook, eventType string, data map[string]any) map[string]any {
	username := hook.BotUsername
	if username == "" {
		username = "jellystics_bot"
	}
	avatarUrl := s.resolveAvatarUrl(ctx, hook)
	payload := map[string]any{
		"username": username,
		"embeds":   []any{buildEmbed(eventType, data, avatarUrl)},
	}
	if avatarUrl != "" {
		payload["avatar_url"] = avatarUrl
	}
	return payload
}

// eventPayload is the body sent for an event: the webhook's own payload when it
// has one, else the Discord embed describing the event.
func (s *Service) eventPayload(ctx context.Context, hook *models.Webhook, eventType string, data map[string]any) any {
	var custom map[string]any
	if json.Unmarshal(hook.Payload, &custom) == nil && len(custom) > 0 {
		return json.RawMessage(hook.Payload)
	}
	return s.buildDiscordPayload(ctx, hook, eventType, data)
}

// BuildTestPayload builds what a test sends: the same body as a real event.
// Always uses task_complete so the test shows a representative embed with all fields.
func (s *Service) BuildTestPayload(ctx context.Context, hook *models.Webhook) any {
	return s.eventPayload(ctx, hook, "task_complete", map[string]any{
		"name":     "Test Task",
		"duration": "123ms",
	})
}

// eventDescriptions provides a human-readable description for each event type.
var eventDescriptions = map[string]string{
	"task_start":      "A scheduled task has started running.",
	"task_complete":   "A task finished successfully.",
	"task_failed":     "A task encountered an error and failed.",
	"backup_complete": "A backup has been created successfully.",
	"api_key_created": "A new API key has been generated.",
	"api_key_deleted": "An API key has been revoked.",
}

func buildEmbed(eventType string, data map[string]any, avatarURL string) map[string]any {
	meta, ok := eventDefs[eventType]
	if !ok {
		return map[string]any{
			"title":     eventType,
			"color":     7506394,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"footer":    map[string]any{"text": "Jellystics"},
		}
	}

	// Author block — Jellystics branding; icon_url only if a public URL is available.
	author := map[string]any{"name": "Jellystics"}
	if avatarURL != "" {
		author["icon_url"] = avatarURL
	}

	// Footer — reuse avatarURL as icon_url (requires text to be present per Discord spec).
	footer := map[string]any{"text": "Jellystics"}
	if avatarURL != "" {
		footer["icon_url"] = avatarURL
	}

	embed := map[string]any{
		"author":      author,
		"title":       meta.Title,
		"description": eventDescriptions[eventType],
		"color":       meta.Color,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"footer":      footer,
	}

	var fields []any
	switch eventType {
	case "task_start", "task_complete", "task_failed":
		if name, _ := data["name"].(string); name != "" {
			fields = append(fields, embedField("Task", name, true))
		}
		if dur, _ := data["duration"].(string); dur != "" {
			fields = append(fields, embedField("Duration", dur, true))
		}
	case "backup_complete":
		if file, _ := data["file"].(string); file != "" {
			fields = append(fields, embedField("File", file, false))
		}
		if size, _ := data["size"].(string); size != "" {
			fields = append(fields, embedField("Size", size, true))
		}
	case "api_key_created", "api_key_deleted":
		if name, _ := data["name"].(string); name != "" {
			fields = append(fields, embedField("Key Name", name, true))
		}
	}

	if len(fields) > 0 {
		embed["fields"] = fields
	}
	return embed
}

func embedField(name, value string, inline bool) map[string]any {
	return map[string]any{"name": name, "value": value, "inline": inline}
}

// ─── HTTP ─────────────────────────────────────────────────────────────────────

// Deliver sends payload to hook with its configured method and headers.
func (s *Service) Deliver(ctx context.Context, hook *models.Webhook, payload any) (*Result, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var headers map[string]string
	if len(hook.Headers) > 0 {
		_ = json.Unmarshal(hook.Headers, &headers)
	}
	return s.Send(ctx, hook.Method, hook.Url, headers, bytes.NewReader(body))
}

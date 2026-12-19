package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Jellystics/Jellystics/internal/database/models"
)

// ValidationError is a client-side problem with a webhook definition.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func bad(format string, a ...any) error { return &ValidationError{fmt.Sprintf(format, a...)} }

// IsValidationError reports whether err (or a wrapped error) is a client error
// (invalid input or forbidden target), as opposed to an internal failure.
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve) || errors.Is(err, ErrInvalidURL) || errors.Is(err, ErrBlockedTarget)
}

var allowedMethods = map[string]bool{"": true, "GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}

// Validate checks a webhook definition before it is stored.
func (s *Service) Validate(ctx context.Context, wh *models.Webhook) error {
	if strings.TrimSpace(wh.Name) == "" || len(wh.Name) > 255 {
		return bad("name is required (max 255 characters)")
	}
	if strings.TrimSpace(wh.TriggerType) == "" || len(wh.TriggerType) > 64 {
		return bad("trigger_type is required")
	}
	if !allowedMethods[strings.ToUpper(wh.Method)] {
		return bad("unsupported method")
	}
	if wh.MaxRetries < 0 || wh.MaxRetries > 100 {
		return bad("max_retries must be between 0 and 100")
	}
	strs := []string{wh.Name, wh.Url, wh.Method, wh.TriggerType, wh.BotUsername, wh.BotAvatarUrl}
	if wh.EventType != nil {
		strs = append(strs, *wh.EventType)
	}
	if wh.Schedule != nil {
		strs = append(strs, *wh.Schedule)
	}
	for _, v := range strs {
		if strings.ContainsRune(v, 0) {
			return bad("NUL characters are not allowed")
		}
		if len(v) > 4096 {
			return bad("a field is too long")
		}
	}
	for name, raw := range map[string][]byte{"headers": wh.Headers, "payload": wh.Payload, "discord_events": wh.DiscordEvents} {
		if strings.Contains(strings.ToLower(string(raw)), `\u0000`) {
			return bad("NUL characters are not allowed in %s", name)
		}
	}
	if trimJSON(wh.Headers) != "" {
		var m map[string]string
		if err := json.Unmarshal(wh.Headers, &m); err != nil {
			return bad("headers must be an object of strings")
		}
		for k, v := range m {
			if k == "" || strings.ContainsAny(k, "\r\n :") || strings.ContainsAny(v, "\r\n") {
				return bad("invalid header %q", k)
			}
		}
	}
	if trimJSON(wh.Payload) != "" {
		var m map[string]any
		if err := json.Unmarshal(wh.Payload, &m); err != nil {
			return bad("payload must be a JSON object")
		}
	}
	if trimJSON(wh.DiscordEvents) != "" {
		var l []string
		if err := json.Unmarshal(wh.DiscordEvents, &l); err != nil {
			return bad("discord_events must be an array of strings")
		}
	}
	return s.CheckURL(ctx, wh.Url)
}

// trimJSON returns "" for absent or JSON null values.
func trimJSON(b []byte) string {
	s := strings.TrimSpace(string(b))
	if s == "null" {
		return ""
	}
	return s
}

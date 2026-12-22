package repository

import "strings"

// NormID makes Jellyfin ids comparable whatever their format (dashed GUID or 32
// hex digits, any case).
func NormID(id string) string { return strings.ToLower(strings.ReplaceAll(id, "-", "")) }

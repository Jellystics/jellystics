// Package textutil holds the text sanitising shared by every write path
// (tracker, plugin sync, imports, Jellyfin catalog sync).
//
// PostgreSQL text / jsonb columns reject the NUL character (U+0000, also
// written \u0000 inside JSON) and byte sequences that are not valid UTF-8.
// One such value in a batch makes the whole statement fail, so every string
// is cleaned before it is written.
package textutil

import (
	"reflect"
	"strings"
	"unicode/utf8"
)

// Clean removes NUL characters and replaces invalid UTF-8 sequences with
// U+FFFD. The input is returned as is (no allocation) when already clean.
func Clean(s string) string {
	if utf8.ValidString(s) && strings.IndexByte(s, 0) < 0 {
		return s
	}
	s = strings.ToValidUTF8(s, "�")
	return strings.ReplaceAll(s, "\x00", "")
}

// CleanJSON is Clean for a JSON document: besides raw NUL bytes and invalid
// UTF-8, it removes the \u0000 escape (which jsonb rejects). An escaped
// backslash followed by "u0000" (the literal text \\u0000) is left untouched.
func CleanJSON(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	if utf8.Valid(b) && !hasNULEscape(b) {
		return b
	}
	s := strings.ToValidUTF8(string(b), "�")
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 0:
			// raw NUL: dropped
		case c == '\\' && i+1 < len(s):
			if s[i+1] == 'u' && i+5 < len(s) && s[i+2:i+6] == "0000" {
				i += 5 // \u0000
				continue
			}
			out = append(out, c, s[i+1])
			i++
		default:
			out = append(out, c)
		}
	}
	return out
}

func hasNULEscape(b []byte) bool {
	for i := 0; i < len(b); i++ {
		switch {
		case b[i] == 0:
			return true
		case b[i] == '\\' && i+1 < len(b):
			if b[i+1] == 'u' && i+5 < len(b) && string(b[i+2:i+6]) == "0000" {
				return true
			}
			i++
		}
	}
	return false
}

// Sanitize cleans, in place, every string field of the struct pointed to by
// v: string, *string, []string, and JSON documents (byte slices, such as
// datatypes.JSON), recursing into nested structs and pointers to structs.
// Anything else (numbers, times, bools) is left untouched.
func Sanitize(v any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		clean(rv.Elem())
	}
}

func clean(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.CanSet() {
			if c := Clean(v.String()); c != v.String() {
				v.SetString(c)
			}
		}
	case reflect.Pointer:
		if !v.IsNil() {
			clean(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if f := v.Field(i); f.CanSet() {
				clean(f)
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			return
		}
		if v.Type().Elem().Kind() == reflect.Uint8 {
			if v.CanSet() {
				cleaned := CleanJSON(v.Bytes())
				if len(cleaned) > 0 && &cleaned[0] == &v.Bytes()[0] {
					return // unchanged
				}
				v.Set(reflect.ValueOf(cleaned).Convert(v.Type()))
			}
			return
		}
		for i := 0; i < v.Len(); i++ {
			clean(v.Index(i))
		}
	}
}

package middleware

import (
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders sets the headers that make browsers treat every response as
// what it claims to be and stop leaking the page URL. It runs before anything
// else so that errors, 404s, CORS preflights and the proxy are covered too.
// The embedded frontend is unaffected: its assets are served with correct
// content types and it does not rely on the Referer header.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

// badText reports whether s contains a NUL byte or is not valid UTF-8.
// PostgreSQL rejects both in text values, which used to surface as a 500.
func badText(s string) bool {
	return strings.IndexByte(s, 0) >= 0 || !utf8.ValidString(s)
}

// RejectBadEncoding answers 400 to any request whose decoded path, query
// string (keys and values) or route parameters contain a NUL byte or invalid
// UTF-8, before a handler can hand them to the database. Register it with
// Use so that route parameters are already resolved.
func RejectBadEncoding() gin.HandlerFunc {
	return func(c *gin.Context) {
		if requestHasBadEncoding(c) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid characters in request"})
			return
		}
		c.Next()
	}
}

func requestHasBadEncoding(c *gin.Context) bool {
	u := c.Request.URL
	if badText(u.Path) || badText(u.RawPath) || badText(u.RawQuery) {
		return true
	}
	for _, p := range c.Params {
		if badText(p.Value) {
			return true
		}
	}
	// %00 and %c3%28 only show up after unescaping the query. Pairs that fail
	// to parse are dropped by ParseQuery and never reach a handler.
	if u.RawQuery != "" {
		q, _ := url.ParseQuery(u.RawQuery)
		for k, vs := range q {
			if badText(k) {
				return true
			}
			for _, v := range vs {
				if badText(v) {
					return true
				}
			}
		}
	}
	// Belt and braces on the escaped forms.
	return strings.Contains(strings.ToLower(u.RawQuery), "%00") ||
		strings.Contains(strings.ToLower(u.EscapedPath()), "%00")
}

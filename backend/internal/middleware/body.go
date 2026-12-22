package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
)

// LimitBody bounds request bodies in size and in the time the client takes to
// send them. The body is read up front, so handlers never block on a slow
// client and long handlers are not concerned by the deadline.
//
// uploadRoutes (gin full paths) keep a streamed, unlimited body; their handlers
// lift the deadline with AllowSlowUpload once the caller is authenticated.
func LimitBody(maxBytes int64, timeout time.Duration, uploadRoutes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength == 0 || c.Request.Body == nil || c.Request.Body == http.NoBody {
			c.Next()
			return
		}
		// Not supported by test recorders: then there is no deadline to set.
		// net/http clears it by itself once the body has been read.
		_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Now().Add(timeout))
		if slices.Contains(uploadRoutes, c.FullPath()) {
			c.Next()
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
				return
			}
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "cannot read the request body"})
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Next()
	}
}

// AllowSlowUpload lifts the deadline of LimitBody: an authenticated upload may
// legitimately take long.
func AllowSlowUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Time{})
		c.Next()
	}
}

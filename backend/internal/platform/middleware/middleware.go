package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		httpx.SetRequestID(c, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func GetRequestID(c *gin.Context) string {
	return httpx.RequestID(c)
}

func Recoverer(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				attrs := append(httpx.RequestAttrs(c),
					slog.String("event", "panic_recovered"),
					slog.Int("status", http.StatusInternalServerError),
					slog.String("error.kind", "panic"),
					slog.Any("panic", rec),
					slog.String("error.stack", string(debug.Stack())),
				)
				httpx.Logger(c, logger).LogAttrs(c.Request.Context(), slog.LevelError, "panic recovered", attrs...)
				httpx.WriteError(c, nil, apperror.Internal(nil))
				c.Abort()
			}
		}()
		c.Next()
	}
}

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		httpx.SetRequestLogger(c, logger)
		start := time.Now()

		c.Next()

		attrs := append(httpx.RequestAttrs(c),
			slog.String("event", "http_request"),
			slog.Int("status", c.Writer.Status()),
			slog.Int("response_bytes", c.Writer.Size()),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
		httpx.Logger(c, logger).LogAttrs(c.Request.Context(), slog.LevelInfo, "http request completed", attrs...)
	}
}

func CORS(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && slices.Contains(allowedOrigins, origin) {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID, If-Match")
			h.Set("Access-Control-Expose-Headers", "ETag")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}

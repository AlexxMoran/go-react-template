package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/platform/config"
)

func TestAPIGroupsApplyTheirOwnTimeouts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{HTTP: config.HTTPConfig{RequestTimeout: 300 * time.Millisecond, StreamMaxDuration: 10 * time.Minute}}
	r := gin.New()
	api, streamAPI := apiGroups(r, cfg, nil)

	deadlines := map[string]time.Time{}
	record := func(name string) gin.HandlerFunc {
		return func(c *gin.Context) {
			deadline, _ := c.Request.Context().Deadline()
			deadlines[name] = deadline
		}
	}
	api.GET("/plain", record("api"))
	streamAPI.GET("/stream", record("stream"))

	for _, path := range []string{"/api/plain", "/api/stream"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil))
	}

	now := time.Now()
	if got := deadlines["api"]; got.IsZero() || got.Sub(now) > 300*time.Millisecond {
		t.Errorf("api deadline = %v, want within 300ms of now", got)
	}
	if got := deadlines["stream"]; got.Sub(now) < 9*time.Minute {
		t.Errorf("stream deadline = %v, want more than 9m away", got)
	}
}

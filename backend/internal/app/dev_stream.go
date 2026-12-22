package app

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

const maxDevStreamEvents = 100

// devStream sends count "tick" events 200ms apart. It exists only in
// development, to check that a stream passes through the proxies unbuffered.
func devStream(cfg config.HTTPConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := strconv.Atoi(c.DefaultQuery("count", "5"))
		if err != nil || count < 1 || count > maxDevStreamEvents {
			count = 5
		}
		events := make(chan httpx.Event)
		go func() {
			defer close(events)
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()
			for n := 1; n <= count; n++ {
				select {
				case <-c.Request.Context().Done():
					return
				case <-ticker.C:
				}
				select {
				case <-c.Request.Context().Done():
					return
				case events <- httpx.Event{Name: "tick", Data: map[string]int{"n": n}}:
				}
			}
		}()
		_ = httpx.Stream(c, cfg.StreamKeepAlive, cfg.StreamMaxDuration, events)
	}
}

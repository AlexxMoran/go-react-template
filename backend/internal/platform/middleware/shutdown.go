package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
)

// EndOnShutdown cancels the request's context once shuttingDown closes.
// http.Server.Shutdown waits for every open response, and a stream never goes
// idle on its own, so stream routes need to be told to finish.
func EndOnShutdown(shuttingDown <-chan struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if shuttingDown == nil {
			c.Next()
			return
		}
		ctx, cancel := context.WithCancel(c.Request.Context())
		defer cancel()
		go func() {
			select {
			case <-shuttingDown:
				cancel()
			case <-ctx.Done():
			}
		}()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

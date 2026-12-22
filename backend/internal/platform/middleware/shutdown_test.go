package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestEndOnShutdownCancelsTheRequestWhenTheServerStops(t *testing.T) {
	gin.SetMode(gin.TestMode)
	shuttingDown := make(chan struct{})
	ended := make(chan error, 1)
	r := gin.New()
	r.GET("/stream", EndOnShutdown(shuttingDown), func(c *gin.Context) {
		<-c.Request.Context().Done()
		ended <- c.Request.Context().Err()
	})

	go r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/stream", nil))
	time.Sleep(10 * time.Millisecond)
	close(shuttingDown)

	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request context error = %v, want context.Canceled", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the request kept running after shutdown began")
	}
}

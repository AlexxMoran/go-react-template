//go:build integration

package integration

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/app"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/logger"
)

// streamServer runs the real handler behind an http.Server whose request and
// write timeouts are far shorter than the stream, so the stream only survives
// if both are lifted for it.
func streamServer(t *testing.T, env string) *httptest.Server {
	t.Helper()
	return streamServerWithShutdown(t, env, nil)
}

func streamServerWithShutdown(t *testing.T, env string, shuttingDown chan struct{}) *httptest.Server {
	t.Helper()
	cfg := config.Config{
		Env: env,
		HTTP: config.HTTPConfig{
			RequestTimeout:    300 * time.Millisecond,
			WriteTimeout:      300 * time.Millisecond,
			StreamMaxDuration: time.Minute,
			StreamKeepAlive:   time.Minute,
			MaxBodyBytes:      1 << 20,
		},
		JWT: config.JWTConfig{
			AccessSecret:  "test-access-secret-test-access-secret",
			RefreshSecret: "test-refresh-secret-test-refresh-secret",
			Issuer:        "goapp-test",
			AccessTTL:     15 * time.Minute,
			RefreshTTL:    24 * time.Hour,
		},
		Redis: config.RedisConfig{Addr: redisAddr},
		App:   config.AppConfig{PublicURL: "http://localhost:4200"},
	}
	srv := httptest.NewUnstartedServer(app.NewServer(cfg, logger.New("test", "error"), pool, jobs.NewClient(cfg.Redis), nil, shuttingDown))
	srv.Config.WriteTimeout = cfg.HTTP.WriteTimeout
	if shuttingDown != nil {
		srv.Config.RegisterOnShutdown(func() { close(shuttingDown) })
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

func TestStream_DevRouteDeliversEventsBeyondRequestTimeout(t *testing.T) {
	srv := streamServer(t, "development")
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api/dev/stream?count=5", nil)
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var ticks int
	var lastAt time.Duration
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		if scanner.Text() == "event: tick" {
			ticks++
			lastAt = time.Since(started)
		}
	}
	if ticks != 5 {
		t.Fatalf("ticks = %d, want 5 (scan error: %v)", ticks, scanner.Err())
	}
	if lastAt <= 300*time.Millisecond {
		t.Fatalf("last tick after %v, want past the 300ms timeouts", lastAt)
	}
}

func TestStream_DevRouteAbsentInProduction(t *testing.T) {
	srv := streamServer(t, "production")
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api/dev/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatal("production answered with an event stream")
	}
}

func TestStream_ShutdownDoesNotWaitForOpenStreams(t *testing.T) {
	srv := streamServerWithShutdown(t, "development", make(chan struct{}))
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api/dev/stream?count=100", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if _, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil {
		t.Fatalf("read first line: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := time.Now()
	if err := srv.Config.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() error = %v after %v, want the open stream to end", err, time.Since(started))
	}
}

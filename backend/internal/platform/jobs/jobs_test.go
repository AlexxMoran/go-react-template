package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/hibiken/asynq"

	"github.com/yourorg/goapp/internal/platform/config"
)

// A Redis that accepts the connection and then never answers is what a readiness
// probe has to survive. The caller's context does not bound go-redis while it is
// establishing the connection, so the guarantee rests entirely on the probe's own
// timeouts; this keeps them inside the readiness budget.
func TestBrokerProbePingFailsFastWhenRedisIsUnresponsive(t *testing.T) {
	const readinessBudget = 2 * time.Second

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = listener.Close() }()

	var mu sync.Mutex
	var accepted []net.Conn
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range accepted {
			_ = conn.Close()
		}
	}()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			accepted = append(accepted, conn)
			mu.Unlock()
		}
	}()

	probe := NewBrokerProbe(config.RedisConfig{Addr: listener.Addr().String()})
	defer func() { _ = probe.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), readinessBudget)
	defer cancel()

	started := time.Now()
	if err := probe.Ping(ctx); err == nil {
		t.Fatal("ping against an unresponsive redis returned no error")
	}

	if elapsed := time.Since(started); elapsed >= readinessBudget {
		t.Errorf("ping took %v, want it to fail within the %v readiness budget", elapsed, readinessBudget)
	}
}

func TestTaskFailureLevel(t *testing.T) {
	failure := errors.New("smtp send: connection refused")
	tests := []struct {
		name     string
		err      error
		retried  int
		maxRetry int
		want     slog.Level
	}{
		{"first attempt with retries left", failure, 0, 5, slog.LevelWarn},
		{"attempt before the last", failure, 4, 5, slog.LevelWarn},
		{"last attempt", failure, 5, 5, slog.LevelError},
		{"task without retries", failure, 0, 0, slog.LevelError},
		{"skip retry on the first attempt", fmt.Errorf("%w: bad payload", asynq.SkipRetry), 0, 5, slog.LevelError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := taskFailureLevel(tc.err, tc.retried, tc.maxRetry); got != tc.want {
				t.Fatalf("taskFailureLevel() = %v, want %v", got, tc.want)
			}
		})
	}
}

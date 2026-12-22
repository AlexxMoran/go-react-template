package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/yourorg/goapp/internal/platform/config"
)

const (
	healthPath      = "/health"
	healthLivePath  = "/health/live"
	healthReadyPath = "/health/ready"
)

const readinessProbeTimeout = 3 * time.Second

func ProbeAPIReadiness(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return probeReadiness(ctx, cfg.HTTP.Port)
}

func ProbeWorkerReadiness(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return probeReadiness(ctx, cfg.Worker.Port)
}

func ProbeSchedulerReadiness(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return probeReadiness(ctx, cfg.Scheduler.Port)
}

// Both images are distroless and ship no shell or HTTP client, so each binary
// probes its own readiness endpoint to act as a container healthcheck. It lives
// here rather than in cmd/ so the route stays defined in one place.
func probeReadiness(ctx context.Context, port int) error {
	ctx, cancel := context.WithTimeout(ctx, readinessProbeTimeout)
	defer cancel()

	url := fmt.Sprintf("http://127.0.0.1:%d%s", port, healthReadyPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readiness returned %s", resp.Status)
	}
	return nil
}

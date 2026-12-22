package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourorg/goapp/internal/app"
)

func main() {
	healthCheck := flag.Bool("health-check", false, "probe the readiness endpoint and exit")
	flag.Parse()

	if *healthCheck {
		if err := app.ProbeSchedulerReadiness(context.Background()); err != nil {
			fmt.Fprintln(os.Stderr, "unhealthy:", err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	if err := app.RunScheduler(ctx); err != nil {
		stop()
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
	stop()
}

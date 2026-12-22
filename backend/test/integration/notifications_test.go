//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/notifications"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/logger"
	"github.com/yourorg/goapp/internal/platform/mail"
	"github.com/yourorg/goapp/test/testsupport"
)

type spyMailer struct {
	got chan mail.Message
}

func (s *spyMailer) Send(_ context.Context, m mail.Message) error {
	s.got <- m
	return nil
}

func TestNotifications_WelcomeEmailFlow(t *testing.T) {
	testsupport.FlushRedis(t, redisAddr)
	redis := config.RedisConfig{Addr: redisAddr}
	log := logger.New("test", "error")
	spy := &spyMailer{got: make(chan mail.Message, 1)}

	worker := jobs.NewWorker(redis, config.JobsConfig{Concurrency: 2}, log)
	notifications.RegisterJobHandlers(worker, spy, log)
	if err := worker.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer worker.Stop()

	enq := notifications.NewEnqueuer(jobs.NewClient(redis))
	if err := enq.NotifyWelcome(context.Background(), 1, "ada@example.com", "Ada", "en"); err != nil {
		t.Fatalf("notify: %v", err)
	}

	select {
	case m := <-spy.got:
		if len(m.To) != 1 || m.To[0] != "ada@example.com" {
			t.Errorf("To = %v, want [ada@example.com]", m.To)
		}
		if m.Subject == "" {
			t.Error("expected a non-empty subject")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("welcome email was not sent within 10s")
	}
}

func TestNotifications_PasswordResetEmailFlow(t *testing.T) {
	testsupport.FlushRedis(t, redisAddr)
	redis := config.RedisConfig{Addr: redisAddr}
	log := logger.New("test", "error")
	spy := &spyMailer{got: make(chan mail.Message, 1)}

	worker := jobs.NewWorker(redis, config.JobsConfig{Concurrency: 2}, log)
	notifications.RegisterJobHandlers(worker, spy, log)
	if err := worker.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer worker.Stop()

	resetURL := "http://localhost:4200/reset-password#token=example"
	enq := notifications.NewEnqueuer(jobs.NewClient(redis))
	if err := enq.NotifyPasswordReset(context.Background(), 1, "ada@example.com", resetURL, "ru"); err != nil {
		t.Fatalf("notify: %v", err)
	}

	select {
	case m := <-spy.got:
		if len(m.To) != 1 || m.To[0] != "ada@example.com" {
			t.Errorf("To = %v, want [ada@example.com]", m.To)
		}
		if m.Subject != "Сброс пароля goapp" || !strings.Contains(m.Text, resetURL) {
			t.Errorf("password reset message = %#v, want the Russian subject and reset URL", m)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("password reset email was not sent within 10s")
	}
}

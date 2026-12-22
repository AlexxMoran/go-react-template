package errortracking

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/yourorg/goapp/internal/platform/config"
)

type capturedEvents struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (c *capturedEvents) all() []*sentry.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*sentry.Event(nil), c.events...)
}

// The events are kept by BeforeSend, which returns nil, so nothing leaves the test.
func newTestLogger(t *testing.T) (*slog.Logger, *capturedEvents, *bytes.Buffer, *Tracker) {
	t.Helper()
	captured := &capturedEvents{}
	tracker, err := newTracker(sentry.ClientOptions{
		Dsn: "https://public@example.invalid/1",
		BeforeSend: func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
			captured.mu.Lock()
			captured.events = append(captured.events, event)
			captured.mu.Unlock()
			return nil
		},
	}, "api")
	if err != nil {
		t.Fatalf("newTracker() error = %v", err)
	}
	var output bytes.Buffer
	base := slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(tracker.Handler(base)), captured, &output, tracker
}

func TestNewWithoutDSNReportsNothing(t *testing.T) {
	tracker, err := New(config.ErrorTrackingConfig{}, "production", "api")
	if err != nil || tracker != nil {
		t.Fatalf("New() = %v, %v; want nil tracker and no error", tracker, err)
	}
	base := slog.NewTextHandler(&bytes.Buffer{}, nil)
	if got := tracker.Handler(base); got != base {
		t.Fatal("a nil tracker must return the handler it was given")
	}
	tracker.Flush()
}

func TestErrorRecordBecomesAnEvent(t *testing.T) {
	logger, captured, output, _ := newTestLogger(t)

	logger.With(slog.String("method", "POST")).Error("request failed",
		slog.String("event", "request_failed"),
		slog.String("route", "/api/v1/projects"),
		slog.Int("status", 500),
		slog.String("error.code", "internal_error"),
		slog.String("error.kind", "*pgconn.PgError"),
		slog.String("error.message", "connection refused"),
		slog.Int64("user_id", 42),
	)

	events := captured.all()
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	event := events[0]
	if event.Message != "request failed: connection refused" {
		t.Errorf("Message = %q", event.Message)
	}
	if event.User.ID != "42" {
		t.Errorf("User.ID = %q, want 42", event.User.ID)
	}
	for key, want := range map[string]string{
		"process": "api", "method": "POST", "route": "/api/v1/projects",
		"status": "500", "error.code": "internal_error",
	} {
		if got := event.Tags[key]; got != want {
			t.Errorf("tag %s = %q, want %q", key, got, want)
		}
	}
	if event.Level != sentry.LevelError {
		t.Errorf("Level = %v, want error", event.Level)
	}
	if !strings.Contains(output.String(), "request failed") {
		t.Errorf("stdout = %q, want the record written as before", output.String())
	}
}

func TestOnlyErrorLevelIsReported(t *testing.T) {
	logger, captured, output, _ := newTestLogger(t)

	logger.Info("http request completed")
	logger.Warn("task failed", slog.String("task", "notifications:welcome_email"))

	if events := captured.all(); len(events) != 0 {
		t.Fatalf("got %d events, want none for info and warn", len(events))
	}
	if strings.Count(output.String(), "\n") != 2 {
		t.Errorf("stdout = %q, want both records", output.String())
	}
}

func TestEmailIsMaskedInTheEventOnly(t *testing.T) {
	logger, captured, output, _ := newTestLogger(t)

	logger.Error("task failed",
		slog.String("task", "notifications:welcome_email"),
		slog.Any("error", errors.New("550 5.1.1 <client@example.com>: recipient rejected")),
	)

	event := captured.all()[0]
	if strings.Contains(event.Message, "client@example.com") || !strings.Contains(event.Message, "[email]") {
		t.Errorf("Message = %q, want the address masked", event.Message)
	}
	for key, value := range event.Contexts["attributes"] {
		if strings.Contains(value.(string), "client@example.com") {
			t.Errorf("attribute %s = %q, want the address masked", key, value)
		}
	}
	if !strings.Contains(output.String(), "client@example.com") {
		t.Errorf("stdout = %q, want the full text kept on the server", output.String())
	}
}

func TestRepeatsAreReportedOnceAMinutePerError(t *testing.T) {
	logger, captured, output, tracker := newTestLogger(t)
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	tracker.now = func() time.Time { return now }

	failOn := func(route string) {
		logger.Error("request failed", slog.String("route", route), slog.String("error.code", "internal_error"))
	}
	for range 100 {
		failOn("/api/v1/projects")
	}
	failOn("/api/v1/reports")
	if got := len(captured.all()); got != 2 {
		t.Fatalf("got %d events, want one per route", got)
	}
	if got := strings.Count(output.String(), "\n"); got != 101 {
		t.Errorf("stdout has %d records, want every one of 101", got)
	}

	now = now.Add(repeatWindow)
	failOn("/api/v1/projects")
	if got := len(captured.all()); got != 3 {
		t.Fatalf("got %d events, want the error reported again after the window", got)
	}
}

func TestGroupedAttributesKeepTheirPrefix(t *testing.T) {
	logger, captured, _, _ := newTestLogger(t)

	logger.WithGroup("job").With(slog.String("id", "welcome-email:7")).Error("task failed",
		slog.Group("payload", slog.Int64("project_id", 7)),
	)

	attributes := captured.all()[0].Contexts["attributes"]
	if attributes["job.id"] != "welcome-email:7" || attributes["job.payload.project_id"] != "7" {
		t.Errorf("attributes = %v, want group-prefixed keys", attributes)
	}
}

func TestDifferentCausesOnOneRouteAreSeparateErrors(t *testing.T) {
	logger, captured, _, _ := newTestLogger(t)
	failWith := func(message string) {
		logger.Error("request failed", slog.String("route", "/api/v1/projects"),
			slog.String("error.code", "internal_error"), slog.String("error.message", message))
	}

	failWith("create project 17: ERROR: deadlock detected (SQLSTATE 40P01)")
	failWith("create project 18: ERROR: deadlock detected (SQLSTATE 40P01)")
	failWith("load project 3: no rows in result set")

	events := captured.all()
	if len(events) != 2 {
		t.Fatalf("got %d events, want one per cause: ids must not split an error", len(events))
	}
	if strings.Join(events[0].Fingerprint, "|") == strings.Join(events[1].Fingerprint, "|") {
		t.Fatalf("fingerprints are equal, want different causes kept apart: %v", events[0].Fingerprint)
	}
}

func TestPanicValueNamesTheError(t *testing.T) {
	logger, captured, _, _ := newTestLogger(t)
	panicAt := func(value string) {
		logger.Error("panic recovered", slog.String("event", "panic_recovered"),
			slog.String("route", "/api/v1/reports"), slog.String("panic", value),
			slog.String("error.stack", "goroutine 42 [running]:\n..."))
	}

	panicAt("runtime error: index out of range [5] with length 3")
	panicAt("assignment to entry in nil map")

	events := captured.all()
	if len(events) != 2 {
		t.Fatalf("got %d events, want one per panic cause", len(events))
	}
	if events[0].Message != "panic recovered: runtime error: index out of range [5] with length 3" {
		t.Errorf("Message = %q, want the panic value in the title", events[0].Message)
	}
}

func TestOnlyTheFirstLineOfAnErrorIdentifiesIt(t *testing.T) {
	logger, captured, _, _ := newTestLogger(t)
	for _, goroutine := range []string{"17", "93"} {
		logger.Error("asynq error", slog.String("error.message",
			"recovering from panic. See the stack trace below for details:\ngoroutine "+goroutine+" [running]:\nmain.go:0x1a5"))
	}
	if got := len(captured.all()); got != 1 {
		t.Fatalf("got %d events, want one: the stack below the first line varies", got)
	}
}

func TestAnOutageIsCappedPerHour(t *testing.T) {
	logger, captured, _, tracker := newTestLogger(t)
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	tracker.now = func() time.Time { return now }

	for route := range 100 {
		logger.Error("request failed", slog.String("route", "/api/v1/route-"+strings.Repeat("x", route)))
	}
	if got := len(captured.all()); got != maxEventsInHour {
		t.Fatalf("got %d events, want the hourly cap of %d", got, maxEventsInHour)
	}

	now = now.Add(budgetWindow)
	logger.Error("request failed", slog.String("route", "/api/v1/after-the-hour"))
	if got := len(captured.all()); got != maxEventsInHour+1 {
		t.Fatalf("got %d events, want reporting to resume after the hour", got)
	}
}

func TestPhoneNumbersAreMasked(t *testing.T) {
	logger, captured, _, _ := newTestLogger(t)
	logger.Error("task failed", slog.String("error.message", "sms to +7 (999) 123-45-67 failed"))

	if message := captured.all()[0].Message; strings.Contains(message, "123-45-67") || !strings.Contains(message, "[phone]") {
		t.Errorf("Message = %q, want the phone masked", message)
	}
}

func TestForgettingKeysKeepsTheOnesStillInTheirWindow(t *testing.T) {
	_, _, _, tracker := newTestLogger(t)
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	tracker.now = func() time.Time { return now }
	for index := range maxRememberedKey - 1 {
		tracker.lastSent[strings.Repeat("k", index+1)] = now.Add(-2 * repeatWindow)
	}
	tracker.lastSent["active"] = now.Add(-repeatWindow / 2)

	if !tracker.allow("new") {
		t.Fatal("a new key must be allowed")
	}
	if tracker.allow("active") {
		t.Fatal("a key still in its window must stay suppressed after old keys are forgotten")
	}
	if len(tracker.lastSent) != 2 {
		t.Fatalf("remembered %d keys, want only the active and the new one", len(tracker.lastSent))
	}
}

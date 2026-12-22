// Package errortracking reports error-level log records to Sentry. Errors are
// already logged once, with stable attributes, at the place that decides they
// need attention, so the log record is the event: modules never call Sentry.
package errortracking

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/yourorg/goapp/internal/platform/config"
)

// Set at build time: -ldflags "-X .../errortracking.release=<commit>".
var release = "dev"

// The free plan allows about 5,000 events a month. One error repeating must not
// spend it, and neither may an outage that breaks every route at once.
const (
	repeatWindow       = time.Minute
	budgetWindow       = time.Hour
	maxEventsInHour    = 60
	maxRememberedKey   = 1000
	flushTimeout       = 2 * time.Second
	maxFingerprintText = 200
)

// Together with the message and the error text these decide which records are
// the same error.
var fingerprintKeys = []string{"event", "route", "error.code", "task"}

var tagKeys = []string{"event", "route", "method", "status", "error.code", "error.kind", "task"}

// Where a record keeps the text of what went wrong, in order of preference.
var errorTextKeys = []string{"error.message", "error", "panic"}

var (
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	phonePattern = regexp.MustCompile(`\+\d[\d\s().\-]{7,}\d|\b\d{10,15}\b`)
	uuidPattern  = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	digitPattern = regexp.MustCompile(`\d+`)
)

type Tracker struct {
	hub     *sentry.Hub
	process string
	now     func() time.Time

	mu          sync.Mutex
	lastSent    map[string]time.Time
	budgetStart time.Time
	budgetSpent int
}

// New returns nil when no DSN is configured; a nil Tracker reports nothing.
func New(cfg config.ErrorTrackingConfig, environment, process string) (*Tracker, error) {
	if cfg.DSN == "" {
		return nil, nil
	}
	return newTracker(sentry.ClientOptions{
		Dsn:         cfg.DSN,
		Environment: environment,
		Release:     release,
	}, process)
}

func newTracker(options sentry.ClientOptions, process string) (*Tracker, error) {
	client, err := sentry.NewClient(options)
	if err != nil {
		return nil, fmt.Errorf("error tracking: %w", err)
	}
	return &Tracker{
		hub:      sentry.NewHub(client, sentry.NewScope()),
		process:  process,
		now:      time.Now,
		lastSent: make(map[string]time.Time),
	}, nil
}

// Handler passes every record to next unchanged and also reports error-level
// ones.
func (t *Tracker) Handler(next slog.Handler) slog.Handler {
	if t == nil {
		return next
	}
	return &handler{next: next, tracker: t}
}

func (t *Tracker) Flush() {
	if t == nil {
		return
	}
	t.hub.Flush(flushTimeout)
}

func (t *Tracker) report(record slog.Record, fields map[string]string) {
	errorText := ""
	for _, key := range errorTextKeys {
		if errorText = fields[key]; errorText != "" {
			break
		}
	}

	fingerprint := []string{record.Message}
	for _, key := range fingerprintKeys {
		fingerprint = append(fingerprint, fields[key])
	}
	fingerprint = append(fingerprint, fingerprintText(errorText))
	if !t.allow(strings.Join(fingerprint, "\x00")) {
		return
	}

	event := sentry.NewEvent()
	event.Level = sentry.LevelError
	event.Timestamp = record.Time
	event.Fingerprint = fingerprint
	event.Message = record.Message
	if errorText != "" {
		event.Message += ": " + redact(errorText)
	}
	event.Tags = map[string]string{"process": t.process}
	for _, key := range tagKeys {
		if value := fields[key]; value != "" {
			event.Tags[key] = redact(value)
		}
	}
	if userID := fields["user_id"]; userID != "" {
		event.User = sentry.User{ID: userID}
	}
	attributes := sentry.Context{}
	for key, value := range fields {
		attributes[key] = redact(value)
	}
	event.Contexts["attributes"] = attributes

	t.hub.CaptureEvent(event)
}

// A key is sent once per repeatWindow, and the process sends at most
// maxEventsInHour events in total.
func (t *Tracker) allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	if last, seen := t.lastSent[key]; seen && now.Sub(last) < repeatWindow {
		return false
	}
	if now.Sub(t.budgetStart) >= budgetWindow {
		t.budgetStart, t.budgetSpent = now, 0
	}
	if t.budgetSpent >= maxEventsInHour {
		return false
	}
	t.budgetSpent++

	if len(t.lastSent) >= maxRememberedKey {
		for remembered, last := range t.lastSent {
			if now.Sub(last) >= repeatWindow {
				delete(t.lastSent, remembered)
			}
		}
		if len(t.lastSent) >= maxRememberedKey {
			clear(t.lastSent)
		}
	}
	t.lastSent[key] = now
	return true
}

// The first line names the failure; ids, counts and positions in it vary
// between occurrences of the same error.
func fingerprintText(errorText string) string {
	line, _, _ := strings.Cut(errorText, "\n")
	line = uuidPattern.ReplaceAllString(redact(line), "<id>")
	line = digitPattern.ReplaceAllString(line, "0")
	if len(line) > maxFingerprintText {
		line = strings.ToValidUTF8(line[:maxFingerprintText], "")
	}
	return line
}

// Logs on the server keep the full text for diagnosis; only what leaves it is
// masked.
func redact(value string) string {
	value = emailPattern.ReplaceAllString(value, "[email]")
	return phonePattern.ReplaceAllString(value, "[phone]")
}

type scopedAttr struct {
	group string
	attr  slog.Attr
}

type handler struct {
	next    slog.Handler
	tracker *Tracker
	// Kept as given and flattened only for error records: loggers built with
	// With on every request would otherwise pay for it on every record.
	attrs []scopedAttr
	group string
}

func (h *handler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelError || h.next.Enabled(ctx, level)
}

func (h *handler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= slog.LevelError {
		fields := make(map[string]string, len(h.attrs)+record.NumAttrs())
		for _, scoped := range h.attrs {
			flatten(fields, scoped.group, scoped.attr)
		}
		record.Attrs(func(attr slog.Attr) bool {
			flatten(fields, h.group, attr)
			return true
		})
		h.tracker.report(record, fields)
	}
	if !h.next.Enabled(ctx, record.Level) {
		return nil
	}
	return h.next.Handle(ctx, record)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	scoped := make([]scopedAttr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(scoped, h.attrs)
	for _, attr := range attrs {
		scoped = append(scoped, scopedAttr{group: h.group, attr: attr})
	}
	return &handler{next: h.next.WithAttrs(attrs), tracker: h.tracker, attrs: scoped, group: h.group}
}

func (h *handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &handler{next: h.next.WithGroup(name), tracker: h.tracker, attrs: h.attrs, group: joinKey(h.group, name)}
}

func flatten(fields map[string]string, group string, attr slog.Attr) {
	value := attr.Value.Resolve()
	if value.Kind() == slog.KindGroup {
		for _, member := range value.Group() {
			flatten(fields, joinKey(group, attr.Key), member)
		}
		return
	}
	if attr.Key == "" {
		return
	}
	fields[joinKey(group, attr.Key)] = value.String()
}

func joinKey(group, key string) string {
	if group == "" {
		return key
	}
	if key == "" {
		return group
	}
	return group + "." + key
}

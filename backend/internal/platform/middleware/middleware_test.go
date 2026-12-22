package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecovererLogsPanicWithRequestContextAndStackTrace(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	router := gin.New()
	router.Use(RequestID(), RequestLogger(logger), Recoverer(logger))
	router.GET("/items/:id", func(c *gin.Context) {
		panic("test panic")
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/items/42", nil)
	request.Header.Set("X-Request-ID", "request-123")
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}

	entries := parseLogEntries(t, logs.String())
	if len(entries) != 2 {
		t.Fatalf("log entries = %d, want 2: %s", len(entries), logs.String())
	}

	panicLog := findEvent(t, entries, "panic_recovered")
	assertLogField(t, panicLog, "request_id", "request-123")
	assertLogField(t, panicLog, "method", http.MethodGet)
	assertLogField(t, panicLog, "route", "/items/:id")
	assertLogField(t, panicLog, "error.kind", "panic")
	stack, ok := panicLog["error.stack"].(string)
	if !ok || !strings.Contains(stack, "TestRecovererLogsPanicWithRequestContextAndStackTrace") {
		t.Fatalf("panic stack = %v, want test stack trace", panicLog["error.stack"])
	}

	accessLog := findEvent(t, entries, "http_request")
	assertLogField(t, accessLog, "status", float64(http.StatusInternalServerError))
}

func parseLogEntries(t *testing.T, output string) []map[string]any {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(output), "\n")
	entries := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("decode log entry %q: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func findEvent(t *testing.T, entries []map[string]any, event string) map[string]any {
	t.Helper()

	for _, entry := range entries {
		if entry["event"] == event {
			return entry
		}
	}
	t.Fatalf("event %q not found in logs: %#v", event, entries)
	return nil
}

func assertLogField(t *testing.T, entry map[string]any, field string, want any) {
	t.Helper()

	if got := entry[field]; got != want {
		t.Fatalf("%s = %v, want %v", field, got, want)
	}
}

func TestCORSLetsBrowsersUseSetupVersions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS([]string{"https://app.example.com"}))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	request.Header.Set("Origin", "https://app.example.com")
	router.ServeHTTP(recorder, request)

	if headers := recorder.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(headers, "If-Match") {
		t.Fatalf("allowed headers = %q, want If-Match among them", headers)
	}
	if exposed := recorder.Header().Get("Access-Control-Expose-Headers"); exposed != "ETag" {
		t.Fatalf("exposed headers = %q, want ETag", exposed)
	}
}

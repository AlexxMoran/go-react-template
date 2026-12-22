package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
)

func TestLimitCapsAtMaximum(t *testing.T) {
	c, _ := testContext("/items?limit=1000")

	limit := Limit(c)

	if limit != maxLimit {
		t.Fatalf("limit = %d, want maxLimit %d", limit, maxLimit)
	}
}

func TestPathInt64ParsesRouteParameter(t *testing.T) {
	c, _ := testContext("/cars/42")
	c.Params = gin.Params{{Key: "carId", Value: "42"}}

	id, err := PathInt64(c, "carId", "Invalid car id")
	if err != nil || id != 42 {
		t.Fatalf("PathInt64() = %d, %v; want 42, nil", id, err)
	}
}

func TestPathInt64ReturnsControlledErrorForInvalidValue(t *testing.T) {
	c, _ := testContext("/cars/nope")
	c.Params = gin.Params{{Key: "carId", Value: "nope"}}

	_, err := PathInt64(c, "carId", "Invalid car id")
	appErr, ok := apperror.As(err)
	if !ok || appErr.MessageKey != "invalid_id" {
		t.Fatalf("error = %v, want invalid_id application error", err)
	}
}

func TestWriteErrorUsesStandardEnvelope(t *testing.T) {
	c, rec := testContext("/items")

	WriteError(c, slog.Default(), apperror.Validation("Validation failed", map[string]string{
		"title": "is required",
	}))

	if c.Writer.Status() != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", c.Writer.Status())
	}

	var body struct {
		Error struct {
			Message    string            `json:"message"`
			MessageKey string            `json:"message_key"`
			Fields     map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.MessageKey != "validation_error" || body.Error.Fields["title"] != "is required" {
		t.Fatalf("error body = %+v, want validation envelope", body.Error)
	}
}

func TestWriteErrorLogsUnexpectedErrorWithRequestContext(t *testing.T) {
	c, _ := testContext("/items")
	SetRequestID(c, "request-123")

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	SetRequestLogger(c, logger)

	WriteError(c, logger, errors.New("database unavailable"))

	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("decode log: %v", err)
	}
	if entry["event"] != "request_failed" || entry["request_id"] != "request-123" {
		t.Fatalf("log entry = %#v, want request failure with request id", entry)
	}
	if entry["route"] != "/items" || entry["error.code"] != "internal_error" {
		t.Fatalf("log entry = %#v, want route and error code", entry)
	}
	if entry["error.message"] != "database unavailable" {
		t.Fatalf("log entry = %#v, want technical error message", entry)
	}
}

func TestWriteErrorLevelDependsOnWhyTheRequestFailed(t *testing.T) {
	tests := []struct {
		name      string
		cancel    func(ctx context.Context) (context.Context, context.CancelFunc)
		wantLevel string
	}{
		{"client went away", func(ctx context.Context) (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(ctx)
			cancel()
			return ctx, cancel
		}, "WARN"},
		{"request ran out of time", func(ctx context.Context) (context.Context, context.CancelFunc) {
			return context.WithTimeout(ctx, -time.Second)
		}, "ERROR"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := testContext("/items")
			ctx, cancel := tc.cancel(c.Request.Context())
			defer cancel()
			c.Request = c.Request.WithContext(ctx)

			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			WriteError(c, logger, ctx.Err())

			var entry map[string]any
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("decode log: %v", err)
			}
			if entry["level"] != tc.wantLevel {
				t.Fatalf("level = %v, want %s", entry["level"], tc.wantLevel)
			}
		})
	}
}

func testContext(target string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	return c, rec
}

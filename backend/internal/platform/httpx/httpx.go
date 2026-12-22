package httpx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
)

const (
	defaultLimit = 10
	maxLimit     = 100

	requestIDKey = "request_id"
	loggerKey    = "request_logger"
)

func SetRequestID(c *gin.Context, id string) {
	c.Set(requestIDKey, id)
}

func RequestID(c *gin.Context) string {
	return c.GetString(requestIDKey)
}

func SetRequestLogger(c *gin.Context, logger *slog.Logger) {
	if logger == nil {
		return
	}
	c.Set(loggerKey, logger.With(slog.String("request_id", RequestID(c))))
}

func Logger(c *gin.Context, fallback *slog.Logger) *slog.Logger {
	if logger, ok := c.Get(loggerKey); ok {
		if scoped, ok := logger.(*slog.Logger); ok {
			return scoped
		}
	}
	if fallback == nil {
		return nil
	}
	return fallback.With(slog.String("request_id", RequestID(c)))
}

func RequestAttrs(c *gin.Context) []slog.Attr {
	attrs := []slog.Attr{
		slog.String("method", c.Request.Method),
		slog.String("route", Route(c)),
	}
	if actor, ok := authz.ActorFrom(c.Request.Context()); ok {
		attrs = append(attrs, slog.Int64("user_id", actor.ID))
	}
	return attrs
}

func Route(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return c.Request.URL.Path
}

type Validator interface {
	Valid(ctx context.Context) map[string]string
}

type DataResponse[T any] struct {
	Data T `json:"data"`
}

type CursorPage[T any] struct {
	Data       []T    `json:"data"`
	NextCursor string `json:"next_cursor,omitempty"`
	TotalCount int64  `json:"total_count"`
}

func Data[T any](c *gin.Context, status int, data T) {
	JSON(c, status, DataResponse[T]{Data: data})
}

func JSON(c *gin.Context, status int, v any) {
	c.JSON(status, v)
}

// DecodeOptional treats a request without a body as the zero value, whether the
// client sent no length or a chunked empty stream; malformed JSON still fails.
func DecodeOptional[T any](c *gin.Context) (T, error) {
	var v T
	if err := c.ShouldBindJSON(&v); err != nil && !errors.Is(err, io.EOF) {
		return v, apperror.BadRequest("invalid_body", "Request body is not valid JSON")
	}
	return v, nil
}

func Decode[T any](c *gin.Context) (T, error) {
	var v T
	if err := c.ShouldBindJSON(&v); err != nil {
		return v, apperror.BadRequest("invalid_body", "Request body is not valid JSON")
	}
	return v, nil
}

func DecodeValid[T Validator](c *gin.Context) (T, error) {
	v, err := Decode[T](c)
	if err != nil {
		return v, err
	}
	if problems := v.Valid(c.Request.Context()); len(problems) > 0 {
		return v, apperror.Validation("Validation failed", problems)
	}
	return v, nil
}

func PathInt64(c *gin.Context, name, invalidMessage string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		return 0, apperror.BadRequest("invalid_id", invalidMessage)
	}
	return id, nil
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Details    map[string]any    `json:"details,omitempty"`
	Message    string            `json:"message"`
	MessageKey string            `json:"message_key"`
	Fields     map[string]string `json:"fields,omitempty"`
}

func WriteError(c *gin.Context, logger *slog.Logger, err error) {
	appErr, ok := apperror.As(err)
	if !ok {
		appErr = apperror.Internal(err)
	}
	logFailure(c, logger, appErr)
	JSON(c, appErr.Status, errorEnvelope{Error: bodyOf(appErr)})
}

func logFailure(c *gin.Context, logger *slog.Logger, appErr *apperror.Error) {
	if appErr.Status >= http.StatusInternalServerError && logger != nil {
		attrs := append(RequestAttrs(c),
			slog.String("event", "request_failed"),
			slog.Int("status", appErr.Status),
			slog.String("error.code", appErr.MessageKey),
			slog.String("error.kind", errorKind(appErr.Err)),
		)
		if appErr.Err != nil {
			attrs = append(attrs, slog.String("error.message", appErr.Err.Error()))
		}
		Logger(c, logger).LogAttrs(c.Request.Context(), failureLevel(c), "request failed", attrs...)
	}
}

func bodyOf(appErr *apperror.Error) errorBody {
	return errorBody{
		Message:    appErr.Message,
		MessageKey: appErr.MessageKey,
		Fields:     appErr.Fields,
		Details:    appErr.Details,
	}
}

// A request whose client went away fails on its cancelled context, and nothing
// is broken; a request that ran out of time is still an error.
func failureLevel(c *gin.Context) slog.Level {
	if errors.Is(c.Request.Context().Err(), context.Canceled) {
		return slog.LevelWarn
	}
	return slog.LevelError
}

func errorKind(err error) string {
	if err == nil {
		return "internal"
	}
	return reflect.TypeOf(err).String()
}

func Limit(c *gin.Context) int {
	limit := atoiDefault(c.Query("limit"), defaultLimit)
	if limit <= 0 {
		return defaultLimit
	}
	return min(limit, maxLimit)
}

func atoiDefault(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}

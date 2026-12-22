package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
)

// Event is one server-sent event. Data is encoded as JSON.
type Event struct {
	Name string
	Data any
	// err is the failure behind an error event, kept so Stream can report it.
	err *apperror.Error
}

// StreamError turns a failure that happens after the stream has started into
// an "error" event carrying the same body WriteError would have rendered.
// Stream sends it itself for an error the producer returns.
func StreamError(err error) Event {
	appErr, ok := apperror.As(err)
	if !ok {
		appErr = apperror.Internal(err)
	}
	return Event{Name: "error", Data: bodyOf(appErr), err: appErr}
}

// Send hands one event to the stream. It returns false once the client has
// left; the producer then stops and returns.
type Send func(Event) bool

// Produce generates a stream's events. It runs in its own goroutine with the
// request's context, which ends when the client leaves or the stream times
// out. An error it returns, if the client is still there, is sent as an
// "error" event.
type Produce func(ctx context.Context, send Send) error

// Stream writes what produce sends as server-sent events until produce
// returns or the client leaves, and must be the only writer of the response.
// The server's write deadline is moved to maxDuration from now, so a stream
// can outlive HTTP_WRITE_TIMEOUT; routes that stream are registered on the
// stream group, whose request timeout is maxDuration as well.
func Stream(c *gin.Context, keepAlive, maxDuration time.Duration, produce Produce) error {
	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	controller := http.NewResponseController(c.Writer)
	if err := controller.SetWriteDeadline(time.Now().Add(maxDuration)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	flush := func() error {
		if err := controller.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		return nil
	}
	if err := flush(); err != nil {
		return err
	}

	// The producer gets the context itself, never the gin.Context: Gin reuses
	// that object for another request once the handler returns.
	ctx := c.Request.Context()
	events := make(chan Event)
	send := func(event Event) bool {
		select {
		case events <- event:
			return true
		case <-ctx.Done():
			return false
		}
	}
	go func() {
		defer close(events)
		if err := produce(ctx, send); err != nil && ctx.Err() == nil {
			send(StreamError(err))
		}
	}()

	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if _, err := fmt.Fprint(c.Writer, ": keep-alive\n\n"); err != nil {
				return err
			}
		case event, open := <-events:
			if !open {
				return nil
			}
			if event.err != nil {
				logFailure(c, Logger(c, nil), event.err)
			}
			data, err := json.Marshal(event.Data)
			if err != nil {
				return fmt.Errorf("encode event %q: %w", event.Name, err)
			}
			if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event.Name, data); err != nil {
				return err
			}
		}
		if err := flush(); err != nil {
			return err
		}
	}
}

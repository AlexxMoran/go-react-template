package httpx

import (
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
func StreamError(err error) Event {
	appErr, ok := apperror.As(err)
	if !ok {
		appErr = apperror.Internal(err)
	}
	return Event{Name: "error", Data: bodyOf(appErr), err: appErr}
}

// Stream writes events as server-sent events until the channel closes or the
// client leaves. It must be the only writer of the response. The server's
// write deadline is moved to maxDuration from now, so a stream can outlive
// HTTP_WRITE_TIMEOUT; routes that stream are registered on the stream group,
// whose request timeout is maxDuration as well.
func Stream(c *gin.Context, keepAlive, maxDuration time.Duration, events <-chan Event) error {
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

	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	done := c.Request.Context().Done()
	for {
		select {
		case <-done:
			return c.Request.Context().Err()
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

package httpx

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/apperror"
)

func TestStreamWritesEventsInOrderAndFlushes(t *testing.T) {
	c, rec := testContext("/stream")

	err := Stream(c, time.Minute, time.Minute, func(_ context.Context, send Send) error {
		send(Event{Name: "a", Data: map[string]int{"x": 1}})
		send(Event{Name: "b", Data: map[string]int{"x": 2}})
		return nil
	})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}

	want := "event: a\ndata: {\"x\":1}\n\nevent: b\ndata: {\"x\":2}\n\n"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}
	if !rec.Flushed {
		t.Fatal("events were not flushed")
	}
	for header, want := range map[string]string{
		"Content-Type":      "text/event-stream",
		"Cache-Control":     "no-cache",
		"X-Accel-Buffering": "no",
	} {
		if got := rec.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

func TestStreamSendsKeepAliveWhileIdle(t *testing.T) {
	c, rec := testContext("/stream")

	err := Stream(c, 10*time.Millisecond, time.Minute, func(context.Context, Send) error {
		time.Sleep(35 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}

	if got := strings.Count(rec.Body.String(), ": keep-alive\n\n"); got < 2 {
		t.Fatalf("keep-alive comments = %d, want at least 2 (body %q)", got, rec.Body.String())
	}
}

func TestStreamStopsProducerWhenClientLeaves(t *testing.T) {
	c, _ := testContext("/stream")
	ctx, cancel := context.WithCancel(context.Background())
	c.Request = c.Request.WithContext(ctx)

	producerDone := make(chan struct{})
	streamDone := make(chan error, 1)
	go func() {
		streamDone <- Stream(c, time.Minute, time.Minute, func(_ context.Context, send Send) error {
			defer close(producerDone)
			for send(Event{Name: "tick", Data: 1}) {
				time.Sleep(time.Millisecond)
			}
			return errors.New("client left")
		})
	}()
	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case err := <-streamDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Stream() error = %v, want context.Canceled", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Stream() kept running after the client left")
	}
	select {
	case <-producerDone:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("the producer kept running after the client left")
	}
}

func TestStreamSendsProducerFailureAsErrorEvent(t *testing.T) {
	c, rec := testContext("/stream")

	err := Stream(c, time.Minute, time.Minute, func(_ context.Context, send Send) error {
		send(Event{Name: "chunk", Data: "partial"})
		return apperror.NotFound("not_found", "Nothing here")
	})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}

	want := "event: chunk\ndata: \"partial\"\n\nevent: error\ndata: {\"message\":\"Nothing here\",\"message_key\":\"not_found\"}\n\n"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}
}

func TestStreamErrorRendersErrorBody(t *testing.T) {
	event := StreamError(apperror.NotFound("not_found", "Nothing here"))

	if event.Name != "error" {
		t.Fatalf("Name = %q, want error", event.Name)
	}
	body, ok := event.Data.(errorBody)
	if !ok || body.MessageKey != "not_found" || body.Message != "Nothing here" {
		t.Fatalf("Data = %#v, want the error body with message_key not_found", event.Data)
	}
}

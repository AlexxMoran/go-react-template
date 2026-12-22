package mail

import (
	"context"
	"net"
	"net/textproto"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/platform/config"
)

func listen(t *testing.T) net.Listener {
	t.Helper()
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func mailerFor(t *testing.T, listener net.Listener, timeout time.Duration) *SMTPMailer {
	t.Helper()
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	portNumber, _ := strconv.Atoi(port)
	return &SMTPMailer{
		cfg:     config.MailConfig{From: "no-reply@app.example.com", SMTP: config.SMTPConfig{Host: host, Port: portNumber}},
		timeout: timeout,
	}
}

// Answers just enough SMTP to accept one message, without STARTTLS or AUTH.
// hangUpAfterData drops the connection once the message is accepted.
func serveOneMessage(listener net.Listener, received chan<- string, hangUpAfterData bool) {
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	text := textproto.NewConn(conn)
	_ = text.PrintfLine("220 fake ESMTP")
	for {
		line, err := text.ReadLine()
		if err != nil {
			return
		}
		verb, _, _ := strings.Cut(strings.ToUpper(line), " ")
		switch verb {
		case "EHLO", "MAIL", "RCPT":
			_ = text.PrintfLine("250 OK")
		case "DATA":
			_ = text.PrintfLine("354 go ahead")
			body, err := text.ReadDotBytes()
			if err != nil {
				return
			}
			_ = text.PrintfLine("250 queued")
			received <- string(body)
			if hangUpAfterData {
				return
			}
		case "QUIT":
			_ = text.PrintfLine("221 bye")
			return
		default:
			_ = text.PrintfLine("502 not implemented")
		}
	}
}

func TestSMTPMailerDeliversTheMessage(t *testing.T) {
	listener := listen(t)
	received := make(chan string, 1)
	go serveOneMessage(listener, received, false)

	err := mailerFor(t, listener, 5*time.Second).Send(context.Background(),
		Message{To: []string{"client@example.com"}, Subject: "Тема", Text: "body"})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	select {
	case body := <-received:
		if !strings.Contains(body, "To: client@example.com") || !strings.HasSuffix(strings.TrimSpace(body), "body") {
			t.Fatalf("received message = %q", body)
		}
	case <-time.After(time.Second):
		t.Fatal("server received no message")
	}
}

func TestSMTPMailerSucceedsWhenTheConnectionDropsAfterTheMessageIsAccepted(t *testing.T) {
	listener := listen(t)
	received := make(chan string, 1)
	go serveOneMessage(listener, received, true)

	err := mailerFor(t, listener, 5*time.Second).Send(context.Background(),
		Message{To: []string{"client@example.com"}, Subject: "s", Text: "body"})
	if err != nil {
		t.Fatalf("Send() error = %v, want success: a retry would send the email twice", err)
	}
	select {
	case <-received:
	case <-time.After(time.Second):
		t.Fatal("server received no message")
	}
}

func TestSMTPMailerGivesUpOnAServerThatStopsAnswering(t *testing.T) {
	listener := listen(t)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		// Accepts the connection and never greets.
		t.Cleanup(func() { _ = conn.Close() })
	}()

	started := time.Now()
	err := mailerFor(t, listener, 200*time.Millisecond).Send(context.Background(),
		Message{To: []string{"client@example.com"}, Subject: "s", Text: "b"})
	if err == nil {
		t.Fatal("Send() succeeded against a silent server")
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("Send() returned after %v, want about the 200ms timeout", elapsed)
	}
}

func TestSMTPMailerStopsWhenTheCallerCancels(t *testing.T) {
	listener := listen(t)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		t.Cleanup(func() { _ = conn.Close() })
	}()

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	started := time.Now()
	err := mailerFor(t, listener, time.Minute).Send(ctx,
		Message{To: []string{"client@example.com"}, Subject: "s", Text: "b"})
	if err == nil {
		t.Fatal("Send() succeeded after cancellation")
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("Send() returned after %v, want shortly after cancellation", elapsed)
	}
}

package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"github.com/yourorg/goapp/internal/platform/config"
)

type Message struct {
	To      []string
	Subject string
	Text    string
	HTML    string
}

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

func New(cfg config.MailConfig, logger *slog.Logger) Mailer {
	if cfg.Driver == config.MailDriverSMTP {
		return &SMTPMailer{cfg: cfg, timeout: sendTimeout}
	}
	return &LogMailer{from: cfg.From, logger: logger}
}

type LogMailer struct {
	from   string
	logger *slog.Logger
}

func (m *LogMailer) Send(_ context.Context, msg Message) error {
	m.logger.Info("email (not sent: log driver)",
		slog.String("from", m.from),
		slog.String("to", strings.Join(msg.To, ", ")),
		slog.String("subject", msg.Subject),
		slog.String("body", msg.Text),
	)
	return nil
}

// net/smtp sets no deadline of its own: a server that accepts the connection
// and stops answering would hold a worker slot for as long as the job lives.
const sendTimeout = 30 * time.Second

type SMTPMailer struct {
	cfg     config.MailConfig
	timeout time.Duration
}

func (m *SMTPMailer) Send(ctx context.Context, msg Message) error {
	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	if err := m.send(ctx, msg); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

func (m *SMTPMailer) send(ctx context.Context, msg Message) error {
	host := m.cfg.SMTP.Host
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(m.cfg.SMTP.Port)))
	if err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if m.cfg.SMTP.Username != "" {
		if ok, _ := client.Extension("AUTH"); !ok {
			return errors.New("server does not support AUTH")
		}
		if err := client.Auth(smtp.PlainAuth("", m.cfg.SMTP.Username, m.cfg.SMTP.Password, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(m.cfg.From); err != nil {
		return err
	}
	for _, recipient := range msg.To {
		if err := client.Rcpt(recipient); err != nil {
			return err
		}
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := data.Write(m.build(msg)); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func (m *SMTPMailer) build(msg Message) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", m.cfg.From)
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(msg.To, ", "))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", msg.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	if msg.HTML == "" {
		b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
		b.WriteString("\r\n")
		b.WriteString(msg.Text)
		return []byte(b.String())
	}

	var body strings.Builder
	parts := multipart.NewWriter(&body)
	writePart(parts, "text/plain", msg.Text)
	writePart(parts, "text/html", msg.HTML)
	_ = parts.Close()
	fmt.Fprintf(&b, "Content-Type: %s\r\n", mime.FormatMediaType("multipart/alternative", map[string]string{"boundary": parts.Boundary()}))
	b.WriteString("\r\n")
	b.WriteString(body.String())
	return []byte(b.String())
}

func writePart(parts *multipart.Writer, contentType, content string) {
	part, _ := parts.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType + "; charset=\"utf-8\""},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	encoder := quotedprintable.NewWriter(part)
	_, _ = encoder.Write([]byte(content))
	_ = encoder.Close()
}

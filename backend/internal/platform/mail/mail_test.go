package mail

import (
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

func TestBuildCarriesTextAndHTMLAsAlternatives(t *testing.T) {
	text := "Здравствуйте!\n\nСсылка: https://app.example.com/profile\n"
	html := "<p>Здравствуйте!</p>" + strings.Repeat("<p>длинная строка без переносов</p>", 60)
	raw := (&SMTPMailer{}).build(Message{To: []string{"owner@example.com"}, Subject: "Тема", Text: text, HTML: html})

	message, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("Content-Type = %q (err %v), want multipart/alternative", message.Header.Get("Content-Type"), err)
	}
	for _, line := range strings.Split(string(raw), "\r\n") {
		if len(line) > 998 {
			t.Fatalf("line of %d characters, want at most 998", len(line))
		}
	}

	reader := multipart.NewReader(message.Body, params["boundary"])
	for _, want := range []struct{ contentType, content string }{
		{`text/plain; charset="utf-8"`, text},
		{`text/html; charset="utf-8"`, html},
	} {
		part, err := reader.NextRawPart()
		if err != nil {
			t.Fatalf("next part: %v", err)
		}
		if got := part.Header.Get("Content-Type"); got != want.contentType {
			t.Fatalf("part Content-Type = %q, want %q", got, want.contentType)
		}
		decoded, err := io.ReadAll(quotedprintable.NewReader(part))
		// Email canonicalizes line breaks to CRLF on the wire.
		if err != nil || strings.ReplaceAll(string(decoded), "\r\n", "\n") != want.content {
			t.Fatalf("part content = %q (err %v), want %q", decoded, err, want.content)
		}
	}
	if _, err := reader.NextPart(); err != io.EOF {
		t.Fatalf("want exactly two parts, next part err = %v", err)
	}
}

func TestBuildEncodesTheSubject(t *testing.T) {
	mailer := &SMTPMailer{}
	tests := []struct {
		name    string
		subject string
	}{
		{name: "ascii", subject: "Welcome to the app"},
		{name: "cyrillic", subject: "Новая заявка в «Северный гараж»"},
		{name: "header injection", subject: "X\r\nBcc: victim@example.com\r\n\r\n<b>phish</b>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			message := string(mailer.build(Message{To: []string{"owner@example.com"}, Subject: tc.subject, Text: "body"}))
			headers, body, found := strings.Cut(message, "\r\n\r\n")
			if !found || body != "body" {
				t.Fatalf("message = %q, want headers, a blank line and the body", message)
			}
			var subject string
			for _, line := range strings.Split(headers, "\r\n") {
				if strings.HasPrefix(line, "Bcc:") {
					t.Fatalf("headers = %q, want no injected header", headers)
				}
				if value, ok := strings.CutPrefix(line, "Subject: "); ok {
					subject = value
				}
			}
			for _, r := range subject {
				if r > '~' {
					t.Fatalf("Subject = %q, want plain ASCII on the wire", subject)
				}
			}
			decoded, err := new(mime.WordDecoder).DecodeHeader(subject)
			if err != nil || decoded != tc.subject {
				t.Fatalf("decoded Subject = %q (err %v), want %q", decoded, err, tc.subject)
			}
		})
	}
}

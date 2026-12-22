package notifications

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yourorg/goapp/internal/platform/mail"
)

func TestAccountEmailsRenderInRecipientLocale(t *testing.T) {
	const resetURL = "https://example.test/reset#token=abc"
	for _, tc := range []struct {
		name        string
		render      func(locale string) (mail.Message, error)
		wantSubject map[string]string
		wantText    map[string][]string
	}{
		{
			name:        "welcome",
			render:      func(locale string) (mail.Message, error) { return renderWelcome("Ada", "ada@example.com", locale) },
			wantSubject: map[string]string{"ru": "Добро пожаловать в goapp", "en": "Welcome to goapp"},
			wantText:    map[string][]string{"ru": {"Здравствуйте, Ada!"}, "en": {"Hi Ada,"}},
		},
		{
			name: "password reset",
			render: func(locale string) (mail.Message, error) {
				return renderPasswordReset("ada@example.com", resetURL, locale)
			},
			wantSubject: map[string]string{"ru": "Сброс пароля goapp", "en": "Reset your goapp password"},
			wantText:    map[string][]string{"ru": {"30 минут", resetURL}, "en": {"30 minutes", resetURL}},
		},
		{
			name:        "password changed",
			render:      func(locale string) (mail.Message, error) { return renderPasswordChanged("ada@example.com", locale) },
			wantSubject: map[string]string{"ru": "Пароль goapp изменён", "en": "Your goapp password was changed"},
			wantText:    map[string][]string{"ru": {"сеансы завершены"}, "en": {"sessions were signed out"}},
		},
	} {
		for _, locale := range []string{"ru", "en"} {
			t.Run(tc.name+"/"+locale, func(t *testing.T) {
				message := mustRenderAccount(t, tc.render, locale)
				if len(message.To) != 1 || message.To[0] != "ada@example.com" {
					t.Fatalf("To = %v, want the recipient", message.To)
				}
				if message.Subject != tc.wantSubject[locale] {
					t.Fatalf("Subject = %q, want %q", message.Subject, tc.wantSubject[locale])
				}
				for _, part := range tc.wantText[locale] {
					if !strings.Contains(message.Text, part) {
						t.Fatalf("Text = %q, want it to contain %q", message.Text, part)
					}
				}
			})
		}
		t.Run(tc.name+"/unknown locale falls back to English", func(t *testing.T) {
			if got := mustRenderAccount(t, tc.render, "de").Subject; got != tc.wantSubject["en"] {
				t.Fatalf("Subject = %q, want the English one", got)
			}
		})
	}
}

func TestWelcomeWithoutFirstNameStillGreets(t *testing.T) {
	if text := mustRenderAccount(t, func(locale string) (mail.Message, error) { return renderWelcome("", "ada@example.com", locale) }, "ru").Text; !strings.HasPrefix(text, "Здравствуйте!") {
		t.Fatalf("Text = %q, want a greeting without a name", text)
	}
	if text := mustRenderAccount(t, func(locale string) (mail.Message, error) { return renderWelcome("", "ada@example.com", locale) }, "en").Text; !strings.HasPrefix(text, "Hi there,") {
		t.Fatalf("Text = %q, want a greeting without a name", text)
	}
}

func TestPasswordResetLinkIsAButtonAndAPlainLink(t *testing.T) {
	const resetURL = "https://example.test/reset#token=abc"
	message, err := renderPasswordReset("ada@example.com", resetURL, "ru")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(message.HTML, `<a href="`+resetURL+`"`) || !strings.Contains(message.HTML, "Сбросить пароль</a>") {
		t.Fatalf("HTML = %q, want a reset button", message.HTML)
	}
	if !strings.Contains(message.Text, "Сбросить пароль:\n"+resetURL+"\n") {
		t.Fatalf("Text = %q, want the label and the full link", message.Text)
	}
}

func TestEveryEmailExistsInEveryLocale(t *testing.T) {
	want := []string{"password_changed", "password_reset", "welcome"}
	for _, locale := range []string{localeRussian, localeEnglish} {
		if got := slices.Sorted(maps.Keys(templates.content[locale])); !slices.Equal(got, want) {
			t.Errorf("%s templates = %v, want %v", locale, got, want)
		}
	}
}

func TestLoadTemplatesRejectsAMissingTranslation(t *testing.T) {
	files := fstest.MapFS{}
	for _, name := range []string{"templates/layout.html", "templates/layout.txt", "templates/ru/common.tmpl", "templates/en/common.tmpl"} {
		files[name] = &fstest.MapFile{Data: []byte("")}
	}
	files["templates/ru/welcome.tmpl"] = &fstest.MapFile{Data: []byte(`{{define "subject"}}x{{end}}{{define "body"}}x{{end}}`)}
	if _, err := loadTemplates(files); err == nil || !strings.Contains(err.Error(), "welcome") {
		t.Fatalf("err = %v, want the missing English welcome named", err)
	}
}

func mustRenderAccount(t *testing.T, render func(locale string) (mail.Message, error), locale string) mail.Message {
	t.Helper()
	message, err := render(locale)
	if err != nil {
		t.Fatalf("render %s: %v", locale, err)
	}
	return message
}

package notifications

import (
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"maps"
	"slices"
	"strings"
	texttemplate "text/template"

	"github.com/yourorg/goapp/internal/platform/mail"
)

const (
	localeRussian = "ru"
	localeEnglish = "en"
)

//go:embed templates
var templateFiles embed.FS

// Loading at start-up turns a broken or missing template into a failed worker
// start and a failed test instead of an email that cannot be sent.
var templates = mustLoadTemplates(templateFiles)

type emailTemplates struct {
	// content holds each email's subject, body, action and outro blocks by
	// locale and name, such as "password_reset".
	content map[string]map[string]*texttemplate.Template
	html    *htmltemplate.Template
	text    *texttemplate.Template
}

func mustLoadTemplates(files fs.FS) emailTemplates {
	loaded, err := loadTemplates(files)
	if err != nil {
		panic(fmt.Sprintf("load email templates: %v", err))
	}
	return loaded
}

func loadTemplates(files fs.FS) (emailTemplates, error) {
	html, err := htmltemplate.ParseFS(files, "templates/layout.html")
	if err != nil {
		return emailTemplates{}, err
	}
	text, err := texttemplate.ParseFS(files, "templates/layout.txt")
	if err != nil {
		return emailTemplates{}, err
	}
	loaded := emailTemplates{content: map[string]map[string]*texttemplate.Template{}, html: html, text: text}
	for _, locale := range []string{localeRussian, localeEnglish} {
		emails, err := loadLocale(files, locale)
		if err != nil {
			return emailTemplates{}, err
		}
		loaded.content[locale] = emails
	}
	russian := slices.Sorted(maps.Keys(loaded.content[localeRussian]))
	english := slices.Sorted(maps.Keys(loaded.content[localeEnglish]))
	if !slices.Equal(russian, english) {
		return emailTemplates{}, fmt.Errorf("locales differ: ru has %v, en has %v", russian, english)
	}
	return loaded, nil
}

func loadLocale(files fs.FS, locale string) (map[string]*texttemplate.Template, error) {
	root := "templates/" + locale
	common := root + "/common.tmpl"
	emails := map[string]*texttemplate.Template{}
	err := fs.WalkDir(files, root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path == common {
			return err
		}
		blocks, err := texttemplate.ParseFS(files, common, path)
		if err != nil {
			return err
		}
		if blocks.Lookup("subject") == nil || blocks.Lookup("body") == nil {
			return fmt.Errorf("%s: want subject and body blocks", path)
		}
		emails[strings.TrimSuffix(strings.TrimPrefix(path, root+"/"), ".tmpl")] = blocks
		return nil
	})
	return emails, err
}

type emailRequest struct {
	Template  string
	Locale    string
	To        string
	FirstName string
	// ActionURL becomes a button in HTML and a labelled link in text.
	ActionURL string
	Data      any
}

type emailLayout struct {
	Locale   string
	Subject  string
	Greeting string
	Body     [][]string
	Action   *emailAction
	Outro    [][]string
}

type emailAction struct {
	Label string
	URL   string
}

// Both versions are built from the same paragraphs, and only layout.html
// handles markup, so data is escaped exactly once.
func renderEmail(request emailRequest) (mail.Message, error) {
	locale := localeEnglish
	if request.Locale == localeRussian {
		locale = localeRussian
	}
	blocks, ok := templates.content[locale][request.Template]
	if !ok {
		return mail.Message{}, fmt.Errorf("no %s email template %q", locale, request.Template)
	}

	var err error
	render := func(name string, data any) string {
		if err != nil || blocks.Lookup(name) == nil {
			return ""
		}
		var out strings.Builder
		err = blocks.ExecuteTemplate(&out, name, data)
		return strings.TrimSpace(out.String())
	}
	layout := emailLayout{
		Locale:   locale,
		Subject:  strings.Join(strings.Fields(render("subject", request.Data)), " "),
		Greeting: render("greeting", request.FirstName),
		Body:     paragraphs(render("body", request.Data)),
		Outro:    paragraphs(render("outro", request.Data)),
	}
	if request.ActionURL != "" {
		layout.Action = &emailAction{Label: render("action", request.Data), URL: request.ActionURL}
	}
	if err != nil {
		return mail.Message{}, fmt.Errorf("render %s email %q: %w", locale, request.Template, err)
	}
	if layout.Action != nil && layout.Action.Label == "" {
		return mail.Message{}, fmt.Errorf("%s email %q has a link but no action label", locale, request.Template)
	}

	var text, html strings.Builder
	if err := templates.text.Execute(&text, layout); err != nil {
		return mail.Message{}, err
	}
	if err := templates.html.Execute(&html, layout); err != nil {
		return mail.Message{}, err
	}
	return mail.Message{To: []string{request.To}, Subject: layout.Subject, Text: text.String(), HTML: html.String()}, nil
}

// paragraphs splits rendered text on blank lines. Lines are trimmed, so
// templates can be indented and conditional blocks leave no stray gaps.
func paragraphs(text string) [][]string {
	var result [][]string
	var current []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			current = append(current, line)
			continue
		}
		if len(current) > 0 {
			result = append(result, current)
			current = nil
		}
	}
	if len(current) > 0 {
		result = append(result, current)
	}
	return result
}

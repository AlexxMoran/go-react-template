package notifications

import "github.com/yourorg/goapp/internal/platform/mail"

func renderWelcome(firstName, email, locale string) (mail.Message, error) {
	return renderEmail(emailRequest{Template: "welcome", Locale: locale, To: email, FirstName: firstName})
}

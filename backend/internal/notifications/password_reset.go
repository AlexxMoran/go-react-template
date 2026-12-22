package notifications

import "github.com/yourorg/goapp/internal/platform/mail"

func renderPasswordReset(email, resetURL, locale string) (mail.Message, error) {
	return renderEmail(emailRequest{Template: "password_reset", Locale: locale, To: email, ActionURL: resetURL})
}

func renderPasswordChanged(email, locale string) (mail.Message, error) {
	return renderEmail(emailRequest{Template: "password_changed", Locale: locale, To: email})
}

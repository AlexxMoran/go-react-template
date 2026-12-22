package usecase

import (
	"regexp"
	"strings"

	"github.com/yourorg/goapp/internal/apperror"
)

const (
	minPasswordCharacters = 8
	maxPasswordCharacters = 32
)

var passwordCharacters = regexp.MustCompile(`^[!-~]*$`)

const (
	defaultLocale = "en"
	localeRussian = "ru"
	localeEnglish = "en"
)

func validateRegister(command RegisterCommand) error {
	if command.Locale != "" {
		if err := validateLocale(command.Locale); err != nil {
			return err
		}
	}
	problems := map[string]string{}
	if !looksLikeEmail(command.Email) {
		problems["email"] = "must be a valid email address"
	}
	if problem := passwordProblem(command.Password); problem != "" {
		problems["password"] = problem
	}
	if strings.TrimSpace(command.FirstName) == "" {
		problems["first_name"] = "is required"
	}
	return validationError(problems)
}

func validateLogin(command LoginCommand) error {
	problems := map[string]string{}
	if strings.TrimSpace(command.Email) == "" {
		problems["email"] = "is required"
	}
	if command.Password == "" {
		problems["password"] = "is required"
	}
	return validationError(problems)
}

func validatePasswordReset(command PasswordResetCommand) error {
	if looksLikeEmail(command.Email) {
		return nil
	}
	return validationError(map[string]string{"email": "must be a valid email address"})
}

func validatePasswordResetConfirmation(command ConfirmPasswordResetCommand) error {
	problems := map[string]string{}
	if strings.TrimSpace(command.Token) == "" {
		problems["token"] = "is required"
	}
	if problem := passwordProblem(command.Password); problem != "" {
		problems["password"] = problem
	}
	return validationError(problems)
}

func validateProfile(command UpdateProfileCommand) error {
	problems := map[string]string{}
	if strings.TrimSpace(command.FirstName) == "" {
		problems["first_name"] = "is required"
	}
	return validationError(problems)
}

func validatePasswordChange(command ChangePasswordCommand) error {
	problems := map[string]string{}
	if command.CurrentPassword == "" {
		problems["current_password"] = "is required"
	}
	if problem := passwordProblem(command.NewPassword); problem != "" {
		problems["new_password"] = problem
	}
	if command.CurrentPassword != "" && command.CurrentPassword == command.NewPassword {
		problems["new_password"] = "must differ from the current password"
	}
	return validationError(problems)
}

func validateLocale(locale string) error {
	switch locale {
	case localeRussian, localeEnglish:
		return nil
	}
	return apperror.BadRequest("invalid_locale", "locale must be 'ru' or 'en'")
}

func registrationLocale(locale string) string {
	if locale == "" {
		return defaultLocale
	}
	return locale
}

func passwordProblem(password string) string {
	switch {
	case !passwordCharacters.MatchString(password):
		return "may contain only Latin letters, digits and symbols"
	case len(password) < minPasswordCharacters:
		return "must be at least 8 characters"
	case len(password) > maxPasswordCharacters:
		return "must be at most 32 characters"
	}
	return ""
}

func validationError(problems map[string]string) error {
	if len(problems) == 0 {
		return nil
	}
	return apperror.Validation("Validation failed", problems)
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func looksLikeEmail(email string) bool {
	email = strings.TrimSpace(email)
	at := strings.IndexByte(email, '@')
	return at > 0 && at < len(email)-1 && strings.IndexByte(email[at+1:], '.') >= 0
}

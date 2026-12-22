package usecase

import (
	"strings"
	"testing"

	"github.com/yourorg/goapp/internal/apperror"
)

func TestValidatePasswordChange(t *testing.T) {
	tests := []struct {
		name    string
		command ChangePasswordCommand
		wantKey string
	}{
		{name: "accepts distinct password", command: ChangePasswordCommand{CurrentPassword: "old-password", NewPassword: "new-password"}},
		{name: "requires current password", command: ChangePasswordCommand{NewPassword: "new-password"}, wantKey: "current_password"},
		{name: "requires long new password", command: ChangePasswordCommand{CurrentPassword: "old-password", NewPassword: "short"}, wantKey: "new_password"},
		{name: "rejects same password", command: ChangePasswordCommand{CurrentPassword: "same-password", NewPassword: "same-password"}, wantKey: "new_password"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertValidationKey(t, validatePasswordChange(test.command), test.wantKey)
		})
	}
}

func TestValidateProfileRequiresFirstName(t *testing.T) {
	for _, blank := range []string{"", "   "} {
		assertValidationKey(t, validateProfile(UpdateProfileCommand{FirstName: blank}), "first_name")
	}
}

func TestValidateRegister(t *testing.T) {
	if err := validateRegister(RegisterCommand{FirstName: "Ada", Email: "ada@example.com", Password: "password123"}); err != nil {
		t.Fatalf("validation error = %v", err)
	}

	assertRegisterKey(t, RegisterCommand{FirstName: "Ada", Email: "not-an-email", Password: "password123"}, "email")
	assertRegisterKey(t, RegisterCommand{FirstName: "Ada", Email: "ada@example.com", Password: "short"}, "password")
	assertRegisterKey(t, RegisterCommand{Email: "ada@example.com", Password: "password123"}, "first_name")
	assertRegisterKey(t, RegisterCommand{FirstName: "   ", Email: "ada@example.com", Password: "password123"}, "first_name")
}

func assertRegisterKey(t *testing.T, command RegisterCommand, key string) {
	t.Helper()
	assertValidationKey(t, validateRegister(command), key)
}

func assertValidationKey(t *testing.T, err error, key string) {
	t.Helper()
	if key == "" {
		if err != nil {
			t.Fatalf("validation error = %v", err)
		}
		return
	}
	appErr, ok := apperror.As(err)
	if !ok || appErr.Fields[key] == "" {
		t.Fatalf("error = %v, want validation error for %q", err, key)
	}
}

func TestPasswordRules(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "accepts 8 characters", password: "Pa$$w0rd"},
		{name: "rejects 7 characters", password: "Pa$$w0r", wantErr: true},
		{name: "accepts 32 characters", password: strings.Repeat("a", 32)},
		{name: "rejects 33 characters", password: strings.Repeat("a", 33), wantErr: true},
		{name: "accepts symbols", password: "!@#$%^&*()_+-=[]{};:'\",.<>/?`~|"},
		{name: "rejects cyrillic", password: "пароль123", wantErr: true},
		{name: "rejects spaces", password: "pass word123", wantErr: true},
		{name: "rejects emoji", password: "password🔑", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantKey := func(key string) string {
				if test.wantErr {
					return key
				}
				return ""
			}
			assertValidationKey(t, validateRegister(RegisterCommand{FirstName: "Ada", Email: "ada@example.com", Password: test.password}), wantKey("password"))
			assertValidationKey(t, validatePasswordResetConfirmation(ConfirmPasswordResetCommand{Token: "token", Password: test.password}), wantKey("password"))
			assertValidationKey(t, validatePasswordChange(ChangePasswordCommand{CurrentPassword: "old-password", NewPassword: test.password}), wantKey("new_password"))
		})
	}
}

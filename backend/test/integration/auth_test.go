//go:build integration

package integration

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/auth"
	"github.com/yourorg/goapp/internal/auth/adapters"
	"github.com/yourorg/goapp/internal/auth/app"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/user"
	"github.com/yourorg/goapp/internal/user/userapi"
	"github.com/yourorg/goapp/test/testsupport"
)

type resetNotice struct{ url string }

type authHarness struct {
	module               *app.Module
	requestPasswordReset *usecase.RequestPasswordReset
	reset                *resetNotice
}
type integrationNotifier struct{ reset *resetNotice }

func (*integrationNotifier) NotifyWelcome(context.Context, int64, string, string, string) error {
	return nil
}

func (n *integrationNotifier) NotifyPasswordReset(_ context.Context, _ int64, _, resetURL, _ string) error {
	n.reset.url = resetURL
	return nil
}

func (*integrationNotifier) NotifyPasswordChanged(context.Context, int64, string, string) error {
	return nil
}

func newAuthModule() *authHarness {
	jwt := auth.NewJWTManager(config.JWTConfig{
		AccessSecret: "test-access-secret-test-access-secret", RefreshSecret: "test-refresh-secret-test-refresh-secret",
		Issuer: "goapp-test", AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour,
	})
	users := user.New(pool)
	reset := &resetNotice{}
	notifier := &integrationNotifier{reset: reset}
	return &authHarness{
		module: app.NewModule(adapters.NewStore(pool), app.Dependencies{
			Users: users, Hasher: auth.PasswordHasher{}, Tokens: jwt, Notifier: notifier,
		}),
		requestPasswordReset: auth.NewRequestPasswordReset(pool, jwt, users, notifier, "https://example.test"),
		reset:                reset,
	}
}

func (h *authHarness) Register(ctx context.Context, p usecase.RegisterCommand) (userapi.User, error) {
	return h.module.Register.Execute(ctx, usecase.RegisterCommand{Email: p.Email, Password: p.Password, FirstName: p.FirstName, LastName: p.LastName})
}

func (h *authHarness) Login(ctx context.Context, email, password string) (userapi.User, usecase.TokenPair, error) {
	pair, err := h.module.Login.Execute(ctx, usecase.LoginCommand{Email: email, Password: password})
	if err != nil {
		return userapi.User{}, usecase.TokenPair{}, err
	}
	u, err := user.New(pool).GetByEmail(ctx, email)
	return u, pair, err
}

func (h *authHarness) Refresh(ctx context.Context, token string) (usecase.TokenPair, error) {
	return h.module.Refresh.Execute(ctx, usecase.RefreshCommand{Token: token})
}

func (h *authHarness) RequestPasswordReset(ctx context.Context, email string) (userapi.User, string, error) {
	h.reset.url = ""
	if _, err := h.requestPasswordReset.Execute(ctx, usecase.RequestPasswordResetCommand{Email: email}); err != nil {
		return userapi.User{}, "", err
	}
	if h.reset.url == "" {
		return userapi.User{}, "", nil
	}
	parsed, err := url.Parse(h.reset.url)
	if err != nil {
		return userapi.User{}, "", err
	}
	token := strings.TrimPrefix(parsed.Fragment, "token=")
	u, err := user.New(pool).GetByEmail(ctx, email)
	return u, token, err
}

func (h *authHarness) ResetPassword(ctx context.Context, token, password string) (int64, error) {
	return 0, h.module.ConfirmPasswordReset.Execute(ctx, usecase.ConfirmPasswordResetCommand{Token: token, Password: password})
}

func (h *authHarness) ChangePassword(ctx context.Context, userID int64, current, new string) (usecase.TokenPair, error) {
	return h.module.ChangePassword.Execute(ctx, usecase.ChangePasswordCommand{Actor: authz.Actor{ID: userID}, CurrentPassword: current, NewPassword: new})
}

func TestAuth_RegisterLoginRefreshRotation(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	if _, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "user@example.com", Password: "password123", FirstName: "Ada", LastName: "Lovelace",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	_, pair, err := svc.Login(ctx, "user@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected a non-empty token pair")
	}

	newPair, err := svc.Refresh(ctx, pair.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if newPair.RefreshToken == pair.RefreshToken {
		t.Error("refresh token should rotate to a new value")
	}

	if _, err := svc.Refresh(ctx, pair.RefreshToken); err == nil {
		t.Error("expected reuse of the rotated (revoked) refresh token to fail")
	}
}

func TestAuth_ConcurrentRefreshAllowsOnlyOneRotation(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	if _, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "race@example.com", Password: "password123", FirstName: "Ada", LastName: "Lovelace",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, pair, err := svc.Login(ctx, "race@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.Refresh(context.Background(), pair.RefreshToken)
			results <- err
		}()
	}

	close(start)
	wg.Wait()
	close(results)

	successes := 0
	failures := 0
	for err := range results {
		if err == nil {
			successes++
			continue
		}
		failures++
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("concurrent refresh results: successes=%d failures=%d, want 1/1", successes, failures)
	}
}

func TestAuth_LoginWrongPassword(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	if _, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "user@example.com", Password: "password123", FirstName: "Ada", LastName: "",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, _, err := svc.Login(ctx, "user@example.com", "wrong-password")
	assertMessageKey(t, err, "invalid_credentials")
}

func TestAuth_RegisterDuplicateEmail(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	if _, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "dup@example.com", Password: "password123", FirstName: "A", LastName: "",
	}); err != nil {
		t.Fatalf("first register: %v", err)
	}
	_, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "dup@example.com", Password: "password123", FirstName: "B", LastName: "",
	})
	assertMessageKey(t, err, "email_taken")
}

func TestAuth_DeletedAccountEmailCanRegisterAgain(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	first, err := svc.Register(ctx, usecase.RegisterCommand{Email: "a@example.com", Password: "password123", FirstName: "Ada"})
	if err != nil {
		t.Fatalf("first register: %v", err)
	}
	if err := svc.module.DeleteAccount.Execute(ctx, usecase.DeleteAccountCommand{Actor: authz.Actor{ID: first.ID}, Password: "password123"}); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	second, err := svc.Register(ctx, usecase.RegisterCommand{Email: "a@example.com", Password: "password123", FirstName: "Ada"})
	if err != nil {
		t.Fatalf("register again: %v", err)
	}
	if second.ID == first.ID {
		t.Fatalf("second account reused ID %d", first.ID)
	}
}

func TestAuth_PasswordResetRevokesSessionsAndConsumesToken(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	if _, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "reset@example.com", Password: "password123", FirstName: "Ada", LastName: "",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, existingSession, err := svc.Login(ctx, "reset@example.com", "password123")
	if err != nil {
		t.Fatalf("login before reset: %v", err)
	}

	_, resetToken, err := svc.RequestPasswordReset(ctx, "reset@example.com")
	if err != nil {
		t.Fatalf("request reset: %v", err)
	}
	if resetToken == "" {
		t.Fatal("expected a non-empty reset token")
	}

	_, throttled, err := svc.RequestPasswordReset(ctx, "reset@example.com")
	if err != nil {
		t.Fatalf("request reset within cooldown: %v", err)
	}
	if throttled != "" {
		t.Fatal("expected the second request within the cooldown to be throttled")
	}

	if _, err := svc.ResetPassword(ctx, resetToken, "new-password123"); err != nil {
		t.Fatalf("reset password: %v", err)
	}
	_, _, err = svc.Login(ctx, "reset@example.com", "password123")
	assertMessageKey(t, err, "invalid_credentials")
	if _, _, err := svc.Login(ctx, "reset@example.com", "new-password123"); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
	if _, err := svc.Refresh(ctx, existingSession.RefreshToken); err == nil {
		t.Fatal("expected the pre-reset refresh token to be revoked")
	}

	_, err = svc.ResetPassword(ctx, resetToken, "another-password123")
	assertMessageKey(t, err, "invalid_or_expired_reset_token")
}

func TestAuth_ChangePasswordKeepsCallerAndRevokesOtherSessions(t *testing.T) {
	testsupport.Truncate(t, pool)
	ctx := context.Background()
	svc := newAuthModule()

	registered, err := svc.Register(ctx, usecase.RegisterCommand{
		Email: "change@example.com", Password: "password123", FirstName: "Ada", LastName: "",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	_, callingSession, err := svc.Login(ctx, "change@example.com", "password123")
	if err != nil {
		t.Fatalf("login on the calling device: %v", err)
	}
	_, otherSession, err := svc.Login(ctx, "change@example.com", "password123")
	if err != nil {
		t.Fatalf("login on a second device: %v", err)
	}

	_, err = svc.ChangePassword(ctx, registered.ID, "wrong-password", "new-password123")
	assertMessageKey(t, err, "invalid_credentials")
	if _, _, err := svc.Login(ctx, "change@example.com", "password123"); err != nil {
		t.Fatalf("expected the original password to still work after a rejected change: %v", err)
	}

	rotated, err := svc.ChangePassword(ctx, registered.ID, "password123", "new-password123")
	if err != nil {
		t.Fatalf("change password: %v", err)
	}

	if _, _, err := svc.Login(ctx, "change@example.com", "new-password123"); err != nil {
		t.Fatalf("login with the new password: %v", err)
	}
	_, _, err = svc.Login(ctx, "change@example.com", "password123")
	assertMessageKey(t, err, "invalid_credentials")

	if _, err := svc.Refresh(ctx, otherSession.RefreshToken); err == nil {
		t.Error("expected the other device's session to be revoked")
	}
	if _, err := svc.Refresh(ctx, callingSession.RefreshToken); err == nil {
		t.Error("expected the caller's pre-change token to be rotated away")
	}
	if _, err := svc.Refresh(ctx, rotated.RefreshToken); err != nil {
		t.Errorf("expected the caller's rotated token to still refresh: %v", err)
	}
}

func TestAuth_RequestPasswordResetDoesNotRevealUnknownEmail(t *testing.T) {
	testsupport.Truncate(t, pool)
	svc := newAuthModule()

	u, token, err := svc.RequestPasswordReset(context.Background(), "missing@example.com")
	if err != nil {
		t.Fatalf("request reset for unknown email: %v", err)
	}
	if u.ID != 0 || token != "" {
		t.Fatalf("unknown email result = user %#v, token %q; want empty result", u, token)
	}
}

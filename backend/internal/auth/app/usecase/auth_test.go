package usecase

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/domain"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type testHasher struct {
	hashCalls, checkCalls int
	check                 bool
}

func (h *testHasher) Hash(s string) (string, error) { h.hashCalls++; return "hashed:" + s, nil }
func (h *testHasher) Check(_, _ string) bool        { h.checkCalls++; return h.check }

type testTokens struct {
	accessCalls, refreshCalls, parseCalls, resetCalls int
	parseID                                           int64
	parseErr                                          error
}

func (t *testTokens) GenerateAccess(userapi.User) (string, error) {
	t.accessCalls++
	return "access", nil
}

func (t *testTokens) GenerateRefresh(int64) (string, time.Time, error) {
	t.refreshCalls++
	return "refresh", time.Now().Add(time.Hour), nil
}

func (t *testTokens) ParseRefresh(string) (int64, error) {
	t.parseCalls++
	return t.parseID, t.parseErr
}
func (t *testTokens) NewPasswordReset() (string, error) { t.resetCalls++; return "reset-token", nil }

type testUsers struct {
	user         userapi.User
	getErr       error
	lookupCalls  int
	lookupEmail  string
	created      userapi.User
	createCalls  int
	createParams userapi.CreateParams
	profile      [2]string
	locale       string
	localeErr    error
}

func (u *testUsers) Create(_ context.Context, p userapi.CreateParams) (userapi.User, error) {
	u.createCalls++
	u.createParams = p
	return u.created, nil
}

func (u *testUsers) UpdateProfile(_ context.Context, id int64, firstName, lastName string) (userapi.User, error) {
	u.profile = [2]string{firstName, lastName}
	return userapi.User{ID: id, FirstName: firstName, LastName: lastName}, nil
}

func (u *testUsers) UpdateLocale(_ context.Context, _ int64, locale string) error {
	if u.localeErr != nil {
		return u.localeErr
	}
	u.locale = locale
	return nil
}

func (u *testUsers) GetByID(context.Context, int64) (userapi.User, error) { return u.user, u.getErr }
func (u *testUsers) GetByEmail(_ context.Context, email string) (userapi.User, error) {
	u.lookupCalls++
	u.lookupEmail = email
	return u.user, u.getErr
}

type testSessionTx struct {
	creates, revokes int
	lock             domainRefreshResult
}
type domainRefreshResult struct {
	token domain.RefreshToken
	found bool
}

func (t *testSessionTx) CreateRefreshToken(context.Context, string, time.Time) error {
	t.creates++
	return nil
}

func (t *testSessionTx) LockRefreshToken(context.Context, string) (domain.RefreshToken, bool, error) {
	return t.lock.token, t.lock.found, nil
}
func (t *testSessionTx) RevokeRefreshToken(context.Context, string) error { t.revokes++; return nil }

type testSessionStore struct {
	calls  int
	tx     *testSessionTx
	runErr error
}

func (s *testSessionStore) RunSession(_ context.Context, _ int64, fn func(SessionTx) error) error {
	s.calls++
	if s.runErr != nil {
		return s.runErr
	}
	return fn(s.tx)
}

// testNotifier fails the test flow when a notification is sent before the
// store committed, if it is given the store's commit flag.
type testNotifier struct {
	committed    *bool
	welcome      int
	changed      int
	changedEmail string
	resetURL     string
	locale       string
	err          error
}

func (n *testNotifier) sentBeforeCommit() error {
	if n.committed != nil && !*n.committed {
		return errors.New("notification ran before commit")
	}
	return nil
}

func (n *testNotifier) NotifyWelcome(_ context.Context, _ int64, _, _, locale string) error {
	n.welcome++
	n.locale = locale
	return n.err
}

func (n *testNotifier) NotifyPasswordReset(_ context.Context, _ int64, _, url, locale string) error {
	if err := n.sentBeforeCommit(); err != nil {
		return err
	}
	n.resetURL = url
	n.locale = locale
	return n.err
}

func (n *testNotifier) NotifyPasswordChanged(_ context.Context, _ int64, email, locale string) error {
	if err := n.sentBeforeCommit(); err != nil {
		return err
	}
	n.changed++
	n.changedEmail = email
	n.locale = locale
	return n.err
}

type testQueue struct {
	calls int
	email string
	err   error
}

func (q *testQueue) EnqueuePasswordResetRequest(_ context.Context, email string) error {
	q.calls++
	q.email = email
	return q.err
}

type testLinks struct{ err error }

func (l testLinks) Build(token string) (string, error) {
	if l.err != nil {
		return "", l.err
	}
	return "https://example.test/reset#token=" + token, nil
}

type testResetRequestTx struct {
	recent                 bool
	creates, invalidations int
}

func (t *testResetRequestTx) HasRecentPasswordReset(context.Context, time.Time) (bool, error) {
	return t.recent, nil
}

func (t *testResetRequestTx) InvalidatePasswordResetTokens(context.Context) error {
	t.invalidations++
	return nil
}

func (t *testResetRequestTx) CreatePasswordResetToken(context.Context, string, time.Time) error {
	t.creates++
	return nil
}

type testResetRequestStore struct {
	tx        *testResetRequestTx
	calls     int
	committed bool
}

func (s *testResetRequestStore) RunResetRequest(_ context.Context, _ int64, fn func(ResetRequestTx) error) error {
	s.calls++
	err := fn(s.tx)
	if err == nil {
		s.committed = true
	}
	return err
}

type testCredentialsTx struct {
	account                                domain.Account
	consumeRefused                         bool
	updatedHash                            string
	updated, allRevokes, creates, consumes int
}

func (tx *testCredentialsTx) Account() domain.Account { return tx.account }
func (tx *testCredentialsTx) UpdatePassword(_ context.Context, hash string) error {
	tx.updated++
	tx.updatedHash = hash
	return nil
}

func (tx *testCredentialsTx) RevokeAllRefreshTokens(context.Context) error {
	tx.allRevokes++
	return nil
}

func (tx *testCredentialsTx) CreateRefreshToken(context.Context, string, time.Time) error {
	tx.creates++
	return nil
}

func (tx *testCredentialsTx) ConsumePasswordResetToken(context.Context, int64) (bool, error) {
	tx.consumes++
	return !tx.consumeRefused, nil
}

type testCredentialsStore struct {
	tx        *testCredentialsTx
	runCalls  int
	committed bool
	reset     domain.ResetToken
	found     bool
}

func (s *testCredentialsStore) RunCredentials(_ context.Context, _ int64, fn func(CredentialsTx) error) error {
	s.runCalls++
	err := fn(s.tx)
	if err == nil {
		s.committed = true
	}
	return err
}

func (s *testCredentialsStore) GetPasswordResetToken(context.Context, string) (domain.ResetToken, bool, error) {
	return s.reset, s.found, nil
}

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var buffer bytes.Buffer
	return slog.New(slog.NewTextHandler(&buffer, nil)), &buffer
}

func assertMessageKey(t *testing.T, err error, want string) {
	t.Helper()
	appErr, ok := apperror.As(err)
	if !ok || appErr.MessageKey != want {
		t.Fatalf("error = %v, want message key %q", err, want)
	}
}

func assertLogged(t *testing.T, buffer *bytes.Buffer, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(buffer.String(), part) {
			t.Fatalf("log = %q, want it to contain %q", buffer.String(), part)
		}
	}
}

func TestLoginWrongPasswordDoesNotIssueTokens(t *testing.T) {
	hasher := &testHasher{}
	tokens := &testTokens{}
	store := &testSessionStore{tx: &testSessionTx{}}
	users := &testUsers{user: userapi.User{ID: 4, HashedPassword: "stored"}}
	_, err := NewLogin(users, store, hasher, tokens).Execute(context.Background(), LoginCommand{Email: "ada@example.com", Password: "wrong-password"})
	if err == nil || hasher.checkCalls != 1 || store.calls != 0 || tokens.accessCalls != 0 || tokens.refreshCalls != 0 {
		t.Fatalf("err=%v checks=%d sessions=%d issued=%d/%d", err, hasher.checkCalls, store.calls, tokens.accessCalls, tokens.refreshCalls)
	}
}

func TestLoginIssuesPairOnlyAfterPasswordAndAccountChecks(t *testing.T) {
	hasher := &testHasher{check: true}
	tokens := &testTokens{}
	store := &testSessionStore{tx: &testSessionTx{}}
	users := &testUsers{user: userapi.User{ID: 4, Email: "ada@example.com", IsActive: true, HashedPassword: "stored"}}
	pair, err := NewLogin(users, store, hasher, tokens).Execute(context.Background(), LoginCommand{Email: " ADA@EXAMPLE.COM ", Password: "correct-password"})
	if err != nil || pair.AccessToken != "access" || pair.RefreshToken != "refresh" || store.tx.creates != 1 || tokens.accessCalls != 1 || tokens.refreshCalls != 1 {
		t.Fatalf("pair=%+v err=%v", pair, err)
	}
	if users.lookupEmail != "ada@example.com" {
		t.Fatalf("lookup email = %q, want normalized email", users.lookupEmail)
	}
}

func TestLoginRejectsInvalidCommandBeforeLookup(t *testing.T) {
	users := &testUsers{}
	_, err := NewLogin(users, &testSessionStore{}, &testHasher{}, &testTokens{}).Execute(context.Background(), LoginCommand{})
	assertValidationKey(t, err, "email")
	if users.lookupCalls != 0 {
		t.Fatalf("lookups = %d, want 0", users.lookupCalls)
	}
}

func TestLoginRefusesInactiveAccountWithoutOpeningSession(t *testing.T) {
	store := &testSessionStore{tx: &testSessionTx{}}
	users := &testUsers{user: userapi.User{ID: 4, IsActive: false, HashedPassword: "stored"}}
	_, err := NewLogin(users, store, &testHasher{check: true}, &testTokens{}).Execute(context.Background(), LoginCommand{Email: "ada@example.com", Password: "correct-password"})
	assertMessageKey(t, err, "inactive_user")
	if store.calls != 0 {
		t.Fatalf("sessions = %d, want 0", store.calls)
	}
}

func TestRefreshParsesBeforeOpeningTransaction(t *testing.T) {
	tokens := &testTokens{parseErr: errors.New("bad token")}
	store := &testSessionStore{tx: &testSessionTx{}}
	_, err := NewRefresh(store, &testUsers{}, tokens).Execute(context.Background(), RefreshCommand{Token: "bad"})
	if err == nil || tokens.parseCalls != 1 || store.calls != 0 {
		t.Fatalf("err=%v parses=%d sessions=%d", err, tokens.parseCalls, store.calls)
	}
}

func TestRefreshRotatesValidToken(t *testing.T) {
	tx := &testSessionTx{lock: domainRefreshResult{token: domain.RefreshToken{UserID: 4, ExpiresAt: time.Now().Add(time.Hour)}, found: true}}
	store := &testSessionStore{tx: tx}
	pair, err := NewRefresh(store, &testUsers{user: userapi.User{ID: 4}}, &testTokens{parseID: 4}).Execute(context.Background(), RefreshCommand{Token: "old"})
	if err != nil || pair.RefreshToken != "refresh" || tx.revokes != 1 || tx.creates != 1 {
		t.Fatalf("pair=%+v err=%v revokes=%d creates=%d", pair, err, tx.revokes, tx.creates)
	}
}

func TestRefreshRejectsRevokedTokenWithoutIssuing(t *testing.T) {
	tx := &testSessionTx{lock: domainRefreshResult{token: domain.RefreshToken{UserID: 4, Revoked: true}, found: true}}
	tokens := &testTokens{parseID: 4}
	_, err := NewRefresh(&testSessionStore{tx: tx}, &testUsers{user: userapi.User{ID: 4}}, tokens).Execute(context.Background(), RefreshCommand{Token: "old"})
	assertMessageKey(t, err, "token_revoked")
	if tx.revokes != 0 || tx.creates != 0 || tokens.accessCalls != 0 {
		t.Fatalf("revokes=%d creates=%d access=%d, want nothing issued", tx.revokes, tx.creates, tokens.accessCalls)
	}
}

func TestRegisterNormalizesEmailAndNotifiesAfterCreate(t *testing.T) {
	users := &testUsers{created: userapi.User{ID: 12, Email: "ada@example.com", FirstName: "Ada"}}
	notifier := &testNotifier{}
	register := NewRegister(users, &testHasher{}, notifier, nil)
	user, err := register.Execute(context.Background(), RegisterCommand{
		FirstName: " Ada ", LastName: " Lovelace ", Email: " ADA@EXAMPLE.COM ", Password: "password123",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if user.ID != 12 || users.createParams.Email != "ada@example.com" || users.createParams.HashedPassword != "hashed:password123" {
		t.Fatalf("user=%+v create params=%+v", user, users.createParams)
	}
	if users.createParams.FirstName != "Ada" || users.createParams.LastName != "Lovelace" {
		t.Fatalf("names = %q %q, want trimmed", users.createParams.FirstName, users.createParams.LastName)
	}
	if notifier.welcome != 1 {
		t.Fatalf("welcome calls = %d, want 1", notifier.welcome)
	}
}

func TestRegisterStoresLocaleAndWelcomesInIt(t *testing.T) {
	for _, tc := range []struct{ name, locale, want string }{
		{name: "omitted defaults to English", locale: "", want: "en"},
		{name: "russian", locale: "ru", want: "ru"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			users := &testUsers{created: userapi.User{ID: 12, Locale: tc.want}}
			notifier := &testNotifier{}
			_, err := NewRegister(users, &testHasher{}, notifier, nil).Execute(context.Background(), RegisterCommand{
				FirstName: "Ada", Email: "ada@example.com", Password: "password123", Locale: tc.locale,
			})
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if users.createParams.Locale != tc.want || notifier.locale != tc.want {
				t.Fatalf("stored locale = %q, welcome locale = %q, want %q", users.createParams.Locale, notifier.locale, tc.want)
			}
		})
	}
}

func TestRegisterRejectsUnsupportedLocaleBeforeCreatingTheUser(t *testing.T) {
	users := &testUsers{}
	_, err := NewRegister(users, &testHasher{}, &testNotifier{}, nil).Execute(context.Background(), RegisterCommand{
		FirstName: "Ada", Email: "ada@example.com", Password: "password123", Locale: "de",
	})
	assertMessageKey(t, err, "invalid_locale")
	if users.createCalls != 0 {
		t.Fatalf("creates = %d, want 0", users.createCalls)
	}
}

func TestUpdateLocaleSavesSupportedLocale(t *testing.T) {
	users := &testUsers{}
	if err := NewUpdateLocale(users).Execute(context.Background(), UpdateLocaleCommand{Actor: authz.Actor{ID: 7}, Locale: "ru"}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if users.locale != "ru" {
		t.Fatalf("saved locale = %q, want ru", users.locale)
	}
}

func TestUpdateLocaleRejectsUnsupportedLocaleWithoutSaving(t *testing.T) {
	for _, invalid := range []string{"", "de", "RU"} {
		users := &testUsers{}
		err := NewUpdateLocale(users).Execute(context.Background(), UpdateLocaleCommand{Actor: authz.Actor{ID: 7}, Locale: invalid})
		assertMessageKey(t, err, "invalid_locale")
		if users.locale != "" {
			t.Fatalf("locale %q saved %q, want nothing saved", invalid, users.locale)
		}
	}
}

func TestRegisterLogsWarningWhenNotificationFails(t *testing.T) {
	logger, buffer := newTestLogger()
	register := NewRegister(&testUsers{created: userapi.User{ID: 12}}, &testHasher{}, &testNotifier{err: errors.New("smtp down")}, logger)
	if _, err := register.Execute(context.Background(), RegisterCommand{FirstName: "Ada", Email: "ada@example.com", Password: "password123"}); err != nil {
		t.Fatalf("Execute() error = %v, want registration to succeed despite the notification failure", err)
	}
	assertLogged(t, buffer, "notify welcome", "smtp down")
}

func TestEnqueuePasswordResetNormalizesEmailAndEnqueues(t *testing.T) {
	queue := &testQueue{}
	if err := NewEnqueuePasswordReset(queue, nil).Execute(context.Background(), PasswordResetCommand{Email: " ADA@EXAMPLE.COM "}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if queue.calls != 1 || queue.email != "ada@example.com" {
		t.Fatalf("queue = %+v, want one enqueue with a normalized email", queue)
	}
}

func TestEnqueuePasswordResetRejectsInvalidEmail(t *testing.T) {
	queue := &testQueue{}
	err := NewEnqueuePasswordReset(queue, nil).Execute(context.Background(), PasswordResetCommand{Email: "not-an-email"})
	assertValidationKey(t, err, "email")
	if queue.calls != 0 {
		t.Fatalf("queue.calls = %d, want 0", queue.calls)
	}
}

func TestEnqueuePasswordResetLogsWarningWhenEnqueueFails(t *testing.T) {
	logger, buffer := newTestLogger()
	queue := &testQueue{err: errors.New("redis down")}
	if err := NewEnqueuePasswordReset(queue, logger).Execute(context.Background(), PasswordResetCommand{Email: "ada@example.com"}); err != nil {
		t.Fatalf("Execute() error = %v, want success despite the queue failure", err)
	}
	assertLogged(t, buffer, "enqueue password reset request", "redis down")
}

func TestRequestPasswordResetThrottlesBeforeGeneratingToken(t *testing.T) {
	tokens := &testTokens{}
	store := &testResetRequestStore{tx: &testResetRequestTx{recent: true}}
	notifier := &testNotifier{}
	u := NewRequestPasswordReset(&testUsers{user: userapi.User{ID: 8, Email: "ada@example.com", IsActive: true}}, store, tokens, testLinks{}, notifier)
	if _, err := u.Execute(context.Background(), RequestPasswordResetCommand{Email: "ada@example.com"}); err != nil {
		t.Fatal(err)
	}
	if tokens.resetCalls != 0 || store.tx.creates != 0 || notifier.resetURL != "" {
		t.Fatalf("tokens=%d creates=%d notice=%q", tokens.resetCalls, store.tx.creates, notifier.resetURL)
	}
}

func TestRequestPasswordResetReplacesTokenAndNotifiesAfterCommit(t *testing.T) {
	store := &testResetRequestStore{tx: &testResetRequestTx{}}
	notifier := &testNotifier{committed: &store.committed}
	u := NewRequestPasswordReset(&testUsers{user: userapi.User{ID: 8, Email: "ada@example.com", Locale: "ru", IsActive: true}}, store, &testTokens{}, testLinks{}, notifier)
	userID, err := u.Execute(context.Background(), RequestPasswordResetCommand{Email: "ada@example.com"})
	if err != nil || userID != 8 {
		t.Fatalf("userID=%d err=%v", userID, err)
	}
	if store.tx.invalidations != 1 || store.tx.creates != 1 || notifier.resetURL != "https://example.test/reset#token=reset-token" || notifier.locale != "ru" {
		t.Fatalf("tx=%+v notice=%q locale=%q", store.tx, notifier.resetURL, notifier.locale)
	}
}

func TestRequestPasswordResetSilentlyIgnoresAccountsThatCannotReset(t *testing.T) {
	deletedAt := time.Now()
	for _, tc := range []struct {
		name   string
		user   userapi.User
		getErr error
	}{
		{name: "unknown email", getErr: apperror.NotFound("not_found", "User not found")},
		{name: "inactive", user: userapi.User{ID: 8, IsActive: false}},
		{name: "deleted", user: userapi.User{ID: 8, IsActive: true, DeletedAt: &deletedAt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testResetRequestStore{tx: &testResetRequestTx{}}
			notifier := &testNotifier{}
			u := NewRequestPasswordReset(&testUsers{user: tc.user, getErr: tc.getErr}, store, &testTokens{}, testLinks{}, notifier)
			userID, err := u.Execute(context.Background(), RequestPasswordResetCommand{Email: "ada@example.com"})
			if err != nil || userID != 0 || store.calls != 0 || notifier.resetURL != "" {
				t.Fatalf("userID=%d err=%v stores=%d notice=%q", userID, err, store.calls, notifier.resetURL)
			}
		})
	}
}

func TestRequestPasswordResetReportsDeliveryFailures(t *testing.T) {
	user := &testUsers{user: userapi.User{ID: 8, Email: "ada@example.com", IsActive: true}}

	notifyErr := errors.New("redis down")
	u := NewRequestPasswordReset(user, &testResetRequestStore{tx: &testResetRequestTx{}}, &testTokens{}, testLinks{}, &testNotifier{err: notifyErr})
	if _, err := u.Execute(context.Background(), RequestPasswordResetCommand{Email: "ada@example.com"}); !errors.Is(err, notifyErr) {
		t.Fatalf("err = %v, want the notification failure so the job retries", err)
	}

	u = NewRequestPasswordReset(user, &testResetRequestStore{tx: &testResetRequestTx{}}, &testTokens{}, testLinks{err: errors.New("bad public url")}, &testNotifier{})
	var linkErr PasswordResetLinkError
	if _, err := u.Execute(context.Background(), RequestPasswordResetCommand{Email: "ada@example.com"}); !errors.As(err, &linkErr) {
		t.Fatalf("err = %v, want PasswordResetLinkError", err)
	}
}

func TestConfirmPasswordResetRejectsInvalidCommand(t *testing.T) {
	store := &testCredentialsStore{tx: &testCredentialsTx{}}
	err := NewConfirmPasswordReset(store, &testHasher{}, &testNotifier{}, nil).Execute(context.Background(), ConfirmPasswordResetCommand{Token: "", Password: "short"})
	appErr, ok := apperror.As(err)
	if !ok || appErr.Fields["token"] == "" || appErr.Fields["password"] == "" {
		t.Fatalf("error = %v, want validation errors for token and password", err)
	}
	if store.runCalls != 0 {
		t.Fatalf("runs = %d, want 0", store.runCalls)
	}
}

func TestConfirmPasswordResetRejectsUnusableTokenBeforeLocking(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reset domain.ResetToken
		found bool
	}{
		{name: "unknown"},
		{name: "used", reset: domain.ResetToken{ID: 1, UserID: 42, Used: true, ExpiresAt: time.Now().Add(time.Hour)}, found: true},
		{name: "expired", reset: domain.ResetToken{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(-time.Minute)}, found: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testCredentialsStore{tx: &testCredentialsTx{}, reset: tc.reset, found: tc.found}
			err := NewConfirmPasswordReset(store, &testHasher{}, &testNotifier{}, nil).Execute(context.Background(), ConfirmPasswordResetCommand{Token: "tok", Password: "password123"})
			assertMessageKey(t, err, "invalid_or_expired_reset_token")
			if store.runCalls != 0 {
				t.Fatalf("runs = %d, want 0", store.runCalls)
			}
		})
	}
}

func TestConfirmPasswordResetRejectsInactiveAccountOrConsumedToken(t *testing.T) {
	for _, tc := range []struct {
		name string
		tx   *testCredentialsTx
	}{
		{name: "inactive account", tx: &testCredentialsTx{account: domain.Account{ID: 42, IsActive: false}}},
		{name: "token consumed concurrently", tx: &testCredentialsTx{account: domain.Account{ID: 42, IsActive: true}, consumeRefused: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testCredentialsStore{tx: tc.tx, reset: domain.ResetToken{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(time.Hour)}, found: true}
			notifier := &testNotifier{}
			err := NewConfirmPasswordReset(store, &testHasher{}, notifier, nil).Execute(context.Background(), ConfirmPasswordResetCommand{Token: "tok", Password: "password123"})
			assertMessageKey(t, err, "invalid_or_expired_reset_token")
			if tc.tx.updated != 0 || tc.tx.allRevokes != 0 || store.committed || notifier.changed != 0 {
				t.Fatalf("tx=%+v committed=%v notices=%d", tc.tx, store.committed, notifier.changed)
			}
		})
	}
}

func TestConfirmPasswordResetUpdatesPasswordRevokesSessionsAndNotifiesOwnerAfterCommit(t *testing.T) {
	tx := &testCredentialsTx{account: domain.Account{ID: 42, Email: "owner@example.com", Locale: "ru", IsActive: true}}
	store := &testCredentialsStore{tx: tx, reset: domain.ResetToken{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(time.Hour)}, found: true}
	notifier := &testNotifier{committed: &store.committed}
	if err := NewConfirmPasswordReset(store, &testHasher{}, notifier, nil).Execute(context.Background(), ConfirmPasswordResetCommand{Token: "tok", Password: "password123"}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if tx.consumes != 1 || tx.updatedHash != "hashed:password123" || tx.allRevokes != 1 || !store.committed {
		t.Fatalf("tx=%+v committed=%v", tx, store.committed)
	}
	if notifier.changed != 1 || notifier.changedEmail != "owner@example.com" || notifier.locale != "ru" {
		t.Fatalf("notices=%d email=%q locale=%q, want one notice to the reset account owner in their locale", notifier.changed, notifier.changedEmail, notifier.locale)
	}
}

func TestConfirmPasswordResetLogsWarningWhenNotificationFails(t *testing.T) {
	logger, buffer := newTestLogger()
	store := &testCredentialsStore{tx: &testCredentialsTx{account: domain.Account{ID: 42, IsActive: true}}, reset: domain.ResetToken{ID: 1, UserID: 42, ExpiresAt: time.Now().Add(time.Hour)}, found: true}
	if err := NewConfirmPasswordReset(store, &testHasher{}, &testNotifier{err: errors.New("smtp down")}, logger).Execute(context.Background(), ConfirmPasswordResetCommand{Token: "tok", Password: "password123"}); err != nil {
		t.Fatalf("Execute() error = %v, want the reset to succeed despite the notification failure", err)
	}
	assertLogged(t, buffer, "notify password changed", "smtp down")
}

func TestChangePasswordChecksBeforeHashingAndNotifiesAfterCommit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		check   bool
		wantErr bool
	}{
		{name: "wrong password", check: false, wantErr: true},
		{name: "valid password", check: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hasher := &testHasher{check: tc.check}
			tokens := &testTokens{}
			store := &testCredentialsStore{tx: &testCredentialsTx{account: domain.Account{ID: 5, IsActive: true, HashedPassword: "stored"}}}
			notifier := &testNotifier{committed: &store.committed}
			useCase := NewChangePassword(store, &testUsers{user: userapi.User{ID: 5, Email: "ada@example.com", Locale: "ru", IsActive: true}}, hasher, tokens, notifier, nil)
			pair, err := useCase.Execute(context.Background(), ChangePasswordCommand{Actor: authz.Actor{ID: 5}, CurrentPassword: "current", NewPassword: "new-password"})
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v", err)
			}
			if !tc.check {
				if hasher.hashCalls != 0 || tokens.accessCalls != 0 || tokens.refreshCalls != 0 || notifier.changed != 0 {
					t.Fatalf("rejected change reached later steps: hashes=%d tokens=%d/%d notices=%d", hasher.hashCalls, tokens.accessCalls, tokens.refreshCalls, notifier.changed)
				}
				return
			}
			if pair.AccessToken != "access" || store.tx.updated != 1 || store.tx.allRevokes != 1 || store.tx.creates != 1 || !store.committed || notifier.changed != 1 || notifier.locale != "ru" {
				t.Fatalf("pair=%+v tx=%+v committed=%v notices=%d locale=%q", pair, store.tx, store.committed, notifier.changed, notifier.locale)
			}
		})
	}
}

func TestChangePasswordRejectsInvalidCommandBeforeLocking(t *testing.T) {
	store := &testCredentialsStore{tx: &testCredentialsTx{}}
	_, err := NewChangePassword(store, &testUsers{}, &testHasher{}, &testTokens{}, &testNotifier{}, nil).Execute(context.Background(), ChangePasswordCommand{Actor: authz.Actor{ID: 7}, NewPassword: "new-password"})
	assertValidationKey(t, err, "current_password")
	if store.runCalls != 0 {
		t.Fatalf("runs = %d, want 0", store.runCalls)
	}
}

func TestChangePasswordLogsWarningWhenNotificationFails(t *testing.T) {
	logger, buffer := newTestLogger()
	store := &testCredentialsStore{tx: &testCredentialsTx{account: domain.Account{ID: 7, IsActive: true}}}
	useCase := NewChangePassword(store, &testUsers{user: userapi.User{ID: 7}}, &testHasher{check: true}, &testTokens{}, &testNotifier{err: errors.New("smtp down")}, logger)
	if _, err := useCase.Execute(context.Background(), ChangePasswordCommand{Actor: authz.Actor{ID: 7}, CurrentPassword: "old-password", NewPassword: "new-password"}); err != nil {
		t.Fatalf("Execute() error = %v, want the change to succeed despite the notification failure", err)
	}
	assertLogged(t, buffer, "notify password changed", "smtp down")
}

func TestUpdateProfileNormalizesFieldsBeforeSaving(t *testing.T) {
	users := &testUsers{}
	user, err := NewUpdateProfile(users).Execute(context.Background(), UpdateProfileCommand{
		Actor: authz.Actor{ID: 7}, FirstName: " Ada ", LastName: " Lovelace ",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if user.ID != 7 || users.profile != [2]string{"Ada", "Lovelace"} {
		t.Fatalf("user=%+v saved=%v, want trimmed fields", user, users.profile)
	}
}

func TestUpdateProfileRejectsBlankFirstNameWithoutSaving(t *testing.T) {
	users := &testUsers{}
	_, err := NewUpdateProfile(users).Execute(context.Background(), UpdateProfileCommand{Actor: authz.Actor{ID: 7}, FirstName: "  "})
	assertValidationKey(t, err, "first_name")
	if users.profile != [2]string{} {
		t.Fatalf("saved = %v, want nothing saved", users.profile)
	}
}

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yourorg/goapp/internal/user"
	"github.com/yourorg/goapp/test/testsupport"
)

const (
	refreshCookieName = "refresh_token"
	refreshPath       = "/api/auth/refresh"
	httpUserEmail     = "ada@example.com"
)

type httpSession struct {
	accessToken string
	refresh     *http.Cookie
}

func registerOverHTTP(t *testing.T, srv http.Handler) {
	t.Helper()
	w := doJSON(t, srv, http.MethodPost, "/api/auth/register", "", registrationBody(httpUserEmail))
	assertHTTPStatus(t, w, http.StatusCreated)
}

func loginOverHTTP(t *testing.T, srv http.Handler, password string) httpSession {
	t.Helper()
	w := doJSON(t, srv, http.MethodPost, "/api/auth/login", "", map[string]string{"email": httpUserEmail, "password": password})
	assertHTTPStatus(t, w, http.StatusOK)
	return sessionFrom(t, w)
}

func sessionFrom(t *testing.T, w *httptest.ResponseRecorder) httpSession {
	t.Helper()
	var body struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode token response: %v (body: %s)", err, w.Body.String())
	}
	if body.AccessToken == "" || body.TokenType != "bearer" {
		t.Fatalf("token response = %+v, want a bearer access token", body)
	}
	cookie := responseRefreshCookie(t, w)
	if cookie.Value == "" {
		t.Fatal("token response should set a non-empty refresh cookie")
	}
	return httpSession{accessToken: body.AccessToken, refresh: cookie}
}

func responseRefreshCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == refreshCookieName {
			return cookie
		}
	}
	t.Fatalf("response sets no %s cookie (headers: %v)", refreshCookieName, w.Header())
	return nil
}

func postWithCookie(t *testing.T, srv http.Handler, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, path, nil)
	if cookie != nil {
		req.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	return w
}

func TestAuthHTTP_LoginSetsHardenedRefreshCookie(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)

	cookie := loginOverHTTP(t, srv, "password123").refresh

	if !cookie.HttpOnly {
		t.Error("refresh cookie must be HttpOnly")
	}
	if cookie.Path != "/api/auth" {
		t.Errorf("refresh cookie path = %q, want /api/auth", cookie.Path)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("refresh cookie SameSite = %v, want Lax by default", cookie.SameSite)
	}
	if cookie.MaxAge <= 0 || cookie.MaxAge > int((24*time.Hour).Seconds()) {
		t.Errorf("refresh cookie MaxAge = %d, want within the 24h refresh TTL", cookie.MaxAge)
	}
}

func TestAuthHTTP_LoginRejectsWrongPasswordWithoutCookie(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)

	w := doJSON(t, srv, http.MethodPost, "/api/auth/login", "", map[string]string{"email": httpUserEmail, "password": "wrong-password"})

	assertHTTPMessageKey(t, w, http.StatusUnauthorized, "invalid_credentials")
	if cookies := w.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("failed login set cookies %v, want none", cookies)
	}
}

func TestAuthHTTP_RefreshRotatesTheCookie(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)
	session := loginOverHTTP(t, srv, "password123")

	assertHTTPMessageKey(t, postWithCookie(t, srv, refreshPath, nil), http.StatusUnauthorized, "missing_token")

	w := postWithCookie(t, srv, refreshPath, session.refresh)
	assertHTTPStatus(t, w, http.StatusOK)
	rotated := sessionFrom(t, w)
	if rotated.refresh.Value == session.refresh.Value {
		t.Fatal("refresh should issue a new refresh token")
	}

	assertHTTPMessageKey(t, postWithCookie(t, srv, refreshPath, session.refresh), http.StatusUnauthorized, "token_revoked")
	assertHTTPStatus(t, postWithCookie(t, srv, refreshPath, rotated.refresh), http.StatusOK)
	assertHTTPStatus(t, doJSON(t, srv, http.MethodGet, "/api/auth/me", rotated.accessToken, nil), http.StatusOK)
}

func TestAuthHTTP_RefreshRejectsAForgedCookie(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()

	w := postWithCookie(t, srv, refreshPath, &http.Cookie{Name: refreshCookieName, Value: "not-a-token"})

	assertHTTPStatus(t, w, http.StatusUnauthorized)
}

func TestAuthHTTP_LogoutRevokesAndClearsTheCookie(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)
	session := loginOverHTTP(t, srv, "password123")

	w := postWithCookie(t, srv, "/api/auth/logout", session.refresh)

	assertHTTPStatus(t, w, http.StatusOK)
	cleared := responseRefreshCookie(t, w)
	if cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Errorf("logout cookie = %q MaxAge %d, want an expired empty cookie", cleared.Value, cleared.MaxAge)
	}
	assertHTTPMessageKey(t, postWithCookie(t, srv, refreshPath, session.refresh), http.StatusUnauthorized, "token_revoked")
}

func TestAuthHTTP_LogoutWithoutCookieStillSucceeds(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()

	w := postWithCookie(t, srv, "/api/auth/logout", nil)

	assertHTTPStatus(t, w, http.StatusOK)
	if cleared := responseRefreshCookie(t, w); cleared.MaxAge >= 0 {
		t.Errorf("logout cookie MaxAge = %d, want the cookie cleared", cleared.MaxAge)
	}
}

func TestAuthHTTP_ChangePasswordReissuesTheSession(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)
	session := loginOverHTTP(t, srv, "password123")
	change := func(token, current string) *httptest.ResponseRecorder {
		return doJSON(t, srv, http.MethodPost, "/api/auth/me/password", token,
			map[string]string{"current_password": current, "new_password": "new-password456"})
	}

	assertHTTPMessageKey(t, change("", "password123"), http.StatusUnauthorized, "unauthorized")
	assertHTTPMessageKey(t, change(session.accessToken, "wrong-password"), http.StatusUnauthorized, "invalid_credentials")

	w := change(session.accessToken, "password123")
	assertHTTPStatus(t, w, http.StatusOK)
	changed := sessionFrom(t, w)

	assertHTTPMessageKey(t, postWithCookie(t, srv, refreshPath, session.refresh), http.StatusUnauthorized, "token_revoked")
	assertHTTPStatus(t, postWithCookie(t, srv, refreshPath, changed.refresh), http.StatusOK)
	assertHTTPMessageKey(t, doJSON(t, srv, http.MethodPost, "/api/auth/login", "",
		map[string]string{"email": httpUserEmail, "password": "password123"}), http.StatusUnauthorized, "invalid_credentials")
	loginOverHTTP(t, srv, "new-password456")
}

func TestAuthHTTP_PasswordResetRequestDoesNotRevealAccounts(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)

	for _, email := range []string{httpUserEmail, "nobody@example.com"} {
		w := doJSON(t, srv, http.MethodPost, "/api/auth/password-reset/request", "", map[string]string{"email": email})
		if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
			t.Errorf("reset request for %s = %d %q, want an empty 204", email, w.Code, w.Body.String())
		}
	}
}

func TestAuthHTTP_PasswordResetConfirmReplacesPasswordOnce(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)
	session := loginOverHTTP(t, srv, "password123")
	_, token, err := newAuthModule().RequestPasswordReset(context.Background(), httpUserEmail)
	if err != nil || token == "" {
		t.Fatalf("issue reset token: token=%q err=%v", token, err)
	}
	confirm := func(token string) *httptest.ResponseRecorder {
		return doJSON(t, srv, http.MethodPost, "/api/auth/password-reset/confirm", "",
			map[string]string{"token": token, "password": "reset-password789"})
	}

	assertHTTPMessageKey(t, confirm("forged-token"), http.StatusBadRequest, "invalid_or_expired_reset_token")
	assertHTTPStatus(t, confirm(token), http.StatusNoContent)
	assertHTTPMessageKey(t, confirm(token), http.StatusBadRequest, "invalid_or_expired_reset_token")

	assertHTTPMessageKey(t, postWithCookie(t, srv, refreshPath, session.refresh), http.StatusUnauthorized, "token_revoked")
	loginOverHTTP(t, srv, "reset-password789")
}

func TestAuthHTTP_LocaleIsStoredAtRegistrationAndUpdatedFromTheInterface(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	body := registrationBody(httpUserEmail)
	body["locale"] = "ru"
	assertHTTPStatus(t, doJSON(t, srv, http.MethodPost, "/api/auth/register", "", body), http.StatusCreated)
	session := loginOverHTTP(t, srv, "password123")
	currentLocale := func() string {
		t.Helper()
		w := doJSON(t, srv, http.MethodGet, "/api/auth/me", session.accessToken, nil)
		assertHTTPStatus(t, w, http.StatusOK)
		var envelope struct {
			Data struct {
				Locale string `json:"locale"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode me: %v (body: %s)", err, w.Body.String())
		}
		return envelope.Data.Locale
	}
	updateLocale := func(token, locale string) *httptest.ResponseRecorder {
		return doJSON(t, srv, http.MethodPut, "/api/auth/me/locale", token, map[string]string{"locale": locale})
	}

	if got := currentLocale(); got != "ru" {
		t.Fatalf("locale after registration = %q, want ru", got)
	}
	assertHTTPMessageKey(t, updateLocale("", "en"), http.StatusUnauthorized, "unauthorized")
	assertHTTPMessageKey(t, updateLocale(session.accessToken, "de"), http.StatusBadRequest, "invalid_locale")
	if got := currentLocale(); got != "ru" {
		t.Fatalf("locale after a rejected update = %q, want ru", got)
	}
	assertHTTPStatus(t, updateLocale(session.accessToken, "en"), http.StatusNoContent)
	if got := currentLocale(); got != "en" {
		t.Fatalf("locale after update = %q, want en", got)
	}
}

func TestAuthHTTP_RegistrationWithoutLocaleStoresEnglish(t *testing.T) {
	testsupport.Truncate(t, pool)
	srv := newTestServer()
	registerOverHTTP(t, srv)
	stored, err := user.New(pool).GetByEmail(context.Background(), httpUserEmail)
	if err != nil {
		t.Fatalf("load user: %v", err)
	}
	if stored.Locale != "en" {
		t.Fatalf("locale = %q, want en", stored.Locale)
	}
}

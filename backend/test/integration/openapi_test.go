//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/yourorg/goapp/api"
	"github.com/yourorg/goapp/test/testsupport"
)

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.Spec)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	return doc
}

func TestOpenAPI_SpecIsValid(t *testing.T) {
	if err := loadSpec(t).Validate(context.Background()); err != nil {
		t.Fatalf("openapi spec is invalid: %v", err)
	}
}

func TestOpenAPI_ResponsesMatchSpec(t *testing.T) {
	testsupport.Truncate(t, pool)

	doc := loadSpec(t)
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("build router: %v", err)
	}
	srv := newTestServer()

	validate := func(method, path, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var reader io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			reader = bytes.NewReader(b)
		}
		req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		route, pathParams, err := router.FindRoute(req)
		if err != nil {
			t.Fatalf("find route %s %s: %v", method, path, err)
		}
		input := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request:    req,
				PathParams: pathParams,
				Route:      route,
				Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
			},
			Status: rec.Code,
			Header: rec.Header(),
		}
		input.SetBodyBytes(rec.Body.Bytes())
		if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
			t.Errorf("%s %s -> %d response violates spec: %v\nbody: %s",
				method, path, rec.Code, err, rec.Body.String())
		}
		return rec
	}

	validate(http.MethodPost, "/api/auth/register", "",
		map[string]any{"email": "invalid", "password": "short", "first_name": ""})
	validate(http.MethodPost, "/api/auth/register", "",
		map[string]any{"email": "spec@example.com", "password": "password123", "first_name": "Spec", "locale": "ru"})
	validate(http.MethodPost, "/api/auth/register", "",
		map[string]any{"email": "spec@example.com", "password": "password123", "first_name": "Spec"})

	loginRec := validate(http.MethodPost, "/api/auth/login", "",
		map[string]string{"email": "spec@example.com", "password": "password123"})
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &tok); err != nil || tok.AccessToken == "" {
		t.Fatalf("login token: %v (body %s)", err, loginRec.Body.String())
	}

	validate(http.MethodGet, "/api/auth/me", tok.AccessToken, nil)
	validate(http.MethodPut, "/api/auth/me/locale", tok.AccessToken, map[string]string{"locale": "ru"})
	validate(http.MethodPut, "/api/auth/me/locale", tok.AccessToken, map[string]string{"locale": "de"})
	validate(http.MethodPut, "/api/auth/me/locale", "", map[string]string{"locale": "ru"})
}

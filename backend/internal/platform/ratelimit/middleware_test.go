package ratelimit_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/ratelimit"
)

var testPolicy = ratelimit.Policy{Name: "test", Every: time.Second, Burst: 1}

type stubBucket struct {
	decision ratelimit.Decision
	err      error
	keys     []string
}

func (s *stubBucket) Allow(_ context.Context, key string) (ratelimit.Decision, error) {
	s.keys = append(s.keys, key)
	return s.decision, s.err
}

func call(bucket ratelimit.Bucket, policy ratelimit.Policy, ip string, actor *authz.Actor) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	if actor != nil {
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(authz.WithActor(c.Request.Context(), actor))
			c.Next()
		})
	}
	r.Use(ratelimit.Middleware(bucket, policy, nil))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	req.RemoteAddr = ip + ":1234"
	r.ServeHTTP(w, req)
	return w
}

func allowed() ratelimit.Decision { return ratelimit.Decision{Allowed: true} }

func TestMiddleware_PassesWhenAllowed(t *testing.T) {
	if got := call(&stubBucket{decision: allowed()}, testPolicy, "10.0.0.1", nil).Code; got != http.StatusOK {
		t.Errorf("got %d, want 200", got)
	}
}

func TestMiddleware_RejectsWhenExhausted(t *testing.T) {
	if got := call(&stubBucket{}, testPolicy, "10.0.0.1", nil).Code; got != http.StatusTooManyRequests {
		t.Errorf("got %d, want 429", got)
	}
}

// A client that is turned away has to be told when it may come back.
func TestMiddleware_AnswersWithRetryAfter(t *testing.T) {
	bucket := &stubBucket{decision: ratelimit.Decision{RetryAfter: 42 * time.Second}}

	if got := call(bucket, testPolicy, "10.0.0.1", nil).Header().Get("Retry-After"); got != "42" {
		t.Errorf("Retry-After = %q, want %q", got, "42")
	}
}

// An unreachable limiter must not become an outage of its own.
func TestMiddleware_FailsOpenWhenBucketErrors(t *testing.T) {
	bucket := &stubBucket{err: errors.New("redis is down")}

	if got := call(bucket, testPolicy, "10.0.0.1", nil).Code; got != http.StatusOK {
		t.Errorf("got %d, want 200", got)
	}
}

// While the limiter is down the middleware must stop consulting it, or every
// request pays its timeout for as long as the outage lasts.
func TestMiddleware_StopsConsultingAFailedBucket(t *testing.T) {
	bucket := &stubBucket{err: errors.New("redis is down")}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(ratelimit.Middleware(bucket, testPolicy, nil))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	for range 10 {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("got %d during the outage, want the request to pass", w.Code)
		}
	}

	if len(bucket.keys) != 1 {
		t.Errorf("bucket consulted %d times during the outage, want 1", len(bucket.keys))
	}
}

func TestMiddleware_ChargesAnonymousTrafficByAddress(t *testing.T) {
	bucket := &stubBucket{decision: allowed()}
	call(bucket, testPolicy, "10.0.0.7", nil)

	if len(bucket.keys) != 1 || bucket.keys[0] != "ip:10.0.0.7" {
		t.Errorf("keys = %v, want [ip:10.0.0.7]", bucket.keys)
	}
}

// A route reachable without authentication must not let a caller buy a fresh
// allowance by presenting a token of their choosing.
func TestMiddleware_AnonymousRouteIgnoresPresentedIdentity(t *testing.T) {
	bucket := &stubBucket{decision: allowed()}
	call(bucket, testPolicy, "10.0.0.9", &authz.Actor{ID: 42})

	if len(bucket.keys) != 1 || bucket.keys[0] != "ip:10.0.0.9" {
		t.Errorf("keys = %v, want [ip:10.0.0.9]", bucket.keys)
	}
}

func TestMiddleware_AuthenticatedPolicyChargesByIdentity(t *testing.T) {
	bucket := &stubBucket{decision: allowed()}
	policy := ratelimit.Policy{Name: "test", Every: time.Second, Burst: 1, KeyBy: ratelimit.ByIdentity}
	call(bucket, policy, "10.0.0.9", &authz.Actor{ID: 42})

	if len(bucket.keys) != 1 || bucket.keys[0] != "user:42" {
		t.Errorf("keys = %v, want [user:42]", bucket.keys)
	}
}

func TestMiddleware_IdentityPolicyFallsBackToAddress(t *testing.T) {
	bucket := &stubBucket{decision: allowed()}
	policy := ratelimit.Policy{Name: "test", Every: time.Second, Burst: 1, KeyBy: ratelimit.ByIdentity}
	call(bucket, policy, "10.0.0.9", nil)

	if len(bucket.keys) != 1 || bucket.keys[0] != "ip:10.0.0.9" {
		t.Errorf("keys = %v, want [ip:10.0.0.9]", bucket.keys)
	}
}

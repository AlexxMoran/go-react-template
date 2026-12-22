package ratelimit

import (
	"context"
	"log/slog"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

// How long checks are skipped after the limiter fails. Without it an outage
// would add the limiter's timeout to every request for as long as it lasts.
const outageCooldown = 5 * time.Second

type Bucket interface {
	Allow(ctx context.Context, key string) (Decision, error)
}

// Handed to modules so a route can declare its own allowance without knowing
// where the counters live.
type Factory func(policy Policy) gin.HandlerFunc

// Rate limiting protects the API rather than defining its correctness, so an
// unreachable limiter lets requests through instead of taking the API down with
// it. Only the transitions are logged; logging every request would turn a Redis
// outage into a second incident in the log pipeline.
func Middleware(bucket Bucket, policy Policy, logger *slog.Logger) gin.HandlerFunc {
	var degradedUntil atomic.Int64

	return func(c *gin.Context) {
		now := time.Now()
		if degradedUntil.Load() > now.UnixNano() {
			c.Next()
			return
		}

		decision, err := bucket.Allow(c.Request.Context(), keyFor(c, policy.KeyBy))
		if err != nil {
			if degradedUntil.Swap(now.Add(outageCooldown).UnixNano()) <= now.UnixNano() && logger != nil {
				logger.Error("rate limiter unavailable, requests pass unchecked",
					slog.String("policy", policy.Name), slog.Any("error", err))
			}
			c.Next()
			return
		}

		if !decision.Allowed {
			if seconds := int(decision.RetryAfter.Seconds()); seconds > 0 {
				c.Header("Retry-After", strconv.Itoa(seconds))
			}
			httpx.WriteError(c, logger, apperror.TooManyRequests(
				"rate_limited", "Too many requests, please slow down"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// Identity only makes a bucket harder to escape where the route already demands
// authentication. On anything a caller can reach anonymously the token is theirs
// to choose, so charging by it would let one host buy a fresh allowance per
// account it holds; those routes stay on the address.
func keyFor(c *gin.Context, keyBy KeyBy) string {
	if keyBy == ByIdentity {
		if actor, ok := authz.ActorFrom(c.Request.Context()); ok && actor != nil {
			return "user:" + strconv.FormatInt(actor.ID, 10)
		}
	}
	return "ip:" + c.ClientIP()
}

package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yourorg/goapp/internal/platform/config"
)

const (
	callTimeout  = 200 * time.Millisecond
	minBucketTTL = time.Minute
	keyPrefix    = "ratelimit:"
)

type Decision struct {
	Allowed    bool
	RetryAfter time.Duration
}

// The clock is read inside the script rather than passed in, so replicas sharing
// a bucket cannot disagree about when it was last refilled.
var tokenBucket = redis.NewScript(`
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local ttl = tonumber(ARGV[3])

local clock = redis.call("TIME")
local now = tonumber(clock[1]) + tonumber(clock[2]) / 1000000

local bucket = redis.call("HMGET", KEYS[1], "tokens", "updated_at")
local tokens = tonumber(bucket[1])
local updated_at = tonumber(bucket[2])

if tokens == nil or updated_at == nil then
  tokens = burst
  updated_at = now
end

tokens = math.min(burst, tokens + math.max(0, now - updated_at) * rate)

local allowed = 0
local retry_after = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
else
  retry_after = math.ceil((1 - tokens) / rate)
end

redis.call("HSET", KEYS[1], "tokens", tokens, "updated_at", now)
redis.call("EXPIRE", KEYS[1], ttl)
return {allowed, retry_after}
`)

type Limiter struct {
	client *redis.Client
}

// Every request pays for this check, so the client fails fast instead of
// inheriting the retry budget the job broker wants.
func New(cfg config.RedisConfig) *Limiter {
	return &Limiter{client: redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  callTimeout,
		ReadTimeout:  callTimeout,
		WriteTimeout: callTimeout,
		MaxRetries:   -1,
	})}
}

func (l *Limiter) Close() error { return l.client.Close() }

// Each policy keeps its own buckets, so a global allowance and a stricter
// per-endpoint one never draw down the same tokens for the same client.
func (l *Limiter) For(policy Policy) *Scope {
	return &Scope{
		client: l.client,
		prefix: keyPrefix + policy.Name + ":",
		rate:   policy.tokensPerSecond(),
		burst:  policy.Burst,
		ttl:    policy.bucketTTL(),
		err:    policy.validate(),
	}
}

type Scope struct {
	client *redis.Client
	prefix string
	rate   float64
	burst  int
	ttl    time.Duration
	err    error
}

// A malformed policy is reported rather than enforced: a zero refill rate would
// otherwise read as "never refills" and lock every caller out permanently.
func (s *Scope) Allow(ctx context.Context, key string) (Decision, error) {
	if s.err != nil {
		return Decision{}, s.err
	}

	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	result, err := tokenBucket.Run(ctx, s.client,
		[]string{s.prefix + key}, s.rate, s.burst, int(s.ttl.Seconds())).Int64Slice()
	if err != nil {
		return Decision{}, err
	}
	if len(result) != 2 {
		return Decision{}, errUnexpectedReply
	}

	return Decision{
		Allowed:    result[0] == 1,
		RetryAfter: time.Duration(result[1]) * time.Second,
	}, nil
}

package ratelimit

import (
	"errors"
	"fmt"
	"time"
)

// ByAddress is the zero value because it is the choice that cannot be gamed: a
// caller picks which token to present, but not which address they arrive from.
// Charging by identity is an improvement only on routes that already require
// authentication, so it has to be asked for.
type KeyBy int

const (
	ByAddress KeyBy = iota
	ByIdentity
)

// Every is a period rather than a rate so that a policy reads as "one attempt a
// minute" instead of 0.0166 requests per second.
type Policy struct {
	Name  string
	Every time.Duration
	Burst int
	KeyBy KeyBy
}

var (
	errInvalidPolicy   = errors.New("rate limit policy must have a positive period and burst")
	errUnexpectedReply = errors.New("rate limiter returned an unexpected reply")
)

func (p Policy) validate() error {
	if p.Every <= 0 || p.Burst < 1 {
		return fmt.Errorf("%w: %q every=%v burst=%d", errInvalidPolicy, p.Name, p.Every, p.Burst)
	}
	return nil
}

func (p Policy) tokensPerSecond() float64 {
	return 1 / p.Every.Seconds()
}

// A bucket is only worth keeping until it would have refilled completely; after
// that a fresh one behaves identically.
func (p Policy) bucketTTL() time.Duration {
	if err := p.validate(); err != nil {
		return minBucketTTL
	}
	if refill := time.Duration(p.Burst) * p.Every; refill > minBucketTTL {
		return refill
	}
	return minBucketTTL
}

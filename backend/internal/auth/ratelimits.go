package auth

import (
	"time"

	"github.com/yourorg/goapp/internal/platform/ratelimit"
)

// Login and register hash with bcrypt at cost 12, which costs hundreds of
// milliseconds of CPU by design, so the global allowance is far too generous for
// them. The rest guard against guessing rather than against cost.
var (
	loginPolicy = ratelimit.Policy{
		Name:  "auth_login",
		Every: 5 * time.Second,
		Burst: 10,
	}
	registerPolicy = ratelimit.Policy{
		Name:  "auth_register",
		Every: 30 * time.Second,
		Burst: 5,
	}
	passwordResetPolicy = ratelimit.Policy{
		Name:  "auth_password_reset",
		Every: time.Minute,
		Burst: 3,
	}
)

// The three above stay on the client address: they are reachable without
// authentication, so a caller who supplied a token would otherwise get an
// allowance per account they hold. This one sits behind requireAuth, where
// identity is both available and the harder bucket to escape.
var passwordChangePolicy = ratelimit.Policy{
	Name:  "auth_password_change",
	Every: time.Minute,
	Burst: 5,
	KeyBy: ratelimit.ByIdentity,
}

var accountDeletionPolicy = ratelimit.Policy{
	Name: "auth_account_deletion", Every: time.Minute, Burst: 5, KeyBy: ratelimit.ByIdentity,
}

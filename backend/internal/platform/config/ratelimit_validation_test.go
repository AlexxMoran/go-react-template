package config

import (
	"testing"
	"time"
)

func TestValidateRejectsUnusableRateLimit(t *testing.T) {
	cases := []struct {
		name      string
		rateLimit RateLimitConfig
		wantError bool
	}{
		{"zero rate never refills", RateLimitConfig{Enabled: true, RPS: 0, Burst: 40}, true},
		{"negative rate", RateLimitConfig{Enabled: true, RPS: -1, Burst: 40}, true},
		{"zero burst blocks everything", RateLimitConfig{Enabled: true, RPS: 20, Burst: 0}, true},
		{"usable", RateLimitConfig{Enabled: true, RPS: 20, Burst: 40}, false},
		{"disabled ignores the values", RateLimitConfig{Enabled: false, RPS: 0, Burst: 0}, false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := Config{
				JWT:       JWTConfig{AccessSecret: "access", RefreshSecret: "refresh"},
				HTTP:      HTTPConfig{StreamKeepAlive: time.Second, StreamMaxDuration: time.Minute},
				App:       AppConfig{PublicURL: "http://localhost:4200"},
				RateLimit: testCase.rateLimit,
				Mail:      MailConfig{Driver: MailDriverLog},
			}
			err := cfg.validate()
			if (err != nil) != testCase.wantError {
				t.Errorf("validate() = %v, want error: %v", err, testCase.wantError)
			}
		})
	}
}

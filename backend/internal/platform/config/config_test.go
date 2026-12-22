package config

import (
	"testing"
	"time"
)

func TestLoadReadsOptionalTemplateFlags(t *testing.T) {
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("METRICS_ENABLED", "true")
	t.Setenv("RATE_LIMIT_ENABLED", "false")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com, https://admin.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if !cfg.Metrics.Enabled {
		t.Fatal("metrics should be enabled")
	}
	if cfg.RateLimit.Enabled {
		t.Fatal("rate limit should be disabled")
	}
	if len(cfg.CORS.AllowedOrigins) != 2 || cfg.CORS.AllowedOrigins[1] != "https://admin.example.com" {
		t.Fatalf("allowed origins = %#v, want two trimmed origins", cfg.CORS.AllowedOrigins)
	}
}

func TestLoadRejectsInsecureProductionCookie(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("COOKIE_SECURE", "false")

	if _, err := Load(); err == nil {
		t.Fatal("expected production config with insecure cookies to fail")
	}
}

func TestLoadRejectsShortProductionSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_ACCESS_SECRET", "short")
	t.Setenv("JWT_REFRESH_SECRET", "short")
	t.Setenv("COOKIE_SECURE", "true")

	if _, err := Load(); err == nil {
		t.Fatal("expected production config with short JWT secrets to fail")
	}
}

func TestLoadAcceptsCompleteProductionConfig(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_PUBLIC_URL", "https://app.example.com")
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("MAIL_DRIVER", "smtp")
	t.Setenv("MAIL_FROM", "no-reply@app.example.com")

	if _, err := Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}
}

func TestLoadRejectsUnknownMailDriver(t *testing.T) {
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("MAIL_DRIVER", "stmp")

	if _, err := Load(); err == nil {
		t.Fatal("expected a misspelled mail driver to fail")
	}
}

func TestLoadRequiresRealMailInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_PUBLIC_URL", "https://app.example.com")
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("COOKIE_SECURE", "true")

	for _, tt := range []struct {
		name, driver, from string
		wantErr            bool
	}{
		{name: "log driver", driver: "log", from: "no-reply@app.example.com", wantErr: true},
		{name: "default driver", driver: "", from: "no-reply@app.example.com", wantErr: true},
		{name: "placeholder sender", driver: "smtp", from: "no-reply@goapp.local", wantErr: true},
		{name: "invalid sender", driver: "smtp", from: "not-an-email", wantErr: true},
		{name: "smtp with a real sender", driver: "SMTP", from: "App <no-reply@app.example.com>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("MAIL_DRIVER", tt.driver)
			t.Setenv("MAIL_FROM", tt.from)
			_, err := Load()
			if tt.wantErr && err == nil {
				t.Fatal("expected production mail config to fail")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("load config: %v", err)
			}
		})
	}
}

func TestLoadRejectsPlaceholderSecretsInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_PUBLIC_URL", "https://app.example.com")
	t.Setenv("JWT_ACCESS_SECRET", "change-me-access-secret-please-32b-min")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("MAIL_DRIVER", "smtp")
	t.Setenv("MAIL_FROM", "no-reply@app.example.com")

	if _, err := Load(); err == nil {
		t.Fatal("expected production config with the template's placeholder secret to fail")
	}
}

func TestLoadDefaultsStreamLimits(t *testing.T) {
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.HTTP.StreamMaxDuration != 10*time.Minute || cfg.HTTP.StreamKeepAlive != 15*time.Second {
		t.Fatalf("stream limits = %v / %v, want 10m / 15s", cfg.HTTP.StreamMaxDuration, cfg.HTTP.StreamKeepAlive)
	}
}

func TestLoadRejectsNonPositiveStreamLimits(t *testing.T) {
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret-test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret-test-refresh-secret")

	for _, variable := range []string{"HTTP_STREAM_KEEP_ALIVE", "HTTP_STREAM_MAX_DURATION"} {
		t.Run(variable, func(t *testing.T) {
			t.Setenv(variable, "0s")
			if _, err := Load(); err == nil {
				t.Fatalf("expected %s=0s to fail", variable)
			}
		})
	}
}

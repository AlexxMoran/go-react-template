package config

import (
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env           string
	Log           LogConfig
	HTTP          HTTPConfig
	DB            DBConfig
	JWT           JWTConfig
	Cookie        CookieConfig
	CORS          CORSConfig
	RateLimit     RateLimitConfig
	Proxies       TrustedProxiesConfig
	Metrics       MetricsConfig
	Redis         RedisConfig
	Jobs          JobsConfig
	Worker        WorkerConfig
	Scheduler     SchedulerConfig
	Mail          MailConfig
	App           AppConfig
	ErrorTracking ErrorTrackingConfig
}

type LogConfig struct {
	Level string
}

type HTTPConfig struct {
	Host              string
	Port              int
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ShutdownTimeout   time.Duration
	RequestTimeout    time.Duration
	StreamMaxDuration time.Duration
	StreamKeepAlive   time.Duration
	MaxBodyBytes      int64
}

type RateLimitConfig struct {
	Enabled bool
	RPS     float64
	Burst   int
}

// Empty means no proxy is trusted and the peer address is used as-is. Behind a
// CDN or load balancer that address is theirs, which would put every client in
// one bucket, so a deployment with hops in front must describe them here.
//
// Platform names a CDN whose own header carries the client address; Gin trusts
// that header without checking the peer, so the origin must be unreachable
// except through the CDN or anyone can forge it.
type TrustedProxiesConfig struct {
	CIDRs    []string
	Platform string
}

type MetricsConfig struct {
	Enabled bool
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JobsConfig struct {
	Concurrency int
}

type WorkerConfig struct {
	Host string
	Port int
}

func (w WorkerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", w.Host, w.Port)
}

type SchedulerConfig struct {
	Host string
	Port int
}

func (s SchedulerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type MailConfig struct {
	Driver string
	From   string
	SMTP   SMTPConfig
}

const (
	MailDriverLog  = "log"
	MailDriverSMTP = "smtp"
)

type AppConfig struct {
	PublicURL string
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}

// An empty DSN turns error reporting off.
type ErrorTrackingConfig struct {
	DSN string
}

func (h HTTPConfig) Addr() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
	MaxConns int32
	MinConns int32
}

func (d DBConfig) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   fmt.Sprintf("%s:%d", d.Host, d.Port),
		Path:   d.Name,
	}
	q := url.Values{}
	q.Set("sslmode", d.SSLMode)
	q.Set("pool_max_conns", strconv.Itoa(int(d.MaxConns)))
	q.Set("pool_min_conns", strconv.Itoa(int(d.MinConns)))
	u.RawQuery = q.Encode()
	return u.String()
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	Issuer        string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type CookieConfig struct {
	Secure   bool
	SameSite string
	Domain   string
}

type CORSConfig struct {
	AllowedOrigins []string
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		Env: getenv("APP_ENV", "development"),
		Log: LogConfig{
			Level: getenv("LOG_LEVEL", "info"),
		},
		HTTP: HTTPConfig{
			Host:              getenv("HTTP_HOST", "0.0.0.0"),
			Port:              getenvInt("HTTP_PORT", 3000),
			ReadTimeout:       getenvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:      getenvDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout:   getenvDuration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
			RequestTimeout:    getenvDuration("HTTP_REQUEST_TIMEOUT", 15*time.Second),
			StreamMaxDuration: getenvDuration("HTTP_STREAM_MAX_DURATION", 10*time.Minute),
			StreamKeepAlive:   getenvDuration("HTTP_STREAM_KEEP_ALIVE", 15*time.Second),
			MaxBodyBytes:      getenvInt64("HTTP_MAX_BODY_BYTES", 1<<20),
		},
		DB: DBConfig{
			Host:     getenv("DB_HOST", "localhost"),
			Port:     getenvInt("DB_PORT", 5432),
			User:     getenv("DB_USER", "postgres"),
			Password: getenv("DB_PASSWORD", "postgres"),
			Name:     getenv("DB_NAME", "goapp"),
			SSLMode:  getenv("DB_SSLMODE", "disable"),
			MaxConns: int32(getenvInt("DB_MAX_CONNS", 20)),
			MinConns: int32(getenvInt("DB_MIN_CONNS", 2)),
		},
		JWT: JWTConfig{
			AccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
			RefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
			Issuer:        getenv("JWT_ISSUER", "goapp"),
			AccessTTL:     getenvDuration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL:    getenvDuration("JWT_REFRESH_TTL", 168*time.Hour),
		},
		Cookie: CookieConfig{
			Secure:   getenvBool("COOKIE_SECURE", false),
			SameSite: getenv("COOKIE_SAMESITE", "lax"),
			Domain:   os.Getenv("COOKIE_DOMAIN"),
		},
		CORS: CORSConfig{
			AllowedOrigins: getenvCSV("CORS_ALLOWED_ORIGINS"),
		},
		RateLimit: RateLimitConfig{
			Enabled: getenvBool("RATE_LIMIT_ENABLED", true),
			RPS:     getenvFloat("RATE_LIMIT_RPS", 20),
			Burst:   getenvInt("RATE_LIMIT_BURST", 40),
		},
		Proxies: TrustedProxiesConfig{
			CIDRs:    getenvCSV("TRUSTED_PROXIES"),
			Platform: getenv("TRUSTED_PLATFORM", ""),
		},
		Metrics: MetricsConfig{
			Enabled: getenvBool("METRICS_ENABLED", false),
		},
		Redis: RedisConfig{
			Addr:     getenv("REDIS_ADDR", "localhost:6379"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       getenvInt("REDIS_DB", 0),
		},
		Jobs: JobsConfig{
			Concurrency: getenvInt("JOBS_CONCURRENCY", 10),
		},
		Worker: WorkerConfig{
			Host: getenv("WORKER_HTTP_HOST", "0.0.0.0"),
			Port: getenvInt("WORKER_HTTP_PORT", 3001),
		},
		Scheduler: SchedulerConfig{
			Host: getenv("SCHEDULER_HTTP_HOST", "0.0.0.0"),
			Port: getenvInt("SCHEDULER_HTTP_PORT", 3002),
		},
		Mail: MailConfig{
			Driver: strings.ToLower(strings.TrimSpace(getenv("MAIL_DRIVER", MailDriverLog))),
			From:   getenv("MAIL_FROM", "no-reply@goapp.local"),
			SMTP: SMTPConfig{
				Host:     getenv("SMTP_HOST", "localhost"),
				Port:     getenvInt("SMTP_PORT", 1025),
				Username: os.Getenv("SMTP_USERNAME"),
				Password: os.Getenv("SMTP_PASSWORD"),
			},
		},
		App: AppConfig{
			PublicURL: getenv("APP_PUBLIC_URL", "http://localhost:4200"),
		},
		ErrorTracking: ErrorTrackingConfig{
			DSN: strings.TrimSpace(os.Getenv("SENTRY_DSN")),
		},
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.JWT.AccessSecret == "" || c.JWT.RefreshSecret == "" {
		return fmt.Errorf("JWT_ACCESS_SECRET and JWT_REFRESH_SECRET are required")
	}
	if err := validatePublicURL(c.App.PublicURL, c.IsProduction()); err != nil {
		return fmt.Errorf("APP_PUBLIC_URL: %w", err)
	}
	// A zero rate would not mean "unlimited"; it would mean the bucket never
	// refills, locking every caller out for good once the burst is spent.
	if c.RateLimit.Enabled {
		if c.RateLimit.RPS <= 0 {
			return fmt.Errorf("RATE_LIMIT_RPS must be greater than 0")
		}
		if c.RateLimit.Burst < 1 {
			return fmt.Errorf("RATE_LIMIT_BURST must be at least 1")
		}
	}
	// A zero keep-alive would panic in the ticker, and a zero duration would
	// end every stream on its first write.
	if c.HTTP.StreamKeepAlive <= 0 || c.HTTP.StreamMaxDuration <= 0 {
		return fmt.Errorf("HTTP_STREAM_KEEP_ALIVE and HTTP_STREAM_MAX_DURATION must be greater than 0")
	}
	if c.Mail.Driver != MailDriverLog && c.Mail.Driver != MailDriverSMTP {
		return fmt.Errorf("MAIL_DRIVER must be %q or %q", MailDriverLog, MailDriverSMTP)
	}
	if c.IsProduction() {
		if len(c.JWT.AccessSecret) < 32 || len(c.JWT.RefreshSecret) < 32 {
			return fmt.Errorf("JWT secrets must be at least 32 bytes in production")
		}
		if isPlaceholderSecret(c.JWT.AccessSecret) || isPlaceholderSecret(c.JWT.RefreshSecret) {
			return fmt.Errorf("JWT secrets still hold the change-me placeholders from .env.example")
		}
		if !c.Cookie.Secure {
			return fmt.Errorf("COOKIE_SECURE must be true in production")
		}
		// The log driver only prints messages, so password reset links would
		// end up in the logs instead of the user's inbox.
		if c.Mail.Driver != MailDriverSMTP {
			return fmt.Errorf("MAIL_DRIVER must be %q in production", MailDriverSMTP)
		}
		if err := validateMailFrom(c.Mail.From); err != nil {
			return fmt.Errorf("MAIL_FROM: %w", err)
		}
	}
	return nil
}

func isPlaceholderSecret(secret string) bool {
	return strings.HasPrefix(strings.ToLower(secret), "change-me")
}

func validateMailFrom(raw string) error {
	address, err := mail.ParseAddress(raw)
	if err != nil {
		return fmt.Errorf("must be an email address")
	}
	if strings.HasSuffix(strings.ToLower(address.Address), ".local") {
		return fmt.Errorf("must use a real domain in production, not %q", address.Address)
	}
	return nil
}

func validatePublicURL(raw string, requireHTTPS bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("must be an absolute URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("must use http or https")
	}
	if requireHTTPS && u.Scheme != "https" {
		return fmt.Errorf("must use https in production")
	}
	return nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getenvInt64(key string, fallback int64) int64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

func getenvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getenvCSV(key string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

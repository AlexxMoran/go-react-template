package app

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/goapp/api"
	"github.com/yourorg/goapp/internal/auth"
	authadapters "github.com/yourorg/goapp/internal/auth/adapters"
	authapp "github.com/yourorg/goapp/internal/auth/app"
	authusecase "github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/notifications"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/health"
	"github.com/yourorg/goapp/internal/platform/httpx"
	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/metrics"
	"github.com/yourorg/goapp/internal/platform/middleware"
	"github.com/yourorg/goapp/internal/platform/ratelimit"
	"github.com/yourorg/goapp/internal/user"
)

// NewServer builds the API handler. Stream routes end when shuttingDown
// closes; nil means they are never told.
func NewServer(cfg config.Config, logger *slog.Logger, pool *pgxpool.Pool, jobClient *jobs.Client, limiter *ratelimit.Limiter, shuttingDown <-chan struct{}) http.Handler {
	notifier := notifications.NewEnqueuer(jobClient)
	resetQueue := auth.NewJobEnqueuer(jobClient)
	jwtManager := auth.NewJWTManager(cfg.JWT)
	userModule := user.New(pool)

	authModule := authapp.NewModule(authadapters.NewStore(pool), authapp.Dependencies{
		Users:           userModule,
		Hasher:          auth.PasswordHasher{},
		Tokens:          jwtManager,
		Notifier:        notifier,
		ResetQueue:      resetQueue,
		AccountDeletion: authusecase.AccountDeletionModules{},
		Logger:          logger,
	})
	authHandler := auth.NewHandler(authModule, cfg.Cookie, jwtManager.RefreshTTL(), logger)

	authenticate := auth.Authenticate(jwtManager, userModule, logger)
	requireAuth := middleware.RequireAuth(logger)

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.TrustedPlatform = cfg.Proxies.Platform
	if err := r.SetTrustedProxies(cfg.Proxies.CIDRs); err != nil {
		logger.Error("invalid TRUSTED_PROXIES, falling back to trusting none", slog.Any("error", err))
		_ = r.SetTrustedProxies(nil)
	}

	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLogger(logger))
	r.Use(middleware.Recoverer(logger))
	r.Use(middleware.SecurityHeaders(cfg.Cookie.Secure))
	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	if cfg.Metrics.Enabled {
		registry := metrics.New()
		r.Use(metrics.Middleware(registry))
		r.GET("/metrics", metrics.Handler(registry))
	}

	checker := health.New()
	checker.Register("database", func(ctx context.Context) error { return pool.Ping(ctx) })
	r.GET(healthPath, live)
	r.GET(healthLivePath, live)
	r.GET(healthReadyPath, ready(checker))

	r.GET("/openapi.yaml", openapiSpec)
	r.GET("/docs", docsUI)

	limit := rateLimitFactory(logger, limiter)
	r.Use(middleware.BodySizeLimit(cfg.HTTP.MaxBodyBytes))

	var shared []gin.HandlerFunc
	if cfg.RateLimit.Enabled {
		// Ahead of authentication: a request turned away for a bad token costs
		// the origin just as much as one that gets through, and would otherwise
		// never be counted at all.
		shared = append(shared, limit(globalPolicy(cfg.RateLimit)))
	}
	shared = append(shared, authenticate)
	api, streamAPI := apiGroups(r, cfg, shared, shuttingDown)
	if cfg.Env == "development" {
		streamAPI.GET("/dev/stream", devStream(cfg.HTTP))
	}

	authHandler.RegisterRoutes(api.Group("/auth"), requireAuth, limit)

	return r
}

// apiGroups returns two groups on /api that share the given middleware and
// differ only in their request timeout: ordinary routes get HTTP_REQUEST_TIMEOUT,
// streaming routes get HTTP_STREAM_MAX_DURATION and end when shutdown begins,
// so a graceful shutdown does not wait for open streams. A module that streams
// receives a subgroup of streamAPI.
func apiGroups(r *gin.Engine, cfg config.Config, shared []gin.HandlerFunc, shuttingDown <-chan struct{}) (api, streamAPI *gin.RouterGroup) {
	with := func(extra ...gin.HandlerFunc) []gin.HandlerFunc {
		return append(append([]gin.HandlerFunc{}, shared...), extra...)
	}
	api = r.Group("/api", with(middleware.Timeout(cfg.HTTP.RequestTimeout))...)
	streamAPI = r.Group("/api", with(middleware.Timeout(cfg.HTTP.StreamMaxDuration), middleware.EndOnShutdown(shuttingDown))...)
	return api, streamAPI
}

// The backstop covers every route, including those that carry their own
// policy. Skipping it there would need either a registry of paths or a reliance
// on registration order, both of which cost more clarity than the extra round
// trip they save on endpoints this rare.
//
// It keys by address. Most of what it guards is reachable anonymously, and on
// those routes identity is the caller's to pick: holding several accounts would
// multiply the allowance by the number of tokens they can present.
func globalPolicy(cfg config.RateLimitConfig) ratelimit.Policy {
	return ratelimit.Policy{
		Name:  "global",
		Every: time.Duration(float64(time.Second) / cfg.RPS),
		Burst: cfg.Burst,
	}
}

// RATE_LIMIT_ENABLED governs only the global backstop. A policy a module pins to
// one of its own routes is a deliberate guard on that endpoint, so it is not
// something a single environment variable should be able to switch off.
func rateLimitFactory(logger *slog.Logger, limiter *ratelimit.Limiter) ratelimit.Factory {
	return func(policy ratelimit.Policy) gin.HandlerFunc {
		if limiter == nil {
			return func(c *gin.Context) { c.Next() }
		}
		return ratelimit.Middleware(limiter.For(policy), policy, logger)
	}
}

type healthResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

func live(c *gin.Context) {
	httpx.JSON(c, http.StatusOK, healthResponse{Status: "ok"})
}

func openapiSpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", api.Spec)
}

func docsUI(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(docsHTML))
}

const docsHTML = `<!doctype html>
<html>
  <head>
    <title>goapp API</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script id="api-reference" data-url="/openapi.yaml"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`

func ready(checker *health.Checker) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthCheckTimeout)
		defer cancel()

		ok, statuses := checker.Run(ctx)
		status := http.StatusOK
		word := "ok"
		if !ok {
			status = http.StatusServiceUnavailable
			word = "unavailable"
		}
		httpx.JSON(c, status, healthResponse{Status: word, Checks: statuses})
	}
}

const maxDevStreamEvents = 100

// devStream sends count "tick" events 200ms apart. It exists only in
// development, to check that a stream passes through the proxies unbuffered.
func devStream(cfg config.HTTPConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := strconv.Atoi(c.DefaultQuery("count", "5"))
		if err != nil || count < 1 || count > maxDevStreamEvents {
			count = 5
		}
		_ = httpx.Stream(c, cfg.StreamKeepAlive, cfg.StreamMaxDuration, func(ctx context.Context, send httpx.Send) error {
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()
			for n := 1; n <= count; n++ {
				select {
				case <-ctx.Done():
					return nil
				case <-ticker.C:
				}
				if !send(httpx.Event{Name: "tick", Data: map[string]int{"n": n}}) {
					return nil
				}
			}
			return nil
		})
	}
}

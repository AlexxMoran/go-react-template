package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

func RequireAuth(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := authz.ActorFrom(c.Request.Context()); !ok {
			httpx.WriteError(c, logger, apperror.Unauthorized("unauthorized", "Authentication required"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireRoleMW(logger *slog.Logger, role authz.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, _ := authz.ActorFrom(c.Request.Context())
		if err := authz.RequireRole(actor, role); err != nil {
			httpx.WriteError(c, logger, err)
			c.Abort()
			return
		}
		c.Next()
	}
}

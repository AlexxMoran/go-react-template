package auth

import (
	"context"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

type ActiveUsers interface {
	IsActive(ctx context.Context, id int64) (bool, error)
}

// Authenticate checks the account on every request, so deleting or
// deactivating it ends access at once instead of when the access token expires.
func Authenticate(jwtm *JWTManager, users ActiveUsers, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.Next()
			return
		}
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			httpx.WriteError(c, logger, apperror.Unauthorized("invalid_token", "Malformed Authorization header"))
			c.Abort()
			return
		}
		claims, err := jwtm.ParseAccess(token)
		if err != nil {
			httpx.WriteError(c, logger, err)
			c.Abort()
			return
		}
		actor, err := claims.Actor()
		if err != nil {
			httpx.WriteError(c, logger, err)
			c.Abort()
			return
		}
		active, err := users.IsActive(c.Request.Context(), actor.ID)
		if err != nil {
			httpx.WriteError(c, logger, err)
			c.Abort()
			return
		}
		if !active {
			httpx.WriteError(c, logger, apperror.Unauthorized("invalid_token", "Account is inactive"))
			c.Abort()
			return
		}
		c.Request = c.Request.WithContext(authz.WithActor(c.Request.Context(), actor))
		c.Next()
	}
}

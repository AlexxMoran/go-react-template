package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/platform/ratelimit"
)

func (h *Handler) RegisterRoutes(r gin.IRouter, requireAuth gin.HandlerFunc, limit ratelimit.Factory) {
	r.POST("/register", limit(registerPolicy), h.Register)
	r.POST("/login", limit(loginPolicy), h.Login)
	r.POST("/password-reset/request", limit(passwordResetPolicy), h.RequestPasswordReset)
	r.POST("/password-reset/confirm", h.ConfirmPasswordReset)
	r.POST("/refresh", h.Refresh)
	r.POST("/logout", h.Logout)

	protected := r.Group("/")
	protected.Use(requireAuth)
	protected.GET("/me", h.Me)
	protected.DELETE("/me", limit(accountDeletionPolicy), h.DeleteAccount)
	protected.PATCH("/me", h.UpdateMe)
	protected.PUT("/me/locale", h.UpdateLocale)
	protected.POST("/me/password", limit(passwordChangePolicy), h.ChangePassword)
}

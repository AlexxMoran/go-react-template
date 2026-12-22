package auth

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/auth/app"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

const refreshCookieName = "refresh_token"

type Handler struct {
	mod        *app.Module
	cookie     config.CookieConfig
	refreshTTL time.Duration
	logger     *slog.Logger
}

func NewHandler(mod *app.Module, cookie config.CookieConfig, refreshTTL time.Duration, logger *slog.Logger) *Handler {
	return &Handler{mod: mod, cookie: cookie, refreshTTL: refreshTTL, logger: logger}
}

func (h *Handler) Register(c *gin.Context) {
	command, err := decodeRegisterCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	user, err := h.mod.Register.Execute(c.Request.Context(), command)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	httpx.Data(c, http.StatusCreated, h.mod.Presenter.PresentUser(user))
}

func (h *Handler) Login(c *gin.Context) {
	command, err := decodeLoginCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	pair, err := h.mod.Login.Execute(c.Request.Context(), command)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	h.setRefreshCookie(c, pair.RefreshToken, pair.RefreshExpiresAt)
	httpx.JSON(c, http.StatusOK, TokenResponse{AccessToken: pair.AccessToken, TokenType: "bearer"})
}

func (h *Handler) RequestPasswordReset(c *gin.Context) {
	command, err := decodePasswordResetCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	if err := h.mod.EnqueuePasswordReset.Execute(c.Request.Context(), command); err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ConfirmPasswordReset(c *gin.Context) {
	command, err := decodeConfirmPasswordResetCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	if err := h.mod.ConfirmPasswordReset.Execute(c.Request.Context(), command); err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Refresh(c *gin.Context) {
	command, err := decodeRefreshCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	pair, err := h.mod.Refresh.Execute(c.Request.Context(), command)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	h.setRefreshCookie(c, pair.RefreshToken, pair.RefreshExpiresAt)
	httpx.JSON(c, http.StatusOK, TokenResponse{AccessToken: pair.AccessToken, TokenType: "bearer"})
}

func (h *Handler) Logout(c *gin.Context) {
	_ = h.mod.Logout(c.Request.Context(), decodeLogoutCommand(c))
	h.clearRefreshCookie(c)
	httpx.JSON(c, http.StatusOK, map[string]string{"detail": "Successfully logged out"})
}

func (h *Handler) Me(c *gin.Context) {
	command, err := decodeGetMeCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	user, err := h.mod.GetMe(c.Request.Context(), command.Actor)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	httpx.Data(c, http.StatusOK, h.mod.Presenter.PresentCurrentUser(command.Actor, user))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	command, err := decodeUpdateProfileCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	user, err := h.mod.UpdateProfile.Execute(c.Request.Context(), command)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	httpx.Data(c, http.StatusOK, h.mod.Presenter.PresentUser(user))
}

func (h *Handler) UpdateLocale(c *gin.Context) {
	command, err := decodeUpdateLocaleCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	if err := h.mod.UpdateLocale.Execute(c.Request.Context(), command); err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	command, err := decodeChangePasswordCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	pair, err := h.mod.ChangePassword.Execute(c.Request.Context(), command)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	h.setRefreshCookie(c, pair.RefreshToken, pair.RefreshExpiresAt)
	httpx.JSON(c, http.StatusOK, TokenResponse{AccessToken: pair.AccessToken, TokenType: "bearer"})
}

func (h *Handler) setRefreshCookie(c *gin.Context, token string, expires time.Time) {
	http.SetCookie(c.Writer, &http.Cookie{Name: refreshCookieName, Value: token, Path: "/api/auth", Domain: h.cookie.Domain, Expires: expires, MaxAge: int(time.Until(expires).Seconds()), HttpOnly: true, Secure: h.cookie.Secure, SameSite: parseSameSite(h.cookie.SameSite)})
}

func (h *Handler) clearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{Name: refreshCookieName, Value: "", Path: "/api/auth", Domain: h.cookie.Domain, MaxAge: -1, HttpOnly: true, Secure: h.cookie.Secure, SameSite: parseSameSite(h.cookie.SameSite)})
}

func parseSameSite(s string) http.SameSite {
	switch strings.ToLower(s) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	command, err := decodeGetMeCommand(c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	request, err := httpx.Decode[struct {
		Password string `json:"password"`
	}](c)
	if err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	if err := h.mod.DeleteAccount.Execute(c.Request.Context(), usecase.DeleteAccountCommand{Actor: command.Actor, Password: request.Password}); err != nil {
		httpx.WriteError(c, h.logger, err)
		return
	}
	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

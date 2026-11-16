package auth

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type AuthService interface {
	Login(ctx context.Context, params LoginParams) (string, User, error)
	Register(ctx context.Context, params RegisterParams) (string, User, error)
}

type Handler struct {
	service      AuthService
	jwtTTL       time.Duration
	cookieSecure bool
}

func NewHandler(service AuthService, jwtTTL time.Duration, cookieSecure bool) *Handler {
	return &Handler{service: service, jwtTTL: jwtTTL, cookieSecure: cookieSecure}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", h.Login)
	rg.POST("/auth/register", h.Register)
	rg.POST("/auth/logout", h.Logout)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	token, u, err := h.service.Login(c.Request.Context(), LoginParams{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	middleware.SetAuthCookie(c, token, h.jwtTTL, h.cookieSecure)
	httpx.OK(c, AuthResponse{ID: u.ID, Email: u.Email})
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	token, u, err := h.service.Register(c.Request.Context(), RegisterParams{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Phone:    req.Phone,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	middleware.SetAuthCookie(c, token, h.jwtTTL, h.cookieSecure)
	httpx.Created(c, AuthResponse{ID: u.ID, Email: u.Email})
}

// Logout expires the auth cookie; the HttpOnly cookie can't be cleared from
// JS. It's a public route, so a caller whose token already expired can still
// clear it, and logging out twice is harmless. The JWT itself stays valid
// until it expires (stateless, no denylist).
func (h *Handler) Logout(c *gin.Context) {
	middleware.ClearAuthCookie(c, h.cookieSecure)
	httpx.NoContent(c)
}

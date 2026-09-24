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
	service AuthService
	jwtTTL  time.Duration
}

func NewHandler(service AuthService, jwtTTL time.Duration) *Handler {
	return &Handler{service: service, jwtTTL: jwtTTL}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", h.Login)
	rg.POST("/auth/register", h.Register)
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

	middleware.SetAuthCookie(c, token, h.jwtTTL)
	httpx.OK(c, AuthResponse{ID: u.ID, Email: u.Email, Role: u.Role})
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

	middleware.SetAuthCookie(c, token, h.jwtTTL)
	httpx.Created(c, AuthResponse{ID: u.ID, Email: u.Email, Role: u.Role})
}

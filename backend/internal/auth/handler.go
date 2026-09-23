package auth

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/pkg/httpx"
)

type AuthService interface {
	Login(ctx context.Context, params LoginParams) (string, error)
	Register(ctx context.Context, params RegisterParams) (string, error)
}

type Handler struct {
	service AuthService
}

func NewHandler(service AuthService) *Handler {
	return &Handler{service: service}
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

	token, err := h.service.Login(c.Request.Context(), LoginParams{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, LoginResponse{Token: token})
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	token, err := h.service.Register(c.Request.Context(), RegisterParams{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Phone:    req.Phone,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Created(c, LoginResponse{Token: token})
}

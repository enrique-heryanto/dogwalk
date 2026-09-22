package auth

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/pkg/httpx"
)

type LoginService interface {
	Login(ctx context.Context, email, password string) (string, error)
}

type Handler struct {
	service LoginService
}

func NewHandler(service LoginService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", h.Login)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(err))
		return
	}

	token, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, LoginResponse{Token: token})
}

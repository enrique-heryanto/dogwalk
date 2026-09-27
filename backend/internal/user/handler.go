package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
)

const (
	// maxAvatarBytes caps the whole multipart body, not just the file part.
	// Applied by middleware.MaxBodySize on the route, so it's in force before
	// anything parses the body (and Gin's 32 MiB multipart spill-to-disk never
	// engages).
	maxAvatarBytes  = 5 << 20
	avatarFormField = "avatar"
)

type ProfileService interface {
	Get(ctx context.Context, userID int64) (Profile, error)
	Update(ctx context.Context, params UpdateParams) (Profile, error)
	UploadAvatar(ctx context.Context, params UploadAvatarParams) (Profile, error)
	RemoveAvatar(ctx context.Context, userID int64) (Profile, error)
}

type Handler struct {
	service ProfileService
}

func NewHandler(service ProfileService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group - every route here reads the
// caller's id from the context set by middleware.Auth.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/me", h.GetMe)
	rg.PUT("/me", h.UpdateMe)
	rg.POST("/me/avatar", middleware.MaxBodySize(maxAvatarBytes), h.UploadAvatar)
	rg.DELETE("/me/avatar", h.DeleteAvatar)
}

func (h *Handler) GetMe(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	profile, err := h.service.Get(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newProfileResponse(profile))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	profile, err := h.service.Update(c.Request.Context(), UpdateParams{
		UserID: userID,
		Name:   req.Name,
		Phone:  req.Phone,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newProfileResponse(profile))
}

func (h *Handler) UploadAvatar(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	// No size check here: middleware.MaxBodySize caps the whole body, and the
	// file part is strictly smaller than the body, so reaching this line means
	// the file is already under the limit.
	fh, err := c.FormFile(avatarFormField)
	if err != nil {
		httpx.Error(c, resolveFormFileError(err))
		return
	}

	f, err := fh.Open()
	if err != nil {
		httpx.Error(c, apperr.Internal("avatar_read_failed", "could not read the uploaded file", err))
		return
	}
	defer f.Close()

	profile, err := h.service.UploadAvatar(c.Request.Context(), UploadAvatarParams{
		UserID: userID,
		File:   f,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newProfileResponse(profile))
}

func (h *Handler) DeleteAvatar(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	profile, err := h.service.RemoveAvatar(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newProfileResponse(profile))
}

// resolveFormFileError separates the three ways reading the file part can
// fail: the body was too big, the part is missing, or the form itself is
// unparseable.
func resolveFormFileError(err error) *apperr.Error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return errAvatarTooLarge()
	}
	if errors.Is(err, http.ErrMissingFile) {
		return errAvatarRequired()
	}
	return apperr.Malformed("malformed_request", "request body is not a valid multipart form")
}

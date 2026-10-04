package dog

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
	"dogwalk/pkg/imageupload"
)

const (
	// maxAvatarBytes caps the whole multipart body, not just the file part.
	// Applied by middleware.MaxBodySize on the route, so it's in force before
	// anything parses the body (and Gin's 32 MiB multipart spill-to-disk never
	// engages).
	maxAvatarBytes  = 5 << 20
	avatarFormField = "avatar"
)

type DogService interface {
	Create(ctx context.Context, params CreateParams) (Dog, error)
	List(ctx context.Context, ownerID int64) ([]Dog, error)
	Get(ctx context.Context, ownerID, dogID int64) (Dog, error)
	Update(ctx context.Context, params UpdateParams) (Dog, error)
	Delete(ctx context.Context, ownerID, dogID int64) error
	UploadAvatar(ctx context.Context, params UploadAvatarParams) (Dog, error)
	RemoveAvatar(ctx context.Context, ownerID, dogID int64) (Dog, error)
}

type Handler struct {
	service DogService
}

func NewHandler(service DogService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group - every route here reads the
// caller's id from the context set by middleware.Auth and only ever sees that
// caller's dogs.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/dogs", h.Create)
	rg.GET("/dogs", h.List)
	rg.GET("/dogs/:id", h.Get)
	rg.PUT("/dogs/:id", h.Update)
	rg.DELETE("/dogs/:id", h.Delete)
	rg.POST("/dogs/:id/avatar", middleware.MaxBodySize(maxAvatarBytes), h.UploadAvatar)
	rg.DELETE("/dogs/:id/avatar", h.DeleteAvatar)
}

func (h *Handler) Create(c *gin.Context) {
	ownerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req DogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	d, err := h.service.Create(c.Request.Context(), CreateParams{
		OwnerID:    ownerID,
		Attributes: req.attributes(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Created(c, newDogResponse(d))
}

func (h *Handler) List(c *gin.Context) {
	ownerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	dogs, err := h.service.List(c.Request.Context(), ownerID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newDogListResponse(dogs))
}

func (h *Handler) Get(c *gin.Context) {
	ownerID, dogID, ok := callerAndDogID(c)
	if !ok {
		return
	}

	d, err := h.service.Get(c.Request.Context(), ownerID, dogID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newDogResponse(d))
}

func (h *Handler) Update(c *gin.Context) {
	ownerID, dogID, ok := callerAndDogID(c)
	if !ok {
		return
	}

	var req DogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	d, err := h.service.Update(c.Request.Context(), UpdateParams{
		OwnerID:    ownerID,
		DogID:      dogID,
		Attributes: req.attributes(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newDogResponse(d))
}

func (h *Handler) Delete(c *gin.Context) {
	ownerID, dogID, ok := callerAndDogID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), ownerID, dogID); err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.NoContent(c)
}

func (h *Handler) UploadAvatar(c *gin.Context) {
	ownerID, dogID, ok := callerAndDogID(c)
	if !ok {
		return
	}

	// No size check here: middleware.MaxBodySize caps the whole body, and the
	// file part is strictly smaller than the body, so reaching this line means
	// the file is already under the limit.
	fh, err := c.FormFile(avatarFormField)
	if err != nil {
		httpx.Error(c, imageupload.ResolveFormFileError(avatarFormField, maxAvatarBytes, err))
		return
	}

	f, err := fh.Open()
	if err != nil {
		httpx.Error(c, apperr.Internal("avatar_read_failed", "could not read the uploaded file", err))
		return
	}
	defer f.Close()

	d, err := h.service.UploadAvatar(c.Request.Context(), UploadAvatarParams{
		OwnerID: ownerID,
		DogID:   dogID,
		File:    f,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newDogResponse(d))
}

func (h *Handler) DeleteAvatar(c *gin.Context) {
	ownerID, dogID, ok := callerAndDogID(c)
	if !ok {
		return
	}

	d, err := h.service.RemoveAvatar(c.Request.Context(), ownerID, dogID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newDogResponse(d))
}

// callerAndDogID reads the authenticated user's id and the :id path param,
// writing the error response itself when either is missing. An :id that
// isn't an integer is reported as dog_not_found rather than a 400 — no such
// dog can exist, and it keeps every "can't see this dog" case identical.
func callerAndDogID(c *gin.Context) (int64, int64, bool) {
	ownerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return 0, 0, false
	}

	dogID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.Error(c, errDogNotFound())
		return 0, 0, false
	}

	return ownerID, dogID, true
}

package user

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

type ProfileService interface {
	Get(ctx context.Context, userID int64) (Profile, error)
	Update(ctx context.Context, params UpdateParams) (Profile, error)
	UploadAvatar(ctx context.Context, params UploadAvatarParams) (Profile, error)
	RemoveAvatar(ctx context.Context, userID int64) (Profile, error)
	CreateWalkerProfile(ctx context.Context, params CreateWalkerProfileParams) (WalkerProfile, error)
	UpdateWalkerProfile(ctx context.Context, params UpdateWalkerProfileParams) (WalkerProfile, error)
	SetAcceptingBookings(ctx context.Context, params SetAcceptingBookingsParams) (AcceptingBookings, error)
	GetWalkerProfile(ctx context.Context, userID int64) (WalkerProfile, error)
	GetPublic(ctx context.Context, id int64) (PublicProfile, error)
}

type Handler struct {
	service ProfileService
}

func NewHandler(service ProfileService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. The /me routes act on the
// caller (their id from middleware.Auth); GET /users/:id reads anyone's public
// profile.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/me", h.GetMe)
	rg.PUT("/me", h.UpdateMe)
	rg.POST("/me/avatar", middleware.MaxBodySize(maxAvatarBytes), h.UploadAvatar)
	rg.DELETE("/me/avatar", h.DeleteAvatar)
	rg.GET("/me/walker-profile", h.GetWalkerProfile)
	rg.POST("/me/walker-profile", h.CreateWalkerProfile)
	rg.PUT("/me/walker-profile", h.UpdateWalkerProfile)
	rg.PUT("/me/walker-profile/accepting-bookings", h.SetAcceptingBookings)
	rg.GET("/users/:id", h.GetUser)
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
		UserID:    userID,
		Name:      req.Name,
		Phone:     req.Phone,
		Address:   req.Address,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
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
		httpx.Error(c, imageupload.ResolveFormFileError(avatarFormField, maxAvatarBytes, err))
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

func (h *Handler) CreateWalkerProfile(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req WalkerProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	w, err := h.service.CreateWalkerProfile(c.Request.Context(), CreateWalkerProfileParams{
		UserID:           userID,
		WalkerAttributes: req.attributes(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Created(c, newWalkerProfileResponse(w))
}

func (h *Handler) UpdateWalkerProfile(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req WalkerProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	w, err := h.service.UpdateWalkerProfile(c.Request.Context(), UpdateWalkerProfileParams{
		UserID:           userID,
		WalkerAttributes: req.attributes(),
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newWalkerProfileResponse(w))
}

func (h *Handler) SetAcceptingBookings(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req AcceptingBookingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	a, err := h.service.SetAcceptingBookings(c.Request.Context(), SetAcceptingBookingsParams{
		UserID:            userID,
		AcceptingBookings: *req.AcceptingBookings,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newAcceptingBookingsResponse(a))
}

func (h *Handler) GetWalkerProfile(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	w, err := h.service.GetWalkerProfile(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newWalkerProfileResponse(w))
}

// GetUser is someone's public profile. A non-integer id is the same 404 as
// an unknown one.
func (h *Handler) GetUser(c *gin.Context) {
	if _, ok := middleware.UserID(c); !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.Error(c, errUserNotFound())
		return
	}

	p, err := h.service.GetPublic(c.Request.Context(), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newPublicProfileResponse(p))
}

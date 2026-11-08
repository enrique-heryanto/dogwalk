package user

import (
	"context"
	"errors"
	"io"
	"log"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/imageupload"
)

// avatarDir is the sub-directory of UPLOAD_DIR avatars are written to.
const avatarDir = "avatars"

type Repository interface {
	GetByID(ctx context.Context, id int64) (Profile, error)
	// Update fails with ErrLocationRequired when it would clear the location
	// of a user who has a walker profile.
	Update(ctx context.Context, params UpdateParams) (Profile, error)
	// SetAvatarPath stores path (nil clears the avatar) and also reports the
	// path it replaced, so the caller can delete the file that's now unused.
	SetAvatarPath(ctx context.Context, userID int64, path *string) (Profile, *string, error)
	// CreateWalkerProfile fails with ErrLocationRequired when the user has no
	// location, checked in the same statement as the insert.
	CreateWalkerProfile(ctx context.Context, w NewWalkerProfile) (WalkerProfile, error)
	UpdateWalkerProfile(ctx context.Context, params UpdateWalkerProfileParams) (WalkerProfile, error)
	SetAcceptingBookings(ctx context.Context, params SetAcceptingBookingsParams) (AcceptingBookings, error)
	GetWalkerProfile(ctx context.Context, userID int64) (WalkerProfile, error)
	GetPublicProfile(ctx context.Context, id int64) (PublicProfile, error)
}

// AvatarStore is the slice of internal/platform/storage this domain needs.
type AvatarStore interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Delete(ctx context.Context, relPath string) error
}

// UpdateParams is a full replace: a nil location (all three nil) clears the
// stored one. Update rejects a partial location before it reaches the
// repository, so the repository can treat Address == nil as "clear".
type UpdateParams struct {
	UserID    int64
	Name      string
	Phone     string
	Address   *string
	Latitude  *float64
	Longitude *float64
}

type CreateWalkerProfileParams struct {
	UserID int64
	WalkerAttributes
}

type UpdateWalkerProfileParams struct {
	UserID int64
	WalkerAttributes
}

type SetAcceptingBookingsParams struct {
	UserID            int64
	AcceptingBookings bool
}

type UploadAvatarParams struct {
	UserID int64
	File   io.Reader
}

type Service struct {
	repo  Repository
	store AvatarStore
}

func NewService(repo Repository, store AvatarStore) *Service {
	return &Service{repo: repo, store: store}
}

func (s *Service) Get(ctx context.Context, userID int64) (Profile, error) {
	p, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return Profile{}, errProfileNotFound()
		}
		return Profile{}, apperr.Internal("profile_read_failed", "could not load the profile", err)
	}

	return p, nil
}

func (s *Service) Update(ctx context.Context, params UpdateParams) (Profile, error) {
	set := 0
	for _, isSet := range []bool{params.Address != nil, params.Latitude != nil, params.Longitude != nil} {
		if isSet {
			set++
		}
	}
	if set != 0 && set != 3 {
		return Profile{}, errLocationIncomplete()
	}

	p, err := s.repo.Update(ctx, params)
	if err != nil {
		switch {
		case errors.Is(err, ErrProfileNotFound):
			return Profile{}, errProfileNotFound()
		case errors.Is(err, ErrLocationRequired):
			return Profile{}, errLocationInUse()
		}
		return Profile{}, apperr.Internal("profile_update_failed", "could not update the profile", err)
	}

	return p, nil
}

// UploadAvatar validates the image by its actual bytes, writes it to the
// store, then points the row at it. The file is written before the row is
// updated so a DB failure leaves nothing referencing a missing file; the
// now-unreferenced file is deleted on that path instead.
func (s *Service) UploadAvatar(ctx context.Context, params UploadAvatarParams) (Profile, error) {
	relPath, body, err := imageupload.Prepare(params.File, avatarDir)
	if err != nil {
		return Profile{}, imageupload.ResolveError(avatarFormField, err)
	}

	if err := s.store.Save(ctx, relPath, body); err != nil {
		return Profile{}, apperr.Internal("avatar_store_failed", "could not save the avatar", err)
	}

	// Either outcome leaves one file unreferenced by the row; delete that one.
	// On failure it's the file just written (the row still names the old one);
	// on success it's the one just replaced.
	profile, previous, err := s.repo.SetAvatarPath(ctx, params.UserID, &relPath)
	if err != nil {
		s.deleteAvatarFile(ctx, &relPath)
		if errors.Is(err, ErrProfileNotFound) {
			return Profile{}, errProfileNotFound()
		}
		return Profile{}, apperr.Internal("avatar_update_failed", "could not save the avatar", err)
	}

	// previous is nil on a first-ever upload, which deleteAvatarFile no-ops on.
	s.deleteAvatarFile(ctx, previous)

	return profile, nil
}

func (s *Service) RemoveAvatar(ctx context.Context, userID int64) (Profile, error) {
	profile, previous, err := s.repo.SetAvatarPath(ctx, userID, nil)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return Profile{}, errProfileNotFound()
		}
		return Profile{}, apperr.Internal("avatar_update_failed", "could not remove the avatar", err)
	}

	s.deleteAvatarFile(ctx, previous)

	return profile, nil
}

// deleteAvatarFile removes a file that's no longer referenced. It's
// best-effort: the row is already correct, so a failure here only leaves an
// orphaned file behind and must not fail the request.
func (s *Service) deleteAvatarFile(ctx context.Context, relPath *string) {
	if relPath == nil || *relPath == "" {
		return
	}

	if err := s.store.Delete(ctx, *relPath); err != nil {
		log.Printf("avatar cleanup failed for %q: %v", *relPath, err)
	}
}

// CreateWalkerProfile gives the user a walker profile, which is what makes
// them a walker: bookable while accepting_bookings is on.
func (s *Service) CreateWalkerProfile(ctx context.Context, params CreateWalkerProfileParams) (WalkerProfile, error) {
	w, err := s.repo.CreateWalkerProfile(ctx, NewWalkerProfile{
		UserID:           params.UserID,
		WalkerAttributes: params.WalkerAttributes,
		// A new walker is bookable straight away. A product default, so it
		// lives here rather than as a DB DEFAULT.
		AcceptingBookings: true,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrWalkerProfileExists):
			return WalkerProfile{}, errWalkerProfileExists()
		case errors.Is(err, ErrLocationRequired):
			return WalkerProfile{}, errLocationRequired()
		}
		return WalkerProfile{}, apperr.Internal("walker_profile_create_failed", "could not create the walker profile", err)
	}

	return w, nil
}

// UpdateWalkerProfile is a full replace of the user's matchmaking fields;
// accepting_bookings is left as is (SetAcceptingBookings changes it).
func (s *Service) UpdateWalkerProfile(ctx context.Context, params UpdateWalkerProfileParams) (WalkerProfile, error) {
	w, err := s.repo.UpdateWalkerProfile(ctx, params)
	if err != nil {
		if errors.Is(err, ErrWalkerProfileNotFound) {
			return WalkerProfile{}, errWalkerProfileNotFound()
		}
		return WalkerProfile{}, apperr.Internal("walker_profile_update_failed", "could not update the walker profile", err)
	}

	return w, nil
}

// SetAcceptingBookings flips only the walker's accepting_bookings switch,
// leaving the matchmaking fields as they are.
func (s *Service) SetAcceptingBookings(ctx context.Context, params SetAcceptingBookingsParams) (AcceptingBookings, error) {
	a, err := s.repo.SetAcceptingBookings(ctx, params)
	if err != nil {
		if errors.Is(err, ErrWalkerProfileNotFound) {
			return AcceptingBookings{}, errWalkerProfileNotFound()
		}
		return AcceptingBookings{}, apperr.Internal("walker_profile_update_failed", "could not update the walker profile", err)
	}

	return a, nil
}

func (s *Service) GetWalkerProfile(ctx context.Context, userID int64) (WalkerProfile, error) {
	w, err := s.repo.GetWalkerProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrWalkerProfileNotFound) {
			return WalkerProfile{}, errWalkerProfileNotFound()
		}
		return WalkerProfile{}, apperr.Internal("walker_profile_read_failed", "could not load the walker profile", err)
	}

	return w, nil
}

// GetPublic is someone's public profile, for any signed-in caller (including
// themselves).
func (s *Service) GetPublic(ctx context.Context, id int64) (PublicProfile, error) {
	p, err := s.repo.GetPublicProfile(ctx, id)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return PublicProfile{}, errUserNotFound()
		}
		return PublicProfile{}, apperr.Internal("user_read_failed", "could not load the user", err)
	}

	return p, nil
}

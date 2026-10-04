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
	Update(ctx context.Context, params UpdateParams) (Profile, error)
	// SetAvatarPath stores path (nil clears the avatar) and also reports the
	// path it replaced, so the caller can delete the file that's now unused.
	SetAvatarPath(ctx context.Context, userID int64, path *string) (Profile, *string, error)
}

// AvatarStore is the slice of internal/platform/storage this domain needs.
type AvatarStore interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Delete(ctx context.Context, relPath string) error
}

type UpdateParams struct {
	UserID int64
	Name   string
	Phone  string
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
	p, err := s.repo.Update(ctx, params)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return Profile{}, errProfileNotFound()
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

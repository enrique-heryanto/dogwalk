package dog

import (
	"context"
	"errors"
	"io"
	"log"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/clock"
	"dogwalk/pkg/imageupload"
)

// avatarDir is the sub-directory of UPLOAD_DIR dog avatars are written to.
const avatarDir = "dog-avatars"

// Every Repository method is scoped to an owner and only sees active dogs:
// a soft-deleted dog or another owner's dog reports ErrDogNotFound.
//
// This is the ownership check. ownerID is always the authenticated caller
// (from the JWT, never the request body), and implementations must put it in
// the WHERE clause of the same statement that reads or writes the row, not
// in a separate fetch-then-compare step: one statement leaves no window for
// the row to change between the check and the write, and it makes "not
// yours" indistinguishable from "doesn't exist".
type Repository interface {
	Create(ctx context.Context, d NewDog) (Dog, error)
	ListByOwner(ctx context.Context, ownerID int64) ([]Dog, error)
	GetByID(ctx context.Context, ownerID, id int64) (Dog, error)
	Update(ctx context.Context, params UpdateParams) (Dog, error)
	SoftDelete(ctx context.Context, ownerID, id int64) error
	// SetAvatarPath stores path (nil clears the avatar) and also reports the
	// path it replaced, so the caller can delete the file that's now unused.
	SetAvatarPath(ctx context.Context, ownerID, id int64, path *string) (Dog, *string, error)
}

// AvatarStore is the slice of internal/platform/storage this domain needs.
type AvatarStore interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Delete(ctx context.Context, relPath string) error
}

type CreateParams struct {
	OwnerID int64
	Attributes
}

type UpdateParams struct {
	OwnerID int64
	DogID   int64
	Attributes
}

type UploadAvatarParams struct {
	OwnerID int64
	DogID   int64
	File    io.Reader
}

type Service struct {
	repo  Repository
	store AvatarStore
	clock clock.Clock
}

func NewService(repo Repository, store AvatarStore, clock clock.Clock) *Service {
	return &Service{repo: repo, store: store, clock: clock}
}

// validateAttributes covers the rules binding tags can't express.
func (s *Service) validateAttributes(a Attributes) error {
	if a.BirthDate.After(s.clock.Now()) {
		return errInvalidBirthDate()
	}
	return nil
}

func (s *Service) Create(ctx context.Context, params CreateParams) (Dog, error) {
	if err := s.validateAttributes(params.Attributes); err != nil {
		return Dog{}, err
	}

	d, err := s.repo.Create(ctx, NewDog{
		OwnerID:    params.OwnerID,
		Attributes: params.Attributes,
	})
	if err != nil {
		return Dog{}, apperr.Internal("dog_create_failed", "could not create the dog", err)
	}

	return d, nil
}

func (s *Service) List(ctx context.Context, ownerID int64) ([]Dog, error) {
	dogs, err := s.repo.ListByOwner(ctx, ownerID)
	if err != nil {
		return nil, apperr.Internal("dog_list_failed", "could not load dogs", err)
	}

	return dogs, nil
}

func (s *Service) Get(ctx context.Context, ownerID, dogID int64) (Dog, error) {
	d, err := s.repo.GetByID(ctx, ownerID, dogID)
	if err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return Dog{}, errDogNotFound()
		}
		return Dog{}, apperr.Internal("dog_read_failed", "could not load the dog", err)
	}

	return d, nil
}

func (s *Service) Update(ctx context.Context, params UpdateParams) (Dog, error) {
	if err := s.validateAttributes(params.Attributes); err != nil {
		return Dog{}, err
	}

	d, err := s.repo.Update(ctx, params)
	if err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return Dog{}, errDogNotFound()
		}
		return Dog{}, apperr.Internal("dog_update_failed", "could not update the dog", err)
	}

	return d, nil
}

// Delete soft-deletes the dog. The avatar file is deliberately kept: booking
// history still shows the dog after it's removed from the active list.
func (s *Service) Delete(ctx context.Context, ownerID, dogID int64) error {
	if err := s.repo.SoftDelete(ctx, ownerID, dogID); err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return errDogNotFound()
		}
		return apperr.Internal("dog_delete_failed", "could not delete the dog", err)
	}

	return nil
}

// UploadAvatar validates the image by its actual bytes, writes it to the
// store, then points the row at it. The file is written before the row is
// updated so a DB failure leaves nothing referencing a missing file; the
// now-unreferenced file is deleted on that path instead.
func (s *Service) UploadAvatar(ctx context.Context, params UploadAvatarParams) (Dog, error) {
	relPath, body, err := imageupload.Prepare(params.File, avatarDir)
	if err != nil {
		return Dog{}, imageupload.ResolveError(avatarFormField, err)
	}

	if err := s.store.Save(ctx, relPath, body); err != nil {
		return Dog{}, apperr.Internal("avatar_store_failed", "could not save the avatar", err)
	}

	// Either outcome leaves one file unreferenced by the row; delete that one.
	// On failure it's the file just written (the row still names the old one);
	// on success it's the one just replaced.
	d, previous, err := s.repo.SetAvatarPath(ctx, params.OwnerID, params.DogID, &relPath)
	if err != nil {
		s.deleteAvatarFile(ctx, &relPath)
		if errors.Is(err, ErrDogNotFound) {
			return Dog{}, errDogNotFound()
		}
		return Dog{}, apperr.Internal("avatar_update_failed", "could not save the avatar", err)
	}

	// previous is nil on a first-ever upload, which deleteAvatarFile no-ops on.
	s.deleteAvatarFile(ctx, previous)

	return d, nil
}

func (s *Service) RemoveAvatar(ctx context.Context, ownerID, dogID int64) (Dog, error) {
	d, previous, err := s.repo.SetAvatarPath(ctx, ownerID, dogID, nil)
	if err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return Dog{}, errDogNotFound()
		}
		return Dog{}, apperr.Internal("avatar_update_failed", "could not remove the avatar", err)
	}

	s.deleteAvatarFile(ctx, previous)

	return d, nil
}

// deleteAvatarFile removes a file that's no longer referenced. It's
// best-effort: the row is already correct, so a failure here only leaves an
// orphaned file behind and must not fail the request.
func (s *Service) deleteAvatarFile(ctx context.Context, relPath *string) {
	if relPath == nil || *relPath == "" {
		return
	}

	if err := s.store.Delete(ctx, *relPath); err != nil {
		log.Printf("dog avatar cleanup failed for %q: %v", *relPath, err)
	}
}

// WalkDuration reports how long a walk takes for one of the owner's active
// dogs, for booking and matchmaking. It returns a plain int rather than a
// Dog so those domains can declare an interface for it without importing
// this package.
func (s *Service) WalkDuration(ctx context.Context, ownerID, dogID int64) (int, error) {
	d, err := s.Get(ctx, ownerID, dogID)
	if err != nil {
		return 0, err
	}

	return d.AvgWalkTimeMinutes, nil
}

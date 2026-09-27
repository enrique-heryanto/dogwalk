package user

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"path"

	"dogwalk/pkg/apperr"
)

const (
	// avatarDir is the sub-directory of UPLOAD_DIR avatars are written to.
	avatarDir = "avatars"
	// sniffLen is what http.DetectContentType inspects.
	sniffLen = 512
)

// allowedImageTypes maps a *sniffed* media type to the extension we store it
// under. The client's Content-Type header and filename are both ignored.
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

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
	// An image shorter than sniffLen is normal - a 156-byte PNG is valid - so a
	// short read is not a failure. ReadFull reports a partial read as
	// io.ErrUnexpectedEOF and a read of nothing at all as io.EOF; neither means
	// the transport broke, so both fall through to the length check rather than
	// the error branch. That leaves n as the only thing separating an empty
	// upload from a small one. (errors.Is(err, io.EOF) would work identically,
	// since ReadFull only reports plain EOF when it read zero bytes.)
	head := make([]byte, sniffLen)
	n, err := io.ReadFull(params.File, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return Profile{}, apperr.Internal("avatar_read_failed", "could not read the uploaded file", err)
	}
	if n == 0 {
		return Profile{}, errAvatarEmpty()
	}

	ext, ok := allowedImageTypes[http.DetectContentType(head[:n])]
	if !ok {
		return Profile{}, errAvatarUnsupportedType()
	}

	relPath, err := newAvatarPath(ext)
	if err != nil {
		return Profile{}, apperr.Internal("avatar_store_failed", "could not save the avatar", err)
	}

	// The sniff above consumed the first n bytes, so replay them ahead of the
	// remainder to hand Save the complete file. This is not avoiding a buffer:
	// ParseMultipartForm has already read the whole part into memory by the time
	// the handler calls us, bounded at maxAvatarBytes by middleware.MaxBodySize
	// (well under Gin's 32 MiB spill-to-disk threshold, so the part is always an
	// in-memory reader). What this avoids is copying those bytes a second time.
	body := io.MultiReader(bytes.NewReader(head[:n]), params.File)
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

// newAvatarPath builds a random, server-controlled filename. The client's
// filename is never used, so it can't influence where the file lands, and the
// extension comes from the sniffed type rather than what was uploaded.
func newAvatarPath(ext string) (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}

	return path.Join(avatarDir, hex.EncodeToString(buf[:])+ext), nil
}

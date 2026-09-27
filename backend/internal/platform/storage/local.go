package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrInvalidPath is returned for a relative path that would escape the store's
// root. It should never happen for paths this package generated, so it mostly
// guards against a poisoned value read back out of the database.
var ErrInvalidPath = errors.New("storage: path escapes root")

// LocalStore writes files under a single root directory (UPLOAD_DIR).
type LocalStore struct {
	root string
}

func NewLocalStore(root string) *LocalStore {
	return &LocalStore{root: root}
}

// Save streams r to relPath. It writes to a temp file in the destination
// directory and renames it into place, so a failed or interrupted copy never
// leaves a partially written file where a reader could find it.
func (s *LocalStore) Save(ctx context.Context, relPath string, r io.Reader) error {
	dest, err := s.resolve(relPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("storage: create dir: %w", err)
	}

	// Same directory as dest, so the rename below stays on one filesystem.
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".tmp-*")
	if err != nil {
		return fmt.Errorf("storage: create temp file: %w", err)
	}

	// Declared as soon as the file exists, so every failure path below unwinds
	// through here instead of repeating the cleanup.
	renamed := false
	defer func() {
		tmp.Close()
		if !renamed {
			os.Remove(tmp.Name())
		}
	}()

	// CreateTemp makes the file 0600; widen it so a reverse proxy or CDN
	// serving UPLOAD_DIR directly can still read what we wrote.
	if err := tmp.Chmod(0o644); err != nil {
		return fmt.Errorf("storage: chmod file: %w", err)
	}

	if _, err := io.Copy(tmp, r); err != nil {
		return fmt.Errorf("storage: write file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("storage: sync file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("storage: close file: %w", err)
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		return fmt.Errorf("storage: rename file: %w", err)
	}
	renamed = true

	return nil
}

// Delete removes relPath. A file that's already gone is not an error, so
// callers can retry cleanup without special-casing it.
func (s *LocalStore) Delete(ctx context.Context, relPath string) error {
	dest, err := s.resolve(relPath)
	if err != nil {
		return err
	}

	if err := os.Remove(dest); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("storage: remove file: %w", err)
	}

	return nil
}

// resolve joins relPath onto the root, rejecting anything that isn't a plain
// relative path. filepath.IsLocal catches absolute paths, "..", and (on
// Windows) reserved names, so a stored path can never reach outside the root.
func (s *LocalStore) resolve(relPath string) (string, error) {
	if !filepath.IsLocal(relPath) {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, relPath)
	}
	return filepath.Join(s.root, relPath), nil
}

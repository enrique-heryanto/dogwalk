// Package dog owns dog profiles (ST13).
//
// Table: dogs. Every profile column is NOT NULL; avatar_path is the only
// nullable field (no avatar). Rows are soft-deleted (deleted_at) and never
// removed, so booking history keeps resolving. Every query here is scoped to
// the caller's owner_id and filters deleted_at IS NULL, so another owner's dog
// and a soft-deleted dog both read as dog_not_found; history screens (owned
// by booking) join regardless.
//
// Routes (any authenticated user, behind middleware.Auth):
// GET/POST /api/v1/dogs, GET/PUT/DELETE /api/v1/dogs/:id,
// POST/DELETE /api/v1/dogs/:id/avatar. PUT is a full replace.
//
// Avatars work exactly like user avatars (pkg/imageupload + the shared
// AvatarStore), written under dog-avatars/ in UPLOAD_DIR. Soft-deleting a dog
// keeps its avatar file, since history screens still show the dog.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package dog

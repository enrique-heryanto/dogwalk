// Package dog owns dog profiles (ST13).
//
// Table: dogs. Rows are soft-deleted (deleted_at) and never removed, so
// booking history keeps resolving. Active listings and the booking picker
// filter deleted_at IS NULL; history screens join regardless.
//
// Routes (owner only): GET/POST /api/v1/dogs, GET/PUT/DELETE /api/v1/dogs/:id.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package dog

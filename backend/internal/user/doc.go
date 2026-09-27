// Package user owns owner and walker profiles (ST13, ST14).
//
// Table: users (name, phone, avatar_path, address, latitude, longitude,
// hourly_rate). Both roles share the row; hourly_rate is only meaningful for
// walkers. Only name and phone are editable today — address is becoming a
// separate collection the user picks from, so it stays read-only until that
// is designed.
//
// Routes (all behind middleware.Auth): GET/PUT /api/v1/me,
// POST/DELETE /api/v1/me/avatar. Planned: GET /api/v1/users/:id (public
// profile with aggregated rating supplied by review through a
// consumer-declared interface).
//
// Avatars live on disk via internal/platform/storage; the DB holds a path
// relative to UPLOAD_DIR and this package maps it to a /uploads/... URL.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package user

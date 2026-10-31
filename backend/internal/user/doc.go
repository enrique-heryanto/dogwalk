// Package user owns owner and walker profiles (ST13, ST14).
//
// Tables: users (name, phone, avatar_path, address, latitude, longitude) and
// walker_profiles. Both roles share the users row. walker_profiles is an optional
// one-to-one row holding the walker's matchmaking fields; its service area is
// a radius around the users row's latitude/longitude, so a profile can only
// be created once the user has a location. Creating one doesn't change the
// user's role. PUT /me edits name, phone and the location (address,
// latitude, longitude - set together or cleared together; it can't be
// cleared while a walker profile exists).
//
// Routes (all behind middleware.Auth): GET/PUT /api/v1/me,
// POST/DELETE /api/v1/me/avatar, GET/POST/PUT /api/v1/me/walker-profile,
// PUT /api/v1/me/walker-profile/accepting-bookings. Planned:
// GET /api/v1/users/:id (public profile with aggregated rating supplied by
// review through a consumer-declared interface).
//
// Avatars live on disk via internal/platform/storage; the DB holds a path
// relative to UPLOAD_DIR and this package maps it to a /uploads/... URL.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package user

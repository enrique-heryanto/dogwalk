// Package user owns owner and walker profiles (ST13, ST14).
//
// Tables: users (name, phone, avatar_path, address, latitude, longitude,
// hourly_rate) and walker_profiles. Both roles share the users row;
// hourly_rate is only meaningful for walkers. walker_profiles is an optional
// one-to-one row holding the walker's matchmaking fields; its service area is
// a radius around the users row's latitude/longitude, so a profile can only
// be created once the user has a location. Creating one doesn't change the
// user's role. Only name and phone are editable today — address is becoming a
// separate collection the user picks from, so it stays read-only until that
// is designed.
//
// Routes (all behind middleware.Auth): GET/PUT /api/v1/me,
// POST/DELETE /api/v1/me/avatar, GET/POST/PUT /api/v1/me/walker-profile. Planned: GET /api/v1/users/:id (public
// profile with aggregated rating supplied by review through a
// consumer-declared interface).
//
// Avatars live on disk via internal/platform/storage; the DB holds a path
// relative to UPLOAD_DIR and this package maps it to a /uploads/... URL.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package user

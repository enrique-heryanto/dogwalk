// Package user owns owner and walker profiles (ST13, ST14).
//
// Tables: users (name, phone, avatar_path, address, latitude, longitude) and
// walker_profiles. There are no account roles: every user can book as a pet
// owner, and having a walker_profiles row (optional, one-to-one) is what makes
// them a walker. It holds the walker's matchmaking fields; its service area is
// a radius around the users row's latitude/longitude, so a profile can only
// be created once the user has a location. PUT /me edits name, phone and the location (address,
// latitude, longitude - set together or cleared together; it can't be
// cleared while a walker profile exists).
//
// walker_profiles.location is a PostGIS copy of the users row's location,
// there for matchmaking's spatial index. users stays the source: this package
// is the only writer of either, and every write that sets the users location
// (or creates a profile) also writes the copy, in the same transaction.
//
// Routes (all behind middleware.Auth): GET/PUT /api/v1/me,
// POST/DELETE /api/v1/me/avatar, GET/POST/PUT /api/v1/me/walker-profile,
// PUT /api/v1/me/walker-profile/accepting-bookings, and GET /api/v1/users/:id
// (anyone's public profile: name, avatar and, while they're bookable, their
// walker profile's matchmaking fields). The rating isn't part of it: clients
// read it from review's GET /users/:id/reviews summary, so this package never
// depends on review.
//
// Avatars live on disk via internal/platform/storage; the DB holds a path
// relative to UPLOAD_DIR and this package maps it to a /uploads/... URL.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package user

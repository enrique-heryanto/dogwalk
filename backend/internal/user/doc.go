// Package user owns owner and walker profiles (ST13, ST14).
//
// Table: users (name, phone, address, latitude, longitude, hourly_rate).
// Both roles share the row; hourly_rate is only meaningful for walkers.
//
// Routes: GET/PUT /api/v1/me, GET /api/v1/users/:id (public profile with
// aggregated rating supplied by review through a consumer-declared interface).
//
// Files: model.go, repository.go, service.go, handler.go, dto.go, errors.go.
package user

// Package matchmaking lists walkers that fit a dog and a time slot (ST02).
//
// Read-only over users (walkers, location), walker_profiles (matchmaking
// fields; only walkers with accepting_bookings = true are listed), bookings
// (slot availability) and reviews (average rating). It owns no table.
// Ranking inputs: distance from the pickup point (pkg/geo haversine now, a
// PostGIS query later), dog size/breed fit, free 30-minute slot, rating.
//
// Route: GET /api/v1/walkers?dog_id&lat&lng&scheduled_at.
//
// Files: model.go, repository.go, service.go, handler.go, dto.go.
package matchmaking

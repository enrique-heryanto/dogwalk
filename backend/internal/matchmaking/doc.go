// Package matchmaking lists the walkers who fit a dog best for a time slot
// (ST02).
//
// Read-only over walker_profiles (matchmaking fields and the location copy;
// only walkers with accepting_bookings = true are listed), users (name,
// avatar) and dogs (the caller's dog). It owns no table.
//
// A search takes the nearest candidateLimit walkers whose service area
// (service_radius_km around their location) covers the pickup point - one
// nearest-first scan of walker_profiles' spatial index - drops the ones
// booked for the slot, scores the rest on how well they cover the dog
// (score.go: weighted criteria, partial credit, no dog field filters anyone
// out), and returns the best resultLimit.
//
// Consumer-declared interface, wired by internal/app:
//
//	AvailabilityChecker  which walkers a live booking holds for the slot (booking)
//
// Route: GET /api/v1/walkers?dog_id&lat&lng&scheduled_at.
//
// Files: model.go, score.go, repository.go, service.go, handler.go, dto.go,
// errors.go.
package matchmaking

package matchmaking

import (
	"context"
	"errors"
	"time"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/clock"
	"dogwalk/pkg/schedule"
)

const (
	// candidateLimit caps how many walkers one search scores: the nearest
	// ones whose service area covers the pickup point. Below it (most
	// places) every such walker is scored; in a dense area the farthest are
	// cut off, so the top results are the best fits among the nearest.
	candidateLimit = 500
	// resultLimit is how many walkers a search returns, best first.
	resultLimit = 20
	// maxServiceRadiusKm is the largest service_radius_km a walker profile
	// accepts (user's max=50), and booking's cap on it. It bounds the search:
	// no walker farther than this can cover the pickup point.
	maxServiceRadiusKm = 50.0
)

type Repository interface {
	// GetDog fails with ErrDogNotFound when the dog isn't the owner's or was
	// removed.
	GetDog(ctx context.Context, ownerID, dogID int64) (Dog, error)
	NearbyWalkers(ctx context.Context, p NearbyParams) ([]Candidate, error)
}

// AvailabilityChecker reports which walkers already have the slot taken
// (booking). Booking owns what holds a slot; asking it, rather than reading
// bookings here, keeps search and booking agreeing on who's free.
type AvailabilityChecker interface {
	BusyWalkers(ctx context.Context, walkerIDs []int64, start, end time.Time) ([]int64, error)
}

type SearchParams struct {
	OwnerID     int64
	DogID       int64
	Latitude    float64
	Longitude   float64
	ScheduledAt time.Time
}

// NearbyParams asks for up to Limit bookable walkers, nearest first, whose
// service area covers the point, leaving out ExcludeUserID (the caller) and
// anyone farther than MaxDistanceM metres.
type NearbyParams struct {
	Latitude      float64
	Longitude     float64
	ExcludeUserID int64
	MaxDistanceM  float64
	Limit         int
}

type Service struct {
	repo         Repository
	availability AvailabilityChecker
	clock        clock.Clock
}

func NewService(repo Repository, availability AvailabilityChecker, clock clock.Clock) *Service {
	return &Service{repo: repo, availability: availability, clock: clock}
}

// Search finds the walkers who fit the owner's dog best for a walk from the
// pickup point at ScheduledAt (ST02). A walker is listed when their service
// area covers the pickup point, they're accepting bookings, and they're free
// for the dog's whole walk; nothing about the dog filters them out. Those are
// scored on how well their profile covers the dog (see fit), and the best
// resultLimit come back, best first.
func (s *Service) Search(ctx context.Context, p SearchParams) ([]Match, error) {
	now := s.clock.Now()
	// The same rule booking applies, so every walker listed is bookable then.
	if err := schedule.Validate(now, p.ScheduledAt); err != nil {
		return nil, errInvalidSchedule(err)
	}

	dog, err := s.repo.GetDog(ctx, p.OwnerID, p.DogID)
	if err != nil {
		if errors.Is(err, ErrDogNotFound) {
			return nil, errDogNotFound()
		}
		return nil, apperr.Internal("dog_read_failed", "could not load the dog", err)
	}

	// The caller is left out: booking refuses a walk with yourself.
	candidates, err := s.repo.NearbyWalkers(ctx, NearbyParams{
		Latitude:      p.Latitude,
		Longitude:     p.Longitude,
		ExcludeUserID: p.OwnerID,
		MaxDistanceM:  maxServiceRadiusKm * 1000,
		Limit:         candidateLimit,
	})
	if err != nil {
		return nil, apperr.Internal("walker_search_failed", "could not search walkers", err)
	}
	if len(candidates) == 0 {
		return []Match{}, nil
	}

	ids := make([]int64, len(candidates))
	for i, c := range candidates {
		ids[i] = c.WalkerID
	}
	end := p.ScheduledAt.Add(time.Duration(dog.AvgWalkTimeMinutes) * time.Minute)
	busyIDs, err := s.availability.BusyWalkers(ctx, ids, p.ScheduledAt, end)
	if err != nil {
		// Already an *apperr.Error from booking.
		return nil, err
	}
	busy := make(map[int64]bool, len(busyIDs))
	for _, id := range busyIDs {
		busy[id] = true
	}

	ageGroup := dog.AgeGroup(now)
	matches := make([]Match, 0, len(candidates))
	for _, c := range candidates {
		if busy[c.WalkerID] {
			continue
		}
		score, mismatches := fit(c, dog, ageGroup)
		matches = append(matches, Match{Candidate: c, Score: score, Mismatches: mismatches})
	}

	rank(matches)
	return matches[:min(len(matches), resultLimit)], nil
}

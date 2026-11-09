package matchmaking

import (
	"math"
	"time"
)

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

// SearchWalkersQuery is the query string of GET /walkers. ScheduledAt is
// RFC 3339; a "+hh:mm" offset has to be URL-encoded (%2B), or the "+" reads
// as a space. The json tags only name the fields in validation errors.
type SearchWalkersQuery struct {
	DogID       int64     `form:"dog_id" json:"dog_id" binding:"required,gt=0"`
	Latitude    *float64  `form:"lat" json:"lat" binding:"required,min=-90,max=90"`
	Longitude   *float64  `form:"lng" json:"lng" binding:"required,min=-180,max=180"`
	ScheduledAt time.Time `form:"scheduled_at" json:"scheduled_at" binding:"required"`
}

// WalkerMatchResponse is one walker in GET /walkers. DistanceKm is rounded to
// 0.1 km. MatchScore is 0-100; Mismatches names the dog fields the walker's
// profile doesn't cover (empty for a full match).
type WalkerMatchResponse struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	AvatarURL  *string  `json:"avatar_url"`
	DistanceKm float64  `json:"distance_km"`
	MatchScore int      `json:"match_score"`
	Mismatches []string `json:"mismatches"`
}

func avatarURL(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	url := avatarURLPrefix + *path
	return &url
}

// newSearchResponse always returns a non-nil slice, so no matches is
// `"data": []`, not `"data": null`.
func newSearchResponse(matches []Match) []WalkerMatchResponse {
	res := make([]WalkerMatchResponse, 0, len(matches))
	for _, m := range matches {
		res = append(res, WalkerMatchResponse{
			ID:         m.WalkerID,
			Name:       m.Name,
			AvatarURL:  avatarURL(m.AvatarPath),
			DistanceKm: math.Round(m.DistanceKm*10) / 10,
			MatchScore: m.Score,
			Mismatches: m.Mismatches,
		})
	}
	return res
}

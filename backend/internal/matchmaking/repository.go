package matchmaking

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"dogwalk/internal/platform/postgres"
)

// ErrDogNotFound is returned when the dog isn't the owner's or was removed.
var ErrDogNotFound = errors.New("dog not found")

// pickupPoint is the search's pickup point, latitude $1 and longitude $2, as
// a geography. ST_MakePoint is (x, y): longitude first. Written out wherever
// it's used rather than joined in from a CTE: a parameter expression is a
// constant to the planner, which the nearest-first index scan needs.
const pickupPoint = `ST_SetSRID(ST_MakePoint($2, $1), 4326)::geography`

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) GetDog(ctx context.Context, ownerID, dogID int64) (Dog, error) {
	const query = `
		SELECT size, energy_level, leash_behavior, temperament, is_reactive, is_escape_artist,
		       birth_date, avg_walk_time_minutes
		FROM dogs
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
	`

	var d Dog
	if err := r.db.GetContext(ctx, &d, query, dogID, ownerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Dog{}, ErrDogNotFound
		}
		return Dog{}, err
	}

	return d, nil
}

// candidateRow is what NearbyWalkers scans into: Candidate's []string fields
// can't be scan targets themselves (see postgres.TextArray).
type candidateRow struct {
	WalkerID              int64              `db:"user_id"`
	Name                  string             `db:"name"`
	AvatarPath            *string            `db:"avatar_path"`
	DistanceKm            float64            `db:"distance_km"`
	AcceptedSizes         postgres.TextArray `db:"accepted_sizes"`
	AcceptedEnergyLevels  postgres.TextArray `db:"accepted_energy_levels"`
	HandledLeashBehaviors postgres.TextArray `db:"handled_leash_behaviors"`
	HandledTemperaments   postgres.TextArray `db:"handled_temperaments"`
	AcceptedAgeGroups     postgres.TextArray `db:"accepted_age_groups"`
	HandlesReactiveDogs   bool               `db:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool               `db:"handles_escape_artists"`
}

// NearbyWalkers lists the bookable walkers whose service area covers the
// pickup point, nearest first, at most p.Limit of them.
//
// The plan must be a nearest-first scan of the partial
// walker_profiles_location_idx (it needs accepting_bookings in the WHERE)
// that stops once LIMIT walkers pass; "every walker in range, then sort" is
// the alternative, and costs ~100x more in a dense area. Two choices below
// keep the planner on it, checked with EXPLAIN ANALYZE on 300k walkers:
//
//   - The scan is bounded with a bare && on _ST_Expand, exactly the index
//     condition ST_DWithin expands to. Postgres estimates the && form well,
//     but estimates geography ST_DWithin at a few dozen rows however many
//     match, which prices the nearest-first plan as a full scan.
//   - Each walker's own radius is an ST_Distance comparison, not a second
//     ST_DWithin, for the same reason: with a per-row distance, ST_DWithin
//     is estimated at ~1 row.
//
// The LIMIT runs before the users join, so only the walkers kept are looked
// up. Distances use the sphere (use_spheroid = false), the model booking's
// haversine check uses, so a walker at the edge of their radius is in or out
// the same way in both, and the radius is capped at MaxDistanceM the same way
// booking caps it. Equal distances come back in no fixed order; rank breaks
// those ties.
func (r *sqlxRepository) NearbyWalkers(ctx context.Context, p NearbyParams) ([]Candidate, error) {
	const query = `
		SELECT c.user_id, u.name, u.avatar_path, c.distance_m / 1000 AS distance_km,
		       c.accepted_sizes, c.accepted_energy_levels, c.handled_leash_behaviors,
		       c.handled_temperaments, c.accepted_age_groups,
		       c.handles_reactive_dogs, c.handles_escape_artists
		FROM (
			SELECT wp.user_id, ST_Distance(wp.location, ` + pickupPoint + `, false) AS distance_m,
			       wp.accepted_sizes, wp.accepted_energy_levels, wp.handled_leash_behaviors,
			       wp.handled_temperaments, wp.accepted_age_groups,
			       wp.handles_reactive_dogs, wp.handles_escape_artists
			FROM walker_profiles AS wp
			WHERE wp.accepting_bookings
			  AND wp.user_id <> $3
			  AND wp.location && _ST_Expand(` + pickupPoint + `, $4)
			  AND ST_Distance(wp.location, ` + pickupPoint + `, false) <= LEAST(wp.service_radius_km * 1000, $4)
			ORDER BY wp.location <-> ` + pickupPoint + `
			LIMIT $5
		) AS c
		JOIN users AS u ON u.id = c.user_id
	`

	var rows []candidateRow
	if err := r.db.SelectContext(ctx, &rows, query,
		p.Latitude, p.Longitude, p.ExcludeUserID, p.MaxDistanceM, p.Limit,
	); err != nil {
		return nil, err
	}

	candidates := make([]Candidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, Candidate{
			WalkerID:              row.WalkerID,
			Name:                  row.Name,
			AvatarPath:            row.AvatarPath,
			DistanceKm:            row.DistanceKm,
			AcceptedSizes:         row.AcceptedSizes,
			AcceptedEnergyLevels:  row.AcceptedEnergyLevels,
			HandledLeashBehaviors: row.HandledLeashBehaviors,
			HandledTemperaments:   row.HandledTemperaments,
			AcceptedAgeGroups:     row.AcceptedAgeGroups,
			HandlesReactiveDogs:   row.HandlesReactiveDogs,
			HandlesEscapeArtists:  row.HandlesEscapeArtists,
		})
	}

	return candidates, nil
}

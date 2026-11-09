package matchmaking

import (
	"cmp"
	"slices"
)

// Criteria a walker is scored on, each named after the dog field it compares
// against. These names are what Match.Mismatches (and the API's mismatches)
// report.
const (
	criterionSize          = "size"
	criterionEnergyLevel   = "energy_level"
	criterionLeashBehavior = "leash_behavior"
	criterionAgeGroup      = "age_group"
	criterionTemperament   = "temperament"
	criterionReactive      = "is_reactive"
	criterionEscapeArtist  = "is_escape_artist"
)

// Criterion weights. Nothing about the dog filters a walker out; each
// criterion the walker covers earns its weight. The ones about handling the
// dog safely (size, reactivity, escaping) weigh most. A product rule, so it
// lives here and changes without a migration.
const (
	weightSize          = 3
	weightReactive      = 3
	weightEscapeArtist  = 2
	weightEnergyLevel   = 2
	weightLeashBehavior = 2
	weightAgeGroup      = 1
	weightTemperament   = 1
)

// fit scores how well a walker's profile covers the dog, 0-100: the share of
// the applicable weight they earn, rounded. The reactive and escape-artist
// criteria only apply when the dog is one, and otherwise count neither for
// nor against anyone. It also returns the criteria the walker misses, in a
// fixed order.
func fit(c Candidate, d Dog, ageGroup string) (int, []string) {
	var earned, possible int
	mismatches := []string{}
	check := func(name string, weight int, met bool) {
		possible += weight
		if met {
			earned += weight
		} else {
			mismatches = append(mismatches, name)
		}
	}

	check(criterionSize, weightSize, slices.Contains(c.AcceptedSizes, d.Size))
	if d.IsReactive {
		check(criterionReactive, weightReactive, c.HandlesReactiveDogs)
	}
	if d.IsEscapeArtist {
		check(criterionEscapeArtist, weightEscapeArtist, c.HandlesEscapeArtists)
	}
	check(criterionEnergyLevel, weightEnergyLevel, slices.Contains(c.AcceptedEnergyLevels, d.EnergyLevel))
	check(criterionLeashBehavior, weightLeashBehavior, slices.Contains(c.HandledLeashBehaviors, d.LeashBehavior))
	check(criterionAgeGroup, weightAgeGroup, slices.Contains(c.AcceptedAgeGroups, ageGroup))
	check(criterionTemperament, weightTemperament, slices.Contains(c.HandledTemperaments, d.Temperament))

	// possible is never 0: the unconditional criteria always count.
	return (earned*200 + possible) / (2 * possible), mismatches
}

// rank orders matches best first: highest score, then nearest, then lowest
// walker id so equal walkers keep a stable order between searches.
func rank(matches []Match) {
	slices.SortFunc(matches, func(a, b Match) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score),
			cmp.Compare(a.DistanceKm, b.DistanceKm),
			cmp.Compare(a.WalkerID, b.WalkerID),
		)
	})
}

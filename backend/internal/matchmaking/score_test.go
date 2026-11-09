package matchmaking

import (
	"slices"
	"testing"
	"time"
)

func fullWalker() Candidate {
	return Candidate{
		AcceptedSizes:         []string{"large"},
		AcceptedEnergyLevels:  []string{"high"},
		HandledLeashBehaviors: []string{"pulls"},
		HandledTemperaments:   []string{"stubborn"},
		AcceptedAgeGroups:     []string{ageGroupAdult},
		HandlesReactiveDogs:   true,
		HandlesEscapeArtists:  true,
	}
}

func TestFit(t *testing.T) {
	calm := Dog{Size: "large", EnergyLevel: "high", LeashBehavior: "pulls", Temperament: "stubborn"}
	hard := calm
	hard.IsReactive, hard.IsEscapeArtist = true, true

	noReactive := fullWalker()
	noReactive.HandlesReactiveDogs = false
	noSize := fullWalker()
	noSize.AcceptedSizes = []string{"small"}

	tests := []struct {
		name       string
		walker     Candidate
		dog        Dog
		score      int
		mismatches []string
	}{
		{"full match", fullWalker(), hard, 100, []string{}},
		// Reactive only counts for a reactive dog: missing it costs nothing here...
		{"reactive skill, calm dog", noReactive, calm, 100, []string{}},
		// ...and 3 of 14 points here.
		{"reactive skill, reactive dog", noReactive, hard, 79, []string{criterionReactive}},
		// 6 of the calm dog's 9 points.
		{"wrong size", noSize, calm, 67, []string{criterionSize}},
		{"nothing", Candidate{}, hard, 0, []string{
			criterionSize, criterionReactive, criterionEscapeArtist, criterionEnergyLevel,
			criterionLeashBehavior, criterionAgeGroup, criterionTemperament,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, mismatches := fit(tt.walker, tt.dog, ageGroupAdult)
			if score != tt.score || !slices.Equal(mismatches, tt.mismatches) {
				t.Errorf("fit = %d %v, want %d %v", score, mismatches, tt.score, tt.mismatches)
			}
		})
	}
}

func TestRank(t *testing.T) {
	m := func(id int64, score int, km float64) Match {
		return Match{Candidate: Candidate{WalkerID: id, DistanceKm: km}, Score: score}
	}
	matches := []Match{m(1, 80, 1), m(2, 100, 5), m(3, 80, 0.5), m(4, 80, 0.5)}
	rank(matches)

	var got []int64
	for _, x := range matches {
		got = append(got, x.WalkerID)
	}
	// Score first, then distance, then id.
	if want := []int64{2, 3, 4, 1}; !slices.Equal(got, want) {
		t.Errorf("rank = %v, want %v", got, want)
	}
}

func TestAgeGroup(t *testing.T) {
	now := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		birth time.Time
		want  string
	}{
		{time.Date(2023, 11, 10, 0, 0, 0, 0, time.UTC), ageGroupYoung}, // 2 the day before turning 3
		{time.Date(2023, 11, 9, 0, 0, 0, 0, time.UTC), ageGroupAdult},  // 3 today
		{time.Date(2018, 11, 10, 0, 0, 0, 0, time.UTC), ageGroupAdult}, // 7
		{time.Date(2018, 11, 9, 0, 0, 0, 0, time.UTC), ageGroupSenior}, // 8 today
	}
	for _, tt := range tests {
		if got := (Dog{BirthDate: tt.birth}).AgeGroup(now); got != tt.want {
			t.Errorf("AgeGroup(%s) = %s, want %s", tt.birth.Format(time.DateOnly), got, tt.want)
		}
	}
}

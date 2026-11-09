package matchmaking

import "time"

// Age groups a dog's birth date falls into, the values walker profiles list
// in accepted_age_groups. Never stored: a dog moves between groups as it
// ages, so it's always computed from "now".
const (
	ageGroupYoung  = "young"  // under 3 years
	ageGroupAdult  = "adult"  // 3-7 years
	ageGroupSenior = "senior" // 8 years and over
)

// Dog is the slice of the owner's dog that walkers are scored against, plus
// its walk length (the slot a walker must be free for).
type Dog struct {
	Size               string    `db:"size"`
	EnergyLevel        string    `db:"energy_level"`
	LeashBehavior      string    `db:"leash_behavior"`
	Temperament        string    `db:"temperament"`
	IsReactive         bool      `db:"is_reactive"`
	IsEscapeArtist     bool      `db:"is_escape_artist"`
	BirthDate          time.Time `db:"birth_date"`
	AvgWalkTimeMinutes int       `db:"avg_walk_time_minutes"`
}

// AgeGroup buckets the dog's age in whole years as of now.
func (d Dog) AgeGroup(now time.Time) string {
	switch age := ageInYears(d.BirthDate, now); {
	case age < 3:
		return ageGroupYoung
	case age < 8:
		return ageGroupAdult
	default:
		return ageGroupSenior
	}
}

func ageInYears(birth, now time.Time) int {
	years := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		years--
	}
	return years
}

// Candidate is a bookable walker whose service area covers the pickup point,
// with the walker-profile fields a dog is scored against. AvatarPath is
// relative to UPLOAD_DIR and nil when no avatar is set.
type Candidate struct {
	WalkerID              int64
	Name                  string
	AvatarPath            *string
	DistanceKm            float64
	AcceptedSizes         []string
	AcceptedEnergyLevels  []string
	HandledLeashBehaviors []string
	HandledTemperaments   []string
	AcceptedAgeGroups     []string
	HandlesReactiveDogs   bool
	HandlesEscapeArtists  bool
}

// Match is a candidate scored against the dog: Score is 0-100, and
// Mismatches names the criteria (see score.go) the walker doesn't cover.
type Match struct {
	Candidate
	Score      int
	Mismatches []string
}

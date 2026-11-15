package dog

import "time"

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

// birthDateLayout is the wire format of birth_date (a calendar date, no time).
const birthDateLayout = "2006-01-02"

// DogRequest is the body for both create and update (update is a full
// replace). Every column is NOT NULL, so every field is required. The
// pointer fields let `required` mean "present" rather than "non-zero": the
// booleans may be false, and the free-text fields may be sent as "" when
// there's nothing to say — they just can't be omitted or null.
type DogRequest struct {
	Name               string  `json:"name" binding:"required,max=100"`
	Breed              string  `json:"breed" binding:"required,max=100"`
	Sex                string  `json:"sex" binding:"required,oneof=male female"`
	BirthDate          string  `json:"birth_date" binding:"required,datetime=2006-01-02"`
	Size               string  `json:"size" binding:"required,oneof=toy small medium large giant"`
	EnergyLevel        string  `json:"energy_level" binding:"required,oneof=low moderate high very_high"`
	LeashBehavior      string  `json:"leash_behavior" binding:"required,oneof=calm pulls lunges reactive"`
	Temperament        string  `json:"temperament" binding:"required,oneof=independent stubborn aloof"`
	IsReactive         *bool   `json:"is_reactive" binding:"required"`
	IsEscapeArtist     *bool   `json:"is_escape_artist" binding:"required"`
	AvgWalkTimeMinutes *int    `json:"avg_walk_time_minutes" binding:"required,gt=0,max=180"` // chat.maxWalk relies on this cap
	FeedingPermissions *string `json:"feeding_permissions" binding:"required,max=2000"`
	SpecialNeeds       *string `json:"special_needs" binding:"required,max=2000"`
	VaccinationInfo    *string `json:"vaccination_info" binding:"required,max=2000"`
	OtherNotes         *string `json:"other_notes" binding:"required,max=2000"`
}

// attributes is only safe to call after binding succeeded, which guarantees
// every pointer is non-nil and BirthDate parses.
func (r DogRequest) attributes() Attributes {
	birthDate, _ := time.Parse(birthDateLayout, r.BirthDate)

	return Attributes{
		Name:               r.Name,
		Breed:              r.Breed,
		Sex:                r.Sex,
		BirthDate:          birthDate,
		Size:               r.Size,
		EnergyLevel:        r.EnergyLevel,
		LeashBehavior:      r.LeashBehavior,
		Temperament:        r.Temperament,
		IsReactive:         *r.IsReactive,
		IsEscapeArtist:     *r.IsEscapeArtist,
		AvgWalkTimeMinutes: *r.AvgWalkTimeMinutes,
		FeedingPermissions: *r.FeedingPermissions,
		SpecialNeeds:       *r.SpecialNeeds,
		VaccinationInfo:    *r.VaccinationInfo,
		OtherNotes:         *r.OtherNotes,
	}
}

type DogResponse struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Breed              string    `json:"breed"`
	Sex                string    `json:"sex"`
	BirthDate          string    `json:"birth_date"`
	Size               string    `json:"size"`
	EnergyLevel        string    `json:"energy_level"`
	LeashBehavior      string    `json:"leash_behavior"`
	Temperament        string    `json:"temperament"`
	IsReactive         bool      `json:"is_reactive"`
	IsEscapeArtist     bool      `json:"is_escape_artist"`
	AvgWalkTimeMinutes int       `json:"avg_walk_time_minutes"`
	FeedingPermissions string    `json:"feeding_permissions"`
	SpecialNeeds       string    `json:"special_needs"`
	VaccinationInfo    string    `json:"vaccination_info"`
	OtherNotes         string    `json:"other_notes"`
	AvatarURL          *string   `json:"avatar_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func newDogResponse(d Dog) DogResponse {
	res := DogResponse{
		ID:                 d.ID,
		Name:               d.Name,
		Breed:              d.Breed,
		Sex:                d.Sex,
		BirthDate:          d.BirthDate.Format(birthDateLayout),
		Size:               d.Size,
		EnergyLevel:        d.EnergyLevel,
		LeashBehavior:      d.LeashBehavior,
		Temperament:        d.Temperament,
		IsReactive:         d.IsReactive,
		IsEscapeArtist:     d.IsEscapeArtist,
		AvgWalkTimeMinutes: d.AvgWalkTimeMinutes,
		FeedingPermissions: d.FeedingPermissions,
		SpecialNeeds:       d.SpecialNeeds,
		VaccinationInfo:    d.VaccinationInfo,
		OtherNotes:         d.OtherNotes,
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
	}

	if d.AvatarPath != nil && *d.AvatarPath != "" {
		url := avatarURLPrefix + *d.AvatarPath
		res.AvatarURL = &url
	}

	return res
}

// newDogListResponse always returns a non-nil slice so an owner with no dogs
// gets `"data": []`, not `"data": null`.
func newDogListResponse(dogs []Dog) []DogResponse {
	res := make([]DogResponse, 0, len(dogs))
	for _, d := range dogs {
		res = append(res, newDogResponse(d))
	}
	return res
}

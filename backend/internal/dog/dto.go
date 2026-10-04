package dog

import "time"

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

// DogRequest is the body for both create and update (update is a full
// replace). Every column is NOT NULL, so every field is required. The
// pointer fields let `required` mean "present" rather than "non-zero": age 0
// is a valid puppy, and the three free-text fields may be sent as "" when
// there's nothing to say — they just can't be omitted or null.
type DogRequest struct {
	Name               string   `json:"name" binding:"required,max=100"`
	Age                *int     `json:"age" binding:"required,min=0"`
	Breed              string   `json:"breed" binding:"required,max=100"`
	SizeKg             *float64 `json:"size_kg" binding:"required,gt=0"`
	AvgWalkTimeMinutes *int     `json:"avg_walk_time_minutes" binding:"required,gt=0"`
	FeedingPermissions *string  `json:"feeding_permissions" binding:"required,max=2000"`
	SpecialNeeds       *string  `json:"special_needs" binding:"required,max=2000"`
	VaccinationInfo    *string  `json:"vaccination_info" binding:"required,max=2000"`
}

// attributes is only safe to call after binding succeeded, which guarantees
// every pointer is non-nil.
func (r DogRequest) attributes() Attributes {
	return Attributes{
		Name:               r.Name,
		Age:                *r.Age,
		Breed:              r.Breed,
		SizeKg:             *r.SizeKg,
		AvgWalkTimeMinutes: *r.AvgWalkTimeMinutes,
		FeedingPermissions: *r.FeedingPermissions,
		SpecialNeeds:       *r.SpecialNeeds,
		VaccinationInfo:    *r.VaccinationInfo,
	}
}

type DogResponse struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Age                int       `json:"age"`
	Breed              string    `json:"breed"`
	SizeKg             float64   `json:"size_kg"`
	AvgWalkTimeMinutes int       `json:"avg_walk_time_minutes"`
	FeedingPermissions string    `json:"feeding_permissions"`
	SpecialNeeds       string    `json:"special_needs"`
	VaccinationInfo    string    `json:"vaccination_info"`
	AvatarURL          *string   `json:"avatar_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func newDogResponse(d Dog) DogResponse {
	res := DogResponse{
		ID:                 d.ID,
		Name:               d.Name,
		Age:                d.Age,
		Breed:              d.Breed,
		SizeKg:             d.SizeKg,
		AvgWalkTimeMinutes: d.AvgWalkTimeMinutes,
		FeedingPermissions: d.FeedingPermissions,
		SpecialNeeds:       d.SpecialNeeds,
		VaccinationInfo:    d.VaccinationInfo,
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

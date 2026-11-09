package user

import "time"

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

// UpdateProfileRequest's location fields are pointers so a missing/null one
// is told apart from "" or 0 (0 is a real latitude). Whether all three are
// sent together is checked by the service, not here.
type UpdateProfileRequest struct {
	Name      string   `json:"name" binding:"required,max=100"`
	Phone     string   `json:"phone" binding:"required,max=32"`
	Address   *string  `json:"address" binding:"omitempty,min=1,max=500"`
	Latitude  *float64 `json:"latitude" binding:"omitempty,min=-90,max=90"`
	Longitude *float64 `json:"longitude" binding:"omitempty,min=-180,max=180"`
}

type ProfileResponse struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	Phone     string   `json:"phone"`
	AvatarURL *string  `json:"avatar_url"`
	Address   *string  `json:"address"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

func newProfileResponse(p Profile) ProfileResponse {
	res := ProfileResponse{
		ID:        p.ID,
		Name:      p.Name,
		Email:     p.Email,
		Phone:     p.Phone,
		Address:   p.Address,
		Latitude:  p.Latitude,
		Longitude: p.Longitude,
	}

	res.AvatarURL = avatarURL(p.AvatarPath)

	return res
}

// avatarURL maps a stored avatar path to its public URL, nil when unset.
func avatarURL(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	url := avatarURLPrefix + *path
	return &url
}

// WalkerProfileRequest is the walker profile body. Every list except
// handled_temperaments (ranking only) needs at least one value; `required` on
// a slice only rejects a missing/null list, so `[]` is valid there. The
// boolean pointers let `required` mean "present", so false is accepted.
// accepting_bookings isn't part of it: a new profile starts accepting, and
// only PUT /me/walker-profile/accepting-bookings changes it (an
// accepting_bookings sent here is an unknown field and ignored).
type WalkerProfileRequest struct {
	// max must match booking's maxPickupDistanceKm and matchmaking's
	// maxServiceRadiusKm, which bound how far a pickup can be.
	ServiceRadiusKm       int      `json:"service_radius_km" binding:"required,min=1,max=50"`
	AcceptedSizes         []string `json:"accepted_sizes" binding:"required,min=1,unique,dive,oneof=toy small medium large giant"`
	AcceptedEnergyLevels  []string `json:"accepted_energy_levels" binding:"required,min=1,unique,dive,oneof=low moderate high very_high"`
	HandledLeashBehaviors []string `json:"handled_leash_behaviors" binding:"required,min=1,unique,dive,oneof=calm pulls lunges reactive"`
	HandledTemperaments   []string `json:"handled_temperaments" binding:"required,unique,dive,oneof=independent stubborn aloof"`
	AcceptedAgeGroups     []string `json:"accepted_age_groups" binding:"required,min=1,unique,dive,oneof=young adult senior"`
	HandlesReactiveDogs   *bool    `json:"handles_reactive_dogs" binding:"required"`
	HandlesEscapeArtists  *bool    `json:"handles_escape_artists" binding:"required"`
}

// attributes is only safe to call after binding succeeded, which guarantees
// every pointer is non-nil.
func (r WalkerProfileRequest) attributes() WalkerAttributes {
	return WalkerAttributes{
		ServiceRadiusKm:       r.ServiceRadiusKm,
		AcceptedSizes:         r.AcceptedSizes,
		AcceptedEnergyLevels:  r.AcceptedEnergyLevels,
		HandledLeashBehaviors: r.HandledLeashBehaviors,
		HandledTemperaments:   r.HandledTemperaments,
		AcceptedAgeGroups:     r.AcceptedAgeGroups,
		HandlesReactiveDogs:   *r.HandlesReactiveDogs,
		HandlesEscapeArtists:  *r.HandlesEscapeArtists,
	}
}

// AcceptingBookingsRequest is the body of the walker's on/off switch. The
// pointer lets `required` mean "present", so false is accepted.
type AcceptingBookingsRequest struct {
	AcceptingBookings *bool `json:"accepting_bookings" binding:"required"`
}

type AcceptingBookingsResponse struct {
	AcceptingBookings bool      `json:"accepting_bookings"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func newAcceptingBookingsResponse(a AcceptingBookings) AcceptingBookingsResponse {
	return AcceptingBookingsResponse{
		AcceptingBookings: a.AcceptingBookings,
		UpdatedAt:         a.UpdatedAt,
	}
}

type WalkerProfileResponse struct {
	UserID                int64     `json:"user_id"`
	ServiceRadiusKm       int       `json:"service_radius_km"`
	AcceptedSizes         []string  `json:"accepted_sizes"`
	AcceptedEnergyLevels  []string  `json:"accepted_energy_levels"`
	HandledLeashBehaviors []string  `json:"handled_leash_behaviors"`
	HandledTemperaments   []string  `json:"handled_temperaments"`
	AcceptedAgeGroups     []string  `json:"accepted_age_groups"`
	HandlesReactiveDogs   bool      `json:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool      `json:"handles_escape_artists"`
	AcceptingBookings     bool      `json:"accepting_bookings"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

func newWalkerProfileResponse(w WalkerProfile) WalkerProfileResponse {
	return WalkerProfileResponse{
		UserID:                w.UserID,
		ServiceRadiusKm:       w.ServiceRadiusKm,
		AcceptedSizes:         w.AcceptedSizes,
		AcceptedEnergyLevels:  w.AcceptedEnergyLevels,
		HandledLeashBehaviors: w.HandledLeashBehaviors,
		HandledTemperaments:   w.HandledTemperaments,
		AcceptedAgeGroups:     w.AcceptedAgeGroups,
		HandlesReactiveDogs:   w.HandlesReactiveDogs,
		HandlesEscapeArtists:  w.HandlesEscapeArtists,
		AcceptingBookings:     w.AcceptingBookings,
		CreatedAt:             w.CreatedAt,
		UpdatedAt:             w.UpdatedAt,
	}
}

// PublicProfileResponse is GET /users/:id. Walker is null unless the user can
// be booked as a walker.
type PublicProfileResponse struct {
	ID        int64                 `json:"id"`
	Name      string                `json:"name"`
	AvatarURL *string               `json:"avatar_url"`
	Walker    *PublicWalkerResponse `json:"walker"`
}

// PublicWalkerResponse is the matchmaking side of a walker profile: what dogs
// they take and how far they go. The on/off switch and timestamps stay
// private to GET /me/walker-profile.
type PublicWalkerResponse struct {
	ServiceRadiusKm       int      `json:"service_radius_km"`
	AcceptedSizes         []string `json:"accepted_sizes"`
	AcceptedEnergyLevels  []string `json:"accepted_energy_levels"`
	HandledLeashBehaviors []string `json:"handled_leash_behaviors"`
	HandledTemperaments   []string `json:"handled_temperaments"`
	AcceptedAgeGroups     []string `json:"accepted_age_groups"`
	HandlesReactiveDogs   bool     `json:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool     `json:"handles_escape_artists"`
}

func newPublicProfileResponse(p PublicProfile) PublicProfileResponse {
	res := PublicProfileResponse{ID: p.ID, Name: p.Name, AvatarURL: avatarURL(p.AvatarPath)}
	if w := p.Walker; w != nil {
		res.Walker = &PublicWalkerResponse{
			ServiceRadiusKm:       w.ServiceRadiusKm,
			AcceptedSizes:         nonNil(w.AcceptedSizes),
			AcceptedEnergyLevels:  nonNil(w.AcceptedEnergyLevels),
			HandledLeashBehaviors: nonNil(w.HandledLeashBehaviors),
			HandledTemperaments:   nonNil(w.HandledTemperaments),
			AcceptedAgeGroups:     nonNil(w.AcceptedAgeGroups),
			HandlesReactiveDogs:   w.HandlesReactiveDogs,
			HandlesEscapeArtists:  w.HandlesEscapeArtists,
		}
	}
	return res
}

// nonNil keeps an empty list `[]` in JSON instead of `null`.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

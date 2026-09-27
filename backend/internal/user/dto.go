package user

// avatarURLPrefix must match the static mount in internal/app.
const avatarURLPrefix = "/uploads/"

type UpdateProfileRequest struct {
	Name  string `json:"name" binding:"required,max=100"`
	Phone string `json:"phone" binding:"required,max=32"`
}

type ProfileResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Phone     string  `json:"phone"`
	AvatarURL *string `json:"avatar_url"`
}

func newProfileResponse(p Profile) ProfileResponse {
	res := ProfileResponse{
		ID:    p.ID,
		Name:  p.Name,
		Email: p.Email,
		Phone: p.Phone,
	}

	if p.AvatarPath != nil && *p.AvatarPath != "" {
		url := avatarURLPrefix + *p.AvatarPath
		res.AvatarURL = &url
	}

	return res
}

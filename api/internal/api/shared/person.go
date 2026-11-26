package shared

import (
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

// PersonBody is the Person shape the REST API returns everywhere a person is
// named: a member or a placeholder.
type PersonBody struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Email         *string `json:"email"`
	AvatarURL     string  `json:"avatar_url"`
	IsPlaceholder bool    `json:"is_placeholder"`
}

func NewPerson(user domainuser.User) PersonBody {
	return PersonBody{
		ID:            user.ID.String(),
		Name:          user.Name,
		Email:         nullableEmail(user.Email),
		AvatarURL:     user.AvatarURL,
		IsPlaceholder: user.IsPlaceholder(),
	}
}

func nullableEmail(email string) *string {
	trimmed := email
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

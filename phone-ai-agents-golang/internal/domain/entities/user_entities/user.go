package user_entities

import (
	"errors"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	PasswordSalt string
	DisplayName  *string
	AvatarUrl    *string
	Bio          *string
}

func (u *User) Validate() error {
	if u.Email == "" {
		return errors.New("email cannot be empty")
	}
	if u.PasswordHash == "" {
		return errors.New("password cannot be empty")
	}
	if u.PasswordSalt == "" {
		return errors.New("password salt cannot be empty")
	}

	return nil
}

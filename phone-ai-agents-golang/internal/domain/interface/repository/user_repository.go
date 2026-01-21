package repository

import (
	"context"
	"your-girlfriend-golang/internal/domain/entities/user_entities"

	"github.com/google/uuid"
)

type UserRepository interface {
	Save(ctx context.Context, email, passwordHash, passwordSalt string) (*user_entities.User, error)
	GetByID(ctx context.Context, id string) (*user_entities.User, error)
	GetByEmail(ctx context.Context, email string) (*user_entities.User, error)
	UpdateUserPassword(ctx context.Context, id uuid.UUID, passwordHash, passwordSalt string) error
}

package repository

import (
	"context"
	"your-girlfriend-golang/internal/domain/entities/password_reset_token_entities"

	"github.com/google/uuid"
)

type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token string, userId uuid.UUID) (*password_reset_token_entities.PasswordResetToken, error)
	GetByToken(ctx context.Context, token string) (*password_reset_token_entities.PasswordResetToken, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

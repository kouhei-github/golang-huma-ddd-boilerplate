package repository

import (
	"context"
	"time"

	db "your-girlfriend-golang/internal/db/sqlc"
	"your-girlfriend-golang/internal/domain/entities/password_reset_token_entities"

	"github.com/google/uuid"
)

type PostgresPasswordResetTokenRepository struct {
	queries db.Querier
}

func NewPostgresPasswordResetTokenRepository(queries db.Querier) *PostgresPasswordResetTokenRepository {
	return &PostgresPasswordResetTokenRepository{queries: queries}
}

func (r *PostgresPasswordResetTokenRepository) Create(ctx context.Context, token string, userId uuid.UUID) (*password_reset_token_entities.PasswordResetToken, error) {
	expiresAt := time.Now().Add(24 * time.Hour)
	record, err := r.queries.CreatePasswordResetToken(ctx, db.CreatePasswordResetTokenParams{
		Token:     token,
		UserID:    userId,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, err
	}

	passwordResetToken := password_reset_token_entities.PasswordResetToken{
		Token:     record.Token,
		UserID:    record.UserID,
		ExpiresAt: record.ExpiresAt,
	}

	return &passwordResetToken, nil
}

func (r *PostgresPasswordResetTokenRepository) GetByToken(ctx context.Context, token string) (*password_reset_token_entities.PasswordResetToken, error) {
	record, err := r.queries.GetPasswordResetTokenByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	passwordResetToken := password_reset_token_entities.PasswordResetToken{
		Token:     record.Token,
		UserID:    record.UserID,
		ExpiresAt: record.ExpiresAt,
	}

	return &passwordResetToken, nil
}

func (r *PostgresPasswordResetTokenRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeletePasswordResetToken(ctx, id)
}

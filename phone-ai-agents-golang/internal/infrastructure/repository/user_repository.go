package repository

import (
	"context"

	db "your-girlfriend-golang/internal/db/sqlc"
	"your-girlfriend-golang/internal/domain/entities/user_entities"

	"github.com/google/uuid"
)

type PostgresUserRepository struct {
	queries db.Querier
}

func NewPostgresUserRepository(queries db.Querier) *PostgresUserRepository {
	return &PostgresUserRepository{queries: queries}
}

func (r *PostgresUserRepository) Save(ctx context.Context, email, passwordHash, passwordSalt string) (*user_entities.User, error) {
	record, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		PasswordSalt: passwordSalt,
	})

	if err != nil {
		return nil, err
	}

	user := user_entities.User{
		ID:           record.ID,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		PasswordSalt: record.PasswordSalt,
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*user_entities.User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	record, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return mapToUserEntity(record), nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*user_entities.User, error) {
	record, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return mapToUserEntity(record), nil
}

func (r *PostgresUserRepository) UpdateUserPassword(ctx context.Context, id uuid.UUID, passwordHash, passwordSalt string) error {
	return r.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
		PasswordSalt: passwordSalt,
	})
}

func mapToUserEntity(record db.User) *user_entities.User {
	var displayName, avatarUrl, bio *string
	if record.DisplayName.Valid {
		displayName = &record.DisplayName.String
	}
	if record.AvatarUrl.Valid {
		avatarUrl = &record.AvatarUrl.String
	}
	if record.Bio.Valid {
		bio = &record.Bio.String
	}

	return &user_entities.User{
		ID:           record.ID,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		PasswordSalt: record.PasswordSalt,
		DisplayName:  displayName,
		AvatarUrl:    avatarUrl,
		Bio:          bio,
	}
}

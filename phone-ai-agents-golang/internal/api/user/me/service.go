package me

import (
	"context"
	"your-girlfriend-golang/internal/domain/interface/repository"
	"your-girlfriend-golang/internal/utils"
)

type MeService struct {
	userRepository repository.UserRepository
}

func NewMeService(userRepository repository.UserRepository) *MeService {
	return &MeService{userRepository: userRepository}
}

func (s *MeService) GetMe(ctx context.Context, userID string) (*MeResponse, error) {
	user, err := s.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, utils.NewNotFoundError("ユーザーが見つかりませんでした。")
	}

	return &MeResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		DisplayName: user.DisplayName,
		AvatarUrl:   user.AvatarUrl,
		Bio:         user.Bio,
	}, nil
}

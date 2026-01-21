package me

import (
	"context"
	"your-girlfriend-golang/internal/api/middleware"
	"your-girlfriend-golang/internal/utils"
)

type MeHandler struct {
	service *MeService
}

func NewMeHandler(svc *MeService) *MeHandler {
	return &MeHandler{service: svc}
}

func (h *MeHandler) GetMe(ctx context.Context, input *MeInput) (*MeOutput, error) {
	user := middleware.GetAuthenticatedUser(ctx)
	if user == nil {
		return nil, utils.NewUnauthorizedError("認証が必要です。")
	}

	resp, err := h.service.GetMe(ctx, user.UserId)
	if err != nil {
		return nil, err
	}
	return &MeOutput{
		Body: resp,
	}, nil
}

package auth

import (
	"context"
	"your-girlfriend-golang/internal/utils"
)

type AuthenticationHandler struct {
	service *AuthenticationService
}

func NewAuthenticationHandler(svc *AuthenticationService) *AuthenticationHandler {
	return &AuthenticationHandler{
		service: svc,
	}
}

func (h *AuthenticationHandler) SignUpHandler(ctx context.Context, input *SignUpInput) (*SignUpOutput, error) {
	if err := utils.CustomValidator(input); err != nil {
		return nil, err
	}

	resp, err := h.service.SignUp(ctx, input)
	if err != nil {
		return nil, err
	}

	return &SignUpOutput{
		Body: resp,
	}, nil
}

func (h *AuthenticationHandler) SignInHandler(ctx context.Context, input *SignInInput) (*AuthenticatedOutput, error) {
	if err := utils.CustomValidator(input); err != nil {
		return nil, err
	}

	resp, err := h.service.SignIn(ctx, input)
	if err != nil {
		return nil, err
	}

	return &AuthenticatedOutput{
		Body: resp,
	}, nil
}

func (h *AuthenticationHandler) RefreshHandler(ctx context.Context, input *RefreshTokenInput) (*AuthenticatedOutput, error) {
	if err := utils.CustomValidator(input); err != nil {
		return nil, err
	}

	resp, err := h.service.Refresh(ctx, input)
	if err != nil {
		return nil, err
	}

	return &AuthenticatedOutput{
		Body: resp,
	}, nil
}

func (h *AuthenticationHandler) ForgotPasswordHandler(ctx context.Context, input *ForgotPasswordInput) (*ForgotPasswordOutput, error) {
	if err := utils.CustomValidator(input); err != nil {
		return nil, err
	}

	resp, err := h.service.ForgotPassword(ctx, input)
	if err != nil {
		return nil, err
	}

	return &ForgotPasswordOutput{
		Body: resp,
	}, nil
}

func (h *AuthenticationHandler) PasswordResetHandler(ctx context.Context, input *PasswordResetInput) (*PasswordResetOutput, error) {
	if err := utils.CustomValidator(input); err != nil {
		return nil, err
	}

	resp, err := h.service.PasswordReset(ctx, input)
	if err != nil {
		return nil, err
	}

	return &PasswordResetOutput{
		Body: resp,
	}, nil
}

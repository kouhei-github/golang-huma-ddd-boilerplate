package auth

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"
	"your-girlfriend-golang/internal/domain/interface/external"
	"your-girlfriend-golang/internal/domain/interface/repository"
	"your-girlfriend-golang/internal/utils"

	"github.com/google/uuid"
)

type AuthenticationService struct {
	passwordHash                 external.PasswordHash
	userRepository               repository.UserRepository
	jwtToken                     external.JwtToken
	email                        external.Email
	passwordResetTokenRepository repository.PasswordResetTokenRepository
}

func NewAuthenticationService(passwordHash external.PasswordHash, userRepository repository.UserRepository, jwtToken external.JwtToken, email external.Email, passwordResetTokenRepository repository.PasswordResetTokenRepository) *AuthenticationService {
	return &AuthenticationService{passwordHash: passwordHash, userRepository: userRepository, jwtToken: jwtToken, email: email, passwordResetTokenRepository: passwordResetTokenRepository}
}

func (s *AuthenticationService) SignUp(ctx context.Context, input *SignUpInput) (*SignUpResponse, error) {
	email := input.Body.Email
	password := input.Body.Password

	hashed, err := s.passwordHash.GenerateHash([]byte(password), nil)
	if err != nil {
		fmt.Println(err)
		return nil, utils.NewBadRequestError("ハッシュに失敗しました。")
	}

	encodedHash := base64.StdEncoding.EncodeToString(hashed.Hash)
	encodedSalt := base64.StdEncoding.EncodeToString(hashed.Salt)

	user, err := s.userRepository.Save(ctx, email, encodedHash, encodedSalt)
	if err != nil {
		fmt.Println(err)
		return nil, utils.NewBadRequestError("ユーザーの保存に失敗しました。")
	}

	return &SignUpResponse{
		Id:    user.ID.String(),
		Email: user.Email,
	}, nil
}

func (s *AuthenticationService) SignIn(ctx context.Context, input *SignInInput) (*AuthenticatedResponse, error) {
	user, err := s.userRepository.GetByEmail(ctx, input.Body.Email)
	if err != nil {
		return nil, utils.NewBadRequestError("ユーザーが見つかりませんでした。")
	}

	// Base64デコードしてハッシュとソルトを取得
	storedHash, err := base64.StdEncoding.DecodeString(user.PasswordHash)
	if err != nil {
		return nil, utils.NewBadRequestError("認証に失敗しました。")
	}

	storedSalt, err := base64.StdEncoding.DecodeString(user.PasswordSalt)
	if err != nil {
		return nil, utils.NewBadRequestError("認証に失敗しました。")
	}

	// パスワード検証
	if err := s.passwordHash.Compare(storedHash, storedSalt, []byte(input.Body.Password)); err != nil {
		return nil, utils.NewBadRequestError("メールアドレスまたはパスワードが正しくありません。")
	}

	tokenPair, err := s.jwtToken.GenerateTokenPair(user.ID.String())
	if err != nil {
		return nil, utils.NewBadRequestError("JWTトークン生成に失敗しました。")
	}

	return &AuthenticatedResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.AccessTokenExpiresIn,
	}, nil
}

func (s *AuthenticationService) Refresh(ctx context.Context, input *RefreshTokenInput) (*AuthenticatedResponse, error) {
	jwtClaims, err := s.jwtToken.ValidateToken(input.Body.RefreshToken)
	if err != nil {
		return nil, utils.NewUnauthorizedError("Invalid token")
	}
	if jwtClaims.ExpiresAt.Compare(time.Now()) < 0 {
		return nil, utils.NewUnauthorizedError("Token has expired")
	}
	tokenPair, err := s.jwtToken.GenerateTokenPair(jwtClaims.UserID)
	if err != nil {
		return nil, utils.NewBadRequestError("JWTトークン生成に失敗しました。")
	}

	return &AuthenticatedResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.AccessTokenExpiresIn,
	}, nil
}

func (s *AuthenticationService) ForgotPassword(ctx context.Context, input *ForgotPasswordInput) (*ForgotPasswordResponse, error) {
	email := input.Body.Email
	user, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return nil, utils.NewNotFoundError("User not found")
	}

	passwordResetToken, err := s.passwordResetTokenRepository.Create(ctx, uuid.New().String(), user.ID)
	if err != nil {
		return nil, utils.NewBadRequestError("パスワードリセットトークンの生成に失敗しました。")
	}

	body := passwordResetToken.GenerateEmailBody()
	// メール送信
	err = s.email.Send(ctx, email, "パスワードリセット", body)
	if err != nil {
		return nil, utils.NewBadRequestError("メール送信に失敗しました。")
	}

	return &ForgotPasswordResponse{Message: "パスワードリセットメールを送信しました。"}, nil
}

func (s *AuthenticationService) PasswordReset(ctx context.Context, input *PasswordResetInput) (*PasswordResetResponse, error) {
	email := input.Body.Email
	user, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return nil, utils.NewNotFoundError("User not found")
	}
	fmt.Println(input.Body.Token)
	passwordResetToken, err := s.passwordResetTokenRepository.GetByToken(ctx, input.Body.Token)
	if err != nil {
		fmt.Println(err)
		return nil, utils.NewBadRequestError("パスワードリセットトークンが見つかりませんでした。")
	}

	if passwordResetToken.IsExpire() {
		return nil, utils.NewBadRequestError("パスワードリセットトークンが期限切れです。")
	}

	if passwordResetToken.UserID != user.ID {
		return nil, utils.NewBadRequestError("パスワードリセットトークンが不正です。")
	}

	hashed, err := s.passwordHash.GenerateHash([]byte(input.Body.Password), nil)
	if err != nil {
		fmt.Println(err)
		return nil, utils.NewBadRequestError("ハッシュに失敗しました。")
	}

	encodedHash := base64.StdEncoding.EncodeToString(hashed.Hash)
	encodedSalt := base64.StdEncoding.EncodeToString(hashed.Salt)

	err = s.userRepository.UpdateUserPassword(ctx, user.ID, encodedHash, encodedSalt)
	if err != nil {
		return nil, utils.NewBadRequestError("パスワードの更新に失敗しました。")
	}

	return &PasswordResetResponse{
		Message: "パスワードの更新に成功しました。",
	}, nil
}

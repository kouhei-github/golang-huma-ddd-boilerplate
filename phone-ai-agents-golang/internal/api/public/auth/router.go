package auth

import (
	"github.com/danielgtaylor/huma/v2"
)

func RegisterAuthRoutes(api huma.API, ctrl *AuthenticationHandler) {
	huma.Register(api, huma.Operation{
		OperationID: "register",
		Method:      "POST",
		Path:        "/api/public/register",
		Summary:     "ユーザー登録",
		Tags:        []string{"Auth"},
	}, ctrl.SignUpHandler)

	huma.Register(api, huma.Operation{
		OperationID: "signIn",
		Method:      "POST",
		Path:        "/api/public/signin",
		Summary:     "ログイン",
		Tags:        []string{"Auth"},
	}, ctrl.SignInHandler)

	huma.Register(api, huma.Operation{
		OperationID: "refresh",
		Method:      "POST",
		Path:        "/api/public/refresh",
		Summary:     "トークンリフレッシュ",
		Tags:        []string{"Auth"},
	}, ctrl.RefreshHandler)

	huma.Register(api, huma.Operation{
		OperationID: "forgotPassword",
		Method:      "POST",
		Path:        "/api/public/forgot-password",
		Summary:     "パスワード忘却時のリセットメール送信",
		Tags:        []string{"Auth"},
	}, ctrl.ForgotPasswordHandler)

	huma.Register(api, huma.Operation{
		OperationID: "passwordReset",
		Method:      "POST",
		Path:        "/api/public/password-reset",
		Summary:     "パスワードリセット",
		Tags:        []string{"Auth"},
	}, ctrl.PasswordResetHandler)

}

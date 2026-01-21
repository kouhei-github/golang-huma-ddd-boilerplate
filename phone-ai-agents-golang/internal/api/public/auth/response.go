package auth

type SignUpResponse struct {
	Id    string `json:"id" doc:"ユーザーのID"`
	Email string `json:"email" doc:"ユーザーのメールアドレス"`
}

type SignUpOutput struct {
	Body *SignUpResponse
}

type AuthenticatedResponse struct {
	AccessToken  string `json:"access_token" doc:"アクセストークン"`
	RefreshToken string `json:"refresh_token" doc:"リフレッシュトークン"`
	ExpiresIn    int64  `json:"expires_in" doc:"アクセストークンの有効期限"`
}

type AuthenticatedOutput struct {
	Body *AuthenticatedResponse
}

type ForgotPasswordResponse struct {
	Message string `json:"message" doc:"パスワードリセットの結果メッセージ"`
}

type ForgotPasswordOutput struct {
	Body *ForgotPasswordResponse
}

type PasswordResetResponse struct {
	Message string `json:"message" doc:"パスワードリセットの結果メッセージ"`
}

type PasswordResetOutput struct {
	Body *PasswordResetResponse
}

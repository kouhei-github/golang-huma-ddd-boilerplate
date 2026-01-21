package auth

type SignUpBody struct {
	Email    string `json:"email" doc:"ユーザーのメールアドレス" validate:"required,email"`
	Password string `json:"password" doc:"ユーザーのパスワード" validate:"required,min=8,max=100"`
}
type SignUpInput struct {
	Body SignUpBody
}

type SignInBody struct {
	Email    string `json:"email" doc:"ユーザーのメールアドレス" validate:"required,email"`
	Password string `json:"password" doc:"ユーザーのパスワード" validate:"required,min=8,max=100"`
}
type SignInInput struct {
	Body SignInBody
}

type RefreshTokenBody struct {
	RefreshToken string `json:"refresh_token" doc:"リフレッシュトークン" validate:"required"`
}

type RefreshTokenInput struct {
	Body RefreshTokenBody
}

type ForgotPasswordBody struct {
	Email string `json:"email" doc:"ユーザーのメールアドレス" validate:"required,email"`
}
type ForgotPasswordInput struct {
	Body ForgotPasswordBody
}

type PasswordResetBody struct {
	Email    string `json:"email" doc:"ユーザーのメールアドレス" validate:"required,email"`
	Token    string `json:"token" doc:"パスワードリセットトークン" validate:"required"`
	Password string `json:"password" doc:"ユーザーのパスワード" validate:"required,min=8,max=100"`
}
type PasswordResetInput struct {
	Body PasswordResetBody
}

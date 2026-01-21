package me

type MeResponse struct {
	ID          string  `json:"id" doc:"ユーザーのID"`
	Email       string  `json:"email" doc:"ユーザーのメールアドレス"`
	DisplayName *string `json:"display_name,omitempty" doc:"ユーザーの表示名"`
	AvatarUrl   *string `json:"avatar_url,omitempty" doc:"ユーザーのアバターURL"`
	Bio         *string `json:"bio,omitempty" doc:"ユーザーのプロフィール情報"`
}

type MeOutput struct {
	Body *MeResponse
}

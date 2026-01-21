package password_reset_token_entities

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PasswordResetToken struct {
	Token     string    `json:"token"`
	UserID    uuid.UUID `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (prt *PasswordResetToken) Validate() error {
	if prt.Token == "" {
		return errors.New("token cannot be empty")
	}
	if prt.UserID == uuid.Nil {
		return errors.New("user ID cannot be empty")
	}
	if prt.ExpiresAt.IsZero() {
		return errors.New("expires at cannot be empty")
	}
	return nil
}

func (prt *PasswordResetToken) GenerateEmailBody() string {
	return fmt.Sprintf(`パスワード再設定のご案内

		いつもご利用いただきありがとうございます。
		お客様のアカウントでパスワードの再設定リクエストが行われました。
		
		以下のコードを入力して、新しいパスワードの設定を完了してください：
		%s
		
		※このトークンの有効期限は24時間です。
		※本メールに心当たりがない場合は、このメールを破棄してください。`, prt.Token)
}

func (prt *PasswordResetToken) IsExpire() bool {
	return prt.ExpiresAt.Before(time.Now())
}

-- 000002_create_password_reset_tokens_table.up.sql
-- パスワードリセットトークンテーブルの作成

CREATE TABLE password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- インデックス
CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_tokens_token ON password_reset_tokens(token);
CREATE INDEX idx_password_reset_tokens_expires_at ON password_reset_tokens(expires_at);

-- コメント
COMMENT ON TABLE password_reset_tokens IS 'パスワードリセットトークンテーブル';
COMMENT ON COLUMN password_reset_tokens.id IS 'トークンID（UUID）';
COMMENT ON COLUMN password_reset_tokens.user_id IS 'ユーザーID（外部キー）';
COMMENT ON COLUMN password_reset_tokens.token IS 'リセットトークン';
COMMENT ON COLUMN password_reset_tokens.expires_at IS 'トークン有効期限';
COMMENT ON COLUMN password_reset_tokens.created_at IS '作成日時';

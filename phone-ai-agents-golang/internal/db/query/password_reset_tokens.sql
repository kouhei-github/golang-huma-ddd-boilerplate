-- password_reset_tokens.sql
-- パスワードリセットトークン関連のクエリ定義

-- name: CreatePasswordResetToken :one
-- トークンを作成
INSERT INTO password_reset_tokens (user_id, token, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetPasswordResetTokenByToken :one
-- トークン文字列で取得（有効期限チェック含む）
SELECT * FROM password_reset_tokens
WHERE token = $1
  AND expires_at > NOW()
LIMIT 1;

-- name: DeletePasswordResetToken :exec
-- トークンを削除（使用後）
DELETE FROM password_reset_tokens
WHERE id = $1;

-- name: DeletePasswordResetTokensByUserID :exec
-- ユーザーの全トークンを削除
DELETE FROM password_reset_tokens
WHERE user_id = $1;

-- name: DeleteExpiredPasswordResetTokens :execrows
-- 期限切れトークンを一括削除（バッチ用）
DELETE FROM password_reset_tokens
WHERE expires_at <= NOW();

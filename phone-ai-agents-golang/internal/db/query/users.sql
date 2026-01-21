-- uses.sql
-- ユーザー関連のクエリ定義

-- name: CreateUser :one
-- ユーザーを作成
INSERT INTO users (email, password_hash, password_salt)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByID :one
-- IDでユーザーを取得
SELECT * FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserByEmail :one
-- メールアドレスでユーザーを取得（ログイン認証用）
SELECT * FROM users
WHERE email = $1
LIMIT 1;

-- name: UpdateUserProfile :one
-- プロフィールを更新
UPDATE users
SET
    display_name = $2,
    avatar_url = $3,
    bio = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
-- パスワードを更新
UPDATE users
SET
    password_hash = $2,
    password_salt = $3,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteUser :exec
-- ユーザーを削除
DELETE FROM users
WHERE id = $1;

-- name: ExistsUserByEmail :one
-- メールアドレスの重複チェック
SELECT EXISTS (
    SELECT 1 FROM users
    WHERE email = $1
) AS exists;

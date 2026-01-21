-- categories.sql
-- カテゴリ関連のクエリ定義

-- name: CreateCategory :one
-- カテゴリを作成
INSERT INTO categories (user_id, name, color)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetCategoryByID :one
-- IDでカテゴリを取得
SELECT * FROM categories
WHERE id = $1
LIMIT 1;

-- name: ListCategoriesByUserID :many
-- ユーザーのカテゴリ一覧を取得（作成日順）
SELECT * FROM categories
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: UpdateCategory :one
-- カテゴリを更新
UPDATE categories
SET
    name = $2,
    color = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCategory :exec
-- カテゴリを削除
DELETE FROM categories
WHERE id = $1;

-- name: CountCategoriesByUserID :one
-- ユーザーのカテゴリ数を取得
SELECT COUNT(*) AS count FROM categories
WHERE user_id = $1;

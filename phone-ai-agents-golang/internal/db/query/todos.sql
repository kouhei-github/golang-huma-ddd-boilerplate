-- todos.sql
-- TODO関連のクエリ定義

-- name: CreateTodo :one
-- TODOを作成
INSERT INTO todos (user_id, category_id, title, description, due_date, priority)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTodoByID :one
-- IDでTODOを取得
SELECT * FROM todos
WHERE id = $1
LIMIT 1;

-- name: GetTodoByIDWithCategory :one
-- カテゴリ情報も含めてTODOを取得（JOIN）
SELECT
    t.id,
    t.user_id,
    t.category_id,
    t.title,
    t.description,
    t.due_date,
    t.priority,
    t.status,
    t.created_at,
    t.updated_at,
    c.name AS category_name,
    c.color AS category_color
FROM todos t
LEFT JOIN categories c ON t.category_id = c.id
WHERE t.id = $1
LIMIT 1;

-- name: ListTodosByUserID :many
-- ユーザーのTODO一覧を取得（基本）
SELECT * FROM todos
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListTodosByUserIDWithFilters :many
-- フィルタ付きTODO一覧を取得
-- status, priority, category_id, 期限範囲でフィルタ可能
SELECT * FROM todos
WHERE user_id = $1
  AND (sqlc.narg('status')::todo_status IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('priority')::todo_priority IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('category_id')::uuid IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('due_date_from')::timestamptz IS NULL OR due_date >= sqlc.narg('due_date_from'))
  AND (sqlc.narg('due_date_to')::timestamptz IS NULL OR due_date <= sqlc.narg('due_date_to'))
ORDER BY
    CASE WHEN due_date IS NULL THEN 1 ELSE 0 END,
    due_date ASC,
    created_at DESC
LIMIT sqlc.narg('limit_count')::int
OFFSET sqlc.narg('offset_count')::int;

-- name: UpdateTodo :one
-- TODOを更新
UPDATE todos
SET
    title = $2,
    description = $3,
    due_date = $4,
    priority = $5,
    category_id = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateTodoStatus :one
-- TODOのステータスのみ更新
UPDATE todos
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteTodo :exec
-- TODOを削除
DELETE FROM todos
WHERE id = $1;

-- name: CountTodosByUserID :one
-- ユーザーのTODO数を取得
SELECT COUNT(*) AS count FROM todos
WHERE user_id = $1;

-- name: CountTodosByStatus :many
-- ステータス別TODO数を取得（ダッシュボード用）
SELECT status, COUNT(*) AS count
FROM todos
WHERE user_id = $1
GROUP BY status;

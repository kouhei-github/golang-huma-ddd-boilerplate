-- subtasks.sql
-- サブタスク関連のクエリ定義

-- name: CreateSubtask :one
-- サブタスクを作成
INSERT INTO subtasks (todo_id, title, sort_order)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetSubtaskByID :one
-- IDでサブタスクを取得
SELECT * FROM subtasks
WHERE id = $1
LIMIT 1;

-- name: ListSubtasksByTodoID :many
-- TODOのサブタスク一覧を取得（sort_order順）
SELECT * FROM subtasks
WHERE todo_id = $1
ORDER BY sort_order ASC, created_at ASC;

-- name: UpdateSubtask :one
-- サブタスクを更新
UPDATE subtasks
SET
    title = $2,
    is_completed = $3,
    sort_order = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateSubtaskCompletion :one
-- サブタスクの完了状態のみ更新
UPDATE subtasks
SET
    is_completed = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSubtask :exec
-- サブタスクを削除
DELETE FROM subtasks
WHERE id = $1;

-- name: DeleteSubtasksByTodoID :exec
-- TODOの全サブタスクを削除
DELETE FROM subtasks
WHERE todo_id = $1;

-- name: GetMaxSortOrderByTodoID :one
-- TODOの最大sort_orderを取得（新規作成時のsort_order決定用）
SELECT COALESCE(MAX(sort_order), 0) AS max_sort_order
FROM subtasks
WHERE todo_id = $1;

-- name: BulkUpdateSubtaskOrder :exec
-- サブタスクの並び順を一括更新
UPDATE subtasks
SET
    sort_order = $2,
    updated_at = NOW()
WHERE id = $1;

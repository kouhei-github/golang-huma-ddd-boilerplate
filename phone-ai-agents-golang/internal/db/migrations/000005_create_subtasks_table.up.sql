-- 000005_create_subtasks_table.up.sql
-- サブタスクテーブルの作成

CREATE TABLE subtasks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    todo_id UUID NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- インデックス
CREATE INDEX idx_subtasks_todo_id ON subtasks(todo_id);
CREATE INDEX idx_subtasks_todo_id_sort_order ON subtasks(todo_id, sort_order);

-- コメント
COMMENT ON TABLE subtasks IS 'サブタスクテーブル';
COMMENT ON COLUMN subtasks.id IS 'サブタスクID（UUID）';
COMMENT ON COLUMN subtasks.todo_id IS 'TODOID（外部キー）';
COMMENT ON COLUMN subtasks.title IS 'サブタスクタイトル';
COMMENT ON COLUMN subtasks.is_completed IS '完了フラグ';
COMMENT ON COLUMN subtasks.sort_order IS '並び順';
COMMENT ON COLUMN subtasks.created_at IS '作成日時';
COMMENT ON COLUMN subtasks.updated_at IS '更新日時';

-- 000004_create_todos_table.up.sql
-- TODOテーブルの作成

-- ENUM型の定義
CREATE TYPE todo_priority AS ENUM ('low', 'medium', 'high', 'urgent');
CREATE TYPE todo_status AS ENUM ('pending', 'in_progress', 'completed');

CREATE TABLE todos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    due_date TIMESTAMP WITH TIME ZONE,
    priority todo_priority NOT NULL DEFAULT 'medium',
    status todo_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- インデックス
CREATE INDEX idx_todos_user_id ON todos(user_id);
CREATE INDEX idx_todos_category_id ON todos(category_id);
CREATE INDEX idx_todos_user_id_status ON todos(user_id, status);
CREATE INDEX idx_todos_user_id_priority ON todos(user_id, priority);
CREATE INDEX idx_todos_due_date ON todos(due_date) WHERE due_date IS NOT NULL;

-- コメント
COMMENT ON TABLE todos IS 'TODOタスクテーブル';
COMMENT ON COLUMN todos.id IS 'TODOID（UUID）';
COMMENT ON COLUMN todos.user_id IS 'ユーザーID（外部キー）';
COMMENT ON COLUMN todos.category_id IS 'カテゴリID（外部キー、NULL可）';
COMMENT ON COLUMN todos.title IS 'タスクタイトル';
COMMENT ON COLUMN todos.description IS 'タスク詳細';
COMMENT ON COLUMN todos.due_date IS '期限日時';
COMMENT ON COLUMN todos.priority IS '優先度（low, medium, high, urgent）';
COMMENT ON COLUMN todos.status IS 'ステータス（pending, in_progress, completed）';
COMMENT ON COLUMN todos.created_at IS '作成日時';
COMMENT ON COLUMN todos.updated_at IS '更新日時';

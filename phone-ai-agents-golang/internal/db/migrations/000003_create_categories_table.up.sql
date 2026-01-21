-- 000003_create_categories_table.up.sql
-- カテゴリテーブルの作成

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    color VARCHAR(7),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_categories_user_id_name UNIQUE (user_id, name)
);

-- インデックス
CREATE INDEX idx_categories_user_id ON categories(user_id);

-- コメント
COMMENT ON TABLE categories IS 'TODOカテゴリテーブル';
COMMENT ON COLUMN categories.id IS 'カテゴリID（UUID）';
COMMENT ON COLUMN categories.user_id IS 'ユーザーID（外部キー）';
COMMENT ON COLUMN categories.name IS 'カテゴリ名';
COMMENT ON COLUMN categories.color IS 'UI表示用カラーコード（例: #FF5733）';
COMMENT ON COLUMN categories.created_at IS '作成日時';
COMMENT ON COLUMN categories.updated_at IS '更新日時';

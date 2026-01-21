# Database Layer

データベーススキーマ、マイグレーション、SQLCによる型安全なクエリ生成を管理。

## ディレクトリ構成

```
db/
├── migrations/    # SQLマイグレーションファイル
├── query/         # SQLクエリ定義（SQLC用）
└── sqlc/          # SQLC自動生成コード（編集禁止）
```

## 技術スタック

- **データベース**: PostgreSQL
- **マイグレーション**: golang-migrate
- **クエリ生成**: SQLC

## SQLC設定（sqlc.yaml）

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "internal/db/query"
    schema: "internal/db/migrations"
    gen:
      go:
        package: "sqlc"
        out: "internal/db/sqlc"
        sql_package: "pgx/v5"
        emit_json_tags: true
        emit_interface: true
        overrides:
          - db_type: "uuid"
            go_type:
              import: "github.com/google/uuid"
              type: "UUID"
          - db_type: "timestamptz"
            go_type: "time.Time"
          - db_type: "timestamp"
            go_type: "time.Time"
```

## migrations/

### ファイル命名規則

```
{6桁連番}_{説明}.up.sql    # 適用用
{6桁連番}_{説明}.down.sql  # ロールバック用
```

例:
```
000001_create_users_table.up.sql
000001_create_users_table.down.sql
000002_create_items_table.up.sql
000002_create_items_table.down.sql
```

### マイグレーションファイルの書き方

#### UP（適用）

```sql
-- 000001_create_users_table.up.sql

-- UUID拡張（最初のマイグレーションで）
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cognito_id VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    family_name VARCHAR(100),
    given_name VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- インデックスは必ず作成
CREATE INDEX idx_users_cognito_id ON users(cognito_id);
CREATE INDEX idx_users_email ON users(email);

-- コメントでテーブルの説明を追加
COMMENT ON TABLE users IS 'ユーザー情報';
COMMENT ON COLUMN users.cognito_id IS 'CognitoユーザーID';
```

#### DOWN（ロールバック）

```sql
-- 000001_create_users_table.down.sql

DROP TABLE IF EXISTS users;
```

### 外部キー制約

```sql
CREATE TABLE items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_items_user_id ON items(user_id);
```

## query/

SQLCが読み込むクエリ定義ファイル。

### ファイル構成

```
query/
├── users.sql      # ユーザー関連クエリ
├── items.sql      # アイテム関連クエリ
└── ...
```

### クエリ定義の書き方

```sql
-- name: GetUserByID :one
-- ユーザーIDでユーザーを取得
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: GetUserByCognitoID :one
-- CognitoIDでユーザーを取得
SELECT * FROM users WHERE cognito_id = $1 LIMIT 1;

-- name: ListUsers :many
-- 全ユーザーを取得（作成日降順）
SELECT * FROM users ORDER BY created_at DESC;

-- name: ListUsersByTenantID :many
-- テナントIDでユーザー一覧を取得
SELECT * FROM users WHERE tenant_id = $1 ORDER BY created_at DESC;

-- name: CreateUser :one
-- ユーザーを作成
INSERT INTO users (cognito_id, email, family_name, given_name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateUser :one
-- ユーザー情報を更新
UPDATE users
SET family_name = $2, given_name = $3, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
-- ユーザーを削除
DELETE FROM users WHERE id = $1;

-- name: CountUsersByTenantID :one
-- テナントのユーザー数をカウント
SELECT COUNT(*) FROM users WHERE tenant_id = $1;
```

### クエリタイプ

| タイプ | 用途 | 戻り値 |
|--------|------|--------|
| `:one` | 1件取得 | `(*Row, error)` |
| `:many` | 複数件取得 | `([]Row, error)` |
| `:exec` | 実行のみ | `error` |
| `:execrows` | 影響行数取得 | `(int64, error)` |
| `:execresult` | 結果取得 | `(sql.Result, error)` |

### 複雑なクエリ例

#### JOIN

```sql
-- name: GetUserWithTenant :one
SELECT
    u.*,
    t.name as tenant_name
FROM users u
JOIN tenants t ON u.tenant_id = t.id
WHERE u.id = $1;
```

#### ページネーション

```sql
-- name: ListUsersPaginated :many
SELECT * FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
```

#### 条件付きフィルタ

```sql
-- name: ListUsersFiltered :many
SELECT * FROM users
WHERE
    ($1::uuid IS NULL OR tenant_id = $1)
    AND ($2::text IS NULL OR email ILIKE '%' || $2 || '%')
ORDER BY created_at DESC;
```

## sqlc/（自動生成）

**このディレクトリ内のファイルは編集禁止**

SQLCが生成するファイル:
- `db.go` - データベース接続インターフェース
- `models.go` - テーブルに対応する構造体
- `querier.go` - クエリメソッドインターフェース
- `*.sql.go` - 各クエリファイルに対応するメソッド実装

### 生成されるインターフェース

```go
type Querier interface {
    GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
    ListUsers(ctx context.Context) ([]User, error)
    CreateUser(ctx context.Context, arg CreateUserParams) (User, error)
    // ...
}
```

### 使用方法

```go
import "phone-ai-agents-golang/internal/db/sqlc"

// Querierインターフェースを使用
func NewUserRepository(queries sqlc.Querier) repository.UserRepository {
    return &userRepository{queries: queries}
}
```

## コマンド

```bash
# SQLC生成
make sqlc-generate
# または
sqlc generate

# マイグレーション適用
make migrate-up

# マイグレーションロールバック
make migrate-down

# マイグレーション状態確認
make migrate-status

# 新規マイグレーション作成
make migrate-create name=create_xxx_table
```

## 注意事項

- `sqlc/`内のファイルは絶対に手動編集しない
- マイグレーションファイルは必ずペア（up/down）で作成
- 本番環境でのDOWNマイグレーションは慎重に
- インデックスは適切に作成（特にFKカラム）
- `ON DELETE CASCADE`の使用は設計に応じて判断

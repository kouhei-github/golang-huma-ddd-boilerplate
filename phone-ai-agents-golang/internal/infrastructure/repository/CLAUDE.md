# Repository Implementations

`domain/interface/repository/` で定義されたインターフェースの具体的な実装。

## 現在の状態

このディレクトリは現在空です（将来の実装用プレースホルダー）。

## 目的

- SQLCで生成されたクエリを使用したデータアクセス
- ドメイン層のリポジトリインターフェースを満たす
- DBモデルとドメインエンティティ間の変換

## ファイル構成例

```
repository/
├── user_repository.go      # UserRepository実装
├── item_repository.go      # ItemRepository実装
├── order_repository.go     # OrderRepository実装
└── transaction_manager.go  # トランザクション管理
```

## 実装パターン

### 基本的なリポジトリ実装

```go
// internal/infrastructure/repository/user_repository.go
package repository

import (
    "context"
    "errors"
    "fmt"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "your-girlfriend-golang/internal/db/sqlc"
    "your-girlfriend-golang/internal/domain/entities"
    "your-girlfriend-golang/internal/domain/interface/repository"
)

// 非公開構造体
type userRepository struct {
    queries sqlc.Querier
}

// コンストラクタはインターフェースを返す
func NewUserRepository(queries sqlc.Querier) repository.UserRepository {
    return &userRepository{queries: queries}
}

// GetByID IDでユーザーを取得
func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
    user, err := r.queries.GetUserByID(ctx, id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, repository.ErrNotFound
        }
        return nil, fmt.Errorf("failed to get user by id: %w", err)
    }
    return mapUserToEntity(user), nil
}

// GetByCognitoID CognitoIDでユーザーを取得
func (r *userRepository) GetByCognitoID(ctx context.Context, cognitoID string) (*entities.User, error) {
    user, err := r.queries.GetUserByCognitoID(ctx, cognitoID)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, repository.ErrNotFound
        }
        return nil, fmt.Errorf("failed to get user by cognito id: %w", err)
    }
    return mapUserToEntity(user), nil
}

// List 全ユーザーを取得
func (r *userRepository) List(ctx context.Context) ([]*entities.User, error) {
    users, err := r.queries.ListUsers(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to list user_entities: %w", err)
    }
    return mapUsersToEntities(users), nil
}

// ListByTenantID テナントIDでユーザー一覧を取得
func (r *userRepository) ListByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*entities.User, error) {
    users, err := r.queries.ListUsersByTenantID(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("failed to list user_entities by tenant: %w", err)
    }
    return mapUsersToEntities(users), nil
}

// Create ユーザーを作成
func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
    _, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
        CognitoID:  user.CognitoID,
        Email:      user.Email,
        FamilyName: toNullString(user.FamilyName),
        GivenName:  toNullString(user.GivenName),
        TenantID:   user.TenantID,
        Role:       string(user.Role),
        Status:     string(user.Status),
    })
    if err != nil {
        // 重複キーエラーの判定
        if isDuplicateKeyError(err) {
            return repository.ErrDuplicateKey
        }
        return fmt.Errorf("failed to create user: %w", err)
    }
    return nil
}

// Update ユーザー情報を更新
func (r *userRepository) Update(ctx context.Context, user *entities.User) error {
    _, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
        ID:         user.ID,
        FamilyName: toNullString(user.FamilyName),
        GivenName:  toNullString(user.GivenName),
        Role:       string(user.Role),
        Status:     string(user.Status),
    })
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return repository.ErrNotFound
        }
        return fmt.Errorf("failed to update user: %w", err)
    }
    return nil
}

// Delete ユーザーを削除
func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
    err := r.queries.DeleteUser(ctx, id)
    if err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }
    return nil
}
```

### エンティティ変換関数

```go
// DBモデル → ドメインエンティティ
func mapUserToEntity(u sqlc.User) *entities.User {
    return &entities.User{
        ID:         u.ID,
        CognitoID:  u.CognitoID,
        Email:      u.Email,
        FamilyName: fromNullString(u.FamilyName),
        GivenName:  fromNullString(u.GivenName),
        TenantID:   u.TenantID,
        Role:       entities.UserRole(u.Role),
        Status:     entities.UserStatus(u.Status),
        CreatedAt:  u.CreatedAt,
        UpdatedAt:  u.UpdatedAt,
    }
}

// スライス変換
func mapUsersToEntities(users []sqlc.User) []*entities.User {
    result := make([]*entities.User, len(users))
    for i, u := range users {
        result[i] = mapUserToEntity(u)
    }
    return result
}

// Nullable型のヘルパー関数
func toNullString(s string) sql.NullString {
    if s == "" {
        return sql.NullString{}
    }
    return sql.NullString{String: s, Valid: true}
}

func fromNullString(ns sql.NullString) string {
    if ns.Valid {
        return ns.String
    }
    return ""
}

// pgx用のNullable型の場合
func toNullUUID(id *uuid.UUID) pgtype.UUID {
    if id == nil {
        return pgtype.UUID{}
    }
    return pgtype.UUID{Bytes: *id, Valid: true}
}
```

### ページネーション対応

```go
func (r *itemRepository) ListByUserIDPaginated(
    ctx context.Context,
    userID uuid.UUID,
    limit, offset int,
) (*repository.ItemsPage, error) {
    // カウント取得
    total, err := r.queries.CountItemsByUserID(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("failed to count items: %w", err)
    }

    // アイテム取得
    items, err := r.queries.ListItemsByUserIDPaginated(ctx, sqlc.ListItemsByUserIDPaginatedParams{
        UserID: userID,
        Limit:  int32(limit),
        Offset: int32(offset),
    })
    if err != nil {
        return nil, fmt.Errorf("failed to list items: %w", err)
    }

    return &repository.ItemsPage{
        Items: mapItemsToEntities(items),
        Total: total,
    }, nil
}
```

### トランザクション管理

```go
// internal/infrastructure/repository/transaction_manager.go
package repository

import (
    "context"
    "fmt"

    "github.com/jackc/pgx/v5/pgxpool"
    "your-girlfriend-golang/internal/db/sqlc"
    "your-girlfriend-golang/internal/domain/interface/repository"
)

type transactionManager struct {
    pool *pgxpool.Pool
}

func NewTransactionManager(pool *pgxpool.Pool) repository.TransactionManager {
    return &transactionManager{pool: pool}
}

type txKey struct{}

func (tm *transactionManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
    tx, err := tm.pool.Begin(ctx)
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }

    // トランザクションをコンテキストに格納
    txCtx := context.WithValue(ctx, txKey{}, tx)

    if err := fn(txCtx); err != nil {
        if rbErr := tx.Rollback(ctx); rbErr != nil {
            return fmt.Errorf("rollback failed: %v, original error: %w", rbErr, err)
        }
        return err
    }

    if err := tx.Commit(ctx); err != nil {
        return fmt.Errorf("failed to commit transaction: %w", err)
    }

    return nil
}

// リポジトリでトランザクションを使用
func (r *userRepository) getQueries(ctx context.Context) sqlc.Querier {
    if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
        return sqlc.New(tx)
    }
    return r.queries
}
```

### エラー判定ヘルパー

```go
// internal/infrastructure/repository/errors.go
package repository

import (
    "strings"

    "github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQLエラーコード
const (
    pgUniqueViolation     = "23505"
    pgForeignKeyViolation = "23503"
)

func isDuplicateKeyError(err error) bool {
    if pgErr, ok := err.(*pgconn.PgError); ok {
        return pgErr.Code == pgUniqueViolation
    }
    return false
}

func isForeignKeyError(err error) bool {
    if pgErr, ok := err.(*pgconn.PgError); ok {
        return pgErr.Code == pgForeignKeyViolation
    }
    return false
}
```

## DIコンテナでの登録

```go
// internal/di/container.go
func NewContainer() *Container {
    envConfig := utils.EnvConfig{}

    // DB接続
    pool := connectDB(envConfig)
    queries := sqlc.New(pool)

    // リポジトリ初期化
    userRepo := infra_repository.NewUserRepository(queries)
    itemRepo := infra_repository.NewItemRepository(queries)
    txManager := infra_repository.NewTransactionManager(pool)

    return &Container{
        DB:              pool,
        Queries:         queries,
        UserRepository:  userRepo,
        ItemRepository:  itemRepo,
        TxManager:       txManager,
        // ...
    }
}
```

## 新規リポジトリ追加の手順

### 1. SQLクエリ定義

```sql
-- internal/db/query/items.sql
-- name: GetItemByID :one
SELECT * FROM items WHERE id = $1;

-- name: ListItemsByUserID :many
SELECT * FROM items WHERE user_id = $1 ORDER BY created_at DESC;

-- name: CreateItem :one
INSERT INTO items (user_id, name, description)
VALUES ($1, $2, $3)
RETURNING *;
```

### 2. SQLC生成

```bash
make sqlc-generate
```

### 3. リポジトリインターフェース定義

```go
// internal/domain/interface/repository/item_repository.go
type ItemRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Item, error)
    ListByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.Item, error)
    Create(ctx context.Context, item *entities.Item) error
}
```

### 4. リポジトリ実装

```go
// internal/infrastructure/repository/item_repository.go
type itemRepository struct {
    queries sqlc.Querier
}

func NewItemRepository(queries sqlc.Querier) repository.ItemRepository {
    return &itemRepository{queries: queries}
}

// メソッド実装...
```

### 5. DIコンテナに登録

## 注意事項

- 構造体は非公開（小文字始まり）
- コンストラクタはインターフェースを返す
- DBモデルをそのまま返さない（エンティティに変換）
- エラーは適切にラップ（`fmt.Errorf("...: %w", err)`）
- `pgx.ErrNoRows` は `repository.ErrNotFound` に変換
- contextは必ず第一引数

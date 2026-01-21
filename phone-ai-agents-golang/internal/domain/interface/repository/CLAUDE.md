# Repository Interfaces

データアクセス層への依存を抽象化するリポジトリインターフェース群。

## 現在の状態

このディレクトリは現在空です（将来の実装用プレースホルダー）。

## 目的

- データベースアクセスの抽象化
- テスト時にモックへ差し替え可能に
- SQLCやORMの実装詳細を隠蔽

## リポジトリパターン

```
Service → Repository(interface) ← RepositoryImpl
              ↑ 抽象に依存           ↑ sqlc.Querierを使用
```

## インターフェース定義の基本パターン

### 基本的なCRUD

```go
// internal/domain/interface/repository/user_repository.go
package repository

import (
    "context"
    "github.com/google/uuid"
    "your-girlfriend-golang/internal/domain/entities"
)

type UserRepository interface {
    // 取得
    GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
    GetByCognitoID(ctx context.Context, cognitoID string) (*entities.User, error)
    GetByEmail(ctx context.Context, email string) (*entities.User, error)

    // 一覧取得
    List(ctx context.Context) ([]*entities.User, error)
    ListByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*entities.User, error)

    // 作成・更新・削除
    Create(ctx context.Context, user *entities.User) error
    Update(ctx context.Context, user *entities.User) error
    Delete(ctx context.Context, id uuid.UUID) error
}
```

### ページネーション対応

```go
type ItemRepository interface {
    // ページネーション付き一覧取得
    ListPaginated(ctx context.Context, params ListItemsParams) (*ItemsPage, error)
}

type ListItemsParams struct {
    UserID   uuid.UUID
    Limit    int
    Offset   int
    SortBy   string
    SortDesc bool
}

type ItemsPage struct {
    Items []*entities.Item
    Total int64
}
```

### フィルタリング対応

```go
type OrderRepository interface {
    // 複合条件での検索
    Search(ctx context.Context, params SearchOrdersParams) ([]*entities.Order, error)
}

type SearchOrdersParams struct {
    UserID    *uuid.UUID
    Status    *entities.OrderStatus
    FromDate  *time.Time
    ToDate    *time.Time
    MinAmount *int64
    MaxAmount *int64
}
```

### トランザクション対応

```go
type TransactionManager interface {
    // トランザクション内で処理を実行
    WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// 使用例（サービス内）
func (s OrderService) CreateOrder(ctx context.Context, order *entities.Order) error {
    return s.txManager.WithTx(ctx, func(ctx context.Context) error {
        // トランザクション内で複数のリポジトリ操作
        if err := s.orderRepo.Create(ctx, order); err != nil {
            return err
        }
        if err := s.inventoryRepo.Decrement(ctx, order.ItemID, order.Quantity); err != nil {
            return err
        }
        return nil
    })
}
```

## ファイル構成例

```
repository/
├── user_repository.go        # ユーザーリポジトリ
├── item_repository.go        # アイテムリポジトリ
├── order_repository.go       # 注文リポジトリ
├── tenant_repository.go      # テナントリポジトリ
└── transaction_manager.go    # トランザクション管理
```

## 各リポジトリの例

### UserRepository

```go
package repository

import (
    "context"
    "github.com/google/uuid"
    "your-girlfriend-golang/internal/domain/entities"
)

type UserRepository interface {
    // 単一取得
    GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
    GetByCognitoID(ctx context.Context, cognitoID string) (*entities.User, error)
    GetByEmail(ctx context.Context, email string) (*entities.User, error)

    // 一覧取得
    ListByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*entities.User, error)

    // カウント
    CountByTenantID(ctx context.Context, tenantID uuid.UUID) (int64, error)

    // 作成・更新・削除
    Create(ctx context.Context, user *entities.User) error
    Update(ctx context.Context, user *entities.User) error
    Delete(ctx context.Context, id uuid.UUID) error

    // 存在確認
    ExistsByEmail(ctx context.Context, email string) (bool, error)
}
```

### ItemRepository

```go
package repository

type ItemRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Item, error)
    ListByUserID(ctx context.Context, userID uuid.UUID) ([]*entities.Item, error)
    ListByUserIDPaginated(ctx context.Context, userID uuid.UUID, limit, offset int) (*ItemsPage, error)
    Create(ctx context.Context, item *entities.Item) error
    Update(ctx context.Context, item *entities.Item) error
    Delete(ctx context.Context, id uuid.UUID) error

    // バッチ操作
    CreateBatch(ctx context.Context, items []*entities.Item) error
    DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}

type ItemsPage struct {
    Items []*entities.Item
    Total int64
}
```

## エラーハンドリング

### 標準エラー定義

```go
// internal/domain/interface/repository/errors.go
package repository

import "errors"

var (
    ErrNotFound      = errors.New("record not found")
    ErrDuplicateKey  = errors.New("duplicate key")
    ErrForeignKey    = errors.New("foreign key violation")
)
```

### 実装側でのエラー変換

```go
// infrastructure/repository/user_repository.go
func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
    user, err := r.queries.GetUserByID(ctx, id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, repository.ErrNotFound
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    return mapToEntity(user), nil
}
```

### サービス側でのエラー処理

```go
func (s UserService) GetUser(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
    user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        if errors.Is(err, repository.ErrNotFound) {
            return nil, utils.NewNotFoundError("ユーザーが見つかりません")
        }
        return nil, err
    }
    return mapToResponse(user), nil
}
```

## 設計原則

### 1. エンティティを返す

```go
// NG: DBモデルを直接返す
type UserRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*sqlc.User, error)
}

// OK: ドメインエンティティを返す
type UserRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
}
```

### 2. コレクションの戻り値

```go
// NG: nilを返す可能性
func (r *repo) List(ctx context.Context) ([]*entities.User, error) {
    // 0件の場合nilを返す
}

// OK: 空スライスを返す
func (r *repo) List(ctx context.Context) ([]*entities.User, error) {
    users := make([]*entities.User, 0)
    // ...
    return users, nil
}
```

### 3. インターフェースの粒度

```go
// NG: 巨大なインターフェース
type Repository interface {
    // 50個のメソッド...
}

// OK: 適切な粒度で分割
type UserRepository interface { /* 10メソッド */ }
type ItemRepository interface { /* 8メソッド */ }
type OrderRepository interface { /* 12メソッド */ }
```

## 新規リポジトリ追加の手順

### 1. インターフェース定義

```go
// internal/domain/interface/repository/xxx_repository.go
package repository

type XxxRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Xxx, error)
    // ...
}
```

### 2. 実装作成

`internal/infrastructure/repository/xxx_repository.go` に実装を作成。

### 3. DIコンテナに登録

```go
// internal/di/container.go
type Container struct {
    XxxRepository repository.XxxRepository
}

func NewContainer() *Container {
    xxxRepo := infra_repository.NewXxxRepository(queries)
    // ...
}
```

## 注意事項

- インターフェースはドメイン層で定義
- 実装はinfrastructure層で行う
- メソッドシグネチャはDB実装に依存しない形に
- contextは必ず第一引数
- エラーは標準error型を返す

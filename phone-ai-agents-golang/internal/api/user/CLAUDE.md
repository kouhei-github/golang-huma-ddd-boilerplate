# User API Layer

JWT認証が必要なユーザー向けエンドポイントを定義するディレクトリ。

## 認証フロー

```
Request → CORSミドルウェア → Recoveryミドルウェア → AuthMiddleware → Handler
```

`AuthMiddleware`が以下を実行:
1. `Authorization: Bearer {token}` ヘッダーからJWTトークンを取得
2. Cognito JWKSを使用してトークンを検証
3. トークンからユーザー情報を抽出
4. コンテキストに`AuthenticatedUser`を格納

## 認証ユーザー情報の取得

```go
import "phone-ai-agents-golang/internal/api/middleware"

func (h Handler) Method(ctx context.Context, input *Input) (*Output, error) {
    // コンテキストから認証済みユーザーを取得
    user := middleware.GetAuthenticatedUser(ctx)

    // 利用可能なフィールド
    user.ID           // uuid.UUID - データベース上のユーザーID
    user.CognitoID    // string - CognitoのユーザーID (sub)
    user.Email        // string - メールアドレス
    user.FamilyName   // string - 姓
    user.GivenName    // string - 名
    user.TenantID     // uuid.UUID - 所属テナントID
    user.TenantName   // string - テナント名
    user.IsOwner      // bool - テナントオーナーかどうか
    user.Role         // string - ロール
}
```

## 現在の実装

このディレクトリは現在空です（将来の実装用プレースホルダー）。

## 新規認証必須エンドポイントの追加手順

### 1. 機能ディレクトリ作成

```bash
mkdir internal/api/user/{機能名}
```

### 2. 各ファイルを作成

#### request.go

```go
package {機能名}

import "github.com/google/uuid"

type GetItemInput struct {
    ID uuid.UUID `path:"id" doc:"アイテムID"`
}

type CreateItemInput struct {
    Body struct {
        Name        string  `json:"name" minLength:"1" maxLength:"255" doc:"名前"`
        Description *string `json:"description,omitempty" doc:"説明"`
    }
}
```

#### response.go

```go
package {機能名}

import (
    "time"
    "github.com/google/uuid"
)

type ItemResponse struct {
    ID          uuid.UUID  `json:"id"`
    UserID      uuid.UUID  `json:"user_id"`
    Name        string     `json:"name"`
    Description *string    `json:"description,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

type ItemsListResponse struct {
    Items []ItemResponse `json:"items"`
    Total int            `json:"total"`
}
```

#### service.go

```go
package {機能名}

import (
    "context"
    "github.com/google/uuid"
    "phone-ai-agents-golang/internal/domain/interface/repository"
)

type {機能名}Service struct {
    repo repository.{機能名}Repository
}

func New{機能名}Service(repo repository.{機能名}Repository) {機能名}Service {
    return {機能名}Service{repo: repo}
}

// ユーザーIDを受け取ってユーザー固有のデータを操作
func (s {機能名}Service) GetUserItems(ctx context.Context, userID uuid.UUID) ([]ItemResponse, error) {
    items, err := s.repo.ListByUserID(ctx, userID)
    if err != nil {
        return nil, err
    }
    return mapToResponses(items), nil
}
```

#### handler.go

```go
package {機能名}

import (
    "context"
    "phone-ai-agents-golang/internal/api/middleware"
)

type {機能名}Handler struct {
    service {機能名}Service
}

func New{機能名}Handler(svc {機能名}Service) {機能名}Handler {
    return {機能名}Handler{service: svc}
}

type ListItemsOutput struct {
    Body ItemsListResponse
}

func (h {機能名}Handler) ListItems(ctx context.Context, input *ListItemsInput) (*ListItemsOutput, error) {
    // 認証済みユーザーを取得
    user := middleware.GetAuthenticatedUser(ctx)

    // ユーザーIDを使ってサービスを呼び出し
    items, err := h.service.GetUserItems(ctx, user.ID)
    if err != nil {
        return nil, err
    }

    return &ListItemsOutput{
        Body: ItemsListResponse{Items: items, Total: len(items)},
    }, nil
}
```

#### router.go

```go
package {機能名}

import (
    "net/http"
    "github.com/danielgtaylor/huma/v2"
)

func Register{機能名}Routes(api huma.API, handler {機能名}Handler) {
    huma.Register(api, huma.Operation{
        OperationID:   "list-items",
        Method:        http.MethodGet,
        Path:          "/api/user/{機能名}",
        Summary:       "List user items",
        Tags:          []string{"{機能名}"},
        Security:      []map[string][]string{{"bearer": {}}},  // 認証必須を明示
    }, handler.ListItems)
}
```

### 3. DIコンテナに登録

`internal/di/container.go`:
```go
type Container struct {
    // ...
    {機能名}Handler {機能名}.{機能名}Handler
}
```

### 4. ルーターに登録（認証ミドルウェア適用グループ内）

`internal/di/router.go`:
```go
func SetupRouter(container *Container) http.Handler {
    // ...

    // 認証必須ルート
    r.Group(func(r chi.Router) {
        r.Use(authMiddleware.Handler)

        // ここに認証必須エンドポイントを登録
        {機能名}.Register{機能名}Routes(api, container.{機能名}Handler)
    })

    // ...
}
```

## 認可パターン

### リソースオーナーチェック

```go
func (s Service) GetItem(ctx context.Context, userID, itemID uuid.UUID) (ItemResponse, error) {
    item, err := s.repo.GetByID(ctx, itemID)
    if err != nil {
        return ItemResponse{}, err
    }

    // リソースの所有者かチェック
    if item.UserID != userID {
        return ItemResponse{}, utils.NewForbiddenError("このリソースにアクセスする権限がありません")
    }

    return mapToResponse(item), nil
}
```

### テナントチェック

```go
func (h Handler) GetTenantResource(ctx context.Context, input *Input) (*Output, error) {
    user := middleware.GetAuthenticatedUser(ctx)

    // 同じテナントのリソースのみアクセス可能
    result, err := h.service.GetByTenantID(ctx, user.TenantID, input.ID)
    if err != nil {
        return nil, err
    }

    return &Output{Body: result}, nil
}
```

### オーナー権限チェック

```go
func (h Handler) AdminAction(ctx context.Context, input *Input) (*Output, error) {
    user := middleware.GetAuthenticatedUser(ctx)

    if !user.IsOwner {
        return nil, utils.NewForbiddenError("この操作にはオーナー権限が必要です")
    }

    // オーナー限定の処理
}
```

## 注意事項

- すべてのハンドラで`middleware.GetAuthenticatedUser(ctx)`を使用
- ユーザーID/テナントIDに基づくデータフィルタリングを徹底
- センシティブな操作には追加の認可チェックを実装
- エラーメッセージで内部情報を漏らさない

# API Layer

HTTPリクエストを処理するInterface Adaptersレイヤー。

## ディレクトリ構成

```
api/
├── middleware/     # HTTPミドルウェア
├── public/         # 認証不要エンドポイント
└── user/           # 認証必須エンドポイント
```

## エンドポイントの種類

### public/
認証不要の公開エンドポイント。ヘルスチェック、ログイン、サインアップなど。

### user/
JWT認証が必要なユーザー向けエンドポイント。ミドルウェアで`AuthMiddleware`が適用される。

## middleware/

| ファイル | 機能 |
|---------|------|
| `auth.go` | Cognito JWT認証、ユーザー情報をコンテキストに格納 |
| `admin_auth.go` | 管理API用ヘッダー認証（x-company-id, x-system-id） |
| `cors.go` | CORSヘッダー設定、OPTIONSリクエスト処理 |
| `recovery.go` | panic回復、500エラー返却 |

### 認証ユーザーの取得

```go
import "phone-ai-agents-golang/internal/api/middleware"

func (h Handler) Method(ctx context.Context, input *Input) (*Output, error) {
    user := middleware.GetAuthenticatedUser(ctx)
    userID := user.ID        // uuid.UUID
    cognitoID := user.CognitoID
    email := user.Email
}
```

## 機能パッケージの構成（フラット構造）

各機能は1つのパッケージ内に5つのファイルを配置：

```
api/public/{機能}/
├── handler.go     # HTTPハンドラ（Humaオペレーション）
├── router.go      # ルート登録
├── service.go     # ビジネスロジック
├── request.go     # リクエストDTO・クエリパラメータ
└── response.go    # レスポンスDTO
```

## 実装パターン

### handler.go

```go
package feature

import "context"

type FeatureHandler struct {
    service FeatureService
}

func NewFeatureHandler(svc FeatureService) FeatureHandler {
    return FeatureHandler{service: svc}
}

// Output構造体（Body フィールドにレスポンス型を格納）
type GetFeatureOutput struct {
    Body FeatureResponse
}

func (h FeatureHandler) GetFeature(ctx context.Context, input *GetFeatureInput) (*GetFeatureOutput, error) {
    result, err := h.service.Get(ctx, input.ID)
    if err != nil {
        return nil, err
    }
    return &GetFeatureOutput{Body: result}, nil
}
```

### router.go

```go
package feature

import "github.com/danielgtaylor/huma/v2"

func RegisterRoutes(api huma.API, handler FeatureHandler) {
    huma.Register(api, huma.Operation{
        OperationID: "get-feature",
        Method:      http.MethodGet,
        Path:        "/api/features/{id}",
        Summary:     "Get feature by ID",
        Tags:        []string{"Features"},
    }, handler.GetFeature)
}
```

### request.go

```go
package feature

import "github.com/google/uuid"

// パスパラメータ
type GetFeatureInput struct {
    ID uuid.UUID `path:"id" doc:"Feature ID"`
}

// クエリパラメータ
type ListFeaturesInput struct {
    Limit  int    `query:"limit" default:"20" doc:"取得件数"`
    Offset int    `query:"offset" default:"0" doc:"オフセット"`
    Status string `query:"status" doc:"ステータスフィルター"`
}

// リクエストボディ
type CreateFeatureInput struct {
    Body struct {
        Name        string  `json:"name" minLength:"1" maxLength:"255" doc:"名前"`
        Description *string `json:"description,omitempty" doc:"説明"`
    }
}
```

### response.go

```go
package feature

import (
    "time"
    "github.com/google/uuid"
)

type FeatureResponse struct {
    ID          uuid.UUID `json:"id"`
    Name        string    `json:"name"`
    Description *string   `json:"description,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type FeaturesListResponse struct {
    Features []FeatureResponse `json:"features"`
    Total    int               `json:"total"`
}
```

### service.go

```go
package feature

import (
    "context"
    "your-girlfriend-golang/internal/domain/interface/repository"
)

type FeatureService struct {
    repo repository.FeatureRepository
}

func NewFeatureService(repo repository.FeatureRepository) FeatureService {
    return FeatureService{repo: repo}
}

func (s FeatureService) Get(ctx context.Context, id uuid.UUID) (FeatureResponse, error) {
    feature, err := s.repo.GetFeature(ctx, id)
    if err != nil {
        return FeatureResponse{}, err
    }
    return mapToResponse(feature), nil
}

// 変換関数は非公開
func mapToResponse(f *db.Feature) FeatureResponse {
    return FeatureResponse{
        ID:        f.ID,
        Name:      f.Name,
        CreatedAt: f.CreatedAt,
        UpdatedAt: f.UpdatedAt,
    }
}
```

## 新機能追加の手順

1. `internal/api/{public|user}/{機能}/` ディレクトリを作成
2. 5つのファイル（handler, router, request, response, service）を作成
3. `internal/di/container.go` にハンドラを追加
4. `internal/di/router.go` にルート登録を追加

## 詳細ドキュメント

- `public/CLAUDE.md` - 公開エンドポイントの詳細
- `user/CLAUDE.md` - 認証必須エンドポイントの詳細

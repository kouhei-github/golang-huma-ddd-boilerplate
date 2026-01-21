# Public API Layer

認証不要の公開エンドポイントを定義するディレクトリ。

## 用途

- ヘルスチェック
- ログイン/サインアップ
- パスワードリセット
- 公開情報の取得
- Webhook受信

## 現在の実装

### hello/
ヘルスチェック用のサンプルエンドポイント。

| ファイル | 役割 |
|---------|------|
| `handler.go` | `HelloHandler` - HTTPハンドラ、`GetHello`メソッド |
| `service.go` | `HelloService` - ビジネスロジック、`Hello`メソッド |
| `request.go` | `HelloInput` - クエリパラメータ（`name`） |
| `response.go` | `HelloResponse` - JSON応答（`message`フィールド） |
| `router.go` | `RegisterHealthRoutes` - `GET /api/health`を登録 |

#### エンドポイント

```
GET /api/health?name={name}
```

**レスポンス例:**
```json
{"message": "Hello, World!"}
{"message": "Hello, Kohei!"}  // name=Kohei の場合
```

## 新規公開エンドポイントの追加手順

### 1. 機能ディレクトリ作成

```bash
mkdir internal/api/public/{機能名}
```

### 2. 各ファイルを作成

#### request.go

```go
package {機能名}

// クエリパラメータやパスパラメータを定義
type GetSomethingInput struct {
    ID string `path:"id" doc:"リソースID"`
}

// リクエストボディがある場合
type CreateSomethingInput struct {
    Body struct {
        Name string `json:"name" minLength:"1" doc:"名前"`
    }
}
```

#### response.go

```go
package {機能名}

type SomethingResponse struct {
    ID      string `json:"id"`
    Name    string `json:"name"`
    Message string `json:"message,omitempty"`
}
```

#### service.go

```go
package {機能名}

import "context"

type {機能名}Service struct {
    // 必要に応じてリポジトリ等を注入
}

func New{機能名}Service() {機能名}Service {
    return {機能名}Service{}
}

func (s {機能名}Service) DoSomething(ctx context.Context, input string) (SomethingResponse, error) {
    // ビジネスロジック
    return SomethingResponse{}, nil
}
```

#### handler.go

```go
package {機能名}

import "context"

type {機能名}Handler struct {
    service {機能名}Service
}

func New{機能名}Handler(svc {機能名}Service) {機能名}Handler {
    return {機能名}Handler{service: svc}
}

type GetSomethingOutput struct {
    Body SomethingResponse
}

func (h {機能名}Handler) GetSomething(ctx context.Context, input *GetSomethingInput) (*GetSomethingOutput, error) {
    result, err := h.service.DoSomething(ctx, input.ID)
    if err != nil {
        return nil, err
    }
    return &GetSomethingOutput{Body: result}, nil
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
        OperationID: "get-something",
        Method:      http.MethodGet,
        Path:        "/api/{機能名}/{id}",
        Summary:     "Get something by ID",
        Tags:        []string{"{機能名}"},
    }, handler.GetSomething)
}
```

### 3. DIコンテナに登録

`internal/di/container.go`:
```go
type Container struct {
    HelloHandler    hello.HelloHandler
    {機能名}Handler {機能名}.{機能名}Handler  // 追加
}

func NewContainer() *Container {
    // ...
    {機能名}Service := {機能名}.New{機能名}Service()
    {機能名}Handler := {機能名}.New{機能名}Handler({機能名}Service)
    // ...
}
```

### 4. ルーターに登録

`internal/di/router.go`:
```go
func SetupRouter(container *Container) http.Handler {
    // ...
    hello.RegisterHealthRoutes(api, container.HelloHandler)
    {機能名}.Register{機能名}Routes(api, container.{機能名}Handler)  // 追加
    // ...
}
```

## 注意事項

- 認証が不要なエンドポイントのみ配置
- センシティブな情報は返さない
- レートリミットの考慮が必要な場合あり
- Webhookは署名検証を実装すること

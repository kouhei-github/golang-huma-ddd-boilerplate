# Middleware Layer (src/api/middleware/)

このディレクトリはHTTPミドルウェアを管理します。

## ディレクトリ構成

```
middleware/
├── cors.go        # CORS設定
├── recovery.go    # パニックリカバリ
└── auth.go        # 認証ミドルウェア（実装時）
```

## 実装済みミドルウェア

### cors.go

CORSヘッダーを設定し、プリフライトリクエストを処理します。

```go
func CORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, PUT, PATCH, POST, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

### recovery.go

パニックをキャッチしてサーバークラッシュを防ぎます。

```go
func Recovery(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("[Panic]: %v\n%s", err, debug.Stack())
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

## ミドルウェアの追加方法

### 1. ミドルウェア関数の作成

```go
package middleware

import "net/http"

func MyMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 前処理

        next.ServeHTTP(w, r)

        // 後処理
    })
}
```

### 2. ルーターへの登録

`src/di/router.go` でミドルウェアを登録します。

```go
func SetupRouter(container *Container) *chi.Mux {
    router := chi.NewRouter()

    // グローバルミドルウェア（すべてのリクエストに適用）
    router.Use(middleware.Recovery)
    router.Use(middleware.CORS)
    router.Use(middleware.MyMiddleware)  // 追加

    // ...
}
```

### 3. 特定ルートへの適用

```go
// 特定のルートグループにのみ適用
router.Route("/api/auth", func(r chi.Router) {
    r.Use(middleware.AuthRequired)  // このグループのみに適用
    // auth routes...
})
```

## 認証ミドルウェアの実装例

```go
package middleware

import (
    "context"
    "net/http"
    "strings"
)

type AuthMiddleware struct {
    // JWT検証などに必要な依存
}

func NewAuthMiddleware() *AuthMiddleware {
    return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Authorization header required", http.StatusUnauthorized)
            return
        }

        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
            return
        }

        token := parts[1]
        userID, err := m.validateToken(token)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        ctx := context.WithValue(r.Context(), "user_id", userID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func (m *AuthMiddleware) validateToken(token string) (string, error) {
    // JWT検証ロジック
    return "", nil
}
```

## ミドルウェアの実行順序

ミドルウェアは登録順に実行されます（チェーン形式）:

```
Request
    ↓
Recovery (最初に登録 = 最外側)
    ↓
CORS
    ↓
Logger
    ↓
Auth
    ↓
Handler (Controller)
    ↓
Auth (後処理)
    ↓
Logger (後処理)
    ↓
CORS (後処理)
    ↓
Recovery (後処理)
    ↓
Response
```

## ベストプラクティス

1. **Recovery**: 最初に登録して全てのパニックをキャッチ
2. **CORS**: Recoveryの次に登録
3. **Logger**: リクエストログを記録
4. **Auth**: 認証が必要なルートグループにのみ適用
5. ミドルウェア内でのエラーは適切なHTTPステータスコードを返す
6. contextを使用してリクエストスコープのデータを渡す

# Utils Layer (internal/utils/)

このディレクトリはアプリケーション全体で使用するユーティリティ関数を管理します。

## ファイル構成

```
utils/
├── env.go           # 環境変数管理
├── error_handler.go # エラーハンドリング
└── http_request.go  # HTTPリクエストユーティリティ
```

## env.go

環境変数の取得と管理を行います。

### EnvConfig

```go
type EnvConfig struct{}

func NewEnvConfig() EnvConfig {
    return EnvConfig{}
}
```

### 環境変数の取得メソッド

| メソッド | 環境変数 | デフォルト値 |
|----------|----------|-------------|
| `GetEnv()` | ENV | development |
| `GetDbHost()` | DB_HOST | localhost |
| `GetDbPort()` | DB_PORT | 5432 |
| `GetDbUser()` | DB_USER | postgres |
| `GetDbPass()` | DB_PASSWORD | postgres |
| `GetDbName()` | DB_NAME | omakase |
| `GetDbSslMode()` | DB_SSLMODE | disable |
| `GetPort()` | PORT | 8000 |
| `GetAwsRegion()` | AWS_REGION | ap-northeast-1 |
| `GetAwsAccessKeyID()` | AWS_ACCESS_KEY_ID | (空) |
| `GetAwsSecretAccessKey()` | AWS_SECRET_ACCESS_KEY | (空) |
| `GetAwsSessionToken()` | AWS_SESSION_TOKEN | (空) |
| `GetS3Bucket()` | S3_BUCKET | (空) |

### 新しい環境変数の追加

```go
// デフォルト値あり
func (e EnvConfig) GetRedisHost() string {
    return getEnvOrDefault("REDIS_HOST", "localhost")
}

// デフォルト値なし（必須）
func (e EnvConfig) GetSecretKey() string {
    return os.Getenv("SECRET_KEY")
}
```

## error_handler.go

HTTPエラーレスポンスの生成を行います。

### 定義済みエラー

```go
var (
    ErrNotFound     = errors.New("resource not found")
    ErrBadRequest   = errors.New("bad request")
    ErrInternal     = errors.New("internal server error")
    ErrConflict     = errors.New("resource already exists")
    ErrUnauthorized = errors.New("unauthorized")
)
```

### エラー生成関数

| 関数 | ステータスコード |
|------|-----------------|
| `NewNotFoundError(message)` | 404 Not Found |
| `NewBadRequestError(message)` | 400 Bad Request |
| `NewInternalError(message)` | 500 Internal Server Error |
| `NewConflictError(message)` | 409 Conflict |

### 使用例

```go
// Repository層での使用
func (r *todoRepository) GetTodo(ctx context.Context, id uuid.UUID) (*db.Todo, error) {
    todo, err := r.queries.GetTodo(ctx, id)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, utils.NewNotFoundError("todo not found")
        }
        return nil, fmt.Errorf("failed to get todo: %w", err)
    }
    return &todo, nil
}
```

### 新しいエラータイプの追加

```go
// エラー定義
var ErrForbidden = errors.New("forbidden")

// エラー生成関数
func NewForbiddenError(message string) huma.StatusError {
    return huma.NewError(http.StatusForbidden, message)
}
```

## ユーティリティ関数の追加ガイドライン

### 1. 新しいファイルを追加する場合

- 機能ごとにファイルを分ける
- 命名: `{機能}_handler.go` または `{機能}.go`

例:
- `jwt.go` - JWT関連のユーティリティ
- `validation.go` - バリデーション関連
- `crypto.go` - 暗号化関連

### 2. 実装例: JWT ユーティリティ

```go
// utils/jwt.go
package utils

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type JWTConfig struct {
    SecretKey     string
    TokenDuration time.Duration
}

type Claims struct {
    UserID string `json:"user_id"`
    jwt.RegisteredClaims
}

func GenerateToken(config JWTConfig, userID string) (string, error) {
    claims := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.TokenDuration)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(config.SecretKey))
}

func ValidateToken(config JWTConfig, tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(config.SecretKey), nil
    })
    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    return nil, errors.New("invalid token")
}
```

## ベストプラクティス

1. **純粋関数**: 副作用のない関数を心がける
2. **エラーハンドリング**: 適切なエラータイプを返す
3. **テスト容易性**: モックしやすい設計
4. **ドメイン非依存**: ビジネスロジックを含めない

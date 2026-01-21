# Dependency Injection Layer

アプリケーション全体の依存性を管理するDIコンテナとルーター設定。

## ファイル構成

```
di/
├── container.go   # DIコンテナ（依存性の組み立て）
└── router.go      # HTTPルーター設定
```

## container.go

### 役割

- すべての依存性（Repository、Service、Handler等）のインスタンス化
- 依存関係の注入
- リソースのライフサイクル管理

### 構造

```go
type Container struct {
    // データベース
    DB      *pgxpool.Pool
    Queries sqlc.Querier

    // 外部サービスクライアント
    AuthClient    external.AuthClient
    StorageClient external.StorageClient
    EmailClient   external.EmailClient
    QueueClient   external.QueueClient

    // リポジトリ
    UserRepository repository.UserRepository
    ItemRepository repository.ItemRepository

    // ハンドラ
    HelloHandler hello.HelloHandler
    UserHandler  user.UserHandler
}

func NewContainer() *Container {
    // 1. 設定読み込み
    envConfig := utils.EnvConfig{}

    // 2. データベース接続
    db := connectDB(envConfig)
    queries := sqlc.New(db)

    // 3. 外部サービスクライアント初期化
    authClient := external.NewCognitoClient(envConfig)
    storageClient := external.NewS3Client(envConfig)

    // 4. リポジトリ初期化
    userRepo := repository.NewUserRepository(queries)
    itemRepo := repository.NewItemRepository(queries)

    // 5. サービス初期化
    helloService := hello.NewHelloService()
    userService := user.NewUserService(userRepo)

    // 6. ハンドラ初期化
    helloHandler := hello.NewHelloHandler(helloService)
    userHandler := user.NewUserHandler(userService)

    return &Container{
        DB:             db,
        Queries:        queries,
        AuthClient:     authClient,
        StorageClient:  storageClient,
        UserRepository: userRepo,
        ItemRepository: itemRepo,
        HelloHandler:   helloHandler,
        UserHandler:    userHandler,
    }
}

func (c *Container) Close() error {
    if c.DB != nil {
        c.DB.Close()
    }
    return nil
}
```

### 依存性の追加手順

1. `Container`構造体にフィールドを追加
2. `NewContainer()`で初期化ロジックを追加
3. 必要に応じて`Close()`でクリーンアップ処理を追加

## router.go

### 役割

- HTTPルーターの設定
- ミドルウェアチェーンの構築
- エンドポイントの登録

### 構造

```go
func SetupRouter(container *Container) http.Handler {
    // 1. chiルーター作成
    r := chi.NewRouter()

    // 2. グローバルミドルウェア
    r.Use(chi_middleware.Logger)
    r.Use(middleware.Recovery())
    r.Use(middleware.CORS())

    // 3. Huma API作成
    api := humachi.New(r, huma.DefaultConfig("API", "1.0.0"))

    // 4. 認証ミドルウェア
    authMiddleware := middleware.NewAuthMiddleware(
        container.EnvConfig,
        container.Queries,
    )

    // 5. 公開エンドポイント登録（認証不要）
    hello.RegisterHealthRoutes(api, container.HelloHandler)

    // 6. 認証必須エンドポイント登録
    r.Group(func(r chi.Router) {
        r.Use(authMiddleware.Handler)

        // ユーザー向けエンドポイント
        userAPI := humachi.New(r, huma.DefaultConfig("User API", "1.0.0"))
        user.RegisterUserRoutes(userAPI, container.UserHandler)
    })

    return r
}
```

### ミドルウェアの順序

```
Request
    ↓
Logger          # リクエストログ
    ↓
Recovery        # panic回復
    ↓
CORS            # CORSヘッダー
    ↓
[AuthMiddleware] # 認証（認証必須ルートのみ）
    ↓
Handler
```

### 新規エンドポイント追加

#### 公開エンドポイント

```go
// SetupRouter内
hello.RegisterHealthRoutes(api, container.HelloHandler)
newFeature.RegisterRoutes(api, container.NewFeatureHandler)  // 追加
```

#### 認証必須エンドポイント

```go
// SetupRouter内、認証グループ内
r.Group(func(r chi.Router) {
    r.Use(authMiddleware.Handler)
    userAPI := humachi.New(r, huma.DefaultConfig("User API", "1.0.0"))

    user.RegisterUserRoutes(userAPI, container.UserHandler)
    newFeature.RegisterRoutes(userAPI, container.NewFeatureHandler)  // 追加
})
```

## main.goとの連携

```go
// cmd/app/main.go
func main() {
    // DIコンテナ作成
    container := di.NewContainer()
    defer container.Close()

    // ルーター取得
    router := di.SetupRouter(container)

    // サーバー起動
    envConfig := utils.EnvConfig{}
    port := envConfig.GetPort()

    log.Printf("Server starting on port %s", port)
    if err := http.ListenAndServe(":"+port, router); err != nil {
        log.Fatal(err)
    }
}
```

## 設計原則

### 依存性逆転の原則

```go
// 具体的な実装ではなくインターフェースに依存
type Container struct {
    UserRepository repository.UserRepository  // インターフェース
    AuthClient     external.AuthClient        // インターフェース
}
```

### コンストラクタインジェクション

```go
// 依存性はコンストラクタで注入
func NewUserService(repo repository.UserRepository) UserService {
    return UserService{repo: repo}
}
```

### 単一責任

- `container.go`: 依存性の組み立てのみ
- `router.go`: ルーティング設定のみ

## テストでの利用

```go
// モックを注入したコンテナ作成
func NewTestContainer(mockRepo repository.UserRepository) *Container {
    return &Container{
        UserRepository: mockRepo,
        // ...
    }
}
```

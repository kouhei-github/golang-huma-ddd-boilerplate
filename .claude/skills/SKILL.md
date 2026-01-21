---
name: phone-ai-agents-golang
description: Your Girlfriendプロジェクト専用のGolang開発ガイドライン。Huma + SQLC + PostgreSQLスタックでAPIを構築する際に使用。Go設計原則（Accept Interface/Return Struct、インターフェース最小化）とデータベース設計（インデックス、N+1防止、リレーション）に重点を置き、パフォーマンスとコード品質を維持する。
---

# Your Girlfriend Golang 開発ガイドライン

## 1. Go設計原則

### 1.1 Accept Interface, Return Struct

関数は引数としてインターフェースを受け取り、戻り値として具体的な構造体を返す。

```go
// ✅ OK
func NewUserService(repo UserRepository) UserService {
    return UserService{repo: repo}
}

// ❌ NG: 構造体を受け取る
func NewUserService(repo *UserRepositoryImpl) UserService { ... }

// ❌ NG: インターフェースを返す
func NewUserService(repo UserRepository) UserServiceInterface { ... }
```

**理由**: テスタビリティ（モック差し替え可能）、明確な契約、柔軟性

### 1.2 インターフェースの最小化

利用者側で定義し、必要最小限のメソッドのみ含める。

```go
// ✅ OK: 必要なメソッドのみ
type userRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
    Update(ctx context.Context, user *entities.User) error
}

// ❌ NG: 使わないメソッドも含む巨大インターフェース
type UserRepository interface {
    GetByID(...) 
    GetByEmail(...)
    List(...)
    Create(...)
    Update(...)
    Delete(...)
    // ... 20個のメソッド
}
```

#### インターフェース分離の原則 (ISP)

```go
type UserReader interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
}

type UserWriter interface {
    Create(ctx context.Context, user *entities.User) error
}

// 必要に応じて組み合わせ
type UserRepository interface {
    UserReader
    UserWriter
}
```

---

## 2. データベース設計とパフォーマンス

### 2.1 必須インデックス

| 対象 | 理由 |
|------|------|
| 外部キー (FK) カラム | JOINとWHERE句の高速化 |
| UNIQUE制約カラム | 重複チェックの高速化 |
| 頻繁に検索するカラム | クエリパフォーマンス |
| ORDER BYで使用するカラム | ソートの高速化 |

```sql
CREATE TABLE items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- FK には必ずインデックス
CREATE INDEX idx_items_user_id ON items(user_id);
CREATE INDEX idx_items_category_id ON items(category_id);
CREATE INDEX idx_items_status ON items(status);
CREATE INDEX idx_items_created_at ON items(created_at DESC);

-- 複合インデックス（よく一緒に使う条件）
CREATE INDEX idx_items_user_status ON items(user_id, status);
```

### 2.2 N+1問題の防止

#### ❌ NG: ループ内でクエリ発行

```go
func (s Service) GetUsersWithPosts(ctx context.Context) ([]UserWithPosts, error) {
    users, _ := s.userRepo.List(ctx)  // 1回
    for _, user := range users {
        posts, _ := s.postRepo.ListByUserID(ctx, user.ID)  // N回！
    }
}
```

#### ✅ OK: JOINで1回のクエリ

```sql
-- name: GetUsersWithPosts :many
SELECT u.id, u.email, p.id as post_id, p.title
FROM users u
LEFT JOIN posts p ON u.id = p.user_id
ORDER BY u.created_at DESC;
```

#### ✅ OK: IN句でバッチ取得

```sql
-- name: ListPostsByUserIDs :many
SELECT * FROM posts WHERE user_id = ANY($1::uuid[]);
```

```go
func (s Service) GetUsersWithPosts(ctx context.Context) ([]UserWithPosts, error) {
    users, _ := s.userRepo.List(ctx)

    userIDs := make([]uuid.UUID, len(users))
    for i, u := range users {
        userIDs[i] = u.ID
    }

    posts, _ := s.postRepo.ListByUserIDs(ctx, userIDs)  // 1回のクエリ

    // メモリ上でマッピング
    postsByUser := make(map[uuid.UUID][]*entities.Post)
    for _, post := range posts {
        postsByUser[post.UserID] = append(postsByUser[post.UserID], post)
    }
    // ...
}
```

### 2.3 リレーション設計

#### One-to-One
```sql
CREATE TABLE user_profiles (
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    ...
);
CREATE UNIQUE INDEX idx_user_profiles_user_id ON user_profiles(user_id);
```

#### One-to-Many
```sql
CREATE TABLE posts (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ...
);
CREATE INDEX idx_posts_user_id ON posts(user_id);
```

#### Many-to-Many
```sql
CREATE TABLE post_tags (
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);
CREATE INDEX idx_post_tags_post_id ON post_tags(post_id);
CREATE INDEX idx_post_tags_tag_id ON post_tags(tag_id);
```

---

## 3. 実装パターン

### 3.1 ディレクトリ構成

```
db/
├── migrations/    # {6桁連番}_{説明}.up.sql / .down.sql
├── query/         # SQLクエリ定義
└── sqlc/          # 自動生成（編集禁止）

api/{public|user}/{機能}/
├── handler.go     # HTTPハンドラ（薄く保つ）
├── router.go      # ルート登録
├── service.go     # ビジネスロジック
├── request.go     # リクエストDTO
└── response.go    # レスポンスDTO
```

### 3.2 Handler（薄く保つ）

```go
func (h FeatureHandler) GetFeature(ctx context.Context, input *GetFeatureInput) (*GetFeatureOutput, error) {
    result, err := h.service.Get(ctx, input.ID)
    if err != nil {
        return nil, err
    }
    return &GetFeatureOutput{Body: result}, nil
}
```

### 3.3 Service

```go
type featureRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Feature, error)
}

type FeatureService struct {
    repo featureRepository
}

func NewFeatureService(repo featureRepository) FeatureService {
    return FeatureService{repo: repo}
}
```

### 3.4 Repository

```go
type userRepository struct {
    queries sqlc.Querier
}

func NewUserRepository(queries sqlc.Querier) *userRepository {
    return &userRepository{queries: queries}
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
    user, err := r.queries.GetUserByID(ctx, id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, repository.ErrNotFound
        }
        return nil, fmt.Errorf("get user by id: %w", err)
    }
    return mapUserToEntity(user), nil
}
```

### 3.5 エラーハンドリング

```go
// Repository層
var ErrNotFound = errors.New("not found")

// Service層: errors.Is()でチェック、HTTPエラーに変換
func (s UserService) GetUser(ctx context.Context, id uuid.UUID) (UserResponse, error) {
    user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        if errors.Is(err, repository.ErrNotFound) {
            return UserResponse{}, utils.NewNotFoundError("user not found")
        }
        return UserResponse{}, err
    }
    return mapToResponse(user), nil
}
```

---

## 4. チェックリスト

### 新機能追加時
- [ ] インターフェースは最小限か
- [ ] Accept interface, return struct に従っているか
- [ ] FKカラムにインデックスを作成したか
- [ ] N+1問題が発生していないか

### コードレビュー時
- [ ] ループ内でDBクエリを発行していないか
- [ ] JOINまたはIN句でバッチ取得しているか
- [ ] 巨大なインターフェースを定義していないか

---

## 5. コマンド

```bash
make dev              # 開発サーバー起動
make sqlc-generate    # SQLC生成
make migrate-up       # マイグレーション適用
make migrate-down     # マイグレーションロールバック
make migrate-create name=create_xxx_table
```
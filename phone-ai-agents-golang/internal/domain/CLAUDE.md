# Domain Layer

クリーンアーキテクチャの最内層。ビジネスルールとエンティティを定義。

## ディレクトリ構成

```
domain/
├── entities/              # ドメインエンティティ
└── interface/             # インターフェース定義
    ├── external/          # 外部サービスインターフェース
    └── repository/        # データアクセスインターフェース
```

## クリーンアーキテクチャでの位置づけ

```
┌─────────────────────────────────────────────────┐
│  Frameworks & Drivers (最外層)                   │
│  - DB, Web Framework, External APIs             │
├─────────────────────────────────────────────────┤
│  Interface Adapters                             │
│  - Controllers, Gateways, Presenters            │
├─────────────────────────────────────────────────┤
│  Application Business Rules                     │
│  - Use Cases                                    │
├─────────────────────────────────────────────────┤
│  Enterprise Business Rules (最内層) ← ここ      │
│  - Entities, Domain Interfaces                  │
└─────────────────────────────────────────────────┘
```

## 依存関係のルール

**domainパッケージは他のパッケージに依存しない**

```go
// OK: 標準ライブラリのみ
import (
    "context"
    "time"
    "github.com/google/uuid"
)

// NG: 外側のレイヤーに依存
import (
    "phone-ai-agents-golang/internal/db/sqlc"        // NG
    "phone-ai-agents-golang/internal/infrastructure" // NG
)
```

## entities/

ビジネスドメインを表現するエンティティ。

### 用途

- ビジネスルールのカプセル化
- ドメイン固有の振る舞い
- バリデーションロジック

### 実装例

```go
package entities

import (
    "time"
    "github.com/google/uuid"
)

type User struct {
    ID        uuid.UUID
    Email     string
    Name      string
    Status    UserStatus
    CreatedAt time.Time
    UpdatedAt time.Time
}

type UserStatus string

const (
    UserStatusActive   UserStatus = "active"
    UserStatusInactive UserStatus = "inactive"
    UserStatusSuspended UserStatus = "suspended"
)

// ドメインロジック
func (u *User) IsActive() bool {
    return u.Status == UserStatusActive
}

func (u *User) CanLogin() bool {
    return u.Status != UserStatusSuspended
}
```

## interface/external/

外部サービス（AWS、サードパーティAPI等）への依存を抽象化。

### 定義済みインターフェース

| インターフェース | 用途 | 想定実装 |
|-----------------|------|----------|
| `AuthClient` | 認証サービス | AWS Cognito |
| `StorageClient` | オブジェクトストレージ | AWS S3 |
| `EmailClient` | メール送信 | AWS SES |
| `QueueClient` | メッセージキュー | AWS SQS |

詳細は `interface/external/CLAUDE.md` を参照。

## interface/repository/

データアクセス層への依存を抽象化。

### 用途

- データベース操作の抽象化
- テスト時のモック差し替え
- 実装の詳細を隠蔽

詳細は `interface/repository/CLAUDE.md` を参照。

## 設計原則

### 1. 依存性逆転の原則 (DIP)

```
Service → Repository(interface) ← RepositoryImpl
              ↑ 抽象に依存
```

外側のレイヤーが内側のインターフェースに依存する。

### 2. インターフェース分離の原則 (ISP)

```go
// NG: 大きすぎるインターフェース
type UserRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
    List(ctx context.Context) ([]*User, error)
    Create(ctx context.Context, user *User) error
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error
    GetByEmail(ctx context.Context, email string) (*User, error)
    GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*User, error)
    CountByTenantID(ctx context.Context, tenantID uuid.UUID) (int, error)
    // ... 20個のメソッド
}

// OK: 必要なメソッドだけを持つ小さなインターフェース
type UserReader interface {
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
}

type UserWriter interface {
    Create(ctx context.Context, user *User) error
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error
}
```

### 3. ドメインロジックのカプセル化

```go
// NG: ロジックが外部に漏れている
if user.Status == "active" && user.Plan == "premium" {
    // 処理
}

// OK: エンティティにロジックをカプセル化
if user.CanAccessPremiumFeature() {
    // 処理
}
```

## 詳細ドキュメント

- `entities/CLAUDE.md` - エンティティの詳細と実装パターン
- `interface/external/CLAUDE.md` - 外部サービスインターフェースの詳細
- `interface/repository/CLAUDE.md` - リポジトリインターフェースの詳細

# Domain Entities

ビジネスドメインを表現するコアエンティティを定義。

## 現在の状態

このディレクトリは現在空です（将来の実装用プレースホルダー）。

## エンティティとは

- ビジネスドメインの核となるオブジェクト
- 一意の識別子を持つ
- ライフサイクルを通じて同一性を維持
- ビジネスルールをカプセル化

## 実装パターン

### 基本的なエンティティ

```go
package entities

import (
    "time"
    "github.com/google/uuid"
)

// User ユーザーエンティティ
type User struct {
    ID          uuid.UUID
    CognitoID   string
    Email       string
    FamilyName  string
    GivenName   string
    TenantID    uuid.UUID
    Role        UserRole
    Status      UserStatus
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// UserRole ユーザーロール
type UserRole string

const (
    UserRoleOwner  UserRole = "owner"
    UserRoleAdmin  UserRole = "admin"
    UserRoleMember UserRole = "member"
)

// UserStatus ユーザーステータス
type UserStatus string

const (
    UserStatusActive    UserStatus = "active"
    UserStatusInvited   UserStatus = "invited"
    UserStatusSuspended UserStatus = "suspended"
)
```

### ドメインロジックの実装

```go
// FullName フルネームを取得
func (u *User) FullName() string {
    return u.FamilyName + " " + u.GivenName
}

// IsActive アクティブかどうか
func (u *User) IsActive() bool {
    return u.Status == UserStatusActive
}

// IsOwner オーナーかどうか
func (u *User) IsOwner() bool {
    return u.Role == UserRoleOwner
}

// CanManageUsers ユーザー管理権限があるか
func (u *User) CanManageUsers() bool {
    return u.Role == UserRoleOwner || u.Role == UserRoleAdmin
}

// CanBeDeleted 削除可能かどうか
func (u *User) CanBeDeleted() bool {
    // オーナーは削除不可
    return u.Role != UserRoleOwner
}
```

### バリデーションロジック

```go
import "errors"

var (
    ErrInvalidEmail    = errors.New("invalid email format")
    ErrEmptyName       = errors.New("name cannot be empty")
    ErrInvalidRole     = errors.New("invalid role")
)

// Validate エンティティのバリデーション
func (u *User) Validate() error {
    if u.Email == "" {
        return ErrInvalidEmail
    }
    if u.FamilyName == "" && u.GivenName == "" {
        return ErrEmptyName
    }
    if !u.Role.IsValid() {
        return ErrInvalidRole
    }
    return nil
}

// IsValid ロールが有効かどうか
func (r UserRole) IsValid() bool {
    switch r {
    case UserRoleOwner, UserRoleAdmin, UserRoleMember:
        return true
    default:
        return false
    }
}
```

### 値オブジェクト（Value Object）

```go
// Email メールアドレス値オブジェクト
type Email struct {
    value string
}

func NewEmail(value string) (Email, error) {
    if !isValidEmail(value) {
        return Email{}, ErrInvalidEmail
    }
    return Email{value: value}, nil
}

func (e Email) String() string {
    return e.value
}

func (e Email) Domain() string {
    parts := strings.Split(e.value, "@")
    if len(parts) == 2 {
        return parts[1]
    }
    return ""
}

func isValidEmail(email string) bool {
    // 簡易的なバリデーション
    return strings.Contains(email, "@") && strings.Contains(email, ".")
}
```

### 集約ルート（Aggregate Root）

```go
// Tenant テナント集約ルート
type Tenant struct {
    ID        uuid.UUID
    Name      string
    Plan      TenantPlan
    Status    TenantStatus
    Owner     *User        // 集約内のエンティティ
    Members   []*User      // 集約内のエンティティコレクション
    CreatedAt time.Time
    UpdatedAt time.Time
}

// AddMember メンバーを追加
func (t *Tenant) AddMember(user *User) error {
    if t.Status != TenantStatusActive {
        return errors.New("cannot add member to inactive tenant")
    }
    if t.MemberCount() >= t.Plan.MaxMembers() {
        return errors.New("member limit reached")
    }
    user.TenantID = t.ID
    user.Role = UserRoleMember
    t.Members = append(t.Members, user)
    return nil
}

// MemberCount メンバー数を取得
func (t *Tenant) MemberCount() int {
    return len(t.Members) + 1 // +1 for owner
}
```

### ドメインイベント

```go
// DomainEvent ドメインイベントインターフェース
type DomainEvent interface {
    OccurredAt() time.Time
    EventType() string
}

// UserCreatedEvent ユーザー作成イベント
type UserCreatedEvent struct {
    UserID     uuid.UUID
    Email      string
    TenantID   uuid.UUID
    occurredAt time.Time
}

func NewUserCreatedEvent(user *User) UserCreatedEvent {
    return UserCreatedEvent{
        UserID:     user.ID,
        Email:      user.Email,
        TenantID:   user.TenantID,
        occurredAt: time.Now(),
    }
}

func (e UserCreatedEvent) OccurredAt() time.Time {
    return e.occurredAt
}

func (e UserCreatedEvent) EventType() string {
    return "user.created"
}
```

## ファイル構成例

```
entities/
├── user.go           # Userエンティティ
├── user_role.go      # UserRole値オブジェクト
├── user_status.go    # UserStatus値オブジェクト
├── tenant.go         # Tenant集約ルート
├── tenant_plan.go    # TenantPlan値オブジェクト
├── email.go          # Email値オブジェクト
└── events.go         # ドメインイベント
```

## 設計原則

### 1. 不変条件の保護

```go
// NG: 外部から直接変更可能
type User struct {
    Status UserStatus
}
user.Status = UserStatusActive  // 直接変更

// OK: メソッド経由で不変条件を保護
func (u *User) Activate() error {
    if u.Status == UserStatusSuspended {
        return errors.New("suspended user cannot be activated directly")
    }
    u.Status = UserStatusActive
    u.UpdatedAt = time.Now()
    return nil
}
```

### 2. 豊富なドメインモデル

```go
// NG: 貧血ドメインモデル（ロジックがサービスに漏れている）
type User struct {
    Status string
}
// サービスでロジックを実装
if user.Status == "active" { ... }

// OK: 豊富なドメインモデル
type User struct {
    status UserStatus
}
func (u *User) IsActive() bool {
    return u.status == UserStatusActive
}
```

### 3. ユビキタス言語

```go
// NG: 技術用語
type User struct {
    IsDeleted bool  // 削除フラグ
}

// OK: ビジネス用語
type User struct {
    Status UserStatus  // Active, Suspended, etc.
}
```

## 注意事項

- エンティティは外部パッケージに依存しない
- DBモデル（sqlc生成）とは分離する
- 変換はinfrastructure/repositoryで行う
- テストしやすい純粋なGoコードで実装

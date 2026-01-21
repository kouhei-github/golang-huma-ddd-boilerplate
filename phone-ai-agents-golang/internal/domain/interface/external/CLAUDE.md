# External Service Interfaces

外部サービス（AWS、サードパーティAPI等）への依存を抽象化するインターフェース群。

## 目的

- 外部サービスの実装詳細を隠蔽
- テスト時にモックへ差し替え可能に
- AWSから他のクラウドへの移行を容易に

## 定義済みインターフェース

### AuthClient（auth_client.go）

認証サービスとの連携用インターフェース。想定実装: AWS Cognito

```go
type AuthClient interface {
    // ユーザー作成
    CreateUser(ctx context.Context, input CreateUserInput) (*CreateUserOutput, error)

    // パスワード設定（招待フロー用）
    SetPermanentPassword(ctx context.Context, email string, password string) error

    // ユーザー削除
    DeleteUser(ctx context.Context, username string) error

    // ユーザー無効化
    DisableUser(ctx context.Context, username string) error

    // ユーザー有効化
    EnableUser(ctx context.Context, username string) error
}

type CreateUserInput struct {
    Email             string
    TemporaryPassword string
    SuppressInvitation bool  // 招待メール抑制
}

type CreateUserOutput struct {
    UserID   string  // Cognito User ID (sub)
    Username string
    Email    string
    Status   string
}
```

#### 使用例

```go
// サービスでの使用
func (s UserService) InviteUser(ctx context.Context, email string) error {
    output, err := s.authClient.CreateUser(ctx, external.CreateUserInput{
        Email:             email,
        TemporaryPassword: generateTempPassword(),
        SuppressInvitation: false,
    })
    if err != nil {
        return fmt.Errorf("failed to create cognito user: %w", err)
    }

    // DBにユーザー情報を保存
    return s.repo.CreateUser(ctx, &User{
        CognitoID: output.UserID,
        Email:     email,
        Status:    UserStatusInvited,
    })
}
```

### StorageClient（storage_client.go）

オブジェクトストレージ操作用インターフェース。想定実装: AWS S3

```go
type StorageClient interface {
    // アップロード用署名付きURL生成
    CreateUploadURL(ctx context.Context, key string, expires time.Duration) (string, error)

    // ダウンロード用署名付きURL生成
    CreateDownloadURL(ctx context.Context, key string, expires time.Duration) (string, error)

    // ファイルダウンロード（バイト列取得）
    DownloadFile(ctx context.Context, key string) ([]byte, error)

    // ファイル削除
    DeleteFile(ctx context.Context, key string) error

    // マルチパートアップロード開始
    CreateMultipartUpload(ctx context.Context, key string) (*MultipartUpload, error)

    // マルチパートアップロード用署名付きURL生成
    CreateMultipartUploadURL(ctx context.Context, key string, uploadID string, partNumber int, expires time.Duration) (string, error)

    // マルチパートアップロード完了
    CompleteMultipartUpload(ctx context.Context, key string, uploadID string, parts []CompletedPart) error

    // マルチパートアップロード中止
    AbortMultipartUpload(ctx context.Context, key string, uploadID string) error
}

type MultipartUpload struct {
    UploadID string
    Key      string
}

type CompletedPart struct {
    ETag       string
    PartNumber int
}
```

#### 使用例

```go
// 署名付きアップロードURL生成
func (s FileService) GetUploadURL(ctx context.Context, filename string) (string, error) {
    key := fmt.Sprintf("uploads/%s/%s", uuid.New().String(), filename)
    url, err := s.storageClient.CreateUploadURL(ctx, key, 15*time.Minute)
    if err != nil {
        return "", err
    }
    return url, nil
}

// 大容量ファイルのマルチパートアップロード
func (s FileService) InitLargeUpload(ctx context.Context, filename string) (*MultipartUpload, error) {
    key := fmt.Sprintf("large-files/%s", filename)
    return s.storageClient.CreateMultipartUpload(ctx, key)
}
```

### EmailClient（email_client.go）

メール送信用インターフェース。想定実装: AWS SES

```go
type EmailClient interface {
    SendEmail(ctx context.Context, input SendEmailInput) error
}

type SendEmailInput struct {
    To       string   // 宛先メールアドレス
    Subject  string   // 件名
    HTMLBody string   // HTML本文
    TextBody string   // テキスト本文（フォールバック用）
    From     string   // 送信元（オプション、デフォルトは環境変数）
    ReplyTo  string   // 返信先（オプション）
}
```

#### 使用例

```go
func (s NotificationService) SendWelcomeEmail(ctx context.Context, user *User) error {
    return s.emailClient.SendEmail(ctx, external.SendEmailInput{
        To:       user.Email,
        Subject:  "ようこそ！アカウントが作成されました",
        HTMLBody: renderWelcomeHTML(user),
        TextBody: renderWelcomeText(user),
    })
}
```

### QueueClient（queue_client.go）

メッセージキュー操作用インターフェース。想定実装: AWS SQS

```go
type QueueClient interface {
    // メッセージ送信
    SendMessage(ctx context.Context, msg QueueMessage) error

    // キューURLを取得
    GetQueueURL() string
}

type QueueMessage struct {
    Body string  // JSON文字列
}
```

#### 使用例

```go
func (s JobService) EnqueueProcessingJob(ctx context.Context, jobID uuid.UUID) error {
    body, _ := json.Marshal(map[string]string{
        "job_id": jobID.String(),
        "action": "process",
    })

    return s.queueClient.SendMessage(ctx, external.QueueMessage{
        Body: string(body),
    })
}
```

## 新規インターフェース追加の手順

### 1. インターフェース定義

```go
// internal/domain/interface/external/payment_client.go
package external

import "context"

type PaymentClient interface {
    CreateCharge(ctx context.Context, input CreateChargeInput) (*Charge, error)
    RefundCharge(ctx context.Context, chargeID string) error
    GetCharge(ctx context.Context, chargeID string) (*Charge, error)
}

type CreateChargeInput struct {
    Amount      int64
    Currency    string
    CustomerID  string
    Description string
}

type Charge struct {
    ID       string
    Amount   int64
    Status   string
    Created  time.Time
}
```

### 2. 実装作成

`internal/infrastructure/external/` に実装を作成。

### 3. DIコンテナに登録

`internal/di/container.go` でインスタンス化し注入。

## モックの作成（テスト用）

```go
// テストファイル内
type mockAuthClient struct {
    createUserFunc func(ctx context.Context, input external.CreateUserInput) (*external.CreateUserOutput, error)
}

func (m *mockAuthClient) CreateUser(ctx context.Context, input external.CreateUserInput) (*external.CreateUserOutput, error) {
    if m.createUserFunc != nil {
        return m.createUserFunc(ctx, input)
    }
    return &external.CreateUserOutput{
        UserID:   "mock-user-id",
        Username: input.Email,
        Email:    input.Email,
        Status:   "CONFIRMED",
    }, nil
}

// テストでの使用
func TestUserService_InviteUser(t *testing.T) {
    mockAuth := &mockAuthClient{
        createUserFunc: func(ctx context.Context, input external.CreateUserInput) (*external.CreateUserOutput, error) {
            return &external.CreateUserOutput{UserID: "test-id"}, nil
        },
    }
    service := NewUserService(mockRepo, mockAuth)
    // テスト実行
}
```

## 設計原則

### インターフェースは利用者が定義

```go
// NG: 実装側がインターフェースを定義
// infrastructure/external/cognito.go
type CognitoClient interface { ... }

// OK: 利用者（ドメイン層）がインターフェースを定義
// domain/interface/external/auth_client.go
type AuthClient interface { ... }
```

### 最小限のインターフェース

```go
// NG: 使わないメソッドも含む
type StorageClient interface {
    Upload(...)
    Download(...)
    Delete(...)
    List(...)              // 使わない
    Copy(...)              // 使わない
    GetMetadata(...)       // 使わない
}

// OK: 必要なメソッドのみ
type StorageClient interface {
    CreateUploadURL(...)
    CreateDownloadURL(...)
    DeleteFile(...)
}
```

## 注意事項

- インターフェースはドメイン層で定義（外側に依存しない）
- メソッドシグネチャは実装に依存しない汎用的な形に
- エラーは標準の`error`型を返す（AWS固有のエラー型は使わない）
- contextは必ず第一引数に

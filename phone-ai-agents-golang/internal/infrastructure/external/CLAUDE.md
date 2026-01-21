# External Service Implementations

`domain/interface/external/` で定義されたインターフェースの具体的な実装。

## 現在の状態

このディレクトリには `external.go` ファイルが存在しますが、現在は空です。

## 目的

- 外部サービス（AWS等）との実際の通信を実装
- ドメイン層のインターフェースを満たす
- 環境変数からの設定読み込み

## ファイル構成例

```
external/
├── cognito_client.go    # AuthClient実装（AWS Cognito）
├── s3_client.go         # StorageClient実装（AWS S3）
├── ses_client.go        # EmailClient実装（AWS SES）
└── sqs_client.go        # QueueClient実装（AWS SQS）
```

## 実装パターン

### AWS Cognito クライアント

```go
// internal/infrastructure/external/cognito_client.go
package external

import (
    "context"
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
    "your-girlfriend-golang/internal/domain/interface/external"
    "your-girlfriend-golang/internal/utils"
)

type cognitoClient struct {
    client     *cognitoidentityprovider.Client
    userPoolID string
}

func NewCognitoClient(envConfig utils.EnvConfig) external.AuthClient {
    cfg, err := config.LoadDefaultConfig(context.Background(),
        config.WithRegion(envConfig.GetAwsRegion()),
    )
    if err != nil {
        panic(fmt.Sprintf("failed to load AWS config: %v", err))
    }

    // ローカル開発用エンドポイント設定
    var client *cognitoidentityprovider.Client
    if endpoint := envConfig.GetCognitoEndpoint(); endpoint != "" {
        client = cognitoidentityprovider.NewFromConfig(cfg, func(o *cognitoidentityprovider.Options) {
            o.BaseEndpoint = aws.String(endpoint)
        })
    } else {
        client = cognitoidentityprovider.NewFromConfig(cfg)
    }

    return &cognitoClient{
        client:     client,
        userPoolID: envConfig.GetCognitoUserPoolID(),
    }
}

func (c *cognitoClient) CreateUser(ctx context.Context, input external.CreateUserInput) (*external.CreateUserOutput, error) {
    result, err := c.client.AdminCreateUser(ctx, &cognitoidentityprovider.AdminCreateUserInput{
        UserPoolId:        aws.String(c.userPoolID),
        Username:          aws.String(input.Email),
        TemporaryPassword: aws.String(input.TemporaryPassword),
        UserAttributes: []types.AttributeType{
            {Name: aws.String("email"), Value: aws.String(input.Email)},
            {Name: aws.String("email_verified"), Value: aws.String("true")},
        },
        MessageAction: func() types.MessageActionType {
            if input.SuppressInvitation {
                return types.MessageActionTypeSuppress
            }
            return ""
        }(),
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create cognito user: %w", err)
    }

    var userID string
    for _, attr := range result.User.Attributes {
        if *attr.Name == "sub" {
            userID = *attr.Value
            break
        }
    }

    return &external.CreateUserOutput{
        UserID:   userID,
        Username: *result.User.Username,
        Email:    input.Email,
        Status:   string(result.User.UserStatus),
    }, nil
}

func (c *cognitoClient) SetPermanentPassword(ctx context.Context, email string, password string) error {
    _, err := c.client.AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{
        UserPoolId: aws.String(c.userPoolID),
        Username:   aws.String(email),
        Password:   aws.String(password),
        Permanent:  true,
    })
    if err != nil {
        return fmt.Errorf("failed to set permanent password: %w", err)
    }
    return nil
}

func (c *cognitoClient) DeleteUser(ctx context.Context, username string) error {
    _, err := c.client.AdminDeleteUser(ctx, &cognitoidentityprovider.AdminDeleteUserInput{
        UserPoolId: aws.String(c.userPoolID),
        Username:   aws.String(username),
    })
    if err != nil {
        return fmt.Errorf("failed to delete cognito user: %w", err)
    }
    return nil
}

func (c *cognitoClient) DisableUser(ctx context.Context, username string) error {
    _, err := c.client.AdminDisableUser(ctx, &cognitoidentityprovider.AdminDisableUserInput{
        UserPoolId: aws.String(c.userPoolID),
        Username:   aws.String(username),
    })
    if err != nil {
        return fmt.Errorf("failed to disable cognito user: %w", err)
    }
    return nil
}

func (c *cognitoClient) EnableUser(ctx context.Context, username string) error {
    _, err := c.client.AdminEnableUser(ctx, &cognitoidentityprovider.AdminEnableUserInput{
        UserPoolId: aws.String(c.userPoolID),
        Username:   aws.String(username),
    })
    if err != nil {
        return fmt.Errorf("failed to enable cognito user: %w", err)
    }
    return nil
}
```

### AWS S3 クライアント

```go
// internal/infrastructure/external/s3_client.go
package external

import (
    "context"
    "fmt"
    "io"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "your-girlfriend-golang/internal/domain/interface/external"
    "your-girlfriend-golang/internal/utils"
)

type s3Client struct {
    client        *s3.Client
    presignClient *s3.PresignClient
    bucket        string
}

func NewS3Client(envConfig utils.EnvConfig) external.StorageClient {
    cfg, err := config.LoadDefaultConfig(context.Background(),
        config.WithRegion(envConfig.GetAwsRegion()),
    )
    if err != nil {
        panic(fmt.Sprintf("failed to load AWS config: %v", err))
    }

    var client *s3.Client
    if endpoint := envConfig.GetS3Endpoint(); endpoint != "" {
        client = s3.NewFromConfig(cfg, func(o *s3.Options) {
            o.BaseEndpoint = aws.String(endpoint)
            o.UsePathStyle = true
        })
    } else {
        client = s3.NewFromConfig(cfg)
    }

    return &s3Client{
        client:        client,
        presignClient: s3.NewPresignClient(client),
        bucket:        envConfig.GetS3Bucket(),
    }
}

func (c *s3Client) CreateUploadURL(ctx context.Context, key string, expires time.Duration) (string, error) {
    result, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    }, s3.WithPresignExpires(expires))
    if err != nil {
        return "", fmt.Errorf("failed to create upload URL: %w", err)
    }
    return result.URL, nil
}

func (c *s3Client) CreateDownloadURL(ctx context.Context, key string, expires time.Duration) (string, error) {
    result, err := c.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    }, s3.WithPresignExpires(expires))
    if err != nil {
        return "", fmt.Errorf("failed to create download URL: %w", err)
    }
    return result.URL, nil
}

func (c *s3Client) DownloadFile(ctx context.Context, key string) ([]byte, error) {
    result, err := c.client.GetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return nil, fmt.Errorf("failed to download file: %w", err)
    }
    defer result.Body.Close()

    return io.ReadAll(result.Body)
}

func (c *s3Client) DeleteFile(ctx context.Context, key string) error {
    _, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return fmt.Errorf("failed to delete file: %w", err)
    }
    return nil
}

// マルチパートアップロード関連メソッドも同様に実装
```

### AWS SES クライアント

```go
// internal/infrastructure/external/ses_client.go
package external

import (
    "context"
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/ses"
    "github.com/aws/aws-sdk-go-v2/service/ses/types"
    "your-girlfriend-golang/internal/domain/interface/external"
    "your-girlfriend-golang/internal/utils"
)

type sesClient struct {
    client    *ses.Client
    fromEmail string
}

func NewSESClient(envConfig utils.EnvConfig) external.EmailClient {
    cfg, err := config.LoadDefaultConfig(context.Background(),
        config.WithRegion(envConfig.GetAwsRegion()),
    )
    if err != nil {
        panic(fmt.Sprintf("failed to load AWS config: %v", err))
    }

    var client *ses.Client
    if endpoint := envConfig.GetSESEndpoint(); endpoint != "" {
        client = ses.NewFromConfig(cfg, func(o *ses.Options) {
            o.BaseEndpoint = aws.String(endpoint)
        })
    } else {
        client = ses.NewFromConfig(cfg)
    }

    return &sesClient{
        client:    client,
        fromEmail: envConfig.GetSESFromEmail(),
    }
}

func (c *sesClient) SendEmail(ctx context.Context, input external.SendEmailInput) error {
    from := c.fromEmail
    if input.From != "" {
        from = input.From
    }

    sesInput := &ses.SendEmailInput{
        Source: aws.String(from),
        Destination: &types.Destination{
            ToAddresses: []string{input.To},
        },
        Message: &types.Message{
            Subject: &types.Content{
                Data:    aws.String(input.Subject),
                Charset: aws.String("UTF-8"),
            },
            Body: &types.Body{},
        },
    }

    if input.HTMLBody != "" {
        sesInput.Message.Body.Html = &types.Content{
            Data:    aws.String(input.HTMLBody),
            Charset: aws.String("UTF-8"),
        }
    }

    if input.TextBody != "" {
        sesInput.Message.Body.Text = &types.Content{
            Data:    aws.String(input.TextBody),
            Charset: aws.String("UTF-8"),
        }
    }

    if input.ReplyTo != "" {
        sesInput.ReplyToAddresses = []string{input.ReplyTo}
    }

    _, err := c.client.SendEmail(ctx, sesInput)
    if err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }
    return nil
}
```

### AWS SQS クライアント

```go
// internal/infrastructure/external/sqs_client.go
package external

import (
    "context"
    "fmt"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/sqs"
    "your-girlfriend-golang/internal/domain/interface/external"
    "your-girlfriend-golang/internal/utils"
)

type sqsClient struct {
    client   *sqs.Client
    queueURL string
}

func NewSQSClient(envConfig utils.EnvConfig) external.QueueClient {
    cfg, err := config.LoadDefaultConfig(context.Background(),
        config.WithRegion(envConfig.GetAwsRegion()),
    )
    if err != nil {
        panic(fmt.Sprintf("failed to load AWS config: %v", err))
    }

    var client *sqs.Client
    if endpoint := envConfig.GetSQSEndpoint(); endpoint != "" {
        client = sqs.NewFromConfig(cfg, func(o *sqs.Options) {
            o.BaseEndpoint = aws.String(endpoint)
        })
    } else {
        client = sqs.NewFromConfig(cfg)
    }

    // キューURLを取得または構築
    queueName := envConfig.GetSQSQueueName()
    queueURL := fmt.Sprintf("%s/queue/%s", envConfig.GetSQSEndpoint(), queueName)

    return &sqsClient{
        client:   client,
        queueURL: queueURL,
    }
}

func (c *sqsClient) SendMessage(ctx context.Context, msg external.QueueMessage) error {
    _, err := c.client.SendMessage(ctx, &sqs.SendMessageInput{
        QueueUrl:    aws.String(c.queueURL),
        MessageBody: aws.String(msg.Body),
    })
    if err != nil {
        return fmt.Errorf("failed to send SQS message: %w", err)
    }
    return nil
}

func (c *sqsClient) GetQueueURL() string {
    return c.queueURL
}
```

## DIコンテナでの登録

```go
// internal/di/container.go
func NewContainer() *Container {
    envConfig := utils.EnvConfig{}

    // 外部サービスクライアント初期化
    authClient := external.NewCognitoClient(envConfig)
    storageClient := external.NewS3Client(envConfig)
    emailClient := external.NewSESClient(envConfig)
    queueClient := external.NewSQSClient(envConfig)

    return &Container{
        AuthClient:    authClient,
        StorageClient: storageClient,
        EmailClient:   emailClient,
        QueueClient:   queueClient,
        // ...
    }
}
```

## ローカル開発

LocalStackを使用してAWSサービスをローカルでエミュレート:

```yaml
# docker-compose.yml
services:
  localstack:
    image: localstack/localstack
    ports:
      - "4566:4566"
    environment:
      - SERVICES=s3,cognito-idp,ses,sqs
```

環境変数でエンドポイントを設定:
```bash
S3_ENDPOINT=http://localhost:4566
COGNITO_ENDPOINT=http://localhost:4566
SES_ENDPOINT=http://localhost:4566
SQS_ENDPOINT=http://localhost:4566
```

## 注意事項

- 構造体は非公開（小文字始まり）、コンストラクタでインターフェースを返す
- AWS SDKのエラーは適切にラップして返す
- 環境変数からの設定読み込みはコンストラクタで行う
- ローカル開発用エンドポイント対応を忘れずに

# Your Girlfriend API - Golang Backend

このプロジェクトはクリーンアーキテクチャに基づいたGolang REST APIです。

## プロジェクト構成

```
your-girlfriend-golang/
├── cmd/
│   └── app/
│       └── main.go           # エントリーポイント
├── internal/
│   ├── api/                  # APIレイヤー（Interface Adapters）
│   │   ├── middleware/       # HTTPミドルウェア
│   │   ├── public/           # 認証不要エンドポイント
│   │   └── user/             # 認証必須エンドポイント
│   ├── db/                   # データベース関連
│   │   ├── migrations/       # マイグレーションファイル
│   │   ├── query/            # SQLクエリ定義
│   │   └── sqlc/             # SQLC自動生成（編集禁止）
│   ├── di/                   # 依存性注入
│   ├── domain/               # ドメインレイヤー
│   │   ├── entities/         # ドメインエンティティ
│   │   └── interface/        # インターフェース定義
│   │       ├── repository/   # データアクセスIF
│   │       └── external/     # 外部サービスIF
│   ├── infrastructure/       # インフラレイヤー
│   │   ├── repository/       # Repository実装
│   │   └── external/         # 外部サービス実装
│   └── utils/                # ユーティリティ
└── tmp/                      # ビルド一時ファイル
```

## 技術スタック

| コンポーネント | 技術 | 用途 |
|---------------|------|------|
| 言語 | Go 1.25.3 | ランタイム |
| HTTPフレームワーク | chi v5.2.2 | 軽量HTTPルーター |
| OpenAPI | Huma v2.34.1 | API仕様・バリデーション |
| データベース | PostgreSQL | メインDB |
| ORM | SQLC | 型安全なSQL生成 |
| 認証 | AWS Cognito | JWT認証 |
| ストレージ | AWS S3 | オブジェクトストレージ |
| メール | AWS SES | メール送信 |
| キュー | AWS SQS | メッセージキュー |
| ホットリロード | Air | 開発用 |

## クリーンアーキテクチャ

### レイヤー構成

```
┌─────────────────────────────────────────────────────────┐
│              Frameworks & Drivers (外側)                │
│   cmd/app/main.go, db/sqlc/, infrastructure/external/   │
├─────────────────────────────────────────────────────────┤
│              Interface Adapters                         │
│       api/*/{機能}/handler.go, infrastructure/          │
├─────────────────────────────────────────────────────────┤
│              Application Business                       │
│               api/*/{機能}/service.go                   │
├─────────────────────────────────────────────────────────┤
│              Enterprise Business (内側)                 │
│             domain/entities/, domain/interface/         │
└─────────────────────────────────────────────────────────┘
```

### 依存関係のルール

1. **内側のレイヤーは外側を参照しない**
2. **依存性逆転**: 外側は内側のインターフェースに依存
3. **データの流れ**: Request → Handler → Service → Repository → DB

```
Handler → Service → Repository(interface)
                          ↑
                infrastructure/repository (実装)
```

## API機能のファイル構成（フラット構造）

各機能は1つのパッケージ内にファイルを配置します（サブディレクトリは作成しない）：

```
internal/api/public/hello/
├── handler.go     # HTTPハンドラ
├── router.go      # ルート登録
├── service.go     # ビジネスロジック
├── request.go     # リクエストDTO
└── response.go    # レスポンスDTO
```

## コマンド

```bash
make dev              # 開発サーバー起動（ホットリロード）
make sqlc-generate    # SQLC生成
make migrate-up       # マイグレーション適用
make migrate-down     # マイグレーションロールバック
make build            # ビルド
make test             # テスト
```

## 環境変数

| 変数名 | 説明 | デフォルト |
|--------|------|-----------|
| ENV | 環境 | development |
| PORT | サーバーポート | 8000 |
| DB_HOST | DBホスト | localhost |
| DB_PORT | DBポート | 5432 |
| DB_USER | DBユーザー | postgres |
| DB_PASSWORD | DBパスワード | postgres |
| DB_NAME | DB名 | app |
| DB_SSLMODE | SSL設定 | disable |
| AWS_REGION | AWSリージョン | ap-northeast-1 |
| COGNITO_USER_POOL_ID | CognitoユーザープールID | - |
| S3_BUCKET | S3バケット名 | - |

## 参照ドキュメント

各ディレクトリの詳細は、それぞれのCLAUDE.mdを参照してください:

- `internal/api/CLAUDE.md` - APIレイヤー
- `internal/db/CLAUDE.md` - データベース関連
- `internal/di/CLAUDE.md` - 依存性注入
- `internal/domain/CLAUDE.md` - ドメインレイヤー
- `internal/infrastructure/external/CLAUDE.md` - 外部サービス実装
- `internal/infrastructure/repository/CLAUDE.md` - リポジトリ実装

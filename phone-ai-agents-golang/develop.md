# TODO API Endpoints Design

## 概要

| 項目 | 設定 |
|------|------|
| ベースパス | `/api/v1` |
| 認証方式 | JWT Bearer Token |
| ページネーション | Offset-based (page, limit) |
| Content-Type | `application/json` |

---

## 1. 認証 API (Public)

### POST /api/v1/auth/register
ユーザー新規登録

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "display_name": "John Doe"
}
```

**Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "display_name": "John Doe",
  "avatar_url": null,
  "bio": null,
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T10:00:00Z",
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600
}
```

---

### POST /api/v1/auth/login
ログイン

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "display_name": "John Doe",
  "avatar_url": "https://example.com/avatar.jpg",
  "bio": "Hello!",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T10:00:00Z",
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600
}
```

---

### POST /api/v1/auth/refresh
トークンリフレッシュ

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600
}
```

---

### POST /api/v1/auth/forgot-password
パスワードリセットリクエスト

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Response (200 OK):**
```json
{
  "message": "If the email exists, a reset link has been sent."
}
```

---

### POST /api/v1/auth/reset-password
パスワードリセット実行

**Request Body:**
```json
{
  "token": "reset-token-string",
  "new_password": "NewSecurePass456!"
}
```

**Response (200 OK):**
```json
{
  "message": "Password has been reset successfully."
}
```

---

## 2. ユーザー API (認証必須)

### GET /api/v1/me
自分のプロフィール取得

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "display_name": "John Doe",
  "avatar_url": "https://example.com/avatar.jpg",
  "bio": "Hello, I'm John!",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T12:00:00Z"
}
```

---

### PUT /api/v1/me
プロフィール更新（全体置換）

**Request Body:**
```json
{
  "display_name": "John Smith",
  "avatar_url": "https://example.com/new-avatar.jpg",
  "bio": "Updated bio"
}
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "display_name": "John Smith",
  "avatar_url": "https://example.com/new-avatar.jpg",
  "bio": "Updated bio",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T14:00:00Z"
}
```

---

### PATCH /api/v1/me
プロフィール部分更新

**Request Body (任意のフィールドを指定):**
```json
{
  "display_name": "Jane Doe"
}
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "display_name": "Jane Doe",
  "avatar_url": "https://example.com/avatar.jpg",
  "bio": "Hello, I'm John!",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T15:00:00Z"
}
```

---

### PATCH /api/v1/me/password
パスワード変更

**Request Body:**
```json
{
  "current_password": "OldPassword123!",
  "new_password": "NewPassword456!"
}
```

**Response (200 OK):**
```json
{
  "message": "Password has been changed successfully."
}
```

---

### DELETE /api/v1/me
アカウント削除

**Request Body:**
```json
{
  "password": "CurrentPassword123!"
}
```

**Response (204 No Content):**
```
(empty body)
```

---

## 3. カテゴリ API (認証必須)

### GET /api/v1/categories
カテゴリ一覧取得

**Query Parameters:**
| パラメータ | 型 | 必須 | デフォルト | 説明 |
|-----------|-----|------|-----------|------|
| page | integer | No | 1 | ページ番号 |
| limit | integer | No | 20 | 1ページあたりの件数 (max: 100) |

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "name": "仕事",
      "color": "#FF5733",
      "created_at": "2025-01-07T10:00:00Z",
      "updated_at": "2025-01-07T10:00:00Z"
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440002",
      "name": "プライベート",
      "color": "#33FF57",
      "created_at": "2025-01-07T11:00:00Z",
      "updated_at": "2025-01-07T11:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total_count": 2,
    "total_pages": 1
  }
}
```

---

### POST /api/v1/categories
カテゴリ作成

**Request Body:**
```json
{
  "name": "買い物",
  "color": "#3357FF"
}
```

**Response (201 Created):**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440003",
  "name": "買い物",
  "color": "#3357FF",
  "created_at": "2025-01-07T12:00:00Z",
  "updated_at": "2025-01-07T12:00:00Z"
}
```

---

### GET /api/v1/categories/:id
カテゴリ詳細取得

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | カテゴリID |

**Response (200 OK):**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "仕事",
  "color": "#FF5733",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T10:00:00Z"
}
```

---

### PUT /api/v1/categories/:id
カテゴリ更新（全体置換）

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | カテゴリID |

**Request Body:**
```json
{
  "name": "仕事関連",
  "color": "#FF0000"
}
```

**Response (200 OK):**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "仕事関連",
  "color": "#FF0000",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T16:00:00Z"
}
```

---

### PATCH /api/v1/categories/:id
カテゴリ部分更新

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | カテゴリID |

**Request Body (任意のフィールド):**
```json
{
  "color": "#00FF00"
}
```

**Response (200 OK):**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "仕事",
  "color": "#00FF00",
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T17:00:00Z"
}
```

---

### DELETE /api/v1/categories/:id
カテゴリ削除

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | カテゴリID |

**Response (204 No Content):**
```
(empty body)
```

---

## 4. TODO API (認証必須)

### GET /api/v1/todos
TODO一覧取得

**Query Parameters:**
| パラメータ | 型 | 必須 | デフォルト | 説明 |
|-----------|-----|------|-----------|------|
| page | integer | No | 1 | ページ番号 |
| limit | integer | No | 20 | 1ページあたりの件数 (max: 100) |
| status | string | No | - | ステータスでフィルタ (pending/in_progress/completed) |
| priority | string | No | - | 優先度でフィルタ (low/medium/high/urgent) |
| category_id | uuid | No | - | カテゴリIDでフィルタ |
| due_date_from | datetime | No | - | 期限の開始日時 (ISO8601) |
| due_date_to | datetime | No | - | 期限の終了日時 (ISO8601) |
| sort | string | No | created_at | ソートフィールド (created_at/updated_at/due_date/priority) |
| order | string | No | desc | ソート順 (asc/desc) |

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": "770e8400-e29b-41d4-a716-446655440001",
      "category_id": "660e8400-e29b-41d4-a716-446655440001",
      "category": {
        "id": "660e8400-e29b-41d4-a716-446655440001",
        "name": "仕事",
        "color": "#FF5733"
      },
      "title": "プロジェクト企画書作成",
      "description": "Q1の企画書を作成する",
      "due_date": "2025-01-15T18:00:00Z",
      "priority": "high",
      "status": "in_progress",
      "subtasks_count": 3,
      "completed_subtasks_count": 1,
      "created_at": "2025-01-07T10:00:00Z",
      "updated_at": "2025-01-07T14:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total_count": 50,
    "total_pages": 3
  }
}
```

---

### POST /api/v1/todos
TODO作成

**Request Body:**
```json
{
  "title": "会議資料準備",
  "description": "来週の会議用の資料を準備する",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "due_date": "2025-01-10T09:00:00Z",
  "priority": "high"
}
```

**Response (201 Created):**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440002",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "category": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "仕事",
    "color": "#FF5733"
  },
  "title": "会議資料準備",
  "description": "来週の会議用の資料を準備する",
  "due_date": "2025-01-10T09:00:00Z",
  "priority": "high",
  "status": "pending",
  "subtasks_count": 0,
  "completed_subtasks_count": 0,
  "created_at": "2025-01-07T15:00:00Z",
  "updated_at": "2025-01-07T15:00:00Z"
}
```

---

### GET /api/v1/todos/:id
TODO詳細取得

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | TODO ID |

**Response (200 OK):**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440001",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "category": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "仕事",
    "color": "#FF5733"
  },
  "title": "プロジェクト企画書作成",
  "description": "Q1の企画書を作成する",
  "due_date": "2025-01-15T18:00:00Z",
  "priority": "high",
  "status": "in_progress",
  "subtasks": [
    {
      "id": "880e8400-e29b-41d4-a716-446655440001",
      "title": "要件整理",
      "is_completed": true,
      "sort_order": 0,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-07T12:00:00Z"
    },
    {
      "id": "880e8400-e29b-41d4-a716-446655440002",
      "title": "ドラフト作成",
      "is_completed": false,
      "sort_order": 1,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-07T10:30:00Z"
    },
    {
      "id": "880e8400-e29b-41d4-a716-446655440003",
      "title": "レビュー依頼",
      "is_completed": false,
      "sort_order": 2,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-07T10:30:00Z"
    }
  ],
  "subtasks_count": 3,
  "completed_subtasks_count": 1,
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T14:00:00Z"
}
```

---

### PUT /api/v1/todos/:id
TODO更新（全体置換）

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | TODO ID |

**Request Body:**
```json
{
  "title": "プロジェクト企画書作成（更新）",
  "description": "Q1の企画書を作成する - 詳細追記",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "due_date": "2025-01-20T18:00:00Z",
  "priority": "urgent",
  "status": "in_progress"
}
```

**Response (200 OK):**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440001",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "category": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "仕事",
    "color": "#FF5733"
  },
  "title": "プロジェクト企画書作成（更新）",
  "description": "Q1の企画書を作成する - 詳細追記",
  "due_date": "2025-01-20T18:00:00Z",
  "priority": "urgent",
  "status": "in_progress",
  "subtasks_count": 3,
  "completed_subtasks_count": 1,
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T18:00:00Z"
}
```

---

### PATCH /api/v1/todos/:id
TODO部分更新

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | TODO ID |

**Request Body (任意のフィールド):**
```json
{
  "priority": "medium"
}
```

**Response (200 OK):**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440001",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "category": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "仕事",
    "color": "#FF5733"
  },
  "title": "プロジェクト企画書作成",
  "description": "Q1の企画書を作成する",
  "due_date": "2025-01-15T18:00:00Z",
  "priority": "medium",
  "status": "in_progress",
  "subtasks_count": 3,
  "completed_subtasks_count": 1,
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T19:00:00Z"
}
```

---

### PUT /api/v1/todos/:id/status
TODOステータス更新（専用エンドポイント）

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | TODO ID |

**Request Body:**
```json
{
  "status": "completed"
}
```

**Response (200 OK):**
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440001",
  "category_id": "660e8400-e29b-41d4-a716-446655440001",
  "category": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "仕事",
    "color": "#FF5733"
  },
  "title": "プロジェクト企画書作成",
  "description": "Q1の企画書を作成する",
  "due_date": "2025-01-15T18:00:00Z",
  "priority": "high",
  "status": "completed",
  "subtasks_count": 3,
  "completed_subtasks_count": 1,
  "created_at": "2025-01-07T10:00:00Z",
  "updated_at": "2025-01-07T20:00:00Z"
}
```

---

### DELETE /api/v1/todos/:id
TODO削除

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | TODO ID |

**Response (204 No Content):**
```
(empty body)
```

---

## 5. サブタスク API (認証必須)

### GET /api/v1/todos/:todo_id/subtasks
サブタスク一覧取得

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| todo_id | uuid | Yes | 親TODO ID |

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": "880e8400-e29b-41d4-a716-446655440001",
      "todo_id": "770e8400-e29b-41d4-a716-446655440001",
      "title": "要件整理",
      "is_completed": true,
      "sort_order": 0,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-07T12:00:00Z"
    },
    {
      "id": "880e8400-e29b-41d4-a716-446655440002",
      "todo_id": "770e8400-e29b-41d4-a716-446655440001",
      "title": "ドラフト作成",
      "is_completed": false,
      "sort_order": 1,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-07T10:30:00Z"
    }
  ]
}
```

---

### POST /api/v1/todos/:todo_id/subtasks
サブタスク作成

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| todo_id | uuid | Yes | 親TODO ID |

**Request Body:**
```json
{
  "title": "最終確認",
  "sort_order": 3
}
```

**Response (201 Created):**
```json
{
  "id": "880e8400-e29b-41d4-a716-446655440004",
  "todo_id": "770e8400-e29b-41d4-a716-446655440001",
  "title": "最終確認",
  "is_completed": false,
  "sort_order": 3,
  "created_at": "2025-01-07T21:00:00Z",
  "updated_at": "2025-01-07T21:00:00Z"
}
```

---

### GET /api/v1/subtasks/:id
サブタスク詳細取得

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | サブタスクID |

**Response (200 OK):**
```json
{
  "id": "880e8400-e29b-41d4-a716-446655440001",
  "todo_id": "770e8400-e29b-41d4-a716-446655440001",
  "title": "要件整理",
  "is_completed": true,
  "sort_order": 0,
  "created_at": "2025-01-07T10:30:00Z",
  "updated_at": "2025-01-07T12:00:00Z"
}
```

---

### PUT /api/v1/subtasks/:id
サブタスク更新（全体置換）

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | サブタスクID |

**Request Body:**
```json
{
  "title": "要件整理（更新）",
  "is_completed": true,
  "sort_order": 0
}
```

**Response (200 OK):**
```json
{
  "id": "880e8400-e29b-41d4-a716-446655440001",
  "todo_id": "770e8400-e29b-41d4-a716-446655440001",
  "title": "要件整理（更新）",
  "is_completed": true,
  "sort_order": 0,
  "created_at": "2025-01-07T10:30:00Z",
  "updated_at": "2025-01-07T22:00:00Z"
}
```

---

### PATCH /api/v1/subtasks/:id
サブタスク部分更新

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | サブタスクID |

**Request Body (任意のフィールド):**
```json
{
  "title": "要件整理（修正）"
}
```

**Response (200 OK):**
```json
{
  "id": "880e8400-e29b-41d4-a716-446655440001",
  "todo_id": "770e8400-e29b-41d4-a716-446655440001",
  "title": "要件整理（修正）",
  "is_completed": true,
  "sort_order": 0,
  "created_at": "2025-01-07T10:30:00Z",
  "updated_at": "2025-01-07T23:00:00Z"
}
```

---

### PUT /api/v1/subtasks/:id/toggle
サブタスク完了トグル

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | サブタスクID |

**Request Body:**
```
(empty body)
```

**Response (200 OK):**
```json
{
  "id": "880e8400-e29b-41d4-a716-446655440002",
  "todo_id": "770e8400-e29b-41d4-a716-446655440001",
  "title": "ドラフト作成",
  "is_completed": true,
  "sort_order": 1,
  "created_at": "2025-01-07T10:30:00Z",
  "updated_at": "2025-01-08T00:00:00Z"
}
```

---

### DELETE /api/v1/subtasks/:id
サブタスク削除

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| id | uuid | Yes | サブタスクID |

**Response (204 No Content):**
```
(empty body)
```

---

### PUT /api/v1/todos/:todo_id/subtasks/reorder
サブタスク並び替え

**Path Parameters:**
| パラメータ | 型 | 必須 | 説明 |
|-----------|-----|------|------|
| todo_id | uuid | Yes | 親TODO ID |

**Request Body:**
```json
{
  "subtask_ids": [
    "880e8400-e29b-41d4-a716-446655440002",
    "880e8400-e29b-41d4-a716-446655440001",
    "880e8400-e29b-41d4-a716-446655440003"
  ]
}
```

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": "880e8400-e29b-41d4-a716-446655440002",
      "todo_id": "770e8400-e29b-41d4-a716-446655440001",
      "title": "ドラフト作成",
      "is_completed": false,
      "sort_order": 0,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-08T01:00:00Z"
    },
    {
      "id": "880e8400-e29b-41d4-a716-446655440001",
      "todo_id": "770e8400-e29b-41d4-a716-446655440001",
      "title": "要件整理",
      "is_completed": true,
      "sort_order": 1,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-08T01:00:00Z"
    },
    {
      "id": "880e8400-e29b-41d4-a716-446655440003",
      "todo_id": "770e8400-e29b-41d4-a716-446655440001",
      "title": "レビュー依頼",
      "is_completed": false,
      "sort_order": 2,
      "created_at": "2025-01-07T10:30:00Z",
      "updated_at": "2025-01-08T01:00:00Z"
    }
  ]
}
```

---

## 6. 共通エラーレスポンス

### 400 Bad Request
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ]
  }
}
```

### 401 Unauthorized
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authentication required"
  }
}
```

### 403 Forbidden
```json
{
  "error": {
    "code": "FORBIDDEN",
    "message": "Access denied to this resource"
  }
}
```

### 404 Not Found
```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Resource not found"
  }
}
```

### 409 Conflict
```json
{
  "error": {
    "code": "CONFLICT",
    "message": "Resource already exists",
    "details": [
      {
        "field": "email",
        "message": "Email already registered"
      }
    ]
  }
}
```

### 422 Unprocessable Entity
```json
{
  "error": {
    "code": "UNPROCESSABLE_ENTITY",
    "message": "Business rule violation",
    "details": [
      {
        "field": "category_id",
        "message": "Category does not belong to the user"
      }
    ]
  }
}
```

### 500 Internal Server Error
```json
{
  "error": {
    "code": "INTERNAL_ERROR",
    "message": "An unexpected error occurred"
  }
}
```

---

## 7. エンドポイント一覧 (サマリー)

### Public (認証不要)
| Method | Endpoint | 説明 |
|--------|----------|------|
| POST | /api/v1/auth/register | ユーザー登録 |
| POST | /api/v1/auth/login | ログイン |
| POST | /api/v1/auth/refresh | トークンリフレッシュ |
| POST | /api/v1/auth/forgot-password | パスワードリセットリクエスト |
| POST | /api/v1/auth/reset-password | パスワードリセット実行 |

### User (認証必須)
| Method | Endpoint | 説明 |
|--------|----------|------|
| GET | /api/v1/me | プロフィール取得 |
| PUT | /api/v1/me | プロフィール更新（全体） |
| PATCH | /api/v1/me | プロフィール更新（部分） |
| PATCH | /api/v1/me/password | パスワード変更 |
| DELETE | /api/v1/me | アカウント削除 |

### Category (認証必須)
| Method | Endpoint | 説明 |
|--------|----------|------|
| GET | /api/v1/categories | 一覧取得 |
| POST | /api/v1/categories | 作成 |
| GET | /api/v1/categories/:id | 詳細取得 |
| PUT | /api/v1/categories/:id | 更新（全体） |
| PATCH | /api/v1/categories/:id | 更新（部分） |
| DELETE | /api/v1/categories/:id | 削除 |

### TODO (認証必須)
| Method | Endpoint | 説明 |
|--------|----------|------|
| GET | /api/v1/todos | 一覧取得 |
| POST | /api/v1/todos | 作成 |
| GET | /api/v1/todos/:id | 詳細取得 |
| PUT | /api/v1/todos/:id | 更新（全体） |
| PATCH | /api/v1/todos/:id | 更新（部分） |
| PUT | /api/v1/todos/:id/status | ステータス更新 |
| DELETE | /api/v1/todos/:id | 削除 |

### Subtask (認証必須)
| Method | Endpoint | 説明 |
|--------|----------|------|
| GET | /api/v1/todos/:todo_id/subtasks | 一覧取得 |
| POST | /api/v1/todos/:todo_id/subtasks | 作成 |
| PUT | /api/v1/todos/:todo_id/subtasks/reorder | 並び替え |
| GET | /api/v1/subtasks/:id | 詳細取得 |
| PUT | /api/v1/subtasks/:id | 更新（全体） |
| PATCH | /api/v1/subtasks/:id | 更新（部分） |
| PUT | /api/v1/subtasks/:id/toggle | 完了トグル |
| DELETE | /api/v1/subtasks/:id | 削除 |

---

## 8. バリデーションルール

### Users
| フィールド | ルール |
|-----------|--------|
| email | 必須, メール形式, 最大255文字, ユニーク |
| password | 必須, 最小8文字, 英数字記号含む |
| display_name | 任意, 最大100文字 |
| avatar_url | 任意, URL形式, 最大500文字 |
| bio | 任意, 最大1000文字 |

### Categories
| フィールド | ルール |
|-----------|--------|
| name | 必須, 最大100文字, user_id内でユニーク |
| color | 任意, #RRGGBB形式 (例: #FF5733) |

### TODOs
| フィールド | ルール |
|-----------|--------|
| title | 必須, 最大255文字 |
| description | 任意, 最大5000文字 |
| category_id | 任意, 存在するカテゴリID, 自分のカテゴリのみ |
| due_date | 任意, ISO8601形式 |
| priority | 必須, enum: low/medium/high/urgent, デフォルト: medium |
| status | 必須, enum: pending/in_progress/completed, デフォルト: pending |

### Subtasks
| フィールド | ルール |
|-----------|--------|
| title | 必須, 最大255文字 |
| is_completed | 必須, boolean, デフォルト: false |
| sort_order | 必須, 非負整数, デフォルト: 0 |

---

## 9. データベーススキーマ (参考)

### users
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    display_name VARCHAR(100),
    avatar_url VARCHAR(500),
    bio TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
```

### password_reset_tokens
```sql
CREATE TABLE password_reset_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
```

### categories
```sql
CREATE TABLE categories (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    color VARCHAR(7),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, name)
);
```

### todos
```sql
CREATE TYPE todo_priority AS ENUM ('low', 'medium', 'high', 'urgent');
CREATE TYPE todo_status AS ENUM ('pending', 'in_progress', 'completed');

CREATE TABLE todos (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    due_date TIMESTAMPTZ,
    priority todo_priority NOT NULL DEFAULT 'medium',
    status todo_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
```

### subtasks
```sql
CREATE TABLE subtasks (
    id UUID PRIMARY KEY,
    todo_id UUID NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
```

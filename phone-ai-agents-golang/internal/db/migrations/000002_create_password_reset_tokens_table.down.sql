-- 000002_create_password_reset_tokens_table.down.sql
-- パスワードリセットトークンテーブルの削除

DROP TABLE IF EXISTS password_reset_tokens;

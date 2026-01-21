-- 000006_add_password_salt.up.sql
-- パスワードソルトカラムの追加

ALTER TABLE users
ADD COLUMN password_salt VARCHAR(255) NOT NULL DEFAULT '';

-- コメント
COMMENT ON COLUMN users.password_salt IS 'パスワードハッシュ用ソルト（Base64エンコード）';

-- 000006_add_password_salt.down.sql
-- パスワードソルトカラムの削除

ALTER TABLE users
DROP COLUMN password_salt;

-- 000004_create_todos_table.down.sql
-- TODOテーブルとENUM型の削除

DROP TABLE IF EXISTS todos;
DROP TYPE IF EXISTS todo_status;
DROP TYPE IF EXISTS todo_priority;

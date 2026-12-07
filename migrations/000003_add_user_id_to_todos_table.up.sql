-- Todos created before user accounts existed have no owner, so they cannot be
-- backfilled to a meaningful user. This project is pre-release, so clear them.
DELETE FROM todos;

ALTER TABLE
    todos
ADD COLUMN
    user_id UUID NOT NULL;

ALTER TABLE
    todos
ADD CONSTRAINT
    fk_todos_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_todos_user_id ON todos(user_id);

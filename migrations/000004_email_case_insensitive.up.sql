-- Normalize addresses stored before the API started lowercasing them.
UPDATE users SET email = lower(email);

-- Enforce case-insensitive uniqueness at the database level, so no code path
-- (scripts, imports, future services) can create accounts that differ only by
-- letter case.
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_key ON users (lower(email));

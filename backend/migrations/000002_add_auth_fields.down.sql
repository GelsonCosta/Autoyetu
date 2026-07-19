-- Remove columns
ALTER TABLE users DROP COLUMN IF EXISTS role;
ALTER TABLE users DROP COLUMN IF EXISTS password_hash;

-- Restore unique constraint (might fail if duplicates exist, but it's down migration)
ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (name);

-- Rename name back to username
ALTER TABLE users RENAME COLUMN name TO username;

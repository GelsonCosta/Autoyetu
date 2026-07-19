-- Rename username to name
ALTER TABLE users RENAME COLUMN username TO name;

-- Drop the unique constraint on name
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_username_key;

-- Add password_hash and role
ALTER TABLE users ADD COLUMN password_hash VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'user';

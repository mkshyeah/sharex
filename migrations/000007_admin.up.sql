ALTER TABLE users ADD COLUMN IF NOT EXISTS is_admin   BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_blocked BOOLEAN NOT NULL DEFAULT FALSE;

-- First registered user becomes admin automatically
UPDATE users SET is_admin = TRUE
WHERE id = (SELECT MIN(id) FROM users);

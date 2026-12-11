UPDATE users SET role = 'viewer' WHERE role IN ('user', 'editor', '');
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'viewer';

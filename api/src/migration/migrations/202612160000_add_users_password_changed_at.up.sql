-- Migration: add_users_password_changed_at
-- Refresh tokens issued before this moment are rejected, so a password change signs out other sessions.
ALTER TABLE users ADD COLUMN password_changed_at TIMESTAMPTZ;

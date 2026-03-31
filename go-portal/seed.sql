-- Seed: initial admin user (username: admin, password: admin123)
-- The password hash below is bcrypt of "admin123" with cost 10.
-- Regenerate with: htpasswd -bnBC 10 "" admin123 | tr -d ':\n'
-- Or run the portal once and create the user via /admin/users/new.

INSERT INTO users (username, email, password_hash, role, is_active, created_at, updated_at)
VALUES (
    'admin',
    'admin@example.com',
    '$2a$10$0b7p3bG7Koe5QgDBgKR4YOIJ3eeD47b4trdfdIpYFz8CcYivWeYHG',
    'admin',
    1,
    NOW(),
    NOW()
)
ON DUPLICATE KEY UPDATE updated_at = updated_at;

-- Seed admin user
-- Email: admin@school.com
-- Password: Admin@123456
-- The password hash below is the bcrypt hash of "Admin@123456"
-- Generated with cost factor 10
INSERT INTO users (name, email, password_hash, role, is_active)
VALUES (
    'System Admin',
    'admin@school.com',
    '$2a$10$M4pArHtGOTXCc/zbcVAVRepIU3qT7wHrdLS0EZ2CeG5XdOnaJSMzq',
    'admin',
    true
)
ON CONFLICT (email) DO NOTHING;

-- Portal database schema
-- Run once to create tables: mysql -u<user> -p<pass> <dbname> < schema.sql

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username      VARCHAR(100)    NOT NULL UNIQUE,
    email         VARCHAR(255)    NOT NULL DEFAULT '',
    password_hash VARCHAR(255)    NOT NULL,
    role          ENUM('admin','user') NOT NULL DEFAULT 'user',
    is_active     TINYINT(1)      NOT NULL DEFAULT 1,
    created_at    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS sessions (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    session_id    CHAR(64)        NOT NULL UNIQUE,
    user_id       BIGINT UNSIGNED NOT NULL,
    created_at    DATETIME        NOT NULL,
    last_activity DATETIME        NOT NULL,
    expires_at    DATETIME        NOT NULL,
    ip_address    VARCHAR(100)    NOT NULL DEFAULT '',
    user_agent    VARCHAR(500)    NOT NULL DEFAULT '',
    INDEX idx_session_id  (session_id),
    INDEX idx_expires_at  (expires_at),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS activity_log (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT UNSIGNED NOT NULL,
    username   VARCHAR(100)    NOT NULL,
    action     VARCHAR(50)     NOT NULL,
    details    VARCHAR(500)    NOT NULL DEFAULT '',
    ip_address VARCHAR(100)    NOT NULL DEFAULT '',
    created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_action     (action),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

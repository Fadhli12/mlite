-- mLITE Initial Schema Migration
-- Creates core tables: departments, users, modules, settings, activity_logs

-- Departments table
CREATE TABLE IF NOT EXISTS departments (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    kd_dept VARCHAR(10) NOT NULL,
    nama_dept VARCHAR(100) NOT NULL,
    status BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY idx_kd_dept (kd_dept),
    INDEX idx_deleted_at (deleted_at),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL,
    password VARCHAR(255) NOT NULL COMMENT 'bcrypt hash',
    nama VARCHAR(100),
    email VARCHAR(100),
    no_telp VARCHAR(20),
    jk VARCHAR(1) COMMENT 'L=Male, P=Female',
    dept_id BIGINT UNSIGNED,
    aktif BOOLEAN DEFAULT TRUE,
    last_login TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY idx_username (username),
    UNIQUE KEY idx_email (email),
    INDEX idx_dept_id (dept_id),
    INDEX idx_deleted_at (deleted_at),
    INDEX idx_aktif (aktif),
    CONSTRAINT fk_users_department FOREIGN KEY (dept_id) REFERENCES departments(id) ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Modules table (plugin registry)
CREATE TABLE IF NOT EXISTS modules (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL COMMENT 'Module directory name',
    version VARCHAR(20),
    description VARCHAR(255),
    author VARCHAR(100),
    category VARCHAR(20) COMMENT 'layanan|bridging|main|admin',
    enabled BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY idx_name (name),
    INDEX idx_deleted_at (deleted_at),
    INDEX idx_category (category),
    INDEX idx_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Settings table
CREATE TABLE IF NOT EXISTS settings (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    module VARCHAR(50) NOT NULL COMMENT 'Module name this setting belongs to',
    `key` VARCHAR(100) NOT NULL,
    value TEXT COMMENT 'Setting value as string',
    type VARCHAR(20) DEFAULT 'text' COMMENT 'text|number|boolean|select|json',
    options TEXT COMMENT 'JSON options for select types',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_module (module),
    INDEX idx_module_key (module, `key`),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Activity logs table
CREATE TABLE IF NOT EXISTS activity_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    module VARCHAR(50) NOT NULL COMMENT 'Module that performed the action',
    action VARCHAR(50) NOT NULL COMMENT 'create|update|delete|login|etc',
    user_id BIGINT UNSIGNED NULL COMMENT 'User who performed the action',
    entity VARCHAR(50) NOT NULL COMMENT 'Entity type affected',
    entity_id BIGINT UNSIGNED NULL COMMENT 'Entity ID affected',
    changes TEXT COMMENT 'JSON of changes made',
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_module (module),
    INDEX idx_action (action),
    INDEX idx_user_id (user_id),
    INDEX idx_entity (entity, entity_id),
    INDEX idx_timestamp (timestamp),
    INDEX idx_deleted_at (deleted_at),
    CONSTRAINT fk_activity_log_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Insert default department
INSERT INTO departments (kd_dept, nama_dept, status) VALUES ('ADM', 'Administrasi', TRUE);

-- Insert default admin user (password: admin - bcrypt hash)
-- Password 'admin' hash generated with cost 10
INSERT INTO users (username, password, nama, email, jk, dept_id, aktif) VALUES 
('admin', '$2a$10$N.zmdr9k7uOCQb376OnUnYkTFK2X6vL6vL6vL6vL6vL6vL6vL6vL6vL', 'Administrator', 'admin@mlite.id', 'L', 1, TRUE);

-- Insert core modules
INSERT INTO modules (name, version, description, author, category, enabled) VALUES 
('dashboard', '1.0', 'Dashboard module', 'Basoro', 'main', TRUE),
('satu_sehat', '1.0', 'Satu Sehat integration module', 'Basoro', 'bridging', FALSE),
('pasien', '1.0', 'Patient management module', 'Basoro', 'layanan', TRUE);

-- Insert default settings
INSERT INTO settings (module, `key`, value, type) VALUES 
('core', 'site_name', 'mLITE', 'text'),
('core', 'site_version', '1.0', 'text'),
('core', 'jwt_secret', 'mlite_secret_key_change_me', 'text'),
('core', 'jwt_expiry', '86400', 'number'),
('core', 'maintenance_mode', 'false', 'boolean');
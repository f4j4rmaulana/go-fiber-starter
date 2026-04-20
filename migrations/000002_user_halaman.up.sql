CREATE TABLE IF NOT EXISTS roles (
    id_role VARCHAR(255) PRIMARY KEY,
    nama_role VARCHAR(255) NOT NULL,
    hak_akses TEXT
);

CREATE TABLE IF NOT EXISTS users (
    id_user VARCHAR(255) PRIMARY KEY, 
    nama VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- user_roles table to handle many-to-many relationship of users and roles from Keycloak
CREATE TABLE IF NOT EXISTS user_roles (
    user_id VARCHAR(255) REFERENCES users(id_user) ON DELETE CASCADE,
    role_id VARCHAR(255) REFERENCES roles(id_role) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS halaman (
    id_halaman UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section VARCHAR(255) NOT NULL UNIQUE,
    konten TEXT NOT NULL,
    created_by VARCHAR(255) REFERENCES users(id_user) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

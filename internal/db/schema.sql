-- Core SQLite Schema for Web Panel
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('superadmin', 'reseller', 'user')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS acl_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role TEXT NOT NULL CHECK (role IN ('superadmin', 'reseller', 'user')),
    permission_key TEXT NOT NULL,
    UNIQUE(role, permission_key)
);

CREATE TABLE IF NOT EXISTS websites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    domain TEXT NOT NULL UNIQUE,
    doc_root TEXT NOT NULL,
    web_engine TEXT NOT NULL CHECK (web_engine IN ('nginx', 'apache')),
    runtime_type TEXT NOT NULL CHECK (runtime_type IN ('php', 'nodejs', 'static', 'proxy')),
    runtime_version TEXT NOT NULL DEFAULT '',
    ssl_enabled INTEGER NOT NULL DEFAULT 0,
    ssl_provider TEXT NOT NULL DEFAULT 'none',
    ssl_auto_renew INTEGER NOT NULL DEFAULT 0,
    quota_storage_mb INTEGER NOT NULL DEFAULT 0,
    quota_bw_gb INTEGER NOT NULL DEFAULT 0,
    limit_ram_mb INTEGER NOT NULL DEFAULT 0,
    limit_cpu_pct INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_websites_user_id ON websites(user_id);

CREATE TABLE IF NOT EXISTS app_processes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    website_id INTEGER NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    name TEXT NOT NULL UNIQUE,
    runtime TEXT NOT NULL CHECK (runtime IN ('nodejs', 'go', 'rust')),
    work_dir TEXT NOT NULL,
    start_cmd TEXT NOT NULL,
    port INTEGER NOT NULL,
    systemd_unit TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'stopped',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_app_processes_website_id ON app_processes(website_id);

CREATE TABLE IF NOT EXISTS databases (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    db_name TEXT NOT NULL UNIQUE,
    db_user TEXT NOT NULL,
    engine TEXT NOT NULL DEFAULT 'mariadb',
    remote_enabled INTEGER NOT NULL DEFAULT 0,
    remote_host TEXT NOT NULL DEFAULT 'localhost',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_databases_user_id ON databases(user_id);

CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    target TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS firewall_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    backend TEXT NOT NULL DEFAULT 'firewalld',
    rule_type TEXT NOT NULL CHECK (rule_type IN ('port', 'ip_block')),
    target TEXT NOT NULL,
    action TEXT NOT NULL CHECK (action IN ('allow', 'deny')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(backend, rule_type, target)
);

CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS backups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    domain TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT 'full',
    db_name TEXT NOT NULL DEFAULT '',
    db_engine TEXT NOT NULL DEFAULT '',
    file_path TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0,
    destination TEXT NOT NULL DEFAULT 'local',
    gdrive_file_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'completed',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_backups_domain ON backups(domain);

CREATE TABLE IF NOT EXISTS backup_schedules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    domain TEXT NOT NULL UNIQUE,
    enabled INTEGER NOT NULL DEFAULT 0,
    frequency TEXT NOT NULL DEFAULT 'daily',
    scope TEXT NOT NULL DEFAULT 'full',
    db_name TEXT NOT NULL DEFAULT '',
    db_engine TEXT NOT NULL DEFAULT '',
    destination TEXT NOT NULL DEFAULT 'local',
    keep_local INTEGER NOT NULL DEFAULT 5,
    keep_cloud INTEGER NOT NULL DEFAULT 5,
    last_run_at DATETIME,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS website_members (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    website_id INTEGER NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'editor',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(website_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_website_members_user ON website_members(user_id);

CREATE TABLE IF NOT EXISTS ip_bans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ip TEXT NOT NULL UNIQUE,
    reason TEXT NOT NULL DEFAULT '',
    attempts INTEGER NOT NULL DEFAULT 0,
    permanent INTEGER NOT NULL DEFAULT 0,
    banned_until DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ip_whitelist (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ip TEXT NOT NULL UNIQUE,
    note TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Default ACL Seed
INSERT OR IGNORE INTO acl_permissions (role, permission_key) VALUES
    ('superadmin', '*'),
    ('reseller', 'user.create'),
    ('reseller', 'site.create'),
    ('reseller', 'site.manage'),
    ('reseller', 'db.manage'),
    ('reseller', 'dns.manage'),
    ('reseller', 'ssl.manage'),
    ('user', 'site.manage_own'),
    ('user', 'file.manage_own'),
    ('user', 'db.manage_own'),
    ('user', 'app.manage_own'),
    ('user', 'ssl.manage_own');

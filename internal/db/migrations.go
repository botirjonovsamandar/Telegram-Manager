package db

// migrations are applied in order; each entry runs in its own transaction.
// Never edit an entry that has shipped — append a new one instead.
var migrations = []string{
	// 001 — initial schema
	`
CREATE TABLE profiles (
    id INTEGER PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    display_name TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    phone_mask TEXT NOT NULL DEFAULT '',
    purpose TEXT NOT NULL DEFAULT '',
    tags TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT 'needs_login',
    provider_type TEXT NOT NULL,
    launchability TEXT NOT NULL DEFAULT 'needs_login',
    profile_path TEXT NOT NULL DEFAULT '',
    tdata_path TEXT NOT NULL DEFAULT '',
    session_file_path TEXT NOT NULL DEFAULT '',
    telegram_exe_path TEXT NOT NULL DEFAULT '',
    proxy_id INTEGER REFERENCES proxies(id) ON DELETE SET NULL,
    notes TEXT NOT NULL DEFAULT '',
    is_favorite INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    last_opened_at DATETIME,
    last_backup_at DATETIME,
    check_due_at DATETIME,
    imported_at DATETIME,
    source_note TEXT NOT NULL DEFAULT ''
);

CREATE TABLE proxies (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    host TEXT NOT NULL,
    port INTEGER NOT NULL,
    username TEXT NOT NULL DEFAULT '',
    password_encrypted TEXT NOT NULL DEFAULT '',
    secret_encrypted TEXT NOT NULL DEFAULT '',
    country TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    provider TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active',
    last_checked_at DATETIME,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE launch_history (
    id INTEGER PRIMARY KEY,
    profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    launched_at DATETIME NOT NULL,
    closed_at DATETIME,
    process_id INTEGER,
    workdir TEXT NOT NULL DEFAULT '',
    proxy_id INTEGER,
    result TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT ''
);

CREATE TABLE backups (
    id INTEGER PRIMARY KEY,
    profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    backup_path TEXT NOT NULL,
    manifest_path TEXT NOT NULL DEFAULT '',
    size_bytes INTEGER NOT NULL DEFAULT 0,
    files_count INTEGER NOT NULL DEFAULT 0,
    encrypted INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    status TEXT NOT NULL DEFAULT 'ok',
    error_message TEXT NOT NULL DEFAULT ''
);

CREATE TABLE tdata_scans (
    id INTEGER PRIMARY KEY,
    profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    scanned_at DATETIME NOT NULL,
    path TEXT NOT NULL DEFAULT '',
    exists_flag INTEGER NOT NULL DEFAULT 0,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    file_count INTEGER NOT NULL DEFAULT 0,
    last_modified_at DATETIME,
    status TEXT NOT NULL DEFAULT '',
    warning_message TEXT NOT NULL DEFAULT ''
);

CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id INTEGER NOT NULL DEFAULT 0,
    details TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE INDEX idx_profiles_status ON profiles(status);
CREATE INDEX idx_profiles_proxy ON profiles(proxy_id);
CREATE INDEX idx_launch_history_profile ON launch_history(profile_id);
CREATE INDEX idx_backups_profile ON backups(profile_id);
CREATE INDEX idx_tdata_scans_profile ON tdata_scans(profile_id);
`,
}

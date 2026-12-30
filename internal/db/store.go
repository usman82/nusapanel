package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Website struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Domain         string    `json:"domain"`
	DocRoot        string    `json:"doc_root"`
	WebEngine      string    `json:"web_engine"`
	RuntimeType    string    `json:"runtime_type"`
	RuntimeVersion string    `json:"runtime_version"`
	SSLEnabled     bool      `json:"ssl_enabled"`
	SSLProvider    string    `json:"ssl_provider"`
	SSLAutoRenew   bool      `json:"ssl_auto_renew"`
	QuotaStorageMB int       `json:"quota_storage_mb"`
	QuotaBWGB      int       `json:"quota_bw_gb"`
	LimitRAMMB     int       `json:"limit_ram_mb"`
	LimitCPUPct    int       `json:"limit_cpu_pct"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type AppProcess struct {
	ID          int64     `json:"id"`
	WebsiteID   int64     `json:"website_id"`
	Name        string    `json:"name"`
	Runtime     string    `json:"runtime"`
	WorkDir     string    `json:"work_dir"`
	StartCmd    string    `json:"start_cmd"`
	Port        int       `json:"port"`
	SystemdUnit string    `json:"systemd_unit"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type DatabaseRecord struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	DBName        string    `json:"db_name"`
	DBUser        string    `json:"db_user"`
	Engine        string    `json:"engine"`
	RemoteEnabled bool      `json:"remote_enabled"`
	RemoteHost    string    `json:"remote_host"`
	CreatedAt     time.Time `json:"created_at"`
}

type FirewallRule struct {
	ID        int64     `json:"id"`
	Backend   string    `json:"backend"`
	RuleType  string    `json:"rule_type"`
	Target    string    `json:"target"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	_ = os.Chmod(dataDir, 0o750)

	dbPath := filepath.Join(dataDir, "panel.db")
	dsn := dbPath + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec(schemaSQL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	// Backfill columns for pre-existing DBs
	_, _ = conn.Exec(`ALTER TABLE databases ADD COLUMN remote_enabled INTEGER NOT NULL DEFAULT 0`)
	_, _ = conn.Exec(`ALTER TABLE databases ADD COLUMN remote_host TEXT NOT NULL DEFAULT 'localhost'`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN ssl_provider TEXT NOT NULL DEFAULT 'none'`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN ssl_auto_renew INTEGER NOT NULL DEFAULT 0`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN quota_storage_mb INTEGER NOT NULL DEFAULT 0`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN quota_bw_gb INTEGER NOT NULL DEFAULT 0`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN limit_ram_mb INTEGER NOT NULL DEFAULT 0`)
	_, _ = conn.Exec(`ALTER TABLE websites ADD COLUMN limit_cpu_pct INTEGER NOT NULL DEFAULT 0`)

	_ = os.Chmod(dbPath, 0o600)
	return &Store{db: conn}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CountUsers() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	return count, err
}

// InitSuperAdmin atomically creates the first superadmin only if zero users exist.
func (s *Store) InitSuperAdmin(username, email, passwordHash string) (*User, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("setup already completed")
	}
	res, err := tx.Exec(
		`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, 'superadmin')`,
		username, email, passwordHash,
	)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{
		ID:        id,
		Username:  username,
		Email:     email,
		Role:      "superadmin",
		Status:    "active",
		CreatedAt: time.Now(),
	}, nil
}

func (s *Store) CreateUser(username, email, passwordHash, role string) (*User, error) {
	res, err := s.db.Exec(
		`INSERT INTO users (username, email, password_hash, role) VALUES (?, ?, ?, ?)`,
		username, email, passwordHash, role,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &User{
		ID:        id,
		Username:  username,
		Email:     email,
		Role:      role,
		Status:    "active",
		CreatedAt: time.Now(),
	}, nil
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	var u User
	err := s.db.QueryRow(
		`SELECT id, username, email, password_hash, role, status, created_at FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByEmail(email string) (*User, error) {
	var u User
	err := s.db.QueryRow(
		`SELECT id, username, email, password_hash, role, status, created_at FROM users WHERE LOWER(email) = LOWER(?)`,
		email,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUsernameByID(userID int64) (string, error) {
	var username string
	err := s.db.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)
	return username, err
}

func (s *Store) UpdateUserPassword(userID int64, passwordHash string) error {
	if _, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, userID); err != nil {
		return err
	}
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return nil
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, username, email, role, status, created_at FROM users ORDER BY id ASC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Status, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) HasPermission(role, perm string) (bool, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM acl_permissions WHERE role = ? AND (permission_key = '*' OR permission_key = ?)`,
		role, perm,
	).Scan(&count)
	return count > 0, err
}

func (s *Store) CreateWebsite(userID int64, domain, docRoot, engine, runtimeType, runtimeVersion string) (*Website, error) {
	res, err := s.db.Exec(
		`INSERT INTO websites (user_id, domain, doc_root, web_engine, runtime_type, runtime_version) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, domain, docRoot, engine, runtimeType, runtimeVersion,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Website{
		ID:             id,
		UserID:         userID,
		Domain:         domain,
		DocRoot:        docRoot,
		WebEngine:      engine,
		RuntimeType:    runtimeType,
		RuntimeVersion: runtimeVersion,
		SSLProvider:    "none",
		Status:         "active",
		CreatedAt:      time.Now(),
	}, nil
}

func (s *Store) GetWebsiteForUser(domain string, userID int64, isAdmin bool) (*Website, error) {
	var w Website
	var sslInt, renewInt int
	var err error
	base := `SELECT id, user_id, domain, doc_root, web_engine, runtime_type, runtime_version, ssl_enabled, ssl_provider, ssl_auto_renew, quota_storage_mb, quota_bw_gb, limit_ram_mb, limit_cpu_pct, status, created_at FROM websites WHERE domain = ?`
	if isAdmin {
		err = s.db.QueryRow(base, domain).Scan(&w.ID, &w.UserID, &w.Domain, &w.DocRoot, &w.WebEngine, &w.RuntimeType, &w.RuntimeVersion, &sslInt, &w.SSLProvider, &renewInt, &w.QuotaStorageMB, &w.QuotaBWGB, &w.LimitRAMMB, &w.LimitCPUPct, &w.Status, &w.CreatedAt)
	} else {
		err = s.db.QueryRow(base+` AND (user_id = ? OR id IN (SELECT website_id FROM website_members WHERE user_id = ?))`, domain, userID, userID).Scan(&w.ID, &w.UserID, &w.Domain, &w.DocRoot, &w.WebEngine, &w.RuntimeType, &w.RuntimeVersion, &sslInt, &w.SSLProvider, &renewInt, &w.QuotaStorageMB, &w.QuotaBWGB, &w.LimitRAMMB, &w.LimitCPUPct, &w.Status, &w.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	w.SSLEnabled = sslInt == 1
	w.SSLAutoRenew = renewInt == 1
	return &w, nil
}

func (s *Store) GetWebsiteByIDForUser(id, userID int64, isAdmin bool) (*Website, error) {
	var w Website
	var sslInt, renewInt int
	var err error
	base := `SELECT id, user_id, domain, doc_root, web_engine, runtime_type, runtime_version, ssl_enabled, ssl_provider, ssl_auto_renew, quota_storage_mb, quota_bw_gb, limit_ram_mb, limit_cpu_pct, status, created_at FROM websites WHERE id = ?`
	if isAdmin {
		err = s.db.QueryRow(base, id).Scan(&w.ID, &w.UserID, &w.Domain, &w.DocRoot, &w.WebEngine, &w.RuntimeType, &w.RuntimeVersion, &sslInt, &w.SSLProvider, &renewInt, &w.QuotaStorageMB, &w.QuotaBWGB, &w.LimitRAMMB, &w.LimitCPUPct, &w.Status, &w.CreatedAt)
	} else {
		err = s.db.QueryRow(base+` AND (user_id = ? OR id IN (SELECT website_id FROM website_members WHERE user_id = ?))`, id, userID, userID).Scan(&w.ID, &w.UserID, &w.Domain, &w.DocRoot, &w.WebEngine, &w.RuntimeType, &w.RuntimeVersion, &sslInt, &w.SSLProvider, &renewInt, &w.QuotaStorageMB, &w.QuotaBWGB, &w.LimitRAMMB, &w.LimitCPUPct, &w.Status, &w.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	w.SSLEnabled = sslInt == 1
	w.SSLAutoRenew = renewInt == 1
	return &w, nil
}

func (s *Store) ListWebsites(userID int64, isAdmin bool) ([]Website, error) {
	query := `SELECT id, user_id, domain, doc_root, web_engine, runtime_type, runtime_version, ssl_enabled, ssl_provider, ssl_auto_renew, quota_storage_mb, quota_bw_gb, limit_ram_mb, limit_cpu_pct, status, created_at FROM websites`
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(query + ` ORDER BY id DESC LIMIT 500`)
	} else {
		rows, err = s.db.Query(query+` WHERE (user_id = ? OR id IN (SELECT website_id FROM website_members WHERE user_id = ?)) ORDER BY id DESC LIMIT 500`, userID, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Website
	for rows.Next() {
		var w Website
		var sslInt, renewInt int
		if err := rows.Scan(&w.ID, &w.UserID, &w.Domain, &w.DocRoot, &w.WebEngine, &w.RuntimeType, &w.RuntimeVersion, &sslInt, &w.SSLProvider, &renewInt, &w.QuotaStorageMB, &w.QuotaBWGB, &w.LimitRAMMB, &w.LimitCPUPct, &w.Status, &w.CreatedAt); err != nil {
			return nil, err
		}
		w.SSLEnabled = sslInt == 1
		w.SSLAutoRenew = renewInt == 1
		list = append(list, w)
	}
	return list, rows.Err()
}

func (s *Store) UpdateWebsiteSSL(domain, provider string, enabled, autoRenew bool) error {
	e, r := 0, 0
	if enabled {
		e = 1
	}
	if autoRenew {
		r = 1
	}
	_, err := s.db.Exec(`UPDATE websites SET ssl_enabled = ?, ssl_provider = ?, ssl_auto_renew = ? WHERE domain = ?`, e, provider, r, domain)
	return err
}

func (s *Store) UpdateWebsitePHP(domain, version string) error {
	_, err := s.db.Exec(`UPDATE websites SET runtime_version = ? WHERE domain = ?`, version, domain)
	return err
}

func (s *Store) UpdateWebsiteDocRoot(domain, docRoot string) error {
	_, err := s.db.Exec(`UPDATE websites SET doc_root = ? WHERE domain = ?`, docRoot, domain)
	return err
}

func (s *Store) UpdateWebsiteStatus(domain, status string) error {
	_, err := s.db.Exec(`UPDATE websites SET status = ? WHERE domain = ?`, status, domain)
	return err
}

func (s *Store) UpdateWebsiteLimits(domain string, storageMB, bwGB, ramMB, cpuPct int) error {
	if storageMB < 0 {
		storageMB = 0
	}
	if bwGB < 0 {
		bwGB = 0
	}
	if ramMB < 0 {
		ramMB = 0
	}
	if cpuPct < 0 {
		cpuPct = 0
	}
	_, err := s.db.Exec(
		`UPDATE websites SET quota_storage_mb = ?, quota_bw_gb = ?, limit_ram_mb = ?, limit_cpu_pct = ? WHERE domain = ?`,
		storageMB, bwGB, ramMB, cpuPct, domain,
	)
	return err
}

func (s *Store) DeleteWebsite(domain string) error {
	_, err := s.db.Exec(`DELETE FROM websites WHERE domain = ?`, domain)
	return err
}

func (s *Store) CreateAppProcess(websiteID int64, name, runtime, workDir, startCmd string, port int, unit string) (*AppProcess, error) {
	res, err := s.db.Exec(
		`INSERT INTO app_processes (website_id, name, runtime, work_dir, start_cmd, port, systemd_unit, status) VALUES (?, ?, ?, ?, ?, ?, ?, 'configured')`,
		websiteID, name, runtime, workDir, startCmd, port, unit,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &AppProcess{
		ID:          id,
		WebsiteID:   websiteID,
		Name:        name,
		Runtime:     runtime,
		WorkDir:     workDir,
		StartCmd:    startCmd,
		Port:        port,
		SystemdUnit: unit,
		Status:      "configured",
		CreatedAt:   time.Now(),
	}, nil
}

func (s *Store) ListAppProcesses(userID int64, isAdmin bool) ([]AppProcess, error) {
	q := `SELECT a.id, a.website_id, a.name, a.runtime, a.work_dir, a.start_cmd, a.port, a.systemd_unit, a.status, a.created_at
	      FROM app_processes a JOIN websites w ON w.id = a.website_id`
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(q + ` ORDER BY a.id DESC LIMIT 500`)
	} else {
		rows, err = s.db.Query(q+` WHERE w.user_id = ? ORDER BY a.id DESC LIMIT 500`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []AppProcess
	for rows.Next() {
		var a AppProcess
		if err := rows.Scan(&a.ID, &a.WebsiteID, &a.Name, &a.Runtime, &a.WorkDir, &a.StartCmd, &a.Port, &a.SystemdUnit, &a.Status, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *Store) GetAppForUser(name string, userID int64, isAdmin bool) (*AppProcess, error) {
	var a AppProcess
	q := `SELECT a.id, a.website_id, a.name, a.runtime, a.work_dir, a.start_cmd, a.port, a.systemd_unit, a.status, a.created_at
	      FROM app_processes a JOIN websites w ON w.id = a.website_id WHERE a.name = ?`
	var err error
	if isAdmin {
		err = s.db.QueryRow(q, name).Scan(&a.ID, &a.WebsiteID, &a.Name, &a.Runtime, &a.WorkDir, &a.StartCmd, &a.Port, &a.SystemdUnit, &a.Status, &a.CreatedAt)
	} else {
		err = s.db.QueryRow(q+` AND w.user_id = ?`, name, userID).Scan(&a.ID, &a.WebsiteID, &a.Name, &a.Runtime, &a.WorkDir, &a.StartCmd, &a.Port, &a.SystemdUnit, &a.Status, &a.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateDatabaseRecord(userID int64, dbName, dbUser, engine string) (*DatabaseRecord, error) {
	if engine == "" {
		engine = "mariadb"
	}
	res, err := s.db.Exec(
		`INSERT INTO databases (user_id, db_name, db_user, engine) VALUES (?, ?, ?, ?)`,
		userID, dbName, dbUser, engine,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &DatabaseRecord{
		ID:         id,
		UserID:     userID,
		DBName:     dbName,
		DBUser:     dbUser,
		Engine:     engine,
		RemoteHost: "localhost",
		CreatedAt:  time.Now(),
	}, nil
}

func (s *Store) GetDatabaseForUser(dbName string, userID int64, isAdmin bool) (*DatabaseRecord, error) {
	var d DatabaseRecord
	var remInt int
	q := `SELECT id, user_id, db_name, db_user, engine, remote_enabled, remote_host, created_at FROM databases WHERE db_name = ?`
	var err error
	if isAdmin {
		err = s.db.QueryRow(q, dbName).Scan(&d.ID, &d.UserID, &d.DBName, &d.DBUser, &d.Engine, &remInt, &d.RemoteHost, &d.CreatedAt)
	} else {
		err = s.db.QueryRow(q+` AND user_id = ?`, dbName, userID).Scan(&d.ID, &d.UserID, &d.DBName, &d.DBUser, &d.Engine, &remInt, &d.RemoteHost, &d.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	d.RemoteEnabled = remInt == 1
	return &d, nil
}

func (s *Store) DeleteDatabaseRecord(dbName string, userID int64, isAdmin bool) error {
	if isAdmin {
		_, err := s.db.Exec(`DELETE FROM databases WHERE db_name = ?`, dbName)
		return err
	}
	_, err := s.db.Exec(`DELETE FROM databases WHERE db_name = ? AND user_id = ?`, dbName, userID)
	return err
}

func (s *Store) ListDatabaseRecords(userID int64, isAdmin bool) ([]DatabaseRecord, error) {
	q := `SELECT id, user_id, db_name, db_user, engine, remote_enabled, remote_host, created_at FROM databases`
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(q + ` ORDER BY id DESC LIMIT 500`)
	} else {
		rows, err = s.db.Query(q+` WHERE user_id = ? ORDER BY id DESC LIMIT 500`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []DatabaseRecord
	for rows.Next() {
		var d DatabaseRecord
		var remInt int
		if err := rows.Scan(&d.ID, &d.UserID, &d.DBName, &d.DBUser, &d.Engine, &remInt, &d.RemoteHost, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.RemoteEnabled = remInt == 1
		list = append(list, d)
	}
	return list, rows.Err()
}

func (s *Store) UpdateDatabaseRemote(dbName string, enabled bool, host string) error {
	remInt := 0
	if enabled {
		remInt = 1
	} else {
		host = "localhost"
	}
	_, err := s.db.Exec(`UPDATE databases SET remote_enabled = ?, remote_host = ? WHERE db_name = ?`, remInt, host, dbName)
	return err
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}

func (s *Store) GetSetting(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

func (s *Store) UpsertFirewallRule(backend, ruleType, target, action string) error {
	if backend == "" {
		backend = "firewalld"
	}
	_, err := s.db.Exec(
		`INSERT INTO firewall_rules (backend, rule_type, target, action) VALUES (?, ?, ?, ?)
		 ON CONFLICT(backend, rule_type, target) DO UPDATE SET action = excluded.action`,
		backend, ruleType, target, action,
	)
	return err
}

func (s *Store) ListFirewallRules() ([]FirewallRule, error) {
	rows, err := s.db.Query(`SELECT id, backend, rule_type, target, action, created_at FROM firewall_rules ORDER BY id DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []FirewallRule
	for rows.Next() {
		var r FirewallRule
		if err := rows.Scan(&r.ID, &r.Backend, &r.RuleType, &r.Target, &r.Action, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *Store) DeleteFirewallRule(id int64) error {
	_, err := s.db.Exec(`DELETE FROM firewall_rules WHERE id = ?`, id)
	return err
}

func (s *Store) Insights() (map[string]int, error) {
	out := map[string]int{"users": 0, "websites": 0, "databases": 0, "apps": 0, "firewall_rules": 0}
	var u, w, d, a, f int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&u)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM websites`).Scan(&w)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM databases`).Scan(&d)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM app_processes`).Scan(&a)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM firewall_rules`).Scan(&f)
	out["users"] = u
	out["websites"] = w
	out["databases"] = d
	out["apps"] = a
	out["firewall_rules"] = f
	return out, nil
}

func (s *Store) SaveSession(tokenHash string, userID int64, expiresAt time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?) ON CONFLICT(token) DO UPDATE SET expires_at = excluded.expires_at`,
		tokenHash, userID, expiresAt.UTC(),
	)
	return err
}

func (s *Store) GetSessionUser(tokenHash string) (*User, error) {
	var u User
	var exp time.Time
	err := s.db.QueryRow(
		`SELECT u.id, u.username, u.email, u.password_hash, u.role, u.status, u.created_at, s.expires_at
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token = ? AND u.status = 'active'`,
		tokenHash,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.CreatedAt, &exp)
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().After(exp) {
		_ = s.DeleteSession(tokenHash)
		return nil, sql.ErrNoRows
	}
	return &u, nil
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, tokenHash)
	return err
}

func (s *Store) LogAudit(userID *int64, action, target, ip string) {
	_, _ = s.db.Exec(
		`INSERT INTO audit_logs (user_id, action, target, ip_address) VALUES (?, ?, ?, ?)`,
		userID, action, target, ip,
	)
}

type BackupRecord struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Domain       string    `json:"domain"`
	Scope        string    `json:"scope"`
	DBName       string    `json:"db_name"`
	DBEngine     string    `json:"db_engine"`
	FilePath     string    `json:"file_path"`
	SizeBytes    int64     `json:"size_bytes"`
	Destination  string    `json:"destination"`
	GDriveFileID string    `json:"gdrive_file_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type BackupSchedule struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Domain      string     `json:"domain"`
	Enabled     bool       `json:"enabled"`
	Frequency   string     `json:"frequency"`
	Scope       string     `json:"scope"`
	DBName      string     `json:"db_name"`
	DBEngine    string     `json:"db_engine"`
	Destination string     `json:"destination"`
	KeepLocal   int        `json:"keep_local"`
	KeepCloud   int        `json:"keep_cloud"`
	LastRunAt   *time.Time `json:"last_run_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (s *Store) CreateBackupRecord(b BackupRecord) (*BackupRecord, error) {
	res, err := s.db.Exec(
		`INSERT INTO backups (user_id, domain, scope, db_name, db_engine, file_path, size_bytes, destination, gdrive_file_id, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.UserID, b.Domain, b.Scope, b.DBName, b.DBEngine, b.FilePath, b.SizeBytes, b.Destination, b.GDriveFileID, b.Status,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	b.ID = id
	b.CreatedAt = time.Now()
	return &b, nil
}

func (s *Store) ListBackups(userID int64, isAdmin bool, domain string) ([]BackupRecord, error) {
	q := `SELECT id, user_id, domain, scope, db_name, db_engine, file_path, size_bytes, destination, gdrive_file_id, status, created_at FROM backups WHERE 1=1`
	var args []any
	if !isAdmin {
		q += ` AND (user_id = ? OR domain IN (SELECT w.domain FROM websites w JOIN website_members m ON m.website_id = w.id WHERE m.user_id = ?))`
		args = append(args, userID, userID)
	}
	if domain != "" {
		q += ` AND domain = ?`
		args = append(args, domain)
	}
	q += ` ORDER BY domain ASC, id DESC LIMIT 500`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []BackupRecord
	for rows.Next() {
		var b BackupRecord
		if err := rows.Scan(&b.ID, &b.UserID, &b.Domain, &b.Scope, &b.DBName, &b.DBEngine, &b.FilePath, &b.SizeBytes, &b.Destination, &b.GDriveFileID, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Store) GetBackupForUser(id int64, userID int64, isAdmin bool) (*BackupRecord, error) {
	var b BackupRecord
	q := `SELECT id, user_id, domain, scope, db_name, db_engine, file_path, size_bytes, destination, gdrive_file_id, status, created_at FROM backups WHERE id = ?`
	var err error
	if isAdmin {
		err = s.db.QueryRow(q, id).Scan(&b.ID, &b.UserID, &b.Domain, &b.Scope, &b.DBName, &b.DBEngine, &b.FilePath, &b.SizeBytes, &b.Destination, &b.GDriveFileID, &b.Status, &b.CreatedAt)
	} else {
		err = s.db.QueryRow(q+` AND (user_id = ? OR domain IN (SELECT w.domain FROM websites w JOIN website_members m ON m.website_id = w.id WHERE m.user_id = ?))`, id, userID, userID).Scan(&b.ID, &b.UserID, &b.Domain, &b.Scope, &b.DBName, &b.DBEngine, &b.FilePath, &b.SizeBytes, &b.Destination, &b.GDriveFileID, &b.Status, &b.CreatedAt)
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Store) DeleteBackupRecord(id int64) error {
	_, err := s.db.Exec(`DELETE FROM backups WHERE id = ?`, id)
	return err
}

func (s *Store) UpsertBackupSchedule(sc BackupSchedule) error {
	en := 0
	if sc.Enabled {
		en = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO backup_schedules (user_id, domain, enabled, frequency, scope, db_name, db_engine, destination, keep_local, keep_cloud, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(domain) DO UPDATE SET
			enabled = excluded.enabled,
			frequency = excluded.frequency,
			scope = excluded.scope,
			db_name = excluded.db_name,
			db_engine = excluded.db_engine,
			destination = excluded.destination,
			keep_local = excluded.keep_local,
			keep_cloud = excluded.keep_cloud,
			updated_at = CURRENT_TIMESTAMP`,
		sc.UserID, sc.Domain, en, sc.Frequency, sc.Scope, sc.DBName, sc.DBEngine, sc.Destination, sc.KeepLocal, sc.KeepCloud,
	)
	return err
}

func (s *Store) ListBackupSchedules(userID int64, isAdmin bool) ([]BackupSchedule, error) {
	q := `SELECT id, user_id, domain, enabled, frequency, scope, db_name, db_engine, destination, keep_local, keep_cloud, last_run_at, updated_at FROM backup_schedules`
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(q + ` ORDER BY domain ASC LIMIT 200`)
	} else {
		rows, err = s.db.Query(q+` WHERE user_id = ? ORDER BY domain ASC LIMIT 200`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []BackupSchedule
	for rows.Next() {
		var sc BackupSchedule
		var en int
		if err := rows.Scan(&sc.ID, &sc.UserID, &sc.Domain, &en, &sc.Frequency, &sc.Scope, &sc.DBName, &sc.DBEngine, &sc.Destination, &sc.KeepLocal, &sc.KeepCloud, &sc.LastRunAt, &sc.UpdatedAt); err != nil {
			return nil, err
		}
		sc.Enabled = en == 1
		list = append(list, sc)
	}
	return list, nil
}

func (s *Store) MarkBackupScheduleRun(domain string) {
	_, _ = s.db.Exec(`UPDATE backup_schedules SET last_run_at = CURRENT_TIMESTAMP WHERE domain = ?`, domain)
}

type WebsiteMember struct {
	ID        int64     `json:"id"`
	WebsiteID int64     `json:"website_id"`
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) ListWebsiteMembers(websiteID int64) ([]WebsiteMember, error) {
	rows, err := s.db.Query(`
		SELECT m.id, m.website_id, m.user_id, u.username, u.email, m.role, m.created_at
		FROM website_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.website_id = ?
		ORDER BY m.id DESC LIMIT 100`, websiteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []WebsiteMember
	for rows.Next() {
		var m WebsiteMember
		if err := rows.Scan(&m.ID, &m.WebsiteID, &m.UserID, &m.Username, &m.Email, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) AddWebsiteMember(websiteID, userID int64, role string) error {
	if role != "editor" && role != "viewer" {
		role = "editor"
	}
	_, err := s.db.Exec(`
		INSERT INTO website_members (website_id, user_id, role)
		VALUES (?, ?, ?)
		ON CONFLICT(website_id, user_id) DO UPDATE SET role = excluded.role`,
		websiteID, userID, role,
	)
	return err
}

func (s *Store) RemoveWebsiteMember(websiteID, userID int64) error {
	_, err := s.db.Exec(`DELETE FROM website_members WHERE website_id = ? AND user_id = ?`, websiteID, userID)
	return err
}

type IPBan struct {
	ID          int64      `json:"id"`
	IP          string     `json:"ip"`
	Reason      string     `json:"reason"`
	Attempts    int        `json:"attempts"`
	Permanent   bool       `json:"permanent"`
	BannedUntil *time.Time `json:"banned_until,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type IPWhitelist struct {
	ID        int64     `json:"id"`
	IP        string    `json:"ip"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type SecurityLog struct {
	ID        int64     `json:"id"`
	IPAddress string    `json:"ip_address"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) IsIPWhitelisted(ip string) bool {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return false
	}
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM ip_whitelist WHERE ip = ?`, ip).Scan(&id); err == nil && id > 0 {
		return true
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	rows, err := s.db.Query(`SELECT ip FROM ip_whitelist WHERE ip LIKE '%/%'`)
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cidr string
		if err := rows.Scan(&cidr); err == nil {
			if _, ipNet, perr := net.ParseCIDR(strings.TrimSpace(cidr)); perr == nil && ipNet.Contains(parsed) {
				return true
			}
		}
	}
	return false
}

func (s *Store) IsIPBanned(ip string) (*IPBan, bool) {
	if s.IsIPWhitelisted(ip) {
		return nil, false
	}
	var b IPBan
	var perm int
	err := s.db.QueryRow(`
		SELECT id, ip, reason, attempts, permanent, banned_until, created_at
		FROM ip_bans
		WHERE ip = ? AND (permanent = 1 OR (banned_until IS NOT NULL AND banned_until > CURRENT_TIMESTAMP))`, ip).
		Scan(&b.ID, &b.IP, &b.Reason, &b.Attempts, &perm, &b.BannedUntil, &b.CreatedAt)
	if err != nil {
		return nil, false
	}
	b.Permanent = perm == 1
	return &b, true
}

func (s *Store) BanIP(ip, reason string, attempts int, duration time.Duration, permanent bool) error {
	perm := 0
	var until any
	if permanent {
		perm = 1
	} else {
		until = time.Now().UTC().Add(duration)
	}
	_, err := s.db.Exec(`
		INSERT INTO ip_bans (ip, reason, attempts, permanent, banned_until)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(ip) DO UPDATE SET
			reason = excluded.reason,
			attempts = excluded.attempts,
			permanent = excluded.permanent,
			banned_until = excluded.banned_until,
			created_at = CURRENT_TIMESTAMP`,
		ip, reason, attempts, perm, until,
	)
	return err
}

func (s *Store) UnbanIP(ip string) error {
	_, err := s.db.Exec(`DELETE FROM ip_bans WHERE ip = ?`, ip)
	return err
}

func (s *Store) CleanupExpiredBans() int64 {
	res, err := s.db.Exec(`DELETE FROM ip_bans WHERE permanent = 0 AND banned_until IS NOT NULL AND banned_until <= CURRENT_TIMESTAMP`)
	if err != nil {
		return 0
	}
	n, _ := res.RowsAffected()
	return n
}

func (s *Store) ListIPBans() ([]IPBan, error) {
	rows, err := s.db.Query(`
		SELECT id, ip, reason, attempts, permanent, banned_until, created_at
		FROM ip_bans
		WHERE permanent = 1 OR (banned_until IS NOT NULL AND banned_until > CURRENT_TIMESTAMP)
		ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []IPBan
	for rows.Next() {
		var b IPBan
		var perm int
		if err := rows.Scan(&b.ID, &b.IP, &b.Reason, &b.Attempts, &perm, &b.BannedUntil, &b.CreatedAt); err != nil {
			return nil, err
		}
		b.Permanent = perm == 1
		list = append(list, b)
	}
	return list, rows.Err()
}

func (s *Store) AddIPWhitelist(ip, note string) error {
	_, err := s.db.Exec(`
		INSERT INTO ip_whitelist (ip, note) VALUES (?, ?)
		ON CONFLICT(ip) DO UPDATE SET note = excluded.note`, ip, note)
	if err != nil {
		return err
	}
	_, _ = s.db.Exec(`DELETE FROM ip_bans WHERE ip = ?`, ip)
	return nil
}

func (s *Store) RemoveIPWhitelist(ip string) error {
	_, err := s.db.Exec(`DELETE FROM ip_whitelist WHERE ip = ?`, ip)
	return err
}

func (s *Store) ListIPWhitelist() ([]IPWhitelist, error) {
	rows, err := s.db.Query(`SELECT id, ip, note, created_at FROM ip_whitelist ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []IPWhitelist
	for rows.Next() {
		var w IPWhitelist
		if err := rows.Scan(&w.ID, &w.IP, &w.Note, &w.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, rows.Err()
}

func (s *Store) ListSecurityLogs(limit int) ([]SecurityLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.Query(`
		SELECT id, ip_address, action, target, created_at
		FROM audit_logs
		WHERE action LIKE 'auth.%' OR action LIKE 'ip.%' OR action LIKE 'firewall.%'
		ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []SecurityLog
	for rows.Next() {
		var l SecurityLog
		if err := rows.Scan(&l.ID, &l.IPAddress, &l.Action, &l.Target, &l.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

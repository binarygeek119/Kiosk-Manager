package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	d, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	d.SetMaxOpenConns(1)
	if _, err := d.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return err
	}
	DB = d
	return migrate()
}

func migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS screens (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  slot INTEGER NOT NULL DEFAULT 1,
  name TEXT NOT NULL,
  rotation TEXT NOT NULL DEFAULT 'normal',
  resolution TEXT NOT NULL DEFAULT 'auto',
  enabled INTEGER NOT NULL DEFAULT 1,
  position_side TEXT NOT NULL DEFAULT 'center',
  position_index INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS displays (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  screen_slot INTEGER NOT NULL,
  url TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'auto',
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS compose_files (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  content TEXT NOT NULL,
  auto_start INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS plugins (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  version TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  repository TEXT,
  manifest_json TEXT NOT NULL,
  installed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS plugin_repositories (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  url TEXT UNIQUE NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  added_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := DB.Exec(schema); err != nil {
		return err
	}
	// seed default repo
	DB.Exec(`INSERT OR IGNORE INTO plugin_repositories (name, url) VALUES (?, ?)`,
		"Official", "https://raw.githubusercontent.com/binarygeek119/Kiosk-Manager-Plugins/main/manifest.json")
	return nil
}

func UserCount() (int, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

func CreateUser(username, hash string) error {
	_, err := DB.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, hash)
	return err
}

func GetUser(username string) (int, string, error) {
	var id int
	var hash string
	err := DB.QueryRow("SELECT id, password_hash FROM users WHERE username = ?", username).Scan(&id, &hash)
	if err != nil {
		return 0, "", err
	}
	return id, hash, nil
}

func Setting(key string) string {
	var v string
	DB.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	return v
}

func SetSetting(key, value string) {
	DB.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
}

func RegisterPlugin(name, version, repository, manifestJSON string) error {
	_, err := DB.Exec(`INSERT INTO plugins (name, version, repository, manifest_json) VALUES (?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET version=excluded.version, repository=excluded.repository, manifest_json=excluded.manifest_json, enabled=1, updated_at=CURRENT_TIMESTAMP`,
		name, version, repository, manifestJSON)
	return err
}

func Info() string {
	return fmt.Sprintf("db ok")
}

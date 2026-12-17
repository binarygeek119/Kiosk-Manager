package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
CREATE TABLE IF NOT EXISTS plugin_updates (
  plugin_name TEXT PRIMARY KEY,
  latest_version TEXT NOT NULL,
  download_url TEXT NOT NULL,
  repository TEXT NOT NULL,
  checked_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := DB.Exec(schema); err != nil {
		return err
	}
	// Keep databases created by early development builds compatible.
	for _, statement := range []string{
		`ALTER TABLE screens ADD COLUMN rotation TEXT NOT NULL DEFAULT 'normal'`,
		`ALTER TABLE screens ADD COLUMN resolution TEXT NOT NULL DEFAULT 'auto'`,
		`ALTER TABLE screens ADD COLUMN position_side TEXT NOT NULL DEFAULT 'center'`,
		`ALTER TABLE screens ADD COLUMN position_index INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE screens ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1`,
	} {
		DB.Exec(statement)
	}
	for _, statement := range []string{
		`ALTER TABLE displays ADD COLUMN content_type TEXT NOT NULL DEFAULT 'browser'`,
		`ALTER TABLE displays ADD COLUMN plugin_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE displays ADD COLUMN plugin_config TEXT NOT NULL DEFAULT '{}'`,
	} {
		DB.Exec(statement)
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

func ChangePassword(username, hash string) error {
	_, err := DB.Exec(`UPDATE users SET password_hash=? WHERE username=?`, hash, username)
	return err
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

type ScreenSetting struct {
	Slot       int
	Resolution string
	Rotation   string
	Position   string
	Enabled    bool
}

type DisplaySetting struct {
	ContentType  string
	URL          string
	PluginName   string
	PluginConfig string
}

func GetDisplay(slot int) DisplaySetting {
	var s DisplaySetting
	err := DB.QueryRow(`SELECT content_type, url, plugin_name, plugin_config FROM displays WHERE screen_slot=? ORDER BY id DESC LIMIT 1`, slot).
		Scan(&s.ContentType, &s.URL, &s.PluginName, &s.PluginConfig)
	if err != nil {
		return DisplaySetting{ContentType: "browser", PluginConfig: "{}"}
	}
	return s
}

func SaveDisplay(slot int, setting DisplaySetting) error {
	result, err := DB.Exec(`UPDATE displays SET content_type=?, url=?, plugin_name=?, plugin_config=? WHERE screen_slot=?`, setting.ContentType, setting.URL, setting.PluginName, setting.PluginConfig, slot)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		_, err = DB.Exec(`INSERT INTO displays (screen_slot, url, content_type, plugin_name, plugin_config) VALUES (?, ?, ?, ?, ?)`, slot, setting.URL, setting.ContentType, setting.PluginName, setting.PluginConfig)
	}
	return err
}

func InstalledPluginNames() []string {
	rows, err := DB.Query(`SELECT name, manifest_json FROM plugins WHERE enabled=1 ORDER BY name`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name, manifest string
		if rows.Scan(&name, &manifest) == nil {
			// Only include plugins that support display assignment (have spawn-displays route)
			if strings.Contains(manifest, "spawn-displays") {
				names = append(names, name)
			}
		}
	}
	return names
}

type PluginRepository struct {
	ID      int
	Name    string
	URL     string
	Enabled bool
}
type InstalledPlugin struct {
	Name       string
	Version    string
	Repository string
	Manifest   string
	Enabled    bool
}

func ListPluginRepositories() []PluginRepository {
	rows, err := DB.Query(`SELECT id, name, url, enabled FROM plugin_repositories ORDER BY name`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var result []PluginRepository
	for rows.Next() {
		var r PluginRepository
		var enabled int
		if rows.Scan(&r.ID, &r.Name, &r.URL, &enabled) == nil {
			r.Enabled = enabled == 1
			result = append(result, r)
		}
	}
	return result
}

func AddPluginRepository(name, url string) error {
	_, err := DB.Exec(`INSERT INTO plugin_repositories (name, url) VALUES (?, ?)`, name, url)
	return err
}
func DeletePluginRepository(id int) error {
	_, err := DB.Exec(`DELETE FROM plugin_repositories WHERE id=?`, id)
	return err
}

func ListInstalledPlugins() []InstalledPlugin {
	rows, err := DB.Query(`SELECT name, version, COALESCE(repository,''), manifest_json, enabled FROM plugins ORDER BY name`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var result []InstalledPlugin
	for rows.Next() {
		var p InstalledPlugin
		var enabled int
		if rows.Scan(&p.Name, &p.Version, &p.Repository, &p.Manifest, &enabled) == nil {
			p.Enabled = enabled == 1
			result = append(result, p)
		}
	}
	return result
}

func SetPluginEnabled(name string, enabled bool) error {
	value := 0
	if enabled {
		value = 1
	}
	_, err := DB.Exec(`UPDATE plugins SET enabled=?, updated_at=CURRENT_TIMESTAMP WHERE name=?`, value, name)
	return err
}

func DeletePlugin(name string) error {
	_, err := DB.Exec(`DELETE FROM plugins WHERE name=?`, name)
	return err
}

type PluginUpdate struct {
	PluginName    string
	LatestVersion string
	DownloadURL   string
	Repository    string
	CheckedAt     string
}

func SavePluginUpdate(update PluginUpdate) error {
	_, err := DB.Exec(`INSERT INTO plugin_updates (plugin_name, latest_version, download_url, repository, checked_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(plugin_name) DO UPDATE SET latest_version=excluded.latest_version, download_url=excluded.download_url, repository=excluded.repository, checked_at=CURRENT_TIMESTAMP`, update.PluginName, update.LatestVersion, update.DownloadURL, update.Repository)
	return err
}

func ListPluginUpdates() map[string]PluginUpdate {
	result := map[string]PluginUpdate{}
	rows, err := DB.Query(`SELECT plugin_name, latest_version, download_url, repository, checked_at FROM plugin_updates`)
	if err != nil {
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var u PluginUpdate
		if rows.Scan(&u.PluginName, &u.LatestVersion, &u.DownloadURL, &u.Repository, &u.CheckedAt) == nil {
			result[u.PluginName] = u
		}
	}
	return result
}

func DeletePluginUpdate(name string) { DB.Exec(`DELETE FROM plugin_updates WHERE plugin_name=?`, name) }

func GetScreen(name string) ScreenSetting {
	var setting ScreenSetting
	var side string
	var index int
	var enabled int
	err := DB.QueryRow(`SELECT slot, resolution, rotation, position_side, position_index, enabled FROM screens WHERE name = ? ORDER BY id DESC LIMIT 1`, name).
		Scan(&setting.Slot, &setting.Resolution, &setting.Rotation, &side, &index, &enabled)
	if err != nil {
		return ScreenSetting{Resolution: "auto", Rotation: "normal", Position: "", Enabled: false}
	}
	setting.Enabled = enabled == 1
	if side == "center" {
		setting.Position = "center"
	} else if side != "" {
		setting.Position = fmt.Sprintf("%s %d", side, index)
	}
	return setting
}

func ScreenRotation(slot int) string {
	var rotation string
	if DB.QueryRow(`SELECT rotation FROM screens WHERE slot=? ORDER BY id DESC LIMIT 1`, slot).Scan(&rotation) != nil || rotation == "" {
		return "normal"
	}
	return rotation
}

func SaveScreen(slot int, name, resolution, rotation, position string, enabled bool) error {
	if name == "" {
		return fmt.Errorf("screen name is required")
	}
	if rotation == "" {
		rotation = "normal"
	}
	if resolution == "" {
		resolution = "auto"
	}
	side := position
	index := 0
	if fields := strings.Fields(position); len(fields) > 0 {
		side = fields[0]
		if len(fields) > 1 {
			fmt.Sscan(fields[1], &index)
		}
	}
	enabledValue := 0
	if enabled {
		enabledValue = 1
	}
	result, err := DB.Exec(`UPDATE screens SET slot=?, resolution=?, rotation=?, position_side=?, position_index=?, enabled=? WHERE name=?`, slot, resolution, rotation, side, index, enabledValue, name)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		_, err = DB.Exec(`INSERT INTO screens (slot, name, resolution, rotation, position_side, position_index, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)`, slot, name, resolution, rotation, side, index, enabledValue)
	}
	return err
}

func EnabledScreenNames() map[string]bool {
	result := map[string]bool{}
	rows, err := DB.Query(`SELECT name FROM screens WHERE enabled=1`)
	if err != nil {
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			result[name] = true
		}
	}
	return result
}

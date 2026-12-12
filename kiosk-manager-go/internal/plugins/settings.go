package plugins

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func settingsDB(name string) (*sql.DB, error) {
	if err := os.MkdirAll(ConfigDir(), 0750); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(ConfigDir(), name+".db"))
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Settings(name string) (map[string]string, error) {
	db, err := settingsDB(name)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var key, value string
		if rows.Scan(&key, &value) == nil {
			result[key] = value
		}
	}
	return result, nil
}

func SaveSettings(name string, values map[string]string) error {
	db, err := settingsDB(name)
	if err != nil {
		return err
	}
	defer db.Close()
	for key, value := range values {
		if _, err := db.Exec(`INSERT INTO settings (key,value) VALUES (?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value); err != nil {
			return err
		}
	}
	return nil
}

func SettingsHandler(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method == http.MethodGet {
		values, err := Settings(name)
		if err != nil {
			writePluginError(w, 500, "settings_failed", err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "settings": values})
		return
	}
	if r.Method != http.MethodPost {
		writePluginError(w, 405, "method_not_allowed", "method is not supported")
		return
	}
	values := map[string]string{}
	if r.Header.Get("Content-Type") == "application/json" {
		json.NewDecoder(r.Body).Decode(&values)
	} else {
		r.ParseForm()
		for key, valuesList := range r.Form {
			if len(valuesList) > 0 {
				values[key] = valuesList[0]
			}
		}
	}
	if err := SaveSettings(name, values); err != nil {
		writePluginError(w, 500, "settings_failed", err.Error())
		return
	}
	if r.Header.Get("Content-Type") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "settings": values})
		return
	}
	http.Redirect(w, r, "/plugins/"+name+"/settings", http.StatusSeeOther)
}

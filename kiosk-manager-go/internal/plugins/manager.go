package plugins

import (
	"encoding/json"
	"fmt"
	"github.com/binarygeek119/Kiosk-Manager/internal/db"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type InstalledPlugin struct {
	Name    string
	Version string
	Dir     string
	Port    int
	Cmd     *exec.Cmd
}

var running = map[string]*InstalledPlugin{}
var mu sync.Mutex

func PluginDir() string {
	if v := os.Getenv("KIOSK_PLUGIN_DIR"); v != "" {
		return v
	}
	return "/var/lib/kiosk-manager/plugins"
}

func ConfigDir() string { return filepath.Join(PluginDir(), "config") }

func readManifest(name string) (map[string]any, error) {
	dir := filepath.Join(PluginDir(), name)
	configDir := ConfigDir()
	if err := os.MkdirAll(configDir, 0750); err != nil {
		return nil, err
	}
	migrateLegacyData(dir, configDir)
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func StartPlugin(name string) error {
	if existing, ok := running[name]; ok {
		if existing.Cmd != nil && existing.Cmd.Process != nil {
			existing.Cmd.Process.Kill()
		}
		delete(running, name)
	}
	m, err := readManifest(name)
	if err != nil {
		return err
	}
	runtime, _ := m["runtime"].(string)
	if runtime != "process" {
		return nil
	}
	entry, _ := m["entry"].(string)
	if entry == "" {
		entry = "index.js"
	}
	port := 9890
	if p, ok := m["port"].(float64); ok {
		port = int(p)
	}
	dir := filepath.Join(PluginDir(), name)
	configDir := ConfigDir()
	if err := os.MkdirAll(configDir, 0750); err != nil {
		return err
	}
	migrateLegacyData(dir, configDir)
	bin := filepath.Join(dir, entry)
	// ensure executable bit is set for packaged binaries
	os.Chmod(bin, 0755)
	cmd := exec.Command(bin)
	cmd.Dir = configDir
	pluginEnv := append(os.Environ(), "PORT="+strconv.Itoa(port), "KIOSK_PLUGIN_CONFIG="+configDir, "PLUGIN_CONFIG_DIR="+configDir, "KIOSK_PLUGIN_ROOT="+dir, "HOME="+configDir, "XDG_CONFIG_HOME="+configDir, "XDG_DATA_HOME="+configDir, "XDG_CACHE_HOME="+filepath.Join(configDir, "cache"))
	cmd.Env = pluginEnv
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		// fallback to node if binary not executable
		cmd = exec.Command("node", filepath.Join(dir, entry))
		cmd.Dir = configDir
		cmd.Env = pluginEnv
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			return err
		}
	}
	running[name] = &InstalledPlugin{Name: name, Dir: dir, Port: port, Cmd: cmd}
	return nil
}

func migrateLegacyData(dir, configDir string) {
	if legacyConfig := filepath.Join(dir, "config"); legacyConfig != configDir {
		copyTree(legacyConfig, configDir)
	}
	legacyPosters := filepath.Join(dir, "posters")
	if _, err := os.Stat(legacyPosters); err == nil {
		copyTree(legacyPosters, filepath.Join(configDir, "posters"))
		os.RemoveAll(legacyPosters)
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".db") && !strings.HasSuffix(entry.Name(), ".sqlite") && !strings.HasSuffix(entry.Name(), ".sqlite3") {
			continue
		}
		source := filepath.Join(dir, entry.Name())
		destination := filepath.Join(configDir, entry.Name())
		if _, err := os.Stat(destination); err != nil {
			os.Rename(source, destination)
		}
	}
}

func StopPlugin(name string) {
	if p, ok := running[name]; ok {
		if p.Cmd != nil && p.Cmd.Process != nil {
			p.Cmd.Process.Kill()
		}
		delete(running, name)
	}
}

func IsRunning(name string) bool {
	mu.Lock()
	defer mu.Unlock()
	if p, ok := running[name]; ok {
		return p.Cmd != nil && p.Cmd.Process != nil
	}
	return false
}

func RestartPlugin(name string) error { StopPlugin(name); return StartPlugin(name) }

func Uninstall(name string) error {
	StopPlugin(name)
	if err := os.RemoveAll(filepath.Join(PluginDir(), name)); err != nil {
		return err
	}
	return db.DeletePlugin(name)
}

func ProxyPlugin(w http.ResponseWriter, r *http.Request, name string) {
	if _, ok := running[name]; !ok {
		if err := StartPlugin(name); err != nil {
			http.Error(w, "plugin not running", 502)
			return
		}
	}
	p := running[name]
	if p == nil {
		http.Error(w, "plugin not running", 502)
		return
	}
	target, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", p.Port))
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ServeHTTP(w, r)
}

func ServePluginUI(w http.ResponseWriter, r *http.Request, name string) {
	dir := filepath.Join(PluginDir(), name)
	manifestBytes, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	var m map[string]any
	json.Unmarshal(manifestBytes, &m)
	ui, _ := m["ui"].(map[string]any)
	entry, _ := ui["entry"].(string)
	if entry == "" {
		entry = "ui/index.html"
	}
	http.ServeFile(w, r, filepath.Join(dir, entry))
}

package plugins

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/binarygeek119/Kiosk-Manager/internal/db"
	"github.com/binarygeek119/Kiosk-Manager/sdk"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type InstalledPlugin struct {
	Name     string
	Version  string
	Dir      string
	Port     int
	Cmd      *exec.Cmd
	Manifest sdk.Manifest
	Token    string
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

func readManifest(name string) (sdk.Manifest, error) {
	dir := filepath.Join(PluginDir(), name)
	configDir := ConfigDir()
	if err := os.MkdirAll(configDir, 0750); err != nil {
		return sdk.Manifest{}, err
	}
	migrateLegacyData(dir, configDir)
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return sdk.Manifest{}, err
	}
	var m sdk.Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return sdk.Manifest{}, err
	}
	allowed := map[string]bool{"sys.exec": true, "sys.file": true, "docker": true, "net.out": true}
	if value := os.Getenv("KIOSK_ALLOWED_CAPS"); value != "" {
		allowed = map[string]bool{}
		for _, cap := range strings.Split(value, ",") {
			allowed[strings.TrimSpace(cap)] = true
		}
	}
	if err := sdk.ValidateManifest(&m, "1.5.8", allowed); err != nil {
		return sdk.Manifest{}, err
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
	entry := "plugin-binary"
	if m.Commands != nil {
		if value, ok := m.Commands["entry"]; ok {
			entry = value
		}
	}
	port := m.Port
	dir := filepath.Join(PluginDir(), name)
	configDir := ConfigDir()
	if err := os.MkdirAll(configDir, 0750); err != nil {
		return err
	}
	migrateLegacyData(dir, configDir)
	bin := filepath.Join(dir, entry)
	if _, err := os.Stat(bin); err != nil {
		bin = filepath.Join(dir, name)
		entry = name
	}
	labelExecutable(bin)
	// ensure executable bit is set for packaged binaries
	os.Chmod(bin, 0755)
	token := randomToken()
	cmd := exec.Command(bin)
	cmd.Dir = configDir
	pluginEnv := append(os.Environ(), "PORT="+strconv.Itoa(port), "KM_PLUGIN_PORT="+strconv.Itoa(port), "KIOSK_PLUGIN_TOKEN="+token, "KM_BASE_URL="+"http://127.0.0.1:8780", "KIOSK_PLUGIN_NAME="+name, "KIOSK_PLUGIN_CONFIG="+configDir, "PLUGIN_CONFIG_DIR="+configDir, "KIOSK_PLUGIN_DATA="+configDir, "KIOSK_PLUGIN_ROOT="+dir, "HOME="+configDir, "XDG_CONFIG_HOME="+configDir, "XDG_DATA_HOME="+configDir, "XDG_CACHE_HOME="+filepath.Join(configDir, "cache"))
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
	if err := waitForHandshake(port, token, &m); err != nil {
		cmd.Process.Kill()
		return err
	}
	running[name] = &InstalledPlugin{Name: name, Dir: dir, Port: port, Cmd: cmd, Manifest: m, Token: token}
	InstallAppUnits(name, m)
	return nil
}

func randomToken() string { b := make([]byte, 24); rand.Read(b); return fmt.Sprintf("%x", b) }
func waitForHandshake(port int, token string, expected *sdk.Manifest) error {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/__meta", port), nil)
		request.Header.Set("kiosk-token", token)
		if response, err := client.Do(request); err == nil {
			var payload struct {
				OK       bool         `json:"ok"`
				Manifest sdk.Manifest `json:"manifest"`
			}
			json.NewDecoder(response.Body).Decode(&payload)
			response.Body.Close()
			if payload.OK && payload.Manifest.Name == expected.Name && payload.Manifest.Version == expected.Version {
				return nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("plugin handshake timed out")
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
	if name == "screenstage-2" {
		exec.Command("pkill", "-f", "screenstage-display").Run()
	}
}

func StopAllPlugins() {
	mu.Lock()
	defer mu.Unlock()
	for name := range running {
		if p := running[name]; p != nil && p.Cmd != nil && p.Cmd.Process != nil {
			p.Cmd.Process.Kill()
		}
		delete(running, name)
	}
	// also kill any spawned display windows (e.g. screenstage-display)
	exec.Command("pkill", "-f", "screenstage-display").Run()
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
	if manifest, err := InstalledManifest(name); err == nil {
		RemoveAppUnits(name, manifest)
	}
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
	var m sdk.Manifest
	json.Unmarshal(manifestBytes, &m)
	entry := "ui/index.html"
	if m.UI != nil && m.UI.Page != "" {
		entry = m.UI.Page
	}
	http.ServeFile(w, r, filepath.Join(dir, entry))
}

package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/binarygeek119/Kiosk-Manager/internal/auth"
	"github.com/binarygeek119/Kiosk-Manager/internal/browser"
	"github.com/binarygeek119/Kiosk-Manager/internal/db"
	"github.com/binarygeek119/Kiosk-Manager/internal/displays"
	"github.com/binarygeek119/Kiosk-Manager/internal/docker"
	kmplugins "github.com/binarygeek119/Kiosk-Manager/internal/plugins"
	"github.com/binarygeek119/Kiosk-Manager/internal/updates"
	"github.com/binarygeek119/Kiosk-Manager/internal/version"
)

//go:embed templates/*.html
var templateFS embed.FS

var templates *template.Template

func LoadTemplates() {
	templates = template.Must(template.ParseFS(templateFS, "templates/*.html"))
}

func Render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	m, _ := data.(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	contentName, _ := m["Content"].(string)
	if contentName == "" {
		// standalone page (login/setup) renders directly
		if err := templates.ExecuteTemplate(w, name, data); err != nil {
			http.Error(w, err.Error(), 500)
		}
		return
	}
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, contentName, data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	m["ContentHTML"] = template.HTML(buf.String())
	if err := templates.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, _ := db.UserCount()
		if n == 0 {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}
		if _, ok := auth.UsernameFromRequest(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func Routes(mux *http.ServeMux) {
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/setup", setupHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("/", guard(dashboardHandler))
	mux.HandleFunc("/screens", guard(screensHandler))
	mux.HandleFunc("/screens/apply", guard(screensApplyHandler))
	mux.HandleFunc("/docker", guard(dockerHandler))
	mux.HandleFunc("/docker/action", guard(dockerActionHandler))
	mux.HandleFunc("/docker/compose", guard(dockerComposeHandler))
	mux.HandleFunc("/displays", guard(displaysHandler))
	mux.HandleFunc("/displays/save", guard(displaysSaveHandler))
	mux.HandleFunc("/displays/stop", guard(displaysStopHandler))
	mux.HandleFunc("/plugins", guard(pluginsHandler))
	mux.HandleFunc("/plugins/action", guard(pluginActionHandler))
	mux.HandleFunc("/plugins/app-action", guard(pluginAppActionHandler))
	mux.HandleFunc("/plugins/check-updates", guard(pluginCheckUpdatesHandler))
	mux.HandleFunc("/plugins/{name}/manifest", guard(pluginManifestHandler))
	mux.HandleFunc("/plugins/{name}/ui", guard(pluginUIHandler))
	mux.HandleFunc("/plugins/{name}/settings", guard(pluginSettingsHandler))
	mux.HandleFunc("/plugins/{name}", guard(pluginUIHandler))
	mux.HandleFunc("/plugins/{name}/proxy/{path...}", guard(pluginProxyHandler))
	mux.HandleFunc("/store", guard(storeHandler))
	mux.HandleFunc("/store/install", guard(storeInstallHandler))
	mux.HandleFunc("/store/repository/add", guard(storeRepositoryAddHandler))
	mux.HandleFunc("/store/repository/delete", guard(storeRepositoryDeleteHandler))
	mux.HandleFunc("/updates", guard(updatesHandler))
	mux.HandleFunc("/updates/system", guard(updatesSystemHandler))
	mux.HandleFunc("/updates/self", guard(updatesSelfHandler))
	mux.HandleFunc("/system", guard(systemHandler))
	mux.HandleFunc("/system/reboot", guard(systemActionHandler))
	mux.HandleFunc("/system/shutdown", guard(systemActionHandler))
	mux.HandleFunc("/system/kill", guard(systemActionHandler))
	mux.HandleFunc("/system/password", guard(passwordHandler))
	mux.HandleFunc("/about", guard(aboutHandler))
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	Render(w, "dashboard.html", map[string]any{"Content": "dashboard_content", "User": username(r)})
}

func screensHandler(w http.ResponseWriter, r *http.Request) {
	outputs, _ := displays.Detect()
	positions := displays.PositionOptions(len(outputs))
	type screenView struct {
		Output   displays.Output
		Mode     string
		Rotation string
		Position string
		Enabled  bool
	}
	views := make([]screenView, 0, len(outputs))
	for i, output := range outputs {
		setting := db.GetScreen(output.Name)
		if setting.Position == "" {
			setting.Position = displays.DefaultPosition(i, len(outputs))
		}
		views = append(views, screenView{Output: output, Mode: setting.Resolution, Rotation: setting.Rotation, Position: setting.Position, Enabled: setting.Enabled})
	}
	message := r.URL.Query().Get("error")
	if message == "" && r.URL.Query().Get("saved") == "1" {
		message = "Screen settings saved to the database."
	}
	Render(w, "screens.html", map[string]any{"Content": "screens_content", "Title": "Screens", "User": username(r), "Screens": views, "Positions": positions, "Message": message, "MessageError": r.URL.Query().Get("error") != ""})
}

func dockerHandler(w http.ResponseWriter, r *http.Request) {
	containers, _ := docker.ListContainers()
	Render(w, "docker.html", map[string]any{"Content": "docker_content", "Title": "Docker", "User": username(r), "Available": docker.Available(), "Containers": containers})
}

func displaysHandler(w http.ResponseWriter, r *http.Request) {
	outputs, _ := displays.Detect()
	type displayView struct {
		Output                    displays.Output
		Slot                      int
		Type, URL, Plugin, Config string
	}
	views := make([]displayView, 0, len(outputs))
	for _, output := range outputs {
		screen := db.GetScreen(output.Name)
		if !screen.Enabled {
			continue
		}
		a := db.GetDisplay(screen.Slot)
		views = append(views, displayView{Output: output, Slot: screen.Slot, Type: a.ContentType, URL: a.URL, Plugin: a.PluginName, Config: a.PluginConfig})
	}
	message := r.URL.Query().Get("error")
	if message == "" && r.URL.Query().Get("saved") == "1" {
		message = "Display settings saved to the database."
	}
	Render(w, "displays.html", map[string]any{"Content": "displays_content", "Title": "Displays", "User": username(r), "Displays": views, "Plugins": db.InstalledPluginNames(), "Message": message, "MessageError": r.URL.Query().Get("error") != ""})
}

func pluginsHandler(w http.ResponseWriter, r *http.Request) {
	installed := db.ListInstalledPlugins()
	updates := db.ListPluginUpdates()
	type pluginView struct {
		db.InstalledPlugin
		Enabled          bool
		Running          bool
		Status           string
		LatestVersion    string
		UpdateAvailable  bool
		UpdateURL        string
		UpdateRepository string
		RouteCount       int
		EventCount       int
		SettingsCount    int
		Apps             []kmplugins.AppStatus
	}
	views := make([]pluginView, 0, len(installed))
	for _, plugin := range installed {
		enabled := plugin.Enabled
		running := kmplugins.IsRunning(plugin.Name)
		status := "Stopped"
		if running {
			status = "Running"
		}
		view := pluginView{InstalledPlugin: plugin, Enabled: enabled, Running: running, Status: status}
		if manifest, err := kmplugins.InstalledManifest(plugin.Name); err == nil {
			if manifest.API != nil {
				view.RouteCount = len(manifest.API.Routes)
			}
			view.EventCount = len(manifest.Events)
			view.SettingsCount = len(manifest.Settings)
			view.Apps = kmplugins.InstalledAppStatuses(plugin.Name, manifest)
		}
		if update, ok := updates[plugin.Name]; ok && kmplugins.VersionNewer(update.LatestVersion, plugin.Version) {
			view.LatestVersion = update.LatestVersion
			view.UpdateAvailable = true
			view.UpdateURL = update.DownloadURL
			view.UpdateRepository = update.Repository
		}
		views = append(views, view)
	}
	message := r.URL.Query().Get("message")
	Render(w, "plugins.html", map[string]any{"Content": "plugins_content", "Title": "Plugins", "User": username(r), "Plugins": views, "Message": message})
}

func CheckPluginUpdates() {
	installed := db.ListInstalledPlugins()
	for _, repo := range db.ListPluginRepositories() {
		if !repo.Enabled {
			continue
		}
		items, err := kmplugins.FetchRepository(repo.URL, repo.Name)
		if err != nil {
			continue
		}
		for _, item := range items {
			for _, plugin := range installed {
				if plugin.Name == item.Name && kmplugins.VersionNewer(item.Version, plugin.Version) {
					db.SavePluginUpdate(db.PluginUpdate{PluginName: item.Name, LatestVersion: item.Version, DownloadURL: item.DownloadURL, Repository: item.RepositoryURL})
				}
			}
		}
	}
}

func StartPluginUpdateChecker() {
	go func() {
		CheckPluginUpdates()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			CheckPluginUpdates()
		}
	}()
}

func storeHandler(w http.ResponseWriter, r *http.Request) {
	type storePlugin struct {
		kmplugins.Plugin
		Installed        bool
		InstalledVersion string
		Update           bool
	}
	installed := map[string]db.InstalledPlugin{}
	for _, item := range db.ListInstalledPlugins() {
		installed[item.Name] = item
	}
	var catalog []storePlugin
	for _, repo := range db.ListPluginRepositories() {
		if !repo.Enabled {
			continue
		}
		items, err := kmplugins.FetchRepository(repo.URL, repo.Name)
		if err != nil {
			continue
		}
		for _, item := range items {
			p := storePlugin{Plugin: item}
			if old, ok := installed[item.Name]; ok {
				p.Installed = true
				p.InstalledVersion = old.Version
				p.Update = kmplugins.VersionNewer(item.Version, old.Version)
			}
			catalog = append(catalog, p)
		}
	}
	message := r.URL.Query().Get("message")
	if errorMessage := r.URL.Query().Get("error"); errorMessage != "" {
		message = "Error: " + errorMessage
	}
	Render(w, "store.html", map[string]any{"Content": "store_content", "Title": "Plugin Store", "User": username(r), "Plugins": catalog, "Repositories": db.ListPluginRepositories(), "Message": message, "MessageError": r.URL.Query().Get("error") != ""})
}

func updatesHandler(w http.ResponseWriter, r *http.Request) {
	avail, tag := updates.SelfUpdateAvailable()
	Render(w, "updates.html", map[string]any{"Content": "updates_content", "Title": "Updates", "User": username(r), "Count": updates.SystemUpdateCount(), "Distro": updates.Distro(), "SelfAvailable": avail, "SelfTag": tag, "System": updates.SystemUpdateState()})
}

func systemHandler(w http.ResponseWriter, r *http.Request) {
	Render(w, "system.html", map[string]any{"Content": "system_content", "Title": "System", "User": username(r), "Message": r.URL.Query().Get("message"), "Error": r.URL.Query().Get("error")})
}

func passwordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	username, ok := auth.UsernameFromRequest(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	current, next, confirm := r.FormValue("current_password"), r.FormValue("new_password"), r.FormValue("confirm_password")
	_, hash, err := db.GetUser(username)
	if err != nil || !auth.CheckPassword(hash, current) {
		http.Redirect(w, r, "/system?error="+url.QueryEscape("Current password is incorrect."), http.StatusSeeOther)
		return
	}
	if next != confirm {
		http.Redirect(w, r, "/system?error="+url.QueryEscape("New passwords do not match."), http.StatusSeeOther)
		return
	}
	if err := auth.ValidatePassword(username, next); err != nil {
		http.Redirect(w, r, "/system?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	newHash, err := auth.HashPassword(next)
	if err != nil {
		http.Redirect(w, r, "/system?error="+url.QueryEscape("Could not hash password."), http.StatusSeeOther)
		return
	}
	if err := db.ChangePassword(username, newHash); err != nil {
		http.Redirect(w, r, "/system?error="+url.QueryEscape("Could not save password."), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/system?message="+url.QueryEscape("Password changed successfully."), http.StatusSeeOther)
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	Render(w, "about.html", map[string]any{"Content": "about_content", "Title": "About", "User": username(r), "Version": version.Version})
}

func username(r *http.Request) string {
	u, _ := auth.UsernameFromRequest(r)
	return u
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		r.ParseForm()
		user := r.FormValue("username")
		pass := r.FormValue("password")
		remember := r.FormValue("remember") == "on"
		_, hash, err := db.GetUser(user)
		if err == nil && auth.CheckPassword(hash, pass) {
			auth.CreateSession(w, user, remember)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		Render(w, "login.html", map[string]any{"Error": "Invalid credentials"})
		return
	}
	Render(w, "login.html", nil)
}

func setupHandler(w http.ResponseWriter, r *http.Request) {
	n, _ := db.UserCount()
	if n > 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == "POST" {
		r.ParseForm()
		user := r.FormValue("username")
		pass := r.FormValue("password")
		confirm := r.FormValue("confirm")
		if user == "" || pass == "" {
			Render(w, "setup.html", map[string]any{"Error": "Username and password required"})
			return
		}
		if pass != confirm {
			Render(w, "setup.html", map[string]any{"Error": "Passwords do not match"})
			return
		}
		if err := auth.ValidatePassword(user, pass); err != nil {
			Render(w, "setup.html", map[string]any{"Error": err.Error()})
			return
		}
		hash, err := auth.HashPassword(pass)
		if err != nil {
			Render(w, "setup.html", map[string]any{"Error": "Failed to hash password"})
			return
		}
		if err := db.CreateUser(user, hash); err != nil {
			Render(w, "setup.html", map[string]any{"Error": "Failed to create user"})
			return
		}
		auth.CreateSession(w, user, true)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	Render(w, "setup.html", nil)
}

func dockerActionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	id := r.FormValue("id")
	action := r.FormValue("action")
	if id != "" && action != "" {
		docker.Action(id, action)
	}
	http.Redirect(w, r, "/docker", http.StatusSeeOther)
}

func dockerComposeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	name := r.FormValue("name")
	content := r.FormValue("content")
	if name == "" {
		name = "default"
	}
	if content != "" {
		docker.ComposeUp(name, content)
	}
	http.Redirect(w, r, "/docker", http.StatusSeeOther)
}

func systemActionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	switch r.URL.Path {
	case "/system/reboot":
		exec.Command("systemctl", "reboot").Run()
	case "/system/shutdown":
		exec.Command("systemctl", "poweroff").Run()
	case "/system/kill":
		os.Exit(0)
	}
	http.Redirect(w, r, "/system", http.StatusSeeOther)
}

func updatesSystemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	updates.StartSystemUpdate()
	http.Redirect(w, r, "/updates", http.StatusSeeOther)
}

func updatesSelfHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	updates.SelfUpdate()
	http.Redirect(w, r, "/updates", http.StatusSeeOther)
}

func screensApplyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	outputs, _ := displays.Detect()
	items := make([]displays.LayoutItem, 0, len(outputs))
	var saveError string
	for i, output := range outputs {
		suffix := fmt.Sprintf("_%d", i)
		enabled := r.FormValue("enabled"+suffix) == "on"
		if err := db.SaveScreen(i+1, output.Name, r.FormValue("mode"+suffix), r.FormValue("rotation"+suffix), r.FormValue("position"+suffix), enabled); err != nil {
			saveError = err.Error()
			continue
		}
		kmplugins.RestartInstalledAppsForScreen(i + 1)
		if !enabled {
			continue
		}
		items = append(items, displays.LayoutItem{
			Output:   output.Name,
			Mode:     r.FormValue("mode" + suffix),
			Rotation: r.FormValue("rotation" + suffix),
			Position: r.FormValue("position" + suffix),
		})
	}
	if saveError != "" {
		http.Redirect(w, r, "/screens?error="+url.QueryEscape("database save failed: "+saveError), http.StatusSeeOther)
		return
	}
	if err := displays.ApplyLayout(items); err != nil {
		http.Redirect(w, r, "/screens?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/screens?saved=1", http.StatusSeeOther)
}

func displaysSaveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	outputs, _ := displays.Detect()
	layoutError := applySavedScreenLayout(outputs)
	var launchError string
	var saveError string
	formIndex := 0
	for _, output := range outputs {
		screen := db.GetScreen(output.Name)
		if !screen.Enabled {
			continue
		}
		suffix := fmt.Sprintf("_%d", formIndex)
		formIndex++
		// capture previous setting so we can stop stale content
		prev := db.GetDisplay(screen.Slot)
		setting := db.DisplaySetting{ContentType: r.FormValue("type" + suffix), URL: r.FormValue("url" + suffix), PluginName: r.FormValue("plugin" + suffix), PluginConfig: r.FormValue("config" + suffix)}
		if setting.ContentType == "" {
			setting.ContentType = "browser"
		}
		if setting.PluginConfig == "" {
			setting.PluginConfig = "{}"
		}
		if err := db.SaveDisplay(screen.Slot, setting); err != nil {
			saveError = err.Error()
			continue
		}
		// stop previous content if type or target changed
		if prev.ContentType == "browser" && (setting.ContentType != "browser" || prev.URL != setting.URL) {
			browser.Stop(screen.Slot)
		}
		if prev.ContentType == "plugin" && prev.PluginName != "" && (setting.ContentType != "plugin" || prev.PluginName != setting.PluginName) {
			kmplugins.StopPlugin(prev.PluginName)
		}
		if setting.ContentType == "browser" && setting.URL != "" {
			if err := browser.Start(browser.Display{Slot: screen.Slot, URL: setting.URL, Output: output.Name, Rotation: screen.Rotation, Mode: screen.Resolution}); err != nil {
				launchError = err.Error()
			}
		}
		if setting.ContentType == "plugin" && setting.PluginName != "" {
			if err := kmplugins.StartPlugin(setting.PluginName); err != nil {
				launchError = err.Error()
			} else if setting.PluginName == "screenstage-2" {
				// give the plugin time to start, then ensure this screen is assigned and spawn its display window
				go func(name, screen string) {
					time.Sleep(2 * time.Second)
					port := 9890
					dir := kmplugins.PluginDir() + "/" + name
					if b, err := os.ReadFile(dir + "/manifest.json"); err == nil {
						var m map[string]any
						if json.Unmarshal(b, &m) == nil {
							if p, ok := m["port"].(float64); ok {
								port = int(p)
							}
						}
					}
					// ensure the screen is in the plugin's assignments
					resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/api/settings", port))
					if err == nil {
						var cur map[string]any
						if json.NewDecoder(resp.Body).Decode(&cur) == nil {
							assignments, _ := cur["assignments"].(map[string]any)
							if assignments == nil {
								assignments = map[string]any{}
							}
							if _, ok := assignments[screen]; !ok {
								assignments[screen] = "movies"
							}
							cur["assignments"] = assignments
							body, _ := json.Marshal(cur)
							http.Post(fmt.Sprintf("http://127.0.0.1:%d/api/settings", port), "application/json", bytes.NewReader(body))
						}
						resp.Body.Close()
					}
					http.Post(fmt.Sprintf("http://127.0.0.1:%d/api/spawn-displays", port), "application/json", nil)
				}(setting.PluginName, output.Name)
			}
		}
	}
	if saveError != "" || launchError != "" || layoutError != "" {
		message := launchError
		if message == "" {
			message = "database save failed: " + saveError
		}
		if message == "" {
			message = layoutError
		}
		http.Redirect(w, r, "/displays?error="+url.QueryEscape(message), http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/displays?saved=1", http.StatusSeeOther)
	}
}

func applySavedScreenLayout(outputs []displays.Output) string {
	items := make([]displays.LayoutItem, 0, len(outputs))
	for _, output := range outputs {
		setting := db.GetScreen(output.Name)
		if !setting.Enabled {
			continue
		}
		items = append(items, displays.LayoutItem{Output: output.Name, Mode: setting.Resolution, Rotation: setting.Rotation, Position: setting.Position})
	}
	if len(items) > 0 {
		if err := displays.ApplyLayout(items); err != nil {
			return err.Error()
		}
	}
	return ""
}

func displaysStopHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	browser.StopAll()
	kmplugins.StopAllPlugins()
	http.Redirect(w, r, "/displays", http.StatusSeeOther)
}

func storeInstallHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	name := r.FormValue("name")
	downloadURL := r.FormValue("downloadUrl")
	repository := r.FormValue("repository")
	if name == "" || downloadURL == "" {
		http.Redirect(w, r, "/store?error="+url.QueryEscape("plugin name and download URL are required"), http.StatusSeeOther)
		return
	}
	kmplugins.StopPlugin(name)
	if err := kmplugins.Install(name, downloadURL, repository); err != nil {
		http.Redirect(w, r, "/store?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	kmplugins.StartPlugin(name)
	// read manifest
	pluginDir := "/var/lib/kiosk-manager/plugins"
	if v := os.Getenv("KIOSK_PLUGIN_DIR"); v != "" {
		pluginDir = v
	}
	manifestBytes, _ := os.ReadFile(pluginDir + "/" + name + "/manifest.json")
	var manifest map[string]any
	json.Unmarshal(manifestBytes, &manifest)
	version := ""
	if v, ok := manifest["version"].(string); ok {
		version = v
	}
	manifestStr := string(manifestBytes)
	db.RegisterPlugin(name, version, repository, manifestStr)
	kmplugins.StartPlugin(name)
	http.Redirect(w, r, "/store?message="+url.QueryEscape("Plugin installed successfully."), http.StatusSeeOther)
}

func storeRepositoryAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	name, repositoryURL := r.FormValue("repositoryName"), r.FormValue("repositoryURL")
	if name != "" && repositoryURL != "" {
		db.AddPluginRepository(name, repositoryURL)
	}
	http.Redirect(w, r, "/store", http.StatusSeeOther)
}

func storeRepositoryDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id"))
	db.DeletePluginRepository(id)
	http.Redirect(w, r, "/store", http.StatusSeeOther)
}

func pluginUIHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	kmplugins.ServePluginUI(w, r, name)
}

func pluginManifestHandler(w http.ResponseWriter, r *http.Request) {
	kmplugins.ServeManifest(w, r.PathValue("name"))
}

func pluginSettingsHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	manifest, err := kmplugins.InstalledManifest(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	values, _ := kmplugins.Settings(name)
	Render(w, "plugin-settings.html", map[string]any{"Content": "plugin_settings_content", "Title": manifest.Name + " Settings", "Name": name, "Manifest": manifest, "Values": values})
}

func pluginProxyHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	path := strings.TrimPrefix(r.PathValue("path"), "/")
	if path == "events" {
		kmplugins.ProxyEvents(w, r, name)
		return
	}
	if path == "settings" {
		kmplugins.SettingsHandler(w, r, name)
		return
	}
	if strings.HasPrefix(path, "static/") {
		kmplugins.ServeStatic(w, r, name, strings.TrimPrefix(path, "static/"))
		return
	}
	kmplugins.ProxyRoute(w, r, name, path)
}

func pluginActionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	name, action := r.FormValue("name"), r.FormValue("action")
	switch action {
	case "start":
		kmplugins.StartPlugin(name)
	case "stop":
		kmplugins.StopPlugin(name)
	case "restart":
		kmplugins.RestartPlugin(name)
	case "enable":
		db.SetPluginEnabled(name, true)
		kmplugins.StartPlugin(name)
	case "disable":
		db.SetPluginEnabled(name, false)
		kmplugins.StopPlugin(name)
	case "uninstall":
		kmplugins.Uninstall(name)
	case "update":
		if downloadURL := r.FormValue("downloadUrl"); downloadURL != "" && kmplugins.Install(name, downloadURL, r.FormValue("repository")) == nil {
			manifestBytes, _ := os.ReadFile(filepath.Join(kmplugins.PluginDir(), name, "manifest.json"))
			var manifest map[string]any
			json.Unmarshal(manifestBytes, &manifest)
			version, _ := manifest["version"].(string)
			db.RegisterPlugin(name, version, r.FormValue("repository"), string(manifestBytes))
			db.DeletePluginUpdate(name)
			kmplugins.RestartPlugin(name)
		}
	}
	http.Redirect(w, r, "/plugins?message="+url.QueryEscape("Plugin action completed."), http.StatusSeeOther)
}

func pluginCheckUpdatesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	CheckPluginUpdates()
	http.Redirect(w, r, "/plugins?message="+url.QueryEscape("Plugin update check complete."), http.StatusSeeOther)
}

func pluginAppActionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	unit, action := r.FormValue("unit"), r.FormValue("action")
	if unit != "" {
		kmplugins.AppAction(unit, action)
	}
	http.Redirect(w, r, "/plugins", http.StatusSeeOther)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	auth.Logout(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

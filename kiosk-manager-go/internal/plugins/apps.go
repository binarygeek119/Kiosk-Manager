package plugins

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/binarygeek119/Kiosk-Manager/internal/db"
	"github.com/binarygeek119/Kiosk-Manager/sdk"
)

type AppStatus struct {
	Name     string
	Unit     string
	Screen   int
	Rotation string
	State    string
}

func desktopUser() string {
	if value := os.Getenv("KIOSK_DESKTOP_USER"); value != "" {
		return value
	}
	if output, err := exec.Command("who").Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] != "root" {
				return fields[0]
			}
		}
	}
	if entries, err := os.ReadDir("/home"); err == nil {
		for _, entry := range entries {
			if entry.IsDir() && entry.Name() != "lost+found" {
				return entry.Name()
			}
		}
	}
	return "kiosk"
}

func displayEnv() string {
	if value := os.Getenv("DISPLAY"); value != "" {
		return value
	}
	return ":0"
}

func unitName(plugin string, app sdk.App) string {
	clean := func(value string) string { return regexp.MustCompile(`[^a-zA-Z0-9_-]+`).ReplaceAllString(value, "-") }
	return fmt.Sprintf("%s-%s-screen%d.service", clean(plugin), clean(app.Name), app.Screen)
}

func UnitName(plugin string, app sdk.App) string { return unitName(plugin, app) }

func appUnit(plugin string, app sdk.App) (string, error) {
	pluginRoot := filepath.Join(PluginDir(), plugin)
	path := filepath.Join(pluginRoot, filepath.Clean(app.Path))
	if !strings.HasPrefix(path, filepath.Clean(pluginRoot)+string(os.PathSeparator)) {
		return "", fmt.Errorf("app path escapes plugin directory")
	}
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	labelExecutable(path)
	rotation := db.ScreenRotation(app.Screen)
	config := ConfigDir()
	wantedBy := app.WantedBy
	if wantedBy == "" {
		wantedBy = "graphical.target"
	}
	userName := desktopUser()
	content := fmt.Sprintf(`[Unit]
Description=Kiosk Manager plugin app %s
After=graphical.target

[Service]
Type=simple
User=%s
WorkingDirectory=%s
Environment=SCREEN=%d
Environment=ROTATION=%s
Environment=DB_META=%s
Environment=DB_STAGE=%s
Environment=DISPLAY=%s
`, app.Name, userName, pluginRoot, app.Screen, rotation, filepath.Join(config, "metadata.db"), filepath.Join(config, "ScreenStage.db"), displayEnv())
	for key, value := range app.Env {
		content += fmt.Sprintf("Environment=%s=%s\n", key, value)
	}
	content += fmt.Sprintf("ExecStart=%s\nRestart=always\nRestartSec=3\n\n[Install]\nWantedBy=%s\n", path, wantedBy)
	return content, nil
}

func labelExecutable(path string) {
	// Fedora SELinux labels /var/lib content as data and denies systemd from
	// executing plugin binaries. Prefer a persistent fcontext rule and fall
	// back to chcon when semanage is not installed.
	if semanage, err := exec.LookPath("semanage"); err == nil {
		pattern := path
		if err := exec.Command(semanage, "fcontext", "-a", "-t", "bin_t", pattern).Run(); err != nil {
			exec.Command(semanage, "fcontext", "-m", "-t", "bin_t", pattern).Run()
		}
		if restorecon, err := exec.LookPath("restorecon"); err == nil {
			exec.Command(restorecon, "-v", path).Run()
			return
		}
	}
	if chcon, err := exec.LookPath("chcon"); err == nil {
		exec.Command(chcon, "--type", "bin_t", path).Run()
	}
}

func systemctl(args ...string) error { return exec.Command("systemctl", args...).Run() }

func InstallAppUnits(plugin string, manifest sdk.Manifest) error {
	for _, app := range manifest.Apps {
		unit, err := appUnit(plugin, app)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join("/etc/systemd/system", unitName(plugin, app)), []byte(unit), 0644); err != nil {
			return err
		}
	}
	if len(manifest.Apps) == 0 {
		return nil
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	for _, app := range manifest.Apps {
		name := unitName(plugin, app)
		systemctl("enable", name)
		systemctl("restart", name)
	}
	return nil
}

func RemoveAppUnits(plugin string, manifest sdk.Manifest) error {
	for _, app := range manifest.Apps {
		name := unitName(plugin, app)
		systemctl("stop", name)
		systemctl("disable", name)
		os.Remove(filepath.Join("/etc/systemd/system", name))
	}
	if len(manifest.Apps) > 0 {
		return systemctl("daemon-reload")
	}
	return nil
}

func RestartAppsForScreen(plugin string, manifest sdk.Manifest, screen int) {
	for _, app := range manifest.Apps {
		if app.Screen == screen {
			if unit, err := appUnit(plugin, app); err == nil {
				os.WriteFile(filepath.Join("/etc/systemd/system", unitName(plugin, app)), []byte(unit), 0644)
				systemctl("daemon-reload")
				systemctl("restart", unitName(plugin, app))
			}
		}
	}
}

func RestartInstalledAppsForScreen(screen int) {
	for _, installed := range db.ListInstalledPlugins() {
		manifest, err := InstalledManifest(installed.Name)
		if err != nil {
			continue
		}
		RestartAppsForScreen(installed.Name, manifest, screen)
	}
}

func InstalledAppStatuses(plugin string, manifest sdk.Manifest) []AppStatus {
	result := make([]AppStatus, 0, len(manifest.Apps))
	for _, app := range manifest.Apps {
		state := strings.TrimSpace(stringOutput("systemctl", "is-active", unitName(plugin, app)))
		if state == "" {
			state = "inactive"
		}
		result = append(result, AppStatus{Name: app.Name, Unit: unitName(plugin, app), Screen: app.Screen, Rotation: db.ScreenRotation(app.Screen), State: state})
	}
	return result
}

func stringOutput(command string, args ...string) string {
	output, _ := exec.Command(command, args...).Output()
	return string(output)
}

func AppAction(unit, action string) error {
	if _, err := user.Current(); err != nil { /* root/non-root behavior is handled by systemd permissions */
	}
	if action != "start" && action != "stop" && action != "restart" {
		return fmt.Errorf("invalid app action")
	}
	return systemctl(action, unit)
}

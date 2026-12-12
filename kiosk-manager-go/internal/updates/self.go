package updates

import (
	"encoding/json"
	"fmt"
	"github.com/binarygeek119/Kiosk-Manager/internal/version"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func SelfUpdateAvailable() (bool, string) {
	resp, err := http.Get("https://api.github.com/repos/binarygeek119/Kiosk-Manager/releases/latest")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false, ""
	}
	var r ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return false, ""
	}
	latest := strings.TrimPrefix(r.TagName, "v")
	if latest == "" || latest == strings.TrimPrefix(version.Version, "v") {
		return false, ""
	}
	return true, r.TagName
}

func SelfUpdate() error {
	ok, tag := SelfUpdateAvailable()
	if !ok {
		return fmt.Errorf("no update available")
	}
	_ = tag
	resp, err := http.Get("https://api.github.com/repos/binarygeek119/Kiosk-Manager/releases/latest")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var r ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}
	assetName := "kiosk-manager-linux-" + runtime.GOARCH
	var downloadURL string
	for _, a := range r.Assets {
		if a.Name == assetName {
			downloadURL = a.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		return fmt.Errorf("asset not found")
	}
	// download
	out, err := http.Get(downloadURL)
	if err != nil {
		return err
	}
	defer out.Body.Close()
	tmp, err := os.CreateTemp("", "kiosk-manager-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, out.Body); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	os.Chmod(tmp.Name(), 0755)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// replace
	backup := exe + ".backup"
	os.Rename(exe, backup)
	if err := os.Rename(tmp.Name(), exe); err != nil {
		os.Rename(backup, exe)
		return err
	}
	// restart via systemctl if available
	exec.Command("systemctl", "restart", "kiosk-manager").Run()
	return nil
}

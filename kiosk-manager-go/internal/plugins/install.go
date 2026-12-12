package plugins

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Install(name, downloadURL, repository string) error {
	if name == "" || downloadURL == "" {
		return fmt.Errorf("name and download url required")
	}
	pluginDir := "/var/lib/kiosk-manager/plugins"
	if v := os.Getenv("KIOSK_PLUGIN_DIR"); v != "" {
		pluginDir = v
	}
	target := filepath.Join(pluginDir, name)
	os.RemoveAll(target)
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	// download
	resp, err := http.Get(downloadURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed: %d", resp.StatusCode)
	}
	// extract tar.gz
	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(hdr.Name)
		if strings.HasPrefix(name, "..") {
			continue
		}
		path := filepath.Join(target, name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(path, 0755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(path), 0755)
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			io.Copy(f, tr)
			f.Close()
		}
	}
	// validate manifest
	manifestBytes, err := os.ReadFile(filepath.Join(target, "manifest.json"))
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return err
	}
	if manifest["name"] != name {
		return fmt.Errorf("manifest name mismatch")
	}
	if _, ok := manifest["version"]; !ok {
		return fmt.Errorf("manifest missing version")
	}
	// install deps if package.json
	if _, err := os.Stat(filepath.Join(target, "package.json")); err == nil {
		cmd := exec.Command("npm", "install", "--omit=dev")
		cmd.Dir = target
		cmd.Run() // best effort
	}
	// register in db handled by caller (web layer)
	return nil
}

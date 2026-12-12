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
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Install(name, downloadURL, repository string) error {
	if name == "" || downloadURL == "" || !regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(name) {
		return fmt.Errorf("name and download url required")
	}
	pluginDir := "/var/lib/kiosk-manager/plugins"
	if v := os.Getenv("KIOSK_PLUGIN_DIR"); v != "" {
		pluginDir = v
	}
	target := filepath.Join(pluginDir, name)
	staging := filepath.Join(pluginDir, "."+name+".staging")
	os.RemoveAll(staging)
	if err := os.MkdirAll(staging, 0755); err != nil {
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
		path := filepath.Join(staging, name)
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
			os.Chmod(path, hdr.FileInfo().Mode())
		}
	}
	// validate manifest
	manifestBytes, err := os.ReadFile(filepath.Join(staging, "manifest.json"))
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
	if _, err := os.Stat(filepath.Join(staging, "package.json")); err == nil {
		cmd := exec.Command("npm", "install", "--omit=dev")
		cmd.Dir = staging
		cmd.Run() // best effort
	}
	backup := target + ".backup-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err := os.Stat(target); err == nil {
		if err := os.Rename(target, backup); err != nil {
			os.RemoveAll(staging)
			return err
		}
	}
	if err := os.Rename(staging, target); err != nil {
		os.Rename(backup, target)
		os.RemoveAll(staging)
		return err
	}
	// preserve plugin databases/settings and downloaded posters across updates
	if info, err := os.Stat(filepath.Join(backup, "posters")); err == nil && info.IsDir() {
		os.MkdirAll(filepath.Join(target, "posters"), 0755)
		// copy files
		if entries, err := os.ReadDir(filepath.Join(backup, "posters")); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				src := filepath.Join(backup, "posters", e.Name())
				dst := filepath.Join(target, "posters", e.Name())
				if data, err := os.ReadFile(src); err == nil {
					os.WriteFile(dst, data, 0644)
				}
			}
		}
	}
	if entries, err := os.ReadDir(backup); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if strings.HasSuffix(e.Name(), ".db") || strings.HasSuffix(e.Name(), ".sqlite") || strings.HasSuffix(e.Name(), ".sqlite3") {
				src := filepath.Join(backup, e.Name())
				dst := filepath.Join(target, e.Name())
				if data, err := os.ReadFile(src); err == nil {
					os.WriteFile(dst, data, 0644)
				}
			}
		}
	}
	os.RemoveAll(backup)
	// register in db handled by caller (web layer)
	return nil
}

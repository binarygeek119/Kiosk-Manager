package plugins

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"github.com/binarygeek119/Kiosk-Manager/sdk"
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
	configDir := filepath.Join(pluginDir, "config")
	if err := os.MkdirAll(configDir, 0750); err != nil {
		return err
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
	var manifest sdk.Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return err
	}
	if manifest.Name != name {
		return fmt.Errorf("manifest name mismatch")
	}
	allowed := map[string]bool{"sys.exec": true, "sys.file": true, "docker": true, "net.out": true}
	if err := sdk.ValidateManifest(&manifest, "1.5.8", allowed); err != nil {
		return err
	}
	// install deps if package.json
	if _, err := os.Stat(filepath.Join(staging, "package.json")); err == nil {
		cmd := exec.Command("npm", "install", "--omit=dev")
		cmd.Dir = staging
		cmd.Run() // best effort
	}
	migrateLegacyData(target, configDir)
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
	// Migrate legacy per-plugin data into the shared persistent config root.
	if _, err := os.Stat(backup); err == nil {
		migrateLegacyData(backup, configDir)
	}
	migrateLegacyData(target, configDir)
	os.RemoveAll(filepath.Join(target, "config"))
	os.RemoveAll(backup)
	if err := InstallAppUnits(name, manifest); err != nil { return err }
	// register in db handled by caller (web layer)
	return nil
}

func copyTree(source, destination string) error {
	if _, err := os.Stat(source); err != nil {
		return nil
	}
	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(destination, relative)
		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode().Perm())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0750); err != nil {
			return err
		}
		return os.WriteFile(targetPath, data, info.Mode().Perm())
	})
}

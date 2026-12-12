package plugins

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Plugin struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	Description   string `json:"description"`
	Author        string `json:"author"`
	DownloadURL   string `json:"downloadUrl"`
	RepositoryURL string `json:"repositoryUrl"`
}

type Manifest struct {
	Plugins []Plugin `json:"plugins"`
}

func FetchManifest(url string) ([]Plugin, error) {
	if !strings.HasSuffix(url, ".json") {
		if isGitHubRepo(url) {
			url = toRawManifest(url)
		} else {
			url = strings.TrimSuffix(url, "/") + "/manifest.json"
		}
	}
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("bad status %d", resp.StatusCode)
	}
	var m Manifest
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, err
	}
	return m.Plugins, nil
}

func isGitHubRepo(url string) bool {
	return strings.HasPrefix(url, "https://github.com/") && !strings.Contains(url, "raw.githubusercontent.com")
}

func toRawManifest(url string) string {
	url = strings.TrimSuffix(url, "/")
	parts := strings.Split(url, "/")
	if len(parts) >= 5 {
		owner := parts[3]
		repo := parts[4]
		return "https://raw.githubusercontent.com/" + owner + "/" + repo + "/main/manifest.json"
	}
	return url
}

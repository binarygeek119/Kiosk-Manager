package plugins

import (
	"encoding/json"
	"fmt"
	"net/http"
	urlpkg "net/url"
	"strconv"
	"strings"
	"time"
)

type Plugin struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Version        string `json:"version"`
	Description    string `json:"description"`
	Author         string `json:"author"`
	DownloadURL    string `json:"downloadUrl"`
	RepositoryURL  string `json:"repositoryUrl"`
	RepositoryName string `json:"-"`
}

type Manifest struct {
	Plugins []Plugin `json:"plugins"`
}

func FetchManifest(url string) ([]Plugin, error) {
	if strings.Contains(url, "github.com/") && strings.Contains(url, "/blob/") {
		parts := strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")
		if len(parts) >= 5 {
			url = "https://github.com/" + parts[0] + "/" + parts[1] + "/raw/refs/heads/" + parts[3] + "/" + strings.Join(parts[4:], "/")
		}
	}
	if !strings.HasSuffix(url, ".json") {
		if isGitHubRepo(url) {
			url = toRawManifest(url)
		} else {
			url = strings.TrimSuffix(url, "/") + "/manifest.json"
		}
	}
	parsed, err := urlpkg.Parse(url)
	if err != nil {
		return nil, err
	}
	if parsed.Host == "raw.githubusercontent.com" {
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) >= 4 {
			url = "https://github.com/" + parts[0] + "/" + parts[1] + "/raw/refs/heads/" + parts[2] + "/" + strings.Join(parts[3:], "/")
			parsed, _ = urlpkg.Parse(url)
		}
	}
	query := parsed.Query()
	query.Set("km_cache", strconv.FormatInt(time.Now().UnixNano(), 10))
	parsed.RawQuery = query.Encode()
	request, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Cache-Control", "no-cache")
	resp, err := http.DefaultClient.Do(request)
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
	for i := range m.Plugins {
		if m.Plugins[i].Name == "" {
			m.Plugins[i].Name = m.Plugins[i].ID
		}
	}
	return m.Plugins, nil
}

func FetchRepository(repositoryURL, repositoryName string) ([]Plugin, error) {
	plugins, err := FetchManifest(repositoryURL)
	for i := range plugins {
		plugins[i].RepositoryURL = repositoryURL
		plugins[i].RepositoryName = repositoryName
	}
	return plugins, err
}

func VersionNewer(candidate, installed string) bool {
	if strings.TrimSpace(candidate) == strings.TrimSpace(installed) {
		return false
	}
	parse := func(value string) []int {
		value = strings.TrimPrefix(value, "v")
		parts := strings.Split(value, ".")
		result := make([]int, 3)
		for i := 0; i < len(parts) && i < 3; i++ {
			fmt.Sscan(parts[i], &result[i])
		}
		return result
	}
	a, b := parse(candidate), parse(installed)
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	// Non-semver catalog versions still get an update action when they differ.
	return strings.TrimSpace(candidate) != strings.TrimSpace(installed)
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

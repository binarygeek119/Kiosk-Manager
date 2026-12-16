package plugins

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/binarygeek119/Kiosk-Manager/sdk"
	"github.com/gorilla/websocket"
)

func Running(name string) (*InstalledPlugin, bool) {
	mu.Lock()
	defer mu.Unlock()
	p, ok := running[name]
	return p, ok
}

func ServeManifest(w http.ResponseWriter, name string) {
	p, err := manifestFor(name)
	if err != nil {
		writePluginError(w, 404, "not_found", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "manifest": p})
}

func InstalledManifest(name string) (sdk.Manifest, error) { return manifestFor(name) }

func manifestFor(name string) (sdk.Manifest, error) {
	data, err := os.ReadFile(filepath.Join(PluginDir(), name, "manifest.json"))
	if err != nil {
		return sdk.Manifest{}, err
	}
	var manifest sdk.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func ProxyRoute(w http.ResponseWriter, r *http.Request, name, op string) {
	p, ok := Running(name)
	if !ok {
		if err := StartPlugin(name); err != nil {
			writePluginError(w, 502, "plugin_unavailable", err.Error())
			return
		}
		p, ok = Running(name)
	}
	if !ok || p == nil {
		writePluginError(w, 502, "plugin_unavailable", "plugin is not running")
		return
	}
	manifest := p.Manifest
	route, found := findRoute(&manifest, op)
	if !found {
		writePluginError(w, 404, "unknown_operation", "operation is not declared", nil)
		return
	}
	if strings.ToUpper(route.Method) != r.Method {
		writePluginError(w, 405, "method_not_allowed", "operation method does not match", nil)
		return
	}
	target := fmt.Sprintf("http://127.0.0.1:%d/%s", p.Port, strings.TrimPrefix(op, "/"))
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	request, _ := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
	request.Header = r.Header.Clone()
	request.Header.Set("kiosk-token", p.Token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		writePluginError(w, 502, "plugin_request_failed", err.Error(), nil)
		return
	}
	defer response.Body.Close()
	if response.Header.Get("kiosk-token") != p.Token {
		writePluginError(w, 502, "invalid_plugin_token", "plugin response token was invalid", nil)
		return
	}
	for key, values := range response.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	io.Copy(w, response.Body)
}

func findRoute(manifest *sdk.Manifest, op string) (sdk.Route, bool) {
	if manifest.API == nil {
		return sdk.Route{}, false
	}
	for _, route := range manifest.API.Routes {
		if route.Op == op {
			if route.Method == "" {
				route.Method = http.MethodPost
			}
			return route, true
		}
	}
	return sdk.Route{}, false
}

func ProxyEvents(w http.ResponseWriter, r *http.Request, name string) {
	p, ok := Running(name)
	if !ok {
		if err := StartPlugin(name); err != nil {
			writePluginError(w, 502, "plugin_unavailable", err.Error())
			return
		}
		p, ok = Running(name)
	}
	if !ok || p == nil {
		writePluginError(w, 502, "plugin_unavailable", "plugin is not running")
		return
	}
	client, response, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/events", p.Port), http.Header{"kiosk-token": []string{p.Token}})
	if response != nil && response.Header.Get("kiosk-token") != p.Token {
		if response.Body != nil {
			response.Body.Close()
		}
		writePluginError(w, 502, "invalid_plugin_token", "plugin events token was invalid", nil)
		return
	}
	if err != nil {
		writePluginError(w, 502, "events_unavailable", err.Error())
		return
	}
	defer client.Close()
	server, err := (&websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer server.Close()
	done := make(chan struct{}, 2)
	bridge := func(dst, src *websocket.Conn) {
		for {
			kind, message, err := src.ReadMessage()
			if err != nil {
				break
			}
			if dst.WriteMessage(kind, message) != nil {
				break
			}
		}
		done <- struct{}{}
	}
	go bridge(server, client)
	go bridge(client, server)
	<-done
}

func ServeStatic(w http.ResponseWriter, r *http.Request, name, pathValue string) {
	manifest, err := manifestFor(name)
	if err != nil {
		writePluginError(w, 404, "not_found", err.Error())
		return
	}
	parts := strings.SplitN(strings.TrimPrefix(pathValue, "/"), "/", 2)
	if len(parts) == 0 {
		writePluginError(w, 404, "not_found", "static file not found")
		return
	}
	root, ok := manifest.Files[parts[0]]
	if !ok {
		writePluginError(w, 404, "not_found", "static mapping not found")
		return
	}
	relative := ""
	if len(parts) > 1 {
		relative = parts[1]
	}
	candidate := filepath.Join(root, filepath.Clean(relative))
	if !strings.HasPrefix(candidate, filepath.Clean(root)+string(os.PathSeparator)) && candidate != filepath.Clean(root) {
		writePluginError(w, 400, "invalid_path", "invalid static path")
		return
	}
	http.ServeFile(w, r, candidate)
}

func writePluginError(w http.ResponseWriter, status int, code, message string, detail ...any) {
	var d any
	if len(detail) > 0 {
		d = detail[0]
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(sdk.ErrorEnvelope{OK: false, Error: &sdk.ErrorBody{Code: code, Msg: message, Detail: d}})
}

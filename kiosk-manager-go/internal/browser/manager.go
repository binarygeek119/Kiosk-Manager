package browser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Display struct {
	Slot     int
	URL      string
	Output   string
	Rotation string
	Mode     string
}
type process struct {
	cmd       *exec.Cmd
	url       string
	debugPort int
}

var mu sync.Mutex
var processes = map[int]*process{}

func browserBinary() string {
	if v := os.Getenv("KIOSK_BROWSER_APP"); v != "" {
		return v
	}
	for _, candidate := range []string{"/opt/kiosk-manager/browser/kiosk-browser", "/usr/local/bin/kiosk-browser"} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if v := os.Getenv("KIOSK_BROWSER"); v != "" {
		return v
	}
	for _, candidate := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(candidate); err == nil {
			return p
		}
	}
	return ""
}

func Stop(slot int) { mu.Lock(); defer mu.Unlock(); stopLocked(slot) }
func stopLocked(slot int) {
	if p := processes[slot]; p != nil && p.cmd.Process != nil {
		p.cmd.Process.Kill()
		delete(processes, slot)
	}
}
func StopAll() {
	mu.Lock()
	defer mu.Unlock()
	for slot := range processes {
		stopLocked(slot)
	}
}

func Start(d Display) error {
	if os.Getenv("KIOSK_HEADLESS") == "1" {
		return fmt.Errorf("browser displays require a graphical X11 session; server is running headless")
	}
	bin := browserBinary()
	if bin == "" {
		return fmt.Errorf("Chrome or Chromium is not installed")
	}
	mu.Lock()
	stopLocked(d.Slot)
	mu.Unlock()
	profile := filepath.Join(os.TempDir(), "kiosk-manager", "browser", strconv.Itoa(d.Slot))
	os.MkdirAll(profile, 0700)
	port := 9222 + d.Slot
	args := []string{"--kiosk", "--start-fullscreen", "--no-first-run", "--disable-session-crashed-bubble", "--disable-infobars", "--noerrdialogs", "--remote-debugging-port=" + strconv.Itoa(port), "--user-data-dir=" + profile, "--app=" + d.URL}
	if strings.Contains(filepath.Base(bin), "kiosk-browser") {
		args = []string{"--url=" + d.URL, "--slot=" + strconv.Itoa(d.Slot), "--output=" + d.Output, "--rotation=" + d.Rotation, "--remote-debugging-port=" + strconv.Itoa(port), "--user-data-dir=" + profile}
	}
	if os.Geteuid() == 0 {
		args = append(args, "--no-sandbox", "--disable-setuid-sandbox")
	}
	cmd := exec.Command(bin, args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	display := os.Getenv("DISPLAY")
	if display == "" {
		display = ":0"
	}
	cmd.Env = append(os.Environ(), "DISPLAY="+display)
	if auth := findXAuthority(); auth != "" {
		cmd.Env = append(cmd.Env, "XAUTHORITY="+auth)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", bin, err)
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	select {
	case err := <-waitCh:
		message := strings.TrimSpace(output.String())
		if message != "" {
			return fmt.Errorf("%s: %s", err, message)
		}
		return err
	case <-time.After(750 * time.Millisecond):
	}
	mu.Lock()
	processes[d.Slot] = &process{cmd: cmd, url: d.URL, debugPort: port}
	mu.Unlock()
	go func() {
		<-waitCh
		mu.Lock()
		if p := processes[d.Slot]; p != nil && p.cmd == cmd {
			delete(processes, d.Slot)
		}
		mu.Unlock()
	}()
	go watch(d.Slot)
	return nil
}

func findXAuthority() string {
	for _, candidate := range []string{os.Getenv("KIOSK_XAUTHORITY"), os.Getenv("XAUTHORITY")} {
		if candidate != "" {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	if candidates, _ := filepath.Glob("/run/user/*/xauth_*"); len(candidates) > 0 {
		return candidates[0]
	}
	if candidates, _ := filepath.Glob("/home/*/.Xauthority"); len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func watch(slot int) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		mu.Lock()
		p := processes[slot]
		if p == nil {
			mu.Unlock()
			return
		}
		url, port := p.url, p.debugPort
		mu.Unlock()
		resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json")
		crashed := false
		if err != nil {
			crashed = true
		} else {
			var tabs []struct {
				URL string `json:"url"`
			}
			json.NewDecoder(resp.Body).Decode(&tabs)
			resp.Body.Close()
			for _, tab := range tabs {
				if strings.HasPrefix(tab.URL, "chrome-error://") {
					crashed = true
				}
			}
		}
		if crashed {
			reload(port, url)
		}
	}
}

func reload(port int, url string) {
	resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/list")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var tabs []struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if json.NewDecoder(resp.Body).Decode(&tabs) != nil || len(tabs) == 0 {
		return
	}
	// Navigating through CDP requires a websocket dependency; relaunching is safer for a crashed kiosk tab.
	mu.Lock()
	defer mu.Unlock()
	for slot, p := range processes {
		if p.debugPort == port {
			stopLocked(slot)
			go func() { time.Sleep(time.Second); Start(Display{Slot: slot, URL: url}) }()
			return
		}
	}
}

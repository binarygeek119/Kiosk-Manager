package displays

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Output struct {
	Name    string   `json:"name"`
	Primary bool     `json:"primary"`
	Modes   []string `json:"modes"`
}

type LayoutItem struct {
	Output   string
	Mode     string
	Rotation string
	Position string
}

func PositionOptions(screenCount int) []string {
	if screenCount <= 1 {
		return []string{"center"}
	}
	options := make([]string, 0, screenCount)
	for i := screenCount / 2; i >= 1; i-- {
		options = append(options, "left "+strconv.Itoa(i))
	}
	if screenCount%2 == 1 {
		options = append(options, "center")
	}
	for i := 1; i <= screenCount/2; i++ {
		options = append(options, "right "+strconv.Itoa(i))
	}
	return options
}

func DefaultPosition(index, screenCount int) string {
	if screenCount <= 1 {
		return "center"
	}
	if screenCount%2 == 1 && index == screenCount/2 {
		return "center"
	}
	if index < screenCount/2 {
		return "left " + strconv.Itoa(screenCount/2-index)
	}
	return "right " + strconv.Itoa(index-screenCount/2+1)
}

func x11Environment(home string) []string {
	env := os.Environ()
	display := os.Getenv("DISPLAY")
	if display == "" {
		display = ":0"
	}
	auth := os.Getenv("KIOSK_XAUTHORITY")
	if auth == "" || !fileExists(auth) {
		if candidate := os.Getenv("XAUTHORITY"); fileExists(candidate) {
			auth = candidate
		}
	}
	if auth == "" || !fileExists(auth) {
		candidates, _ := filepath.Glob("/run/user/*/xauth_*")
		if len(candidates) > 0 {
			auth = candidates[0]
		}
	}
	if auth == "" || !fileExists(auth) {
		candidates, _ := filepath.Glob("/home/*/.Xauthority")
		if len(candidates) > 0 {
			auth = candidates[0]
		}
	}
	if auth == "" {
		auth = filepath.Join(home, ".Xauthority")
	}
	return append(env, "DISPLAY="+display, "XAUTHORITY="+auth)
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func Detect() ([]Output, error) {
	if os.Getenv("KIOSK_HEADLESS") == "1" {
		return []Output{}, nil
	}
	home := "/home/kiosk"
	if v := os.Getenv("KIOSK_HOME"); v != "" {
		home = v
	}
	env := x11Environment(home)
	cmd := exec.Command("xrandr", "--query")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var outputs []Output
	current := ""
	modeSet := map[string]map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && parts[1] == "connected" {
				current = parts[0]
				primary := false
				for _, p := range parts {
					if p == "primary" {
						primary = true
					}
				}
				outputs = append(outputs, Output{Name: current, Primary: primary, Modes: []string{}})
				modeSet[current] = map[string]bool{}
			} else {
				current = ""
			}
			continue
		}
		if current == "" {
			continue
		}
		// mode line
		fields := strings.Fields(line)
		if len(fields) > 0 {
			mode := fields[0]
			if strings.Contains(mode, "x") {
				if !modeSet[current][mode] {
					modeSet[current][mode] = true
					for i := range outputs {
						if outputs[i].Name == current {
							outputs[i].Modes = append(outputs[i].Modes, mode)
						}
					}
				}
			}
		}
	}
	return outputs, nil
}

func ToJSON(outputs []Output) string {
	b, _ := json.Marshal(map[string]any{"ok": true, "outputs": outputs})
	return string(b)
}

func Apply(output, mode, rotation, pos string) error {
	args := []string{"--output", output}
	if mode != "" && mode != "auto" {
		args = append(args, "--mode", mode)
	}
	if rotation != "" && rotation != "normal" {
		args = append(args, "--rotate", rotation)
	}
	if pos != "" && pos != "auto" {
		args = append(args, "--pos", pos)
	}
	cmd := exec.Command("xrandr", args...)
	var commandOutput bytes.Buffer
	cmd.Stdout = &commandOutput
	cmd.Stderr = &commandOutput
	home := "/home/kiosk"
	if v := os.Getenv("KIOSK_HOME"); v != "" {
		home = v
	}
	cmd.Env = x11Environment(home)
	if err := cmd.Run(); err != nil {
		if message := strings.TrimSpace(commandOutput.String()); message != "" {
			return fmt.Errorf("xrandr: %s", message)
		}
		return err
	}
	return nil
}

func ApplyLayout(items []LayoutItem) error {
	if os.Getenv("KIOSK_HEADLESS") == "1" {
		return fmt.Errorf("screen layout requires a graphical X11 session; server is running headless")
	}
	if len(items) == 0 {
		return nil
	}
	widths := make([]int, len(items))
	for i, item := range items {
		mode := item.Mode
		if mode == "auto" || mode == "" {
			mode = "1920x1080"
		}
		parts := strings.SplitN(mode, "x", 2)
		if len(parts) == 2 {
			widths[i], _ = strconv.Atoi(parts[0])
		}
		if widths[i] <= 0 {
			widths[i] = 1024
		}
	}
	args := []string{}
	hasCenter := false
	leftTotal := 0
	for j, other := range items {
		otherPos := strings.Fields(strings.ToLower(other.Position))
		if len(otherPos) > 0 && otherPos[0] == "center" {
			hasCenter = true
		}
		if len(otherPos) > 1 && otherPos[0] == "left" {
			leftTotal += widths[j]
		}
	}
	for _, item := range items {
		pos := strings.Fields(strings.ToLower(item.Position))
		if len(pos) == 0 {
			pos = []string{"center"}
		}
		x := 0
		switch pos[0] {
		case "left":
			count := 1
			if len(pos) > 1 {
				count, _ = strconv.Atoi(pos[1])
			}
			for j, other := range items {
				otherPos := strings.Fields(strings.ToLower(other.Position))
				if hasCenter && len(otherPos) > 0 && otherPos[0] == "center" {
					x -= widths[j]
				}
				if len(otherPos) > 1 && otherPos[0] == "left" {
					otherCount, _ := strconv.Atoi(otherPos[1])
					if otherCount < count {
						x -= widths[j]
					}
				}
			}
		case "right":
			count := 1
			if len(pos) > 1 {
				count, _ = strconv.Atoi(pos[1])
			}
			if !hasCenter {
				x = leftTotal
			}
			for j, other := range items {
				otherPos := strings.Fields(strings.ToLower(other.Position))
				if hasCenter && len(otherPos) > 0 && otherPos[0] == "center" {
					x += widths[j]
				}
				if len(otherPos) > 1 && otherPos[0] == "right" {
					otherCount, _ := strconv.Atoi(otherPos[1])
					if otherCount < count {
						x += widths[j]
					}
				}
			}
		default:
			x = 0
		}
		args = append(args, "--output", item.Output)
		if item.Mode != "" && item.Mode != "auto" {
			args = append(args, "--mode", item.Mode)
		}
		if item.Rotation != "" && item.Rotation != "normal" {
			args = append(args, "--rotate", item.Rotation)
		}
		args = append(args, "--pos", strconv.Itoa(x)+"x0")
	}
	cmd := exec.Command("xrandr", args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	home := "/home/kiosk"
	if v := os.Getenv("KIOSK_HOME"); v != "" {
		home = v
	}
	cmd.Env = x11Environment(home)
	if err := cmd.Run(); err != nil {
		if fallbackErr := applyWaylandLayout(items, widths); fallbackErr == nil {
			return nil
		}
		if fallbackErr := applyKScreenLayout(items, widths); fallbackErr == nil {
			return nil
		}
		if message := strings.TrimSpace(output.String()); message != "" {
			return fmt.Errorf("xrandr: %s (KDE Wayland fallback unavailable; install kscreen or use an X11 session)", message)
		}
		return err
	}
	return nil
}

func applyKScreenLayout(items []LayoutItem, widths []int) error {
	path, err := exec.LookPath("kscreen-doctor")
	if err != nil {
		return err
	}
	args := []string{}
	x := 0
	for i, item := range items {
		rotation := map[string]string{"normal": "none", "left": "left", "right": "right", "inverted": "inverted"}[strings.ToLower(item.Rotation)]
		if rotation == "" {
			rotation = "none"
		}
		args = append(args, "output."+item.Output+".rotation."+rotation, "output."+item.Output+".pos."+strconv.Itoa(x)+",0")
		if item.Mode != "" && item.Mode != "auto" {
			args = append(args, "output."+item.Output+".mode."+item.Mode)
		}
		x += widths[i]
	}
	cmd := exec.Command(path, args...)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	cmd.Env = kdeSessionEnvironment()
	if err := cmd.Run(); err != nil {
		if message := strings.TrimSpace(output.String()); message != "" {
			return fmt.Errorf("kscreen-doctor: %s", message)
		}
		return err
	}
	return nil
}

func kdeSessionEnvironment() []string {
	env := os.Environ()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		return env
	}
	if buses, _ := filepath.Glob("/run/user/*/bus"); len(buses) > 0 {
		bus := buses[0]
		runtimeDir := filepath.Dir(bus)
		env = append(env, "XDG_RUNTIME_DIR="+runtimeDir, "DBUS_SESSION_BUS_ADDRESS=unix:path="+bus)
	}
	return env
}

func applyWaylandLayout(items []LayoutItem, widths []int) error {
	path, err := exec.LookPath("wlr-randr")
	if err != nil {
		return err
	}
	args := []string{}
	for i, item := range items {
		args = append(args, "--output", item.Output)
		if item.Mode != "" && item.Mode != "auto" {
			args = append(args, "--mode", item.Mode)
		}
		transform := map[string]string{"normal": "normal", "left": "90", "right": "270", "inverted": "180"}[strings.ToLower(item.Rotation)]
		if transform == "" {
			transform = "normal"
		}
		args = append(args, "--transform", transform)
		// wlr-randr accepts a comma-separated position. Preserve the same
		// horizontal layout calculated for the X11 backend.
		x := 0
		for j := 0; j < i; j++ {
			x += widths[j]
		}
		args = append(args, "--pos", strconv.Itoa(x)+",0")
	}
	cmd := exec.Command(path, args...)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		if message := strings.TrimSpace(output.String()); message != "" {
			return fmt.Errorf("wlr-randr: %s", message)
		}
		return err
	}
	return nil
}

package displays

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Output struct {
	Name    string   `json:"name"`
	Primary bool     `json:"primary"`
	Modes   []string `json:"modes"`
}

func Detect() ([]Output, error) {
	home := "/home/kiosk"
	if v := os.Getenv("KIOSK_HOME"); v != "" {
		home = v
	}
	env := os.Environ()
	env = append(env, "DISPLAY=:0", "XAUTHORITY="+filepath.Join(home, ".Xauthority"))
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
	env := os.Environ()
	home := "/home/kiosk"
	if v := os.Getenv("KIOSK_HOME"); v != "" {
		home = v
	}
	cmd.Env = append(env, "DISPLAY=:0", "XAUTHORITY="+filepath.Join(home, ".Xauthority"))
	return cmd.Run()
}

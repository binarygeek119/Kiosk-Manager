package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"os/exec"
	usr "os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	maxSlots     = 24
	webUIVersion = "v1.3.1"
)

var rotOK = map[string]bool{"normal": true, "left": true, "right": true, "inverted": true}

type display struct {
	URL      string `json:"url"`
	Rotation string `json:"rotation"`
	Mode     string `json:"mode"`
}

type kioskConfig struct {
	OutputList      string    `json:"output_list"`
	Mode            string    `json:"mode"`
	ScreenWidth     string    `json:"screen_width"`
	ScreenHeight    string    `json:"screen_height"`
	ChromeBin       string    `json:"chrome_bin"`
	StartupDelaySec string    `json:"startup_delay_sec"`
	Displays        []display `json:"displays"`
}

func defaultConfig() kioskConfig {
	return kioskConfig{
		OutputList:      "auto",
		Mode:            "auto",
		ScreenWidth:     "1024",
		ScreenHeight:    "768",
		ChromeBin:       "/usr/bin/google-chrome-stable",
		StartupDelaySec: "0",
		Displays: []display{
			{URL: "http://127.0.0.1:9877", Rotation: "normal", Mode: ""},
			{URL: "http://127.0.0.1:9876", Rotation: "normal", Mode: ""},
		},
	}
}

func kioskPaths() (string, string, string) {
	user := os.Getenv("KIOSK_USER")
	if user == "" {
		user = "kiosk"
	}
	home := "/home/" + user
	return user, home, filepath.Join(home, ".config", "kiosk.json")
}

func loadRaw(path string) map[string]any {
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if json.Unmarshal(data, &out) != nil || out == nil {
		return map[string]any{}
	}
	return out
}

func canonicalKeys(raw map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range raw {
		out[k] = v
	}
	upl := map[string]string{
		"OUTPUT_LIST": "output_list",
		"MODE":        "mode",
		"SCREEN_WIDTH":  "screen_width",
		"SCREEN_HEIGHT": "screen_height",
		"CHROME_BIN":    "chrome_bin",
	}
	for a, b := range upl {
		if v, ok := out[a]; ok {
			if _, exists := out[b]; !exists {
				out[b] = v
			}
			delete(out, a)
		}
	}
	if v, ok := out["docker_startup_delay_sec"]; ok {
		if _, exists := out["startup_delay_sec"]; !exists {
			out["startup_delay_sec"] = v
		}
		delete(out, "docker_startup_delay_sec")
	}
	return out
}

func mergeConfig(raw map[string]any) kioskConfig {
	raw = canonicalKeys(raw)
	base := defaultConfig()
	for k, v := range raw {
		if k == "displays" {
			continue
		}
		switch k {
		case "output_list":
			if s, ok := v.(string); ok {
				base.OutputList = s
			}
		case "mode":
			if s, ok := v.(string); ok {
				base.Mode = s
			}
		case "screen_width":
			if s, ok := v.(string); ok {
				base.ScreenWidth = s
			}
		case "screen_height":
			if s, ok := v.(string); ok {
				base.ScreenHeight = s
			}
		case "chrome_bin":
			if s, ok := v.(string); ok {
				base.ChromeBin = s
			}
		case "startup_delay_sec":
			if s, ok := v.(string); ok {
				base.StartupDelaySec = s
			} else if f, ok := v.(float64); ok {
				base.StartupDelaySec = strconv.Itoa(int(f))
			}
		}
	}
	if disp, ok := raw["displays"].([]any); ok && len(disp) > 0 {
		out := make([]display, 0, len(disp))
		for _, d := range disp {
			if m, ok := d.(map[string]any); ok {
				dd := display{}
				if v, ok := m["url"].(string); ok {
					dd.URL = v
				}
				if v, ok := m["rotation"].(string); ok {
					dd.Rotation = v
				}
				if v, ok := m["mode"].(string); ok {
					dd.Mode = v
				}
				out = append(out, dd)
			}
		}
		if len(out) > 0 {
			base.Displays = out
		}
	}
	return base
}

func formEnvMap(cfg kioskConfig) map[string]string {
	return map[string]string{
		"OUTPUT_LIST":      cfg.OutputList,
		"MODE":             cfg.Mode,
		"SCREEN_WIDTH":     cfg.ScreenWidth,
		"SCREEN_HEIGHT":    cfg.ScreenHeight,
		"CHROME_BIN":       cfg.ChromeBin,
		"STARTUP_DELAY_SEC": cfg.StartupDelaySec,
	}
}

func loadSlots(cfg kioskConfig) [][4]string {
	disp := cfg.Displays
	rows := make([][4]string, 0, maxSlots)
	for i := 1; i <= maxSlots; i++ {
		slot := fmt.Sprintf("%02d", i)
		u, r, m := "", "normal", ""
		if i-1 < len(disp) {
			u = strings.TrimSpace(disp[i-1].URL)
			r = strings.TrimSpace(strings.ToLower(disp[i-1].Rotation))
			if r == "" {
				r = "normal"
			}
			if !rotOK[r] {
				r = "normal"
			}
			m = strings.TrimSpace(disp[i-1].Mode)
		}
		rows = append(rows, [4]string{slot, u, r, m})
	}
	return rows
}

func writeConfig(path string, cfg kioskConfig) error {
	os.MkdirAll(filepath.Dir(path), 0700)
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(cfg); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return os.Rename(tmp, path)
}

func runCmd(name string, args ...string) {
	exec.Command(name, args...).Run()
}

func triggerReload(user, home string) {
	for _, pat := range []string{"google-chrome", "chromium", "chromium-browser"} {
		exec.Command("pkill", "-f", pat).Run()
	}
	autostart := filepath.Join(home, ".config", "openbox", "autostart")
	cmd := fmt.Sprintf("sleep 4; if ! pgrep -f \"google-chrome|chromium|chromium-browser\" >/dev/null 2>&1; then nohup \"%s\" >/dev/null 2>&1 & fi", autostart)
	exec.Command("/bin/bash", "-lc", cmd).Start()
}

func fixLayout(user, home string) {
	triggerReload(user, home)
	autostart := filepath.Join(home, ".config", "openbox", "autostart")
	cmd := "sleep 8; " +
		"mapfile -t geoms < <(xrandr --query 2>/dev/null | awk '/ connected/ {for(i=1;i<=NF;i++) if($i ~ /^[0-9]+x[0-9]+\\+[0-9]+\\+[0-9]+$/){print $i; break}}'); " +
		"outputs=${#geoms[@]}; " +
		"wins=$(pgrep -fc 'google-chrome|chromium|chromium-browser'); " +
		fmt.Sprintf("if [ \"$wins\" -lt \"$outputs\" ]; then nohup \"%s\" >/dev/null 2>&1 & sleep 4; fi; ", autostart) +
		"command -v wmctrl >/dev/null 2>&1 || exit 0; " +
		"mapfile -t wids < <(wmctrl -lx 2>/dev/null | awk 'tolower($3) ~ /(google-chrome|chromium)/ {print $1}'); " +
		"limit=${#wids[@]}; [ $outputs -lt $limit ] && limit=$outputs; " +
		"for ((i=0;i<limit;i++)); do " +
		"  g=${geoms[$i]}; " +
		"  w=${g%%x*}; r=${g#*x}; h=${r%%+*}; r=${r#*+}; x=${r%%+*}; y=${r#*+}; " +
		"  wmctrl -ir \"${wids[$i]}\" -e \"0,$x,$y,$w,$h\" >/dev/null 2>&1 || true; " +
		"done"
	exec.Command("/bin/bash", "-lc", cmd).Start()
}

func xrandrJSON(user, home string) string {
	env := os.Environ()
	env = append(env, "DISPLAY=:0", "XAUTHORITY="+filepath.Join(home, ".Xauthority"))
	cmd := exec.Command("xrandr", "--query")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		b, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error(), "outputs": []any{}})
		return string(b)
	}
	type output struct {
		Name     string `json:"name"`
		Primary  bool   `json:"primary"`
	}
	outputs := []output{}
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.Fields(line)
		if len(parts) >= 2 && parts[1] == "connected" {
			primary := false
			for _, p := range parts {
				if p == "primary" {
					primary = true
				}
			}
			outputs = append(outputs, output{Name: parts[0], Primary: primary})
		}
	}
	b, _ := json.Marshal(map[string]any{"ok": true, "outputs": outputs})
	return string(b)
}

func connectedOutputs(user, home string) []string {
	var data struct {
		OK      bool `json:"ok"`
		Outputs []struct {
			Name string `json:"name"`
		} `json:"outputs"`
	}
	if json.Unmarshal([]byte(xrandrJSON(user, home)), &data) != nil || !data.OK {
		return nil
	}
	names := make([]string, 0, len(data.Outputs))
	for _, o := range data.Outputs {
		names = append(names, o.Name)
	}
	return names
}

func outputModes(user, home string) map[string][]string {
	env := os.Environ()
	env = append(env, "DISPLAY=:0", "XAUTHORITY="+filepath.Join(home, ".Xauthority"))
	cmd := exec.Command("xrandr", "--query")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		return map[string][]string{}
	}
	res := map[string][]string{}
	current := ""
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && parts[1] == "connected" {
				current = parts[0]
				if _, ok := res[current]; !ok {
					res[current] = []string{}
				}
			} else {
				current = ""
			}
			continue
		}
		if current == "" {
			continue
		}
		re := regexp.MustCompile(`^\s*([0-9]+x[0-9]+)\b`)
		m := re.FindStringSubmatch(line)
		if m != nil {
			mode := m[1]
			found := false
			for _, existing := range res[current] {
				if existing == mode {
					found = true
					break
				}
			}
			if !found {
				res[current] = append(res[current], mode)
			}
		}
	}
	return res
}

func displayRowMeta(envMap map[string]string, user, home string) [][2]string {
	connected := connectedOutputs(user, home)
	ol := strings.ToLower(strings.TrimSpace(envMap["OUTPUT_LIST"]))
	if ol == "" || ol == "auto" || ol == "detect" || ol == "any" {
		// use connected
	} else {
		configured := []string{}
		for _, x := range strings.Split(envMap["OUTPUT_LIST"], ",") {
			x = strings.TrimSpace(x)
			if x != "" {
				configured = append(configured, x)
			}
		}
		allIn := true
		for _, n := range configured {
			found := false
			for _, c := range connected {
				if c == n {
					found = true
					break
				}
			}
			if !found {
				allIn = false
				break
			}
		}
		if allIn {
			connected = configured
		}
	}
	if len(connected) > maxSlots {
		connected = connected[:maxSlots]
	}
	if len(connected) == 0 {
		return [][2]string{{"Display 1 (no outputs detected yet)", ""}}
	}
	out := make([][2]string, 0, len(connected))
	for i, name := range connected {
		out = append(out, [2]string{fmt.Sprintf("Display %d — %s", i+1, name), name})
	}
	return out
}

func sel(name, current string) string {
	opts := []string{"normal", "left", "right", "inverted"}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<select name="%s">`, html.EscapeString(name)))
	for _, o := range opts {
		sel := ""
		if o == current {
			sel = " selected"
		}
		b.WriteString(fmt.Sprintf(`<option value="%s"%s>%s</option>`, html.EscapeString(o), sel, html.EscapeString(o)))
	}
	b.WriteString("</select>")
	return b.String()
}

func modeSel(name, current string, modes []string) string {
	type opt struct{ value, label string }
	options := []opt{{"", "global MODE"}, {"auto", "auto"}, {"default", "default"}}
	for _, m := range modes {
		options = append(options, opt{m, m})
	}
	has := false
	for _, o := range options {
		if o.value == current {
			has = true
			break
		}
	}
	if current != "" && !has {
		options = append(options, opt{current, current})
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<select name="%s">`, html.EscapeString(name)))
	for _, o := range options {
		sel := ""
		if o.value == current {
			sel = " selected"
		}
		b.WriteString(fmt.Sprintf(`<option value="%s"%s>%s</option>`, html.EscapeString(o.value), sel, html.EscapeString(o.label)))
	}
	b.WriteString("</select>")
	return b.String()
}

func versionKey(v string) []int {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(v, -1)
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		n, _ := strconv.Atoi(m)
		out = append(out, n)
	}
	if len(out) == 0 {
		out = []int{0}
	}
	return out
}

func versionGreater(a, b string) bool {
	ka := versionKey(a)
	kb := versionKey(b)
	n := len(ka)
	if len(kb) > n {
		n = len(kb)
	}
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(ka) {
			va = ka[i]
		}
		if i < len(kb) {
			vb = kb[i]
		}
		if va != vb {
			return va > vb
		}
	}
	return false
}

func formPage(envMap map[string]string, slots [][4]string, rowMeta [][2]string, outputModes map[string][]string, msg string) string {
	g := func(key, def string) string {
		v := envMap[key]
		if v == "" {
			v = def
		}
		return html.EscapeString(v)
	}
	var rows []string
	visible := len(slots)
	if vm := len(rowMeta); vm > 0 && vm < visible {
		visible = vm
	}
	if visible < 1 {
		visible = 1
	}
	if visible > len(slots) {
		visible = len(slots)
	}
	header := `<div class="grid hdr"><div>Monitor</div><div>Slot</div><div>URL for this display</div><div>Rotation</div><div>Resolution</div></div>`
	rows = append(rows, header)
	for j := 0; j < visible; j++ {
		slot, u, r, m := slots[j][0], slots[j][1], slots[j][2], slots[j][3]
		lab := fmt.Sprintf("Display %d", j+1)
		outName := ""
		if j < len(rowMeta) {
			lab = rowMeta[j][0]
			outName = rowMeta[j][1]
		}
		modes := outputModes[outName]
		rows = append(rows, fmt.Sprintf(
			`<div class="grid">`+
				`<div style="font-size:.82rem;line-height:1.25">%s</div>`+
				`<div class="slot">%s</div>`+
				`<div><input name="URL_%s" type="text" inputmode="url" value="%s" placeholder="https://…" title="This URL opens in the Chrome window for this monitor" autocomplete="off"/></div>`+
				`<div>%s</div>`+
				`<div>%s</div>`+
				`</div>`,
			html.EscapeString(lab), html.EscapeString(slot), html.EscapeString(slot), html.EscapeString(u),
			sel("ROT_"+slot, r), modeSel("MODE_"+slot, m, modes)))
	}
	msgHTML := ""
	if msg != "" {
		msgHTML = fmt.Sprintf(`<p style="color:#86efac">%s</p>`, html.EscapeString(msg))
	}
	body := fmt.Sprintf(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"/><meta name="viewport" content="width=device-width,initial-scale=1"/>
<title>Kiosk display config</title><style>%s</style></head><body>
<h1>Kiosk — URLs per display <span style="font-size:.8rem;color:#9ca3af;margin-left:.5rem">%s</span></h1>
<p>All settings are saved to <code>kiosk.json</code> on this machine.</p>
%s
<form method="post" action="/save">
  <div class="grid" style="margin-top:.25rem">
    <div style="grid-column:1 / span 2">
      <label>OUTPUT_LIST</label>
      <input name="OUTPUT_LIST" value="%s" autocomplete="off"/>
    </div>
  </div>
  <div class="grid" style="margin-top:1rem">
    <div><label>MODE</label><input name="MODE" value="%s" autocomplete="off"/></div>
    <div><label>CHROME_BIN</label><input name="CHROME_BIN" value="%s" autocomplete="off"/></div>
  </div>
  <div class="grid" style="margin-top:.5rem">
    <div><label>SCREEN_WIDTH</label><input name="SCREEN_WIDTH" value="%s" autocomplete="off"/></div>
    <div><label>SCREEN_HEIGHT</label><input name="SCREEN_HEIGHT" value="%s" autocomplete="off"/></div>
  </div>
  <div class="grid" style="margin-top:.5rem">
    <div><label>STARTUP_DELAY_SEC</label><input name="STARTUP_DELAY_SEC" value="%s" inputmode="numeric" autocomplete="off"/></div>
  </div>
  <h2 style="margin-top:1.5rem;font-size:1.05rem">Set URL (and rotation) for each display</h2>
  %s
  <div class="actions">
    <button type="submit">Save to kiosk.json</button>
    <button type="submit" formaction="/reload" formmethod="post" class="warn" onclick="return confirm('Reload kiosk browser pages now?');">Reload pages</button>
    <button type="submit" formaction="/fix-layout" formmethod="post" class="warn" onclick="return confirm('Fix Chrome layout now?');">Fix Chrome layout</button>
    <button type="submit" formaction="/reboot" formmethod="post" class="danger" onclick="return confirm('Reboot this kiosk now?');">Reboot system</button>
  </div>
</form>
</body></html>`,
		pageCSS, webUIVersion, msgHTML,
		g("OUTPUT_LIST", "auto"), g("MODE", "auto"), g("CHROME_BIN", "/usr/bin/google-chrome-stable"),
		g("SCREEN_WIDTH", "1024"), g("SCREEN_HEIGHT", "768"), g("STARTUP_DELAY_SEC", "0"),
		strings.Join(rows, "\n"))
	return body
}

const pageCSS = `
:root { font-family: system-ui, sans-serif; background:#111827; color:#e5e7eb; }
body { max-width: 56rem; margin: 2rem auto; padding: 0 1rem; }
h1 { font-size: 1.25rem; }
label { display:block; margin-top:.5rem; font-size:.8rem; color:#9ca3af; }
input, select { width:100%; padding:.4rem .5rem; border-radius:.35rem; border:1px solid #374151; background:#1f2937; color:#e5e7eb; }
button { margin-top:1rem; padding:.55rem 1rem; border-radius:.35rem; border:0; background:#2563eb; color:#fff; cursor:pointer; }
button.danger { background:#b91c1c; margin-left:.5rem; }
button.warn { background:#92400e; margin-left:.5rem; }
button:disabled { background:#4b5563; color:#9ca3af; cursor:not-allowed; }
.actions { display:flex; gap:.5rem; flex-wrap:wrap; align-items:center; margin-top:1rem; }
.actions form { margin:0; }
.actions button { margin-top:0; }
.grid { display:grid; grid-template-columns: minmax(10rem,1.1fr) 3rem minmax(16rem,1.6fr) 9rem minmax(10rem,1fr); gap:.5rem .75rem; align-items:end; }
.hdr { font-weight:600; color:#9ca3af; font-size:.75rem; margin-bottom:.25rem; }
.slot { font-family: ui-monospace, monospace; color:#d1d5db; padding:.35rem 0; }
@media (max-width:700px){ .grid { grid-template-columns:1fr; } }
`

func readForm(r *http.Request) map[string]string {
	r.ParseForm()
	out := map[string]string{}
	for k, v := range r.Form {
		if len(v) > 0 {
			out[k] = strings.TrimSpace(v[0])
		}
	}
	return out
}

func strToInt(s string) int {
	s = regexp.MustCompile(`[^0-9]`).ReplaceAllString(s, "")
	if s == "" {
		return 0
	}
	n, _ := strconv.Atoi(s)
	return n
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	user, home, pathJSON := kioskPaths()
	msgMap := map[string]string{
		"1": "Saved.", "2": "Reboot requested.", "5": "Pages reloaded.", "6": "Chrome layout fix started.",
	}
	ok := r.URL.Query().Get("ok")
	msg := msgMap[ok]
	raw := loadRaw(pathJSON)
	cfg := mergeConfig(raw)
	envMap := formEnvMap(cfg)
	slots := loadSlots(cfg)
	rowMeta := displayRowMeta(envMap, user, home)
	modes := outputModes(user, home)
	page := formPage(envMap, slots, rowMeta, modes, msg)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}

func handleXRandR(w http.ResponseWriter, r *http.Request) {
	user, home, _ := kioskPaths()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write([]byte(xrandrJSON(user, home)))
}

func handleReloadGet(w http.ResponseWriter, r *http.Request) {
	user, home, _ := kioskPaths()
	triggerReload(user, home)
	http.Redirect(w, r, "/?ok=5", http.StatusSeeOther)
}

func handleFixLayoutGet(w http.ResponseWriter, r *http.Request) {
	user, home, _ := kioskPaths()
	fixLayout(user, home)
	http.Redirect(w, r, "/?ok=6", http.StatusSeeOther)
}

func handleReloadPost(w http.ResponseWriter, r *http.Request) {
	user, home, _ := kioskPaths()
	triggerReload(user, home)
	http.Redirect(w, r, "/?ok=5", http.StatusSeeOther)
}

func handleFixLayoutPost(w http.ResponseWriter, r *http.Request) {
	user, home, _ := kioskPaths()
	fixLayout(user, home)
	http.Redirect(w, r, "/?ok=6", http.StatusSeeOther)
}

func handleReboot(w http.ResponseWriter, r *http.Request) {
	_, _, _ = kioskPaths()
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	cmd := []string{"/usr/bin/systemctl", "reboot"}
	if os.Geteuid() != 0 {
		cmd = append([]string{"sudo", "-n"}, cmd...)
	}
	if err := exec.Command(cmd[0], cmd[1:]...).Run(); err != nil {
		http.Redirect(w, r, "/?ok=reboot_failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?ok=2", http.StatusSeeOther)
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	user, home, pathJSON := kioskPaths()
	form := readForm(r)
	os.MkdirAll(filepath.Dir(pathJSON), 0700)

	prevRaw := loadRaw(pathJSON)
	prev := mergeConfig(prevRaw)

	displays := make([]display, 0, maxSlots)
	for i := 1; i <= maxSlots; i++ {
		slot := fmt.Sprintf("%02d", i)
		u := form["URL_"+slot]
		rot := form["ROT_"+slot]
		if rot == "" {
			rot = "normal"
		}
		if !rotOK[rot] {
			rot = "normal"
		}
		m := form["MODE_"+slot]
		displays = append(displays, display{URL: u, Rotation: rot, Mode: m})
	}
	for len(displays) > 0 && strings.TrimSpace(displays[len(displays)-1].URL) == "" {
		displays = displays[:len(displays)-1]
	}

	out := kioskConfig{
		OutputList:      form["OUTPUT_LIST"],
		Mode:            form["MODE"],
		ScreenWidth:     regexp.MustCompile(`[^0-9]`).ReplaceAllString(form["SCREEN_WIDTH"], ""),
		ScreenHeight:    regexp.MustCompile(`[^0-9]`).ReplaceAllString(form["SCREEN_HEIGHT"], ""),
		ChromeBin:       form["CHROME_BIN"],
		StartupDelaySec: regexp.MustCompile(`[^0-9]`).ReplaceAllString(form["STARTUP_DELAY_SEC"], ""),
		Displays:        displays,
	}
	if out.OutputList == "" {
		out.OutputList = "auto"
	}
	if out.Mode == "" {
		out.Mode = "auto"
	}
	if out.ScreenWidth == "" {
		out.ScreenWidth = "1024"
	}
	if out.ScreenHeight == "" {
		out.ScreenHeight = "768"
	}
	if out.ChromeBin == "" {
		out.ChromeBin = "/usr/bin/google-chrome-stable"
	}
	if out.StartupDelaySec == "" {
		out.StartupDelaySec = "0"
	}
	// preserve unknown keys
	for k, v := range prevRaw {
		_ = v
		if _, ok := map[string]bool{"output_list": true, "mode": true, "screen_width": true, "screen_height": true, "chrome_bin": true, "startup_delay_sec": true, "docker_startup_delay_sec": true, "displays": true}[k]; ok {
			continue
		}
		// ignore unknown for simplicity
	}
	_ = prev

	if err := writeConfig(pathJSON, out); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	triggerReload(user, home)
	// chown
	if pw, err := usr.Lookup(user); err == nil {
		uid, _ := strconv.Atoi(pw.Uid)
		gid, _ := strconv.Atoi(pw.Gid)
		os.Chown(pathJSON, uid, gid)
	}
	os.Chmod(pathJSON, 0600)
	http.Redirect(w, r, "/?ok=1", http.StatusSeeOther)
}

func main() {
	confPath := os.Getenv("KIOSK_WEBUI_CONF")
	if confPath == "" {
		confPath = "/etc/kiosk-webui.env"
	}
	conf := map[string]string{}
	if data, err := os.ReadFile(confPath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			v = strings.Trim(v, "\"'")
			conf[k] = v
		}
	}
	host := conf["BIND"]
	if host == "" {
		host = "127.0.0.1"
	}
	port := conf["PORT"]
	if port == "" {
		port = "8780"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			if r.Method == http.MethodGet {
				handleIndex(w, r)
				return
			}
		}
		// handle GET /reload, /fix-layout
		switch r.URL.Path {
		case "/reload":
			if r.Method == http.MethodGet {
				handleReloadGet(w, r)
				return
			}
		case "/fix-layout":
			if r.Method == http.MethodGet {
				handleFixLayoutGet(w, r)
				return
			}
		case "/api/xrandr.json":
			handleXRandR(w, r)
			return
		}
		http.NotFound(w, r)
	})
	http.HandleFunc("/reload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handleReloadPost(w, r)
		} else if r.Method == http.MethodGet {
			handleReloadGet(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	http.HandleFunc("/fix-layout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handleFixLayoutPost(w, r)
		} else if r.Method == http.MethodGet {
			handleFixLayoutGet(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	http.HandleFunc("/reboot", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handleReboot(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	http.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handleSave(w, r)
		} else {
			http.NotFound(w, r)
		}
	})
	http.HandleFunc("/api/xrandr.json", handleXRandR)

	fmt.Printf("kiosk-webui listening on http://%s:%s/\n", host, port)
	http.ListenAndServe(host+":"+port, nil)
}
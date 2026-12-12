package updates

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Distro() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ID=") {
			return strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
		}
	}
	return "unknown"
}

func SystemUpdateCount() int {
	distro := Distro()
	var cmd *exec.Cmd
	switch distro {
	case "ubuntu", "debian":
		cmd = exec.Command("bash", "-c", "apt list --upgradable 2>/dev/null | wc -l")
	case "fedora":
		cmd = exec.Command("bash", "-c", "dnf check-update -q 2>/dev/null | wc -l")
	default:
		return 0
	}
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	n := 0
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		fmt.Sscan(scanner.Text(), &n)
	}
	if n > 0 {
		n--
	}
	if n < 0 {
		n = 0
	}
	return n
}

func InstallSystemUpdates() error {
	distro := Distro()
	switch distro {
	case "ubuntu", "debian":
		if err := exec.Command("apt-get", "update").Run(); err != nil {
			return err
		}
		return exec.Command("apt-get", "upgrade", "-y").Run()
	case "fedora":
		return exec.Command("dnf", "upgrade", "-y").Run()
	default:
		return fmt.Errorf("unsupported distro")
	}
}

func SelfUpdateAvailable() bool {
	// stub: always false until release integration
	return false
}

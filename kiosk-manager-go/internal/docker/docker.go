package docker

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Container struct {
	ID     string `json:"ID"`
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	Status string `json:"Status"`
	Ports  string `json:"Ports"`
	State  string `json:"State"`
}

func Available() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func ListContainers() ([]Container, error) {
	cmd := exec.Command("docker", "ps", "-a", "--format", "{{json .}}")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var containers []Container
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var c Container
		if err := json.Unmarshal([]byte(line), &c); err == nil {
			containers = append(containers, c)
		}
	}
	return containers, nil
}

func Action(id, action string) error {
	var args []string
	switch action {
	case "start":
		args = []string{"start", id}
	case "stop":
		args = []string{"stop", id}
	case "restart":
		args = []string{"restart", id}
	case "remove":
		args = []string{"rm", "-f", id}
	default:
		return fmt.Errorf("unknown action")
	}
	_ = args
	cmd := exec.Command("docker", args...)
	return cmd.Run()
}

func ComposeUp(name, content string) error {
	dir := "/tmp/km-compose-" + name
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(dir+"/docker-compose.yml", []byte(content), 0644); err != nil {
		return err
	}
	cmd := exec.Command("docker", "compose", "-f", dir+"/docker-compose.yml", "up", "-d")
	cmd.Dir = dir
	return cmd.Run()
}

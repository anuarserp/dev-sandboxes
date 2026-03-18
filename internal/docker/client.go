package docker

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Run executes a docker command and returns combined output.
func Run(args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return output, fmt.Errorf("docker %s: %s\n%s", args[0], err, output)
	}
	return output, nil
}

// Exec runs docker exec interactively (attached to terminal).
func Exec(containerID string, command ...string) error {
	args := append([]string{"exec", "-it", containerID}, command...)
	cmd := exec.Command("docker", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ContainerStatus returns the status of a container (e.g. "running", "exited").
func ContainerStatus(containerID string) string {
	out, err := Run("inspect", "-f", "{{.State.Status}}", containerID)
	if err != nil {
		return "unknown"
	}
	return out
}

// CreateVolume creates a named Docker volume.
func CreateVolume(name string) error {
	_, err := Run("volume", "create", name)
	return err
}

// RemoveVolume removes a named Docker volume.
func RemoveVolume(name string) error {
	_, err := Run("volume", "rm", name)
	return err
}

// CreateContainer creates and starts a container with the given options.
func CreateContainer(name, image, volumeName string, envVars map[string]string) (string, error) {
	args := []string{
		"run", "-d",
		"--name", name,
		"--hostname", name,
		"-v", volumeName + ":/workspace",
	}

	for k, v := range envVars {
		args = append(args, "-e", k+"="+v)
	}

	args = append(args, image)

	id, err := Run(args...)
	if err != nil {
		return "", err
	}
	// Return just the first 12 chars of container ID
	if len(id) > 12 {
		id = id[:12]
	}
	return id, nil
}

// ExecInContainer runs a command inside a running container (non-interactive).
func ExecInContainer(containerID string, command ...string) (string, error) {
	args := append([]string{"exec", containerID}, command...)
	return Run(args...)
}

// StopContainer stops a container.
func StopContainer(containerID string) error {
	_, err := Run("stop", containerID)
	return err
}

// StartContainer starts a stopped container.
func StartContainer(containerID string) error {
	_, err := Run("start", containerID)
	return err
}

// RemoveContainer stops and removes a container.
func RemoveContainer(containerID string) error {
	// Try to stop first, ignore error if already stopped
	Run("stop", containerID)
	_, err := Run("rm", containerID)
	return err
}

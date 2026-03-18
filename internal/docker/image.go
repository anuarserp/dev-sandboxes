package docker

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/anuarserp/devcontainer/internal/dockerfile"
)

const ImageName = "devcontainer-base:latest"

// ImageExists checks if the base image already exists.
func ImageExists() bool {
	out, err := Run("images", "-q", ImageName)
	return err == nil && strings.TrimSpace(out) != ""
}

// BuildImage builds the base image from the embedded Dockerfile.
func BuildImage() error {
	// Write Dockerfile to temp file
	tmp, err := os.CreateTemp("", "devcontainer-Dockerfile-*")
	if err != nil {
		return fmt.Errorf("creating temp Dockerfile: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(dockerfile.Content); err != nil {
		tmp.Close()
		return fmt.Errorf("writing Dockerfile: %w", err)
	}
	tmp.Close()

	fmt.Println("Building base image (this may take a few minutes)...")
	cmd := exec.Command("docker", "build", "-t", ImageName, "-f", tmp.Name(), ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building image: %w", err)
	}
	return nil
}

// EnsureImage builds the image if it doesn't exist yet.
func EnsureImage() error {
	if ImageExists() {
		return nil
	}
	return BuildImage()
}

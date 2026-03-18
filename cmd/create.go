package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/anuarserp/devcontainer/internal/config"
	"github.com/anuarserp/devcontainer/internal/docker"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(createCmd)
}

var createCmd = &cobra.Command{
	Use:   "create <name> <repo> [repos...]",
	Short: "Create a new dev container and clone repos",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		repos := args[1:]
		volumeName := name + "-workspace"

		// 1. Ensure base image
		fmt.Println("Ensuring base image...")
		if err := docker.EnsureImage(); err != nil {
			return fmt.Errorf("image build failed: %w", err)
		}

		// 2. Load env vars
		envVars, err := config.LoadEnv()
		if err != nil {
			return fmt.Errorf("loading env: %w", err)
		}

		// 3. Create named volume
		fmt.Printf("Creating volume %s...\n", volumeName)
		if err := docker.CreateVolume(volumeName); err != nil {
			return fmt.Errorf("creating volume: %w", err)
		}

		// 4. Create and start container
		fmt.Printf("Creating container %s...\n", name)
		containerID, err := docker.CreateContainer(name, docker.ImageName, volumeName, envVars)
		if err != nil {
			return fmt.Errorf("creating container: %w", err)
		}
		fmt.Printf("Container started: %s\n", containerID)

		// 5. Clone repos
		for _, repo := range repos {
			fmt.Printf("Cloning %s...\n", repo)
			if err := cloneRepo(containerID, repo); err != nil {
				fmt.Printf("Warning: failed to clone %s: %v\n", repo, err)
			}
		}

		// 6. Register in registry
		reg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading registry: %w", err)
		}

		entry := config.ContainerEntry{
			Name:        name,
			ContainerID: containerID,
			VolumeName:  volumeName,
			Repos:       repos,
			CreatedAt:   time.Now(),
		}
		if err := reg.Add(entry); err != nil {
			return err
		}

		fmt.Printf("\nContainer %q ready. Use `devcontainer enter %s` to start working.\n", name, name)
		return nil
	},
}

func cloneRepo(containerID, repo string) error {
	// Try gh repo clone first (uses GH_TOKEN)
	_, err := docker.ExecInContainer(containerID, "gh", "repo", "clone", repo, "/workspace/"+repoName(repo))
	if err != nil {
		// Fallback: if it looks like a full URL, use git clone
		if strings.HasPrefix(repo, "https://") || strings.HasPrefix(repo, "git@") {
			_, err = docker.ExecInContainer(containerID, "git", "clone", repo, "/workspace/"+repoName(repo))
		}
	}
	return err
}

func repoName(repo string) string {
	// Extract repo name from URL or owner/repo format
	repo = strings.TrimSuffix(repo, ".git")
	parts := strings.Split(repo, "/")
	return parts[len(parts)-1]
}

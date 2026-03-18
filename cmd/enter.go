package cmd

import (
	"fmt"

	"github.com/anuarserp/devcontainer/internal/config"
	"github.com/anuarserp/devcontainer/internal/docker"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(enterCmd)
}

var enterCmd = &cobra.Command{
	Use:   "enter <name>",
	Short: "Enter a running dev container",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		reg, err := config.Load()
		if err != nil {
			return err
		}

		entry, err := reg.Find(name)
		if err != nil {
			return err
		}

		status := docker.ContainerStatus(entry.ContainerID)
		if status != "running" {
			return fmt.Errorf("container %q is %s (use `devcontainer start %s` first)", name, status, name)
		}

		return docker.Exec(entry.ContainerID, "/bin/bash")
	},
}

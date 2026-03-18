package cmd

import (
	"fmt"

	"github.com/anuarserp/devcontainer/internal/config"
	"github.com/anuarserp/devcontainer/internal/docker"
	"github.com/spf13/cobra"
)

var rmVolumes bool

func init() {
	rmCmd.Flags().BoolVar(&rmVolumes, "volumes", false, "Also remove the workspace volume")
	rootCmd.AddCommand(rmCmd)
}

var rmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Remove a dev container",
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

		// Remove container
		fmt.Printf("Removing container %q...\n", name)
		if err := docker.RemoveContainer(entry.ContainerID); err != nil {
			return fmt.Errorf("removing container: %w", err)
		}

		// Optionally remove volume
		if rmVolumes {
			fmt.Printf("Removing volume %s...\n", entry.VolumeName)
			if err := docker.RemoveVolume(entry.VolumeName); err != nil {
				return fmt.Errorf("removing volume: %w", err)
			}
		}

		// Remove from registry
		if err := reg.Remove(name); err != nil {
			return err
		}

		fmt.Printf("Container %q removed.\n", name)
		return nil
	},
}

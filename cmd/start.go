package cmd

import (
	"fmt"

	"github.com/anuarserp/devcontainer/internal/config"
	"github.com/anuarserp/devcontainer/internal/docker"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(startCmd)
}

var startCmd = &cobra.Command{
	Use:   "start <name>",
	Short: "Start a stopped dev container",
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

		if err := docker.StartContainer(entry.ContainerID); err != nil {
			return err
		}

		fmt.Printf("Container %q started.\n", name)
		return nil
	},
}

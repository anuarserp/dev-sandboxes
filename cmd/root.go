package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devcontainer",
	Short: "Manage isolated dev containers for Claude Code",
}

func Execute() error {
	return rootCmd.Execute()
}

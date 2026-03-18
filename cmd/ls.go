package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/anuarserp/devcontainer/internal/config"
	"github.com/anuarserp/devcontainer/internal/docker"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(lsCmd)
}

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List all dev containers",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		reg, err := config.Load()
		if err != nil {
			return err
		}

		if len(reg.Containers) == 0 {
			fmt.Println("No containers found.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tSTATUS\tCONTAINER ID\tVOLUME\tCREATED")
		for _, c := range reg.Containers {
			status := docker.ContainerStatus(c.ContainerID)
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				c.Name,
				status,
				c.ContainerID,
				c.VolumeName,
				c.CreatedAt.Format("2006-01-02 15:04"),
			)
		}
		return w.Flush()
	},
}

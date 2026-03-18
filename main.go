package main

import (
	"os"

	"github.com/anuarserp/devcontainer/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

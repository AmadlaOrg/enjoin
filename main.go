package main

import (
	"fmt"
	"os"

	"github.com/AmadlaOrg/enjoin/cmd"
	"github.com/spf13/cobra"
)

const (
	appName = "enjoin"
	version = "1.0.0"
)

var rootCmd = &cobra.Command{
	Use:     appName,
	Short:   "System state configuration CLI with enjoin-* plugins",
	Version: version,
}

func init() {
	rootCmd.AddCommand(cmd.ApplyCmd)
	rootCmd.AddCommand(cmd.ValidateCmd)
	rootCmd.AddCommand(cmd.PluginsCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

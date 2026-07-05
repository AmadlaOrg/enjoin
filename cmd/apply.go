package cmd

import (
	"fmt"
	"os"

	"github.com/AmadlaOrg/enjoin/plugin"
	"github.com/spf13/cobra"
)

var (
	applyFrom     string
	applyFilePath string

	applyPluginNew = plugin.New

	// ApplyCmd applies system state configuration via an enjoin plugin.
	ApplyCmd = &cobra.Command{
		Use:   "apply",
		Short: "Apply system state configuration using an enjoin plugin",
		Long:  "Applies system state by delegating to the specified enjoin-* plugin (--from flag).",
		RunE:  runApply,
	}
)

func init() {
	ApplyCmd.Flags().StringVar(&applyFrom, "from", "", "Plugin name to use (e.g. user, service, firewall)")
	ApplyCmd.Flags().StringVarP(&applyFilePath, "file", "f", "", "Input data file (JSON or YAML; default: stdin)")
	_ = ApplyCmd.MarkFlagRequired("from")
}

func runApply(cmd *cobra.Command, args []string) error {
	pluginName := "enjoin-" + applyFrom

	svc := applyPluginNew()
	err := svc.Apply(pluginName, applyFilePath, os.Stdout)
	if err != nil {
		return fmt.Errorf("apply failed: %w", err)
	}

	return nil
}

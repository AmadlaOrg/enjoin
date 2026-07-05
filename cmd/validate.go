package cmd

import (
	"fmt"
	"os"

	"github.com/AmadlaOrg/enjoin/plugin"
	"github.com/spf13/cobra"
)

var (
	validateFrom     string
	validateFilePath string

	validatePluginNew = plugin.New

	// ValidateCmd validates configuration without applying changes.
	ValidateCmd = &cobra.Command{
		Use:   "validate",
		Short: "Validate configuration without applying changes",
		Long:  "Dry-run validation by delegating to the specified enjoin-* plugin (--from flag).",
		RunE:  runValidate,
	}
)

func init() {
	ValidateCmd.Flags().StringVar(&validateFrom, "from", "", "Plugin name to use (e.g. user, service, firewall)")
	ValidateCmd.Flags().StringVarP(&validateFilePath, "file", "f", "", "Input data file (JSON or YAML; default: stdin)")
	_ = ValidateCmd.MarkFlagRequired("from")
}

func runValidate(cmd *cobra.Command, args []string) error {
	pluginName := "enjoin-" + validateFrom

	svc := validatePluginNew()
	err := svc.Validate(pluginName, validateFilePath, os.Stdout)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	return nil
}

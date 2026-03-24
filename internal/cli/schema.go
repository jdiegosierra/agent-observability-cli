package cli

import (
	"strings"

	"github.com/jdiegosierra/agent-observability-cli/internal/schema"
	"github.com/spf13/cobra"
)

func newSchemaCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Inspect provider and command contracts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			providerName, err := resolveProviderName(factory)
			if err != nil {
				return err
			}
			catalog, err := schema.CatalogFor(providerName)
			if err != nil {
				return err
			}
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(catalog)
		},
	}

	providerCmd := &cobra.Command{
		Use:   "provider [name]",
		Short: "Show the schema for a provider",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			providerName, err := resolveProviderName(factory)
			if err != nil {
				return err
			}
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				providerName = args[0]
			}
			contract, err := schema.ProviderSchemaFor(providerName)
			if err != nil {
				return err
			}
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(contract)
		},
	}

	commandCmd := &cobra.Command{
		Use:   "command <id>",
		Short: "Show the schema for a command id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			providerName, err := resolveProviderName(factory)
			if err != nil {
				return err
			}
			contract, err := schema.CommandByID(providerName, args[0])
			if err != nil {
				return err
			}
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(contract)
		},
	}

	cmd.AddCommand(providerCmd, commandCmd)
	return cmd
}

func resolveProviderName(factory *Factory) (string, error) {
	cfg, err := factory.RuntimeConfig()
	if err != nil {
		return "", err
	}
	if cfg.Provider == "" {
		return "loki", nil
	}
	return cfg.Provider, nil
}

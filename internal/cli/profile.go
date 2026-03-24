package cli

import (
	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/spf13/cobra"
)

func newProfileCmd(factory *Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage local profiles",
	}
	cmd.AddCommand(newProfileListCmd(factory))
	cmd.AddCommand(newProfileGetCmd(factory))
	cmd.AddCommand(newProfileUseCmd(factory))
	return cmd
}

func newProfileListCmd(factory *Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured profiles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, fileConfig, err := factory.LoadConfigFile()
			if err != nil {
				return err
			}
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(config.ListProfiles(fileConfig))
		},
	}
}

func newProfileGetCmd(factory *Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "get <name>",
		Short: "Show a profile without leaking secrets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, fileConfig, err := factory.LoadConfigFile()
			if err != nil {
				return err
			}

			profile, ok := fileConfig.Profiles[args[0]]
			if !ok {
				return clierror.NewValidation("profile not found", "run `obs profile list` to inspect the available profile names")
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(config.GetProfileDetails(args[0], profile))
		},
	}
}

func newProfileUseCmd(factory *Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "use <name>",
		Short: "Set the default profile in the config file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, fileConfig, err := factory.LoadConfigFile()
			if err != nil {
				return err
			}

			if _, ok := fileConfig.Profiles[args[0]]; !ok {
				return clierror.NewValidation("profile not found", "run `obs profile list` to inspect the available profile names")
			}

			fileConfig.DefaultProfile = args[0]
			if err := config.SaveFile(path, fileConfig); err != nil {
				return err
			}

			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()
			return rt.Render(map[string]any{"config_path": path, "default_profile": args[0]})
		},
	}
}

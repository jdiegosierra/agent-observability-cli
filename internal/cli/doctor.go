package cli

import (
	"os"

	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/spf13/cobra"
)

func newDoctorCmd(factory *Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Validate runtime config and Loki reachability",
		RunE: func(cmd *cobra.Command, _ []string) error {
			rt, err := factory.Runtime()
			if err != nil {
				return err
			}
			defer rt.Close()

			report := provider.DoctorReport{
				Provider:   rt.Config.Provider,
				Profile:    rt.Config.Profile,
				ConfigPath: rt.Config.ConfigPath,
				Resolved:   rt.Config.Redacted(),
			}

			if _, err := os.Stat(rt.Config.ConfigPath); err == nil {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "config_file", Status: "ok", Message: "config file found"})
			} else if os.IsNotExist(err) {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "config_file", Status: "warn", Message: "config file not found; using env vars and defaults"})
			} else {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "config_file", Status: "fail", Message: err.Error()})
			}

			report.Checks = append(report.Checks, provider.DoctorCheck{Name: "profile", Status: "ok", Message: "active profile resolved"})

			if rt.Config.Loki.URL == "" {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "loki_url", Status: "fail", Message: "missing Loki URL"})
				return rt.Render(report)
			}
			report.Checks = append(report.Checks, provider.DoctorCheck{Name: "loki_url", Status: "ok", Message: rt.Config.Loki.URL})

			client, err := rt.BuildProvider()
			if err != nil {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "provider", Status: "fail", Message: err.Error()})
				return rt.Render(report)
			}

			if rt.Config.DryRun {
				preview, err := client.PreviewDoctor()
				if err != nil {
					return err
				}
				return rt.Render(preview)
			}

			checks, err := client.Doctor(cmd.Context())
			if err != nil {
				report.Checks = append(report.Checks, provider.DoctorCheck{Name: "connectivity", Status: "fail", Message: err.Error()})
				return rt.Render(report)
			}

			report.Checks = append(report.Checks, checks...)
			return rt.Render(report)
		},
	}
}

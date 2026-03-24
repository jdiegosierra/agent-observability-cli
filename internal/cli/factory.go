package cli

import (
	"io"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/logging"
	"github.com/jdiegosierra/agent-observability-cli/internal/output"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/providers"
	"github.com/spf13/cobra"
)

type Factory struct {
	stdout  io.Writer
	stderr  io.Writer
	globals GlobalOptions
}

type GlobalOptions struct {
	ConfigPath string
	Provider   string
	Profile    string
	Output     string
	LogLevel   string
	RequestID  string
	Timeout    time.Duration
	Raw        bool
	DryRun     bool
}

type Runtime struct {
	Stdout io.Writer
	Stderr io.Writer
	Config *config.RuntimeConfig
	Logger *logging.Logger

	provider provider.Provider
}

func NewFactory(stdout, stderr io.Writer) *Factory {
	return &Factory{stdout: stdout, stderr: stderr}
}

func (f *Factory) BindPersistentFlags(cmd *cobra.Command) {
	flags := cmd.PersistentFlags()
	flags.StringVar(&f.globals.ConfigPath, "config", "", "Path to the config file")
	flags.StringVar(&f.globals.Provider, "provider", "", "Provider to use (default: resolved from config)")
	flags.StringVar(&f.globals.Profile, "profile", "", "Profile to use (default: resolved from config)")
	flags.StringVarP(&f.globals.Output, "output", "o", "", "Output format: json, ndjson, yaml, table, csv")
	flags.StringVar(&f.globals.LogLevel, "log-level", "", "Structured log level: off, error, warn, info, debug")
	flags.StringVar(&f.globals.RequestID, "request-id", "", "Optional request correlation id")
	flags.DurationVar(&f.globals.Timeout, "timeout", 0, "Command timeout (for example 15s, 1m)")
	flags.BoolVar(&f.globals.Raw, "raw", false, "Include provider-native response fragments where supported")
	flags.BoolVar(&f.globals.DryRun, "dry-run", false, "Print the normalized request without calling the provider")
}

func (f *Factory) RuntimeConfig() (*config.RuntimeConfig, error) {
	return config.Load(config.LoadOptions{
		ConfigPath: f.globals.ConfigPath,
		Provider:   f.globals.Provider,
		Profile:    f.globals.Profile,
		Output:     f.globals.Output,
		LogLevel:   f.globals.LogLevel,
		RequestID:  f.globals.RequestID,
		Timeout:    f.globals.Timeout,
		Raw:        f.globals.Raw,
		DryRun:     f.globals.DryRun,
	})
}

func (f *Factory) Runtime() (*Runtime, error) {
	cfg, err := f.RuntimeConfig()
	if err != nil {
		return nil, err
	}

	logger, err := logging.New(f.stderr, cfg.LogLevel, cfg.LogFile)
	if err != nil {
		return nil, err
	}

	return &Runtime{Stdout: f.stdout, Stderr: f.stderr, Config: cfg, Logger: logger}, nil
}

func (f *Factory) LoadConfigFile() (string, *config.FileConfig, error) {
	path, err := config.ResolveConfigPath(f.globals.ConfigPath)
	if err != nil {
		return "", nil, err
	}

	fileConfig, err := config.LoadFile(path)
	if err != nil {
		return "", nil, err
	}

	return path, fileConfig, nil
}

func (r *Runtime) Close() error {
	if r == nil || r.Logger == nil {
		return nil
	}
	return r.Logger.Close()
}

func (r *Runtime) Output(defaultIfUnset string) string {
	if r.Config.OutputSet {
		return r.Config.Output
	}
	if defaultIfUnset != "" {
		return defaultIfUnset
	}
	return r.Config.Output
}

func (r *Runtime) Render(value any) error {
	return output.Render(r.Stdout, r.Output(""), value)
}

func (r *Runtime) RenderAs(format string, value any) error {
	return output.Render(r.Stdout, format, value)
}

func (r *Runtime) BuildProvider() (provider.Provider, error) {
	if r.provider != nil {
		return r.provider, nil
	}

	p, err := providers.Build(r.Config, r.Logger)
	if err != nil {
		return nil, err
	}

	r.provider = p
	return r.provider, nil
}

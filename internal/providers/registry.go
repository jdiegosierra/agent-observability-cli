package providers

import (
	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"github.com/jdiegosierra/agent-observability-cli/internal/config"
	"github.com/jdiegosierra/agent-observability-cli/internal/logging"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider"
	"github.com/jdiegosierra/agent-observability-cli/internal/provider/loki"
)

func Build(cfg *config.RuntimeConfig, logger *logging.Logger) (provider.Provider, error) {
	if cfg == nil {
		return nil, clierror.NewInternal("missing runtime config", nil)
	}

	switch cfg.Provider {
	case "loki", "":
		return loki.New(cfg.Loki, logger)
	default:
		return nil, clierror.NewCapability("provider not supported", "use --provider loki for the current MVP")
	}
}

package config

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
	"gopkg.in/yaml.v3"
)

type FileConfig struct {
	DefaultProvider string             `yaml:"default_provider,omitempty" json:"default_provider,omitempty"`
	DefaultProfile  string             `yaml:"default_profile,omitempty" json:"default_profile,omitempty"`
	Output          string             `yaml:"output,omitempty" json:"output,omitempty"`
	Profiles        map[string]Profile `yaml:"profiles,omitempty" json:"profiles,omitempty"`
}

type Profile struct {
	Provider string      `yaml:"provider,omitempty" json:"provider,omitempty"`
	Output   string      `yaml:"output,omitempty" json:"output,omitempty"`
	Loki     LokiProfile `yaml:"loki,omitempty" json:"loki,omitempty"`
}

type LokiProfile struct {
	URL                   string            `yaml:"url,omitempty" json:"url,omitempty"`
	TenantID              string            `yaml:"tenant_id,omitempty" json:"tenant_id,omitempty"`
	AuthMode              string            `yaml:"auth_mode,omitempty" json:"auth_mode,omitempty"`
	Token                 string            `yaml:"token,omitempty" json:"token,omitempty"`
	TokenEnv              string            `yaml:"token_env,omitempty" json:"token_env,omitempty"`
	Username              string            `yaml:"username,omitempty" json:"username,omitempty"`
	UsernameEnv           string            `yaml:"username_env,omitempty" json:"username_env,omitempty"`
	Password              string            `yaml:"password,omitempty" json:"password,omitempty"`
	PasswordEnv           string            `yaml:"password_env,omitempty" json:"password_env,omitempty"`
	Timeout               string            `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	InsecureSkipTLSVerify bool              `yaml:"insecure_skip_tls_verify,omitempty" json:"insecure_skip_tls_verify,omitempty"`
	Headers               map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	DefaultLimit          int               `yaml:"default_limit,omitempty" json:"default_limit,omitempty"`
	DefaultSince          string            `yaml:"default_since,omitempty" json:"default_since,omitempty"`
}

type LoadOptions struct {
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

type RuntimeConfig struct {
	ConfigPath string     `json:"config_path" yaml:"config_path"`
	Provider   string     `json:"provider" yaml:"provider"`
	Profile    string     `json:"profile" yaml:"profile"`
	Output     string     `json:"output" yaml:"output"`
	OutputSet  bool       `json:"-" yaml:"-"`
	Timeout    string     `json:"timeout" yaml:"timeout"`
	LogLevel   string     `json:"log_level" yaml:"log_level"`
	LogFile    string     `json:"log_file,omitempty" yaml:"log_file,omitempty"`
	RequestID  string     `json:"request_id,omitempty" yaml:"request_id,omitempty"`
	Raw        bool       `json:"raw" yaml:"raw"`
	DryRun     bool       `json:"dry_run" yaml:"dry_run"`
	Loki       LokiConfig `json:"loki" yaml:"loki"`

	timeoutDuration time.Duration
}

type LokiConfig struct {
	URL                   string            `json:"url,omitempty" yaml:"url,omitempty"`
	TenantID              string            `json:"tenant_id,omitempty" yaml:"tenant_id,omitempty"`
	AuthMode              string            `json:"auth_mode" yaml:"auth_mode"`
	InsecureSkipTLSVerify bool              `json:"insecure_skip_tls_verify,omitempty" yaml:"insecure_skip_tls_verify,omitempty"`
	Headers               map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	DefaultLimit          int               `json:"default_limit" yaml:"default_limit"`
	DefaultSince          string            `json:"default_since" yaml:"default_since"`

	Token          string
	Username       string
	Password       string
	Timeout        time.Duration
	DefaultSinceIn time.Duration
}

type RuntimeSummary struct {
	ConfigPath string             `json:"config_path" yaml:"config_path"`
	Provider   string             `json:"provider" yaml:"provider"`
	Profile    string             `json:"profile" yaml:"profile"`
	Output     string             `json:"output" yaml:"output"`
	Timeout    string             `json:"timeout" yaml:"timeout"`
	LogLevel   string             `json:"log_level" yaml:"log_level"`
	RequestID  string             `json:"request_id,omitempty" yaml:"request_id,omitempty"`
	Raw        bool               `json:"raw" yaml:"raw"`
	DryRun     bool               `json:"dry_run" yaml:"dry_run"`
	Loki       LokiRuntimeSummary `json:"loki" yaml:"loki"`
}

type LokiRuntimeSummary struct {
	URL                   string            `json:"url,omitempty" yaml:"url,omitempty"`
	TenantID              string            `json:"tenant_id,omitempty" yaml:"tenant_id,omitempty"`
	AuthMode              string            `json:"auth_mode" yaml:"auth_mode"`
	Headers               map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	DefaultLimit          int               `json:"default_limit" yaml:"default_limit"`
	DefaultSince          string            `json:"default_since" yaml:"default_since"`
	InsecureSkipTLSVerify bool              `json:"insecure_skip_tls_verify,omitempty" yaml:"insecure_skip_tls_verify,omitempty"`
	TokenConfigured       bool              `json:"token_configured" yaml:"token_configured"`
	UsernameConfigured    bool              `json:"username_configured" yaml:"username_configured"`
	PasswordConfigured    bool              `json:"password_configured" yaml:"password_configured"`
}

type ProfileSummary struct {
	Name      string `json:"name" yaml:"name"`
	Provider  string `json:"provider" yaml:"provider"`
	URL       string `json:"url,omitempty" yaml:"url,omitempty"`
	AuthMode  string `json:"auth_mode,omitempty" yaml:"auth_mode,omitempty"`
	IsDefault bool   `json:"is_default" yaml:"is_default"`
}

type ProfileDetails struct {
	Name    string        `json:"name" yaml:"name"`
	Profile RedactProfile `json:"profile" yaml:"profile"`
}

type RedactProfile struct {
	Provider string            `json:"provider,omitempty" yaml:"provider,omitempty"`
	Output   string            `json:"output,omitempty" yaml:"output,omitempty"`
	Loki     RedactedLokiEntry `json:"loki" yaml:"loki"`
}

type RedactedLokiEntry struct {
	URL                   string            `json:"url,omitempty" yaml:"url,omitempty"`
	TenantID              string            `json:"tenant_id,omitempty" yaml:"tenant_id,omitempty"`
	AuthMode              string            `json:"auth_mode,omitempty" yaml:"auth_mode,omitempty"`
	TokenEnv              string            `json:"token_env,omitempty" yaml:"token_env,omitempty"`
	Username              string            `json:"username,omitempty" yaml:"username,omitempty"`
	UsernameEnv           string            `json:"username_env,omitempty" yaml:"username_env,omitempty"`
	PasswordEnv           string            `json:"password_env,omitempty" yaml:"password_env,omitempty"`
	Timeout               string            `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	InsecureSkipTLSVerify bool              `json:"insecure_skip_tls_verify,omitempty" yaml:"insecure_skip_tls_verify,omitempty"`
	Headers               map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	DefaultLimit          int               `json:"default_limit,omitempty" yaml:"default_limit,omitempty"`
	DefaultSince          string            `json:"default_since,omitempty" yaml:"default_since,omitempty"`
	TokenConfigured       bool              `json:"token_configured" yaml:"token_configured"`
	PasswordConfigured    bool              `json:"password_configured" yaml:"password_configured"`
}

func DefaultConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to resolve the user config directory", "set --config explicitly to bypass automatic config discovery", nil)
	}

	return filepath.Join(configDir, "obs", "config.yaml"), nil
}

func ResolveConfigPath(configFlag string) (string, error) {
	if strings.TrimSpace(configFlag) != "" {
		return configFlag, nil
	}

	if value := strings.TrimSpace(os.Getenv("OBS_CONFIG")); value != "" {
		return value, nil
	}

	if value := strings.TrimSpace(os.Getenv("OBS_CONFIG_DIR")); value != "" {
		return filepath.Join(value, "config.yaml"), nil
	}

	return DefaultConfigPath()
}

func LoadFile(path string) (*FileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &FileConfig{Profiles: map[string]Profile{}}, nil
		}
		return nil, clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to read the config file", "check the file path and permissions", map[string]any{"config_path": path})
	}

	var cfg FileConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid config file", "fix the YAML syntax or remove the invalid file", map[string]any{"config_path": path})
	}

	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}

	return &cfg, nil
}

func SaveFile(path string, cfg *FileConfig) error {
	if cfg == nil {
		cfg = &FileConfig{}
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to render the config file", "retry after removing unsupported values from the config", nil)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to create the config directory", "check the config path permissions", map[string]any{"config_path": path})
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to write the config file", "check the config path permissions", map[string]any{"config_path": path})
	}

	return nil
}

func Load(opts LoadOptions) (*RuntimeConfig, error) {
	configPath, err := ResolveConfigPath(opts.ConfigPath)
	if err != nil {
		return nil, err
	}

	fileCfg, err := LoadFile(configPath)
	if err != nil {
		return nil, err
	}

	profileName := firstNonEmpty(opts.Profile, os.Getenv("OBS_PROFILE"), fileCfg.DefaultProfile, "default")
	profile := fileCfg.Profiles[profileName]
	defaultProvider := firstNonEmpty(fileCfg.DefaultProvider, "loki")
	providerName := firstNonEmpty(opts.Provider, os.Getenv("OBS_PROVIDER"), profile.Provider, defaultProvider)

	output, outputSet := firstExplicit(opts.Output, os.Getenv("OBS_OUTPUT"), profile.Output, fileCfg.Output)
	if output == "" {
		output = "json"
	}

	logLevel := firstNonEmpty(opts.LogLevel, os.Getenv("OBS_LOG"), "off")
	logFile := strings.TrimSpace(os.Getenv("OBS_LOG_FILE"))

	timeout, timeoutText, err := resolveDuration(opts.Timeout, os.Getenv("OBS_TIMEOUT"), profile.Loki.Timeout, 15*time.Second)
	if err != nil {
		return nil, err
	}

	defaultSince, defaultSinceText, err := resolveDuration(0, os.Getenv("OBS_LOKI_DEFAULT_SINCE"), profile.Loki.DefaultSince, time.Hour)
	if err != nil {
		return nil, err
	}

	defaultLimit, err := resolveInt(os.Getenv("OBS_LOKI_DEFAULT_LIMIT"), profile.Loki.DefaultLimit, 200)
	if err != nil {
		return nil, err
	}

	headers, err := resolveHeaders(profile.Loki.Headers, os.Getenv("OBS_LOKI_HEADERS"))
	if err != nil {
		return nil, err
	}

	token := resolveSecret(os.Getenv("OBS_LOKI_TOKEN"), profile.Loki.Token, profile.Loki.TokenEnv)
	username := resolveSecret(os.Getenv("OBS_LOKI_USERNAME"), profile.Loki.Username, profile.Loki.UsernameEnv)
	password := resolveSecret(os.Getenv("OBS_LOKI_PASSWORD"), profile.Loki.Password, profile.Loki.PasswordEnv)
	authMode := firstNonEmpty(os.Getenv("OBS_LOKI_AUTH_MODE"), profile.Loki.AuthMode)
	if authMode == "" {
		authMode = inferAuthMode(token, username, password)
	}
	if !validAuthMode(authMode) {
		return nil, clierror.NewValidation("invalid Loki auth mode", "use one of: none, bearer, basic")
	}

	resolved := &RuntimeConfig{
		ConfigPath:      configPath,
		Provider:        providerName,
		Profile:         profileName,
		Output:          output,
		OutputSet:       outputSet,
		Timeout:         timeoutText,
		LogLevel:        logLevel,
		LogFile:         logFile,
		RequestID:       strings.TrimSpace(opts.RequestID),
		Raw:             opts.Raw,
		DryRun:          opts.DryRun,
		timeoutDuration: timeout,
		Loki: LokiConfig{
			URL:                   firstNonEmpty(os.Getenv("OBS_LOKI_URL"), profile.Loki.URL),
			TenantID:              firstNonEmpty(os.Getenv("OBS_LOKI_TENANT_ID"), profile.Loki.TenantID),
			AuthMode:              authMode,
			Headers:               headers,
			DefaultLimit:          defaultLimit,
			DefaultSince:          defaultSinceText,
			DefaultSinceIn:        defaultSince,
			Token:                 token,
			Username:              username,
			Password:              password,
			Timeout:               timeout,
			InsecureSkipTLSVerify: resolveBool(os.Getenv("OBS_LOKI_INSECURE_SKIP_TLS_VERIFY"), profile.Loki.InsecureSkipTLSVerify),
		},
	}

	return resolved, nil
}

func (r *RuntimeConfig) TimeoutDuration() time.Duration {
	if r == nil {
		return 0
	}
	return r.timeoutDuration
}

func (r *RuntimeConfig) Redacted() RuntimeSummary {
	if r == nil {
		return RuntimeSummary{}
	}

	return RuntimeSummary{
		ConfigPath: r.ConfigPath,
		Provider:   r.Provider,
		Profile:    r.Profile,
		Output:     r.Output,
		Timeout:    r.Timeout,
		LogLevel:   r.LogLevel,
		RequestID:  r.RequestID,
		Raw:        r.Raw,
		DryRun:     r.DryRun,
		Loki: LokiRuntimeSummary{
			URL:                   r.Loki.URL,
			TenantID:              r.Loki.TenantID,
			AuthMode:              r.Loki.AuthMode,
			Headers:               r.Loki.Headers,
			DefaultLimit:          r.Loki.DefaultLimit,
			DefaultSince:          r.Loki.DefaultSince,
			InsecureSkipTLSVerify: r.Loki.InsecureSkipTLSVerify,
			TokenConfigured:       r.Loki.Token != "",
			UsernameConfigured:    r.Loki.Username != "",
			PasswordConfigured:    r.Loki.Password != "",
		},
	}
}

func ListProfiles(cfg *FileConfig) []ProfileSummary {
	if cfg == nil || len(cfg.Profiles) == 0 {
		return nil
	}

	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)

	result := make([]ProfileSummary, 0, len(names))
	for _, name := range names {
		profile := cfg.Profiles[name]
		result = append(result, ProfileSummary{
			Name:      name,
			Provider:  firstNonEmpty(profile.Provider, cfg.DefaultProvider, "loki"),
			URL:       profile.Loki.URL,
			AuthMode:  firstNonEmpty(profile.Loki.AuthMode, inferAuthMode(profile.Loki.Token, profile.Loki.Username, profile.Loki.Password)),
			IsDefault: name == cfg.DefaultProfile,
		})
	}

	return result
}

func GetProfileDetails(name string, profile Profile) ProfileDetails {
	return ProfileDetails{
		Name: name,
		Profile: RedactProfile{
			Provider: profile.Provider,
			Output:   profile.Output,
			Loki: RedactedLokiEntry{
				URL:                   profile.Loki.URL,
				TenantID:              profile.Loki.TenantID,
				AuthMode:              profile.Loki.AuthMode,
				TokenEnv:              profile.Loki.TokenEnv,
				Username:              profile.Loki.Username,
				UsernameEnv:           profile.Loki.UsernameEnv,
				PasswordEnv:           profile.Loki.PasswordEnv,
				Timeout:               profile.Loki.Timeout,
				InsecureSkipTLSVerify: profile.Loki.InsecureSkipTLSVerify,
				Headers:               profile.Loki.Headers,
				DefaultLimit:          profile.Loki.DefaultLimit,
				DefaultSince:          profile.Loki.DefaultSince,
				TokenConfigured:       profile.Loki.Token != "" || profile.Loki.TokenEnv != "",
				PasswordConfigured:    profile.Loki.Password != "" || profile.Loki.PasswordEnv != "",
			},
		},
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func firstExplicit(values ...string) (string, bool) {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed, true
		}
	}
	return "", false
}

func resolveDuration(flagValue time.Duration, envValue, configValue string, fallback time.Duration) (time.Duration, string, error) {
	if flagValue > 0 {
		return flagValue, flagValue.String(), nil
	}

	for _, candidate := range []string{envValue, configValue} {
		trimmed := strings.TrimSpace(candidate)
		if trimmed == "" {
			continue
		}

		value, err := time.ParseDuration(trimmed)
		if err != nil {
			return 0, "", clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid duration value", "use Go duration strings such as 15s, 5m, 1h", map[string]any{"value": trimmed})
		}
		return value, value.String(), nil
	}

	return fallback, fallback.String(), nil
}

func resolveInt(envValue string, configValue, fallback int) (int, error) {
	trimmed := strings.TrimSpace(envValue)
	if trimmed != "" {
		value, err := strconv.Atoi(trimmed)
		if err != nil {
			return 0, clierror.Wrap(err, clierror.ExitValidation, clierror.ValidationError, "invalid integer value", "use a whole number", map[string]any{"value": trimmed})
		}
		return value, nil
	}

	if configValue > 0 {
		return configValue, nil
	}

	return fallback, nil
}

func resolveBool(envValue string, configValue bool) bool {
	trimmed := strings.TrimSpace(envValue)
	if trimmed == "" {
		return configValue
	}

	value, err := strconv.ParseBool(trimmed)
	if err != nil {
		return configValue
	}

	return value
}

func resolveHeaders(base map[string]string, raw string) (map[string]string, error) {
	headers := map[string]string{}
	for key, value := range base {
		headers[key] = value
	}

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return headers, nil
	}

	items := strings.Split(raw, ",")
	for _, item := range items {
		parts := strings.SplitN(strings.TrimSpace(item), "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, clierror.NewValidation("invalid OBS_LOKI_HEADERS value", "use comma-separated key=value pairs")
		}
		headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}

	return headers, nil
}

func resolveSecret(primary, plain, envRef string) string {
	if value := strings.TrimSpace(primary); value != "" {
		return value
	}

	if envRef = strings.TrimSpace(envRef); envRef != "" {
		if value := strings.TrimSpace(os.Getenv(envRef)); value != "" {
			return value
		}
	}

	return strings.TrimSpace(plain)
}

func inferAuthMode(token, username, password string) string {
	if strings.TrimSpace(token) != "" {
		return "bearer"
	}

	if strings.TrimSpace(username) != "" || strings.TrimSpace(password) != "" {
		return "basic"
	}

	return "none"
}

func validAuthMode(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "none", "bearer", "basic":
		return true
	default:
		return false
	}
}

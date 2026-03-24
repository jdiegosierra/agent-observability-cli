package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadPrecedence(t *testing.T) {
	t.Setenv("TEST_LOKI_TOKEN", "token-from-env-ref")
	t.Setenv("OBS_LOKI_URL", "https://override.example.com")
	t.Setenv("OBS_LOKI_DEFAULT_LIMIT", "150")

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte(`default_provider: loki
default_profile: dev
profiles:
  dev:
    provider: loki
    output: yaml
    loki:
      url: https://loki.example.com
      auth_mode: bearer
      token_env: TEST_LOKI_TOKEN
      timeout: 20s
      default_limit: 300
      default_since: 2h
`)
	if err := os.WriteFile(configPath, content, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(LoadOptions{
		ConfigPath: configPath,
		Output:     "table",
		Timeout:    45 * time.Second,
	})
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Provider != "loki" {
		t.Fatalf("provider = %q, want loki", cfg.Provider)
	}
	if cfg.Profile != "dev" {
		t.Fatalf("profile = %q, want dev", cfg.Profile)
	}
	if cfg.Output != "table" {
		t.Fatalf("output = %q, want table", cfg.Output)
	}
	if !cfg.OutputSet {
		t.Fatal("expected output to be marked as explicit")
	}
	if cfg.Timeout != "45s" {
		t.Fatalf("timeout = %q, want 45s", cfg.Timeout)
	}
	if cfg.Loki.URL != "https://override.example.com" {
		t.Fatalf("loki url = %q, want env override", cfg.Loki.URL)
	}
	if cfg.Loki.Token != "token-from-env-ref" {
		t.Fatalf("loki token = %q, want token-from-env-ref", cfg.Loki.Token)
	}
	if cfg.Loki.DefaultLimit != 150 {
		t.Fatalf("default limit = %d, want 150", cfg.Loki.DefaultLimit)
	}
	if cfg.Loki.DefaultSince != "2h0m0s" {
		t.Fatalf("default since = %q, want 2h0m0s", cfg.Loki.DefaultSince)
	}
}

func TestSaveAndLoadFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := &FileConfig{
		DefaultProvider: "loki",
		DefaultProfile:  "dev",
		Profiles: map[string]Profile{
			"dev": {
				Provider: "loki",
				Loki: LokiProfile{
					URL:          "https://loki.example.com",
					DefaultLimit: 200,
				},
			},
		},
	}

	if err := SaveFile(path, original); err != nil {
		t.Fatalf("save file: %v", err)
	}

	loaded, err := LoadFile(path)
	if err != nil {
		t.Fatalf("load file: %v", err)
	}

	if loaded.DefaultProfile != "dev" {
		t.Fatalf("default profile = %q, want dev", loaded.DefaultProfile)
	}
	if loaded.Profiles["dev"].Loki.URL != "https://loki.example.com" {
		t.Fatalf("url = %q, want https://loki.example.com", loaded.Profiles["dev"].Loki.URL)
	}
}

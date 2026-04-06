package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	APIBase  string `json:"api_base"`
	APIKey   string `json:"api_key"`
	Email    string `json:"email"`
	DevID    string `json:"developer_id"`
	FilePath string `json:"-"`
}

func Load() *Config {
	cfg := &Config{
		APIBase:  envOr("ONCELL_API_URL", "https://api.oncell.ai"),
		FilePath: configPath(),
	}

	data, err := os.ReadFile(cfg.FilePath)
	if err == nil {
		json.Unmarshal(data, cfg)
	}

	// Env overrides file
	if key := os.Getenv("ONCELL_API_KEY"); key != "" {
		cfg.APIKey = key
	}
	if base := os.Getenv("ONCELL_API_URL"); base != "" {
		cfg.APIBase = base
	}

	return cfg
}

func (c *Config) Save() error {
	dir := filepath.Dir(c.FilePath)
	os.MkdirAll(dir, 0700)
	data, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(c.FilePath, data, 0600)
}

func (c *Config) Clear() error {
	return os.Remove(c.FilePath)
}

func (c *Config) IsLoggedIn() bool {
	return c.APIKey != ""
}

func (c *Config) AWSRegion() string {
	return envOr("AWS_REGION", "us-east-1")
}

func (c *Config) ECRRegistry() string {
	return envOr("ONCELL_ECR_REGISTRY", "023360292696.dkr.ecr.us-east-1.amazonaws.com")
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".oncell", "config.json")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

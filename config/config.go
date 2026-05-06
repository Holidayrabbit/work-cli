package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DataDir       string   `yaml:"data_dir"`
	Sources       []string `yaml:"sources"`
	GitRoots      []string `yaml:"git_roots"`
	ChromeProfile string   `yaml:"chrome_profile"`
	LarkCLIPath   string   `yaml:"lark_cli_path"`
}

func ConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".work-cli", "config.yaml")
}

func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		DataDir:       filepath.Join(home, ".work-cli", "data"),
		Sources:       []string{"chrome", "git", "opencode", "claude", "codex", "cursor"},
		GitRoots:      []string{filepath.Join(home, "work")},
		ChromeProfile: "Default",
		LarkCLIPath:   "lark-cli",
	}
}

func Load() (*Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return cfg, nil
	}
	yaml.Unmarshal(data, cfg)
	return cfg, nil
}

func Save(cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0644)
}

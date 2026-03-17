package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const ConfigFile = "qube.yaml"

type QubeConfig struct {
	Name     string   `yaml:"name"`
	Packages []string `yaml:"packages"`
}

func Load() (*QubeConfig, error) {
	data, err := os.ReadFile(ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", ConfigFile, err)
	}
	var cfg QubeConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", ConfigFile, err)
	}
	if cfg.Name == "" {
		return nil, fmt.Errorf("name is required in %s", ConfigFile)
	}
	return &cfg, nil
}

func Save(cfg *QubeConfig) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := os.WriteFile(ConfigFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", ConfigFile, err)
	}
	return nil
}

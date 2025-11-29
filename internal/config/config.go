package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	CurrentContext string             `json:"current_context"`
	Contexts       map[string]Context `json:"contexts"`
}

type Context struct {
	APIToken string    `json:"api_token"`
	Droplets []Droplet `json:"droplets"`
}

type Droplet struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	User string `json:"user"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("nelze zjistit config dir: %w", err)
	}
	path := filepath.Join(dir, "dossh")
	if err := os.MkdirAll(path, 0o700); err != nil {
		return "", fmt.Errorf("nelze vytvořit config dir: %w", err)
	}
	return filepath.Join(path, "config.json"), nil
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// nový config
			return &Config{
				Contexts: make(map[string]Context),
			}, nil
		}
		return nil, fmt.Errorf("nelze číst config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("neplatný JSON v configu: %w", err)
	}

	if cfg.Contexts == nil {
		cfg.Contexts = make(map[string]Context)
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("nelze serializovat config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("nelze zapsat config: %w", err)
	}

	return nil
}

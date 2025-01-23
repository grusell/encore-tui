package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
)

type Config struct {
	Instances []EncoreInstance `json:"instances"`
}

type EncoreInstance interface {
	GetUrl() string
	GetAuthHeader() string
}

type EncoreInstanceImpl struct {
	Url        string  `json:"url"`
	AuthHeader *string `json:"auth_header"`
}

func NewEncoreInstance(url string, authHeader *string) EncoreInstance {
	return &EncoreInstanceImpl{url, authHeader}
}

func (e *EncoreInstanceImpl) GetUrl() string {
	return e.Url
}

func (e *EncoreInstanceImpl) GetAuthHeader() string {
	if e.AuthHeader == nil {
		return ""
	}
	return *e.AuthHeader
}

func configPath() string {
	return xdg.ConfigHome + "/encore-tui/config.json"
}

func SaveConfig(config Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	path := configPath()
	// create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

func LoadConfig(path string) (Config, error) {
	if path == "" {
		path = configPath()
	}

	var config Config

	var cf struct {
		Instances []EncoreInstanceImpl `json:"instances"`
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		slog.Debug("config file does not exist, creating default config")
		SaveConfig(config)
		return config, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := json.Unmarshal(data, &cf); err != nil {
		return config, fmt.Errorf("failed to parse config file: %w", err)
	}

	instances := make([]EncoreInstance, len(cf.Instances))
	for i, instance := range cf.Instances {
		instances[i] = &instance
	}

	return Config{Instances: instances}, nil
}

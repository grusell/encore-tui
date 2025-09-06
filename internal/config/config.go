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
	Clusters []EncoreCluster `json:"Clusters"`
}

type EncoreCluster interface {
	GetName() string
	GetUrl() string
	GetAuthHeader() string
}

type EncoreClusterImpl struct {
	Name       string `json:"name"`
	Url        string `json:"url"`
	AuthHeader string `json:"authHeader"`
}

func NewEncoreCluster(name string, url string, authHeader string) EncoreCluster {
	return &EncoreClusterImpl{name, url, authHeader}
}

func (e *EncoreClusterImpl) GetName() string {
	return e.Name
}

func (e *EncoreClusterImpl) GetUrl() string {
	return e.Url
}

func (e *EncoreClusterImpl) GetAuthHeader() string {
	return e.AuthHeader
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
		Clusters []EncoreClusterImpl `json:"Clusters"`
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		slog.Info("config file does not exist, creating default config", "path", path)
		SaveConfig(config)
		return config, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("failed to read config file: %w", err)
	}
	slog.Info("loaded config", "path", path, "data", string(data))
	if err := json.Unmarshal(data, &cf); err != nil {
		return config, fmt.Errorf("failed to parse config file: %w", err)
	}

	Clusters := make([]EncoreCluster, len(cf.Clusters))
	for i, Cluster := range cf.Clusters {
		Clusters[i] = &Cluster
	}

	return Config{Clusters: Clusters}, nil
}

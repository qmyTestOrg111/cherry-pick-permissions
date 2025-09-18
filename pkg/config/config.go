package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type Role struct {
	Permission string   `yaml:"permission"`
	Members    []string `yaml:"members"`
}

type RepositoryConfig struct {
	Repo          string          `yaml:"repo"`
	Collaborators map[string]Role `yaml:"collaborators"`
}

type Config struct {
	Version      string             `yaml:"version,omitempty"`
	Description  string             `yaml:"description,omitempty"`
	Repositories []RepositoryConfig `yaml:"repositories"`
}

func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func LoadConfigsFromDir(configDir string) (map[string]*Config, error) {
	configs := make(map[string]*Config)

	files, err := filepath.Glob(filepath.Join(configDir, "*.yaml"))
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		config, err := LoadConfig(file)
		if err != nil {
			return nil, err
		}
		configs[filepath.Base(file)] = config
	}

	return configs, nil
}

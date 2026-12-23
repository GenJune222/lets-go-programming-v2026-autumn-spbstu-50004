package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var ErrEmptyPaths = errors.New("input-file and output-file must be specified")

type Settings struct {
	InputPath  string `yaml:"input-file"`
	OutputPath string `yaml:"output-file"`
}

func Parse(configPath string) (Settings, error) {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return Settings{}, fmt.Errorf("read config file: %w", err)
	}

	var settings Settings
	if err := yaml.Unmarshal(raw, &settings); err != nil {
		return Settings{}, fmt.Errorf("decode config file: %w", err)
	}

	settings.InputPath = strings.TrimSpace(settings.InputPath)
	settings.OutputPath = strings.TrimSpace(settings.OutputPath)

	if settings.InputPath == "" || settings.OutputPath == "" {
		return Settings{}, ErrEmptyPaths
	}

	return settings, nil
}

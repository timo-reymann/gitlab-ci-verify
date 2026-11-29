package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/shfmt"
)

// DefaultPath is the default location of the ci-verify configuration file relative to the project root
var DefaultPath = filepath.Join(".gitlab", "ci-verify.yml")

// Config file for gitlab-ci-verify. Each tool gets its own section, new sections can be added later.
type Config struct {
	// Shellformat section with the formatting options for sh(fmt)
	Shellformat *shfmt.FormattingOptions `yaml:"shellformat,omitempty"`
}

// Load reads the config file at the given path. A missing file yields an empty config.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	return Unmarshal(data)
}

// Unmarshal parses the yaml config data into a Config
func Unmarshal(data []byte) (*Config, error) {
	conf := &Config{}
	if err := yaml.Unmarshal(data, conf); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return conf, nil
}

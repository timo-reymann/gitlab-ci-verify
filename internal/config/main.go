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
	// Shfmt section with the switches for the sh(fmt) check
	Shfmt *ShfmtConfig `yaml:"shfmt,omitempty"`
	// Shellcheck section with the options for the shellcheck checks
	Shellcheck *ShellcheckConfig `yaml:"shellcheck,omitempty"`
	// Checks section with the check policies
	Checks *ChecksConfig `yaml:"checks,omitempty"`
	// Opa section with the remote OPA bundles
	Opa *OpaConfig `yaml:"opa,omitempty"`
}

// ShfmtConfig with the switches for the sh(fmt) integration
type ShfmtConfig struct {
	// Enabled turns on the formatting check, the same as the --shfmt flag
	Enabled *bool `yaml:"enabled,omitempty"`
}

// ShellcheckConfig with the options for the shellcheck integration
type ShellcheckConfig struct {
	// Flags are passed to shellcheck as custom flags, the same as the --shellcheck-flags flag
	Flags *string `yaml:"flags,omitempty"`
	// MergedYaml also runs shellcheck on the merged YAML from the CI Lint API, the same as the --shellcheck-merged-yaml flag
	MergedYaml *bool `yaml:"merged_yaml,omitempty"`
}

// ChecksConfig with the check policies
type ChecksConfig struct {
	// Severity sets the finding level at which the run fails, the same as the --severity flag
	Severity *string `yaml:"severity,omitempty"`
	// Exclude lists the check codes the project accepts, the same as the --exclude flag
	Exclude []string `yaml:"exclude,omitempty"`
}

// OpaConfig with the remote OPA bundles for checks
type OpaConfig struct {
	// Bundles lists the remote bundle urls, the same as the --include-opa-bundle flag
	Bundles []string `yaml:"bundles,omitempty"`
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

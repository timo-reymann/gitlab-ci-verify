package cli

import (
	"os"
	"testing"

	"github.com/spf13/pflag"
)

func TestGitlabBaseUrlOverwrite(t *testing.T) {
	tests := []struct {
		name          string
		gitlabBaseUrl string
		expected      string
	}{
		{
			name:          "auto-detect value",
			gitlabBaseUrl: AutoDetectValue,
			expected:      "",
		},
		{
			name:          "explicit value",
			gitlabBaseUrl: "https://gitlab.example.com",
			expected:      "https://gitlab.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := &Configuration{GitlabBaseUrl: tt.gitlabBaseUrl}
			if got := conf.GitlabBaseUrlOverwrite(); got != tt.expected {
				t.Errorf("GitlabBaseUrlOverwrite() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsCIEnv(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected bool
	}{
		{
			name:     "CI environment variable set",
			envValue: "true",
			expected: true,
		},
		{
			name:     "CI environment variable not set",
			envValue: "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv("CI", tt.envValue)
			} else {
				os.Unsetenv("CI")
			}

			conf := &Configuration{}
			if got := conf.IsCIEnv(); got != tt.expected {
				t.Errorf("IsCIEnv() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectedErr error
	}{
		{
			name:        "help flag",
			args:        []string{"--help"},
			expectedErr: ErrAbort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Args = append([]string{"cmd"}, tt.args...)
			conf := NewConfiguration()
			err := conf.Parse("")
			if err != tt.expectedErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.expectedErr)
			}
		})
	}
}

func TestLintDryRunFlag(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected bool
	}{
		{name: "defaults to dry run", args: []string{}, expected: true},
		{name: "explicitly disabled", args: []string{"--lint-dry-run=false"}, expected: false},
		{name: "explicitly enabled", args: []string{"--lint-dry-run"}, expected: true},
	}

	origArgs, origFlags := os.Args, pflag.CommandLine
	defer func() { os.Args, pflag.CommandLine = origArgs, origFlags }()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pflag.CommandLine = pflag.NewFlagSet("cmd", pflag.ContinueOnError)
			os.Args = append([]string{"cmd"}, tt.args...)
			conf := NewConfiguration()
			if err := conf.Parse(""); err != nil {
				t.Fatal(err)
			}
			if conf.LintDryRun != tt.expected {
				t.Errorf("LintDryRun = %v, want %v", conf.LintDryRun, tt.expected)
			}
		})
	}
}

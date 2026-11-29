package cli

import (
	"os"
	"path/filepath"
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

func TestLoadConfigFile(t *testing.T) {
	tmpDir := t.TempDir()

	gitlabDir := filepath.Join(tmpDir, ".gitlab")
	if err := os.Mkdir(gitlabDir, 0o755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	validPath := filepath.Join(gitlabDir, "ci-verify.yml")
	if err := os.WriteFile(validPath, []byte("shellformat:\n  binary_next_line: true\n"), 0o644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	emptyDir := t.TempDir()

	invalidDir := t.TempDir()
	invalidGitlabDir := filepath.Join(invalidDir, ".gitlab")
	if err := os.Mkdir(invalidGitlabDir, 0o755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	invalidPath := filepath.Join(invalidGitlabDir, "ci-verify.yml")
	if err := os.WriteFile(invalidPath, []byte("shellformat: [unclosed\n"), 0o644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	testCases := []struct {
		name        string
		projectRoot string
		wantErr     bool
	}{
		{
			name:        "Config file is loaded and attached",
			projectRoot: tmpDir,
		},
		{
			name:        "Missing config file is not an error",
			projectRoot: emptyDir,
		},
		{
			name:        "Invalid config file fails",
			projectRoot: invalidDir,
			wantErr:     true,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			conf := NewConfiguration()
			err := conf.LoadConfigFile(tt.projectRoot)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfigFile() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if conf.ConfigFile == nil {
				t.Fatal("got nil config file, want non nil")
			}
		})
	}

	conf := NewConfiguration()
	if err := conf.LoadConfigFile(tmpDir); err != nil {
		t.Fatalf("failed to load test config: %v", err)
	}

	if conf.ConfigFile.Shellformat == nil || conf.ConfigFile.Shellformat.BinaryNextLine == nil {
		t.Fatalf("got shellformat config %+v, want binary_next_line set", conf.ConfigFile.Shellformat)
	}

	if !*conf.ConfigFile.Shellformat.BinaryNextLine {
		t.Fatal("got binary_next_line false, want true")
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

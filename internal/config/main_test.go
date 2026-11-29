package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/shfmt"
)

// uintVal returns a pointer to the given uint value
func uintVal(val uint) *uint {
	return &val
}

func TestLoad(t *testing.T) {
	tmpDir := t.TempDir()

	missingPath := filepath.Join(tmpDir, "does-not-exist.yml")

	existingPath := filepath.Join(tmpDir, "ci-verify.yml")
	if err := os.WriteFile(existingPath, []byte("shellformat:\n  binary_next_line: true\n  indent: 2\n"), 0o644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	invalidPath := filepath.Join(tmpDir, "invalid.yml")
	if err := os.WriteFile(invalidPath, []byte("shellformat: [unclosed\n"), 0o644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	testCases := []struct {
		name        string
		path        string
		expected    *Config
		expectedErr bool
	}{
		{
			name:     "Missing file yields empty config",
			path:     missingPath,
			expected: &Config{},
		},
		{
			name: "Shellformat section is parsed",
			path: existingPath,
			expected: &Config{
				Shellformat: &shfmt.FormattingOptions{
					BinaryNextLine: new(true),
					Indent:         uintVal(2),
				},
			},
		},
		{
			name:        "Invalid yaml fails",
			path:        invalidPath,
			expectedErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			conf, err := Load(tc.path)
			if (err != nil) != tc.expectedErr {
				t.Fatalf("got error %v, want error %v", err, tc.expectedErr)
			}

			if tc.expectedErr {
				return
			}

			if conf.Shellformat == nil && tc.expected.Shellformat != nil {
				t.Fatalf("got nil shellformat config, want %+v", tc.expected.Shellformat)
			}

			if conf.Shellformat != nil && tc.expected.Shellformat == nil {
				t.Fatalf("got shellformat config %+v, want nil", conf.Shellformat)
			}

			if conf.Shellformat != nil {
				if !boolPtrEqual(conf.Shellformat.BinaryNextLine, tc.expected.Shellformat.BinaryNextLine) {
					t.Fatalf("got binary_next_line %v, want %v", *conf.Shellformat.BinaryNextLine, *tc.expected.Shellformat.BinaryNextLine)
				}

				if !uintPtrEqual(conf.Shellformat.Indent, tc.expected.Shellformat.Indent) {
					t.Fatalf("got indent %v, want %v", *conf.Shellformat.Indent, *tc.expected.Shellformat.Indent)
				}

				if conf.Shellformat.SpaceRedirects != nil {
					t.Fatalf("got space_redirects %v, want nil", *conf.Shellformat.SpaceRedirects)
				}
			}
		})
	}
}

func TestUnmarshalIgnoresUnknownSections(t *testing.T) {
	data := []byte("future_tool:\n  some_flag: true\nshellformat:\n  switch_case_indent: true\n")

	conf, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("got error %v, want nil", err)
	}

	if conf.Shellformat == nil || conf.Shellformat.SwitchCaseIndent == nil {
		t.Fatalf("got shellformat config %+v, want switch_case_indent set", conf.Shellformat)
	}

	if !*conf.Shellformat.SwitchCaseIndent {
		t.Fatal("got switch_case_indent false, want true")
	}
}

func TestUnmarshalParsesAllSections(t *testing.T) {
	data := []byte(`shellformat:
  indent: 2
shfmt:
  enabled: true
shellcheck:
  flags: "-s sh"
  merged_yaml: true
checks:
  severity: warning
  exclude:
    - SC-2086
opa:
  bundles:
    - https://gitlab.example.com/policies/bundle.tar.gz
`)

	conf, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("got error %v, want nil", err)
	}

	if conf.Shfmt == nil || conf.Shfmt.Enabled == nil || !*conf.Shfmt.Enabled {
		t.Fatalf("got shfmt config %+v, want enabled true", conf.Shfmt)
	}

	if conf.Shellcheck == nil || conf.Shellcheck.Flags == nil || *conf.Shellcheck.Flags != "-s sh" {
		t.Fatalf("got shellcheck config %+v, want flags -s sh", conf.Shellcheck)
	}

	if conf.Shellcheck.MergedYaml == nil || !*conf.Shellcheck.MergedYaml {
		t.Fatalf("got shellcheck config %+v, want merged_yaml true", conf.Shellcheck)
	}

	if conf.Checks == nil || conf.Checks.Severity == nil || *conf.Checks.Severity != "warning" {
		t.Fatalf("got checks config %+v, want severity warning", conf.Checks)
	}

	if len(conf.Checks.Exclude) != 1 || conf.Checks.Exclude[0] != "SC-2086" {
		t.Fatalf("got checks exclude %v, want [SC-2086]", conf.Checks.Exclude)
	}

	if len(conf.Opa.Bundles) != 1 || conf.Opa.Bundles[0] != "https://gitlab.example.com/policies/bundle.tar.gz" {
		t.Fatalf("got opa bundles %v, want one bundle url", conf.Opa.Bundles)
	}
}

func boolPtrEqual(got, want *bool) bool {
	if got == nil || want == nil {
		return got == want
	}

	return *got == *want
}

func uintPtrEqual(got, want *uint) bool {
	if got == nil || want == nil {
		return got == want
	}

	return *got == *want
}

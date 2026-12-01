package ci_yaml

import (
	"github.com/timo-reymann/gitlab-ci-verify/v2/pkg/location"
	"gopkg.in/yaml.v3"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestCreateVirtualCiYamlFile(t *testing.T) {
	projectRoot := "test_data/virtual-file"
	entryFilePath := projectRoot + "/.gitlab-ci.yml"

	entryFileContent, err := os.ReadFile(entryFilePath)
	if err != nil {
		t.Fatalf("Failed to read entry file: %v", err)
	}

	entryFile, err := NewCiYamlFile(entryFileContent)
	if err != nil {
		t.Fatalf("Failed to create entry CiYamlFile: %v", err)
	}

	virtualFile, err := CreateVirtualCiYamlFile(projectRoot, entryFilePath, entryFile)
	if err != nil {
		t.Fatalf("CreateVirtualCiYamlFile() error = %v", err)
	}

	expectedParts := []string{
		projectRoot + "/.gitlab-ci.yml",
		projectRoot + "/.gitlab/ci/templates/.mod_download.gitlab-ci.yml",
		projectRoot + "/.gitlab/ci/pipelines/release.gitlab-ci.yml",
		projectRoot + "/.gitlab/ci/pipelines/merge_request.gitlab-ci.yml",
		projectRoot + "/.gitlab/ci/pipelines/main.gitlab-ci.yml",
	}

	if len(virtualFile.Parts) != len(expectedParts) {
		t.Fatalf("Expected %d parts, got %d", len(expectedParts), len(virtualFile.Parts))
	}

	for i, part := range expectedParts {
		if part != virtualFile.Parts[i].Path {
			t.Errorf("Expected part path to be %s, got %s", part, virtualFile.Parts[i].Path)
		}
	}

	for i, part := range virtualFile.Parts {
		if part.Path != expectedParts[i] {
			t.Errorf("Expected part path to be %s, got %s", expectedParts[i], part.Path)
		}
	}
}

func TestVirtualCiYamlFile_Resolve(t *testing.T) {
	tests := []struct {
		name        string
		parts       []*VirtualCiYamlFilePart
		line        int
		expected    *VirtualCiYamlFilePart
		expectedLoc *location.Location
	}{
		{
			name: "line in first part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        5,
			expected:    &VirtualCiYamlFilePart{StartLine: 1, EndLine: 10, Path: "part1.yml"},
			expectedLoc: location.NewLocation("part1.yml", 4),
		},
		{
			name: "line in second part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        15,
			expected:    &VirtualCiYamlFilePart{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			expectedLoc: location.NewLocation("part2.yml", 4),
		},
		{
			name: "first line of first part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        1,
			expected:    &VirtualCiYamlFilePart{StartLine: 1, EndLine: 10, Path: "part1.yml"},
			expectedLoc: location.NewLocation("part1.yml", 0),
		},
		{
			name: "first line of second part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        11,
			expected:    &VirtualCiYamlFilePart{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			expectedLoc: location.NewLocation("part2.yml", 0),
		},
		{
			name: "line before first part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        0,
			expected:    nil,
			expectedLoc: nil,
		},
		{
			name: "line after last part",
			parts: []*VirtualCiYamlFilePart{
				{StartLine: 1, EndLine: 10, Path: "part1.yml"},
				{StartLine: 11, EndLine: 20, Path: "part2.yml"},
			},
			line:        21,
			expected:    nil,
			expectedLoc: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &VirtualCiYamlFile{
				Parts: tt.parts,
			}
			result, loc := v.Resolve(tt.line)
			if !reflect.DeepEqual(tt.expected, result) || !reflect.DeepEqual(tt.expectedLoc, loc) {
				t.Errorf("Resolve(%d) = %v, %v; want %v, %v", tt.line, result, loc, tt.expected, tt.expectedLoc)
			}
		})
	}
}

func TestCreateVirtualCiYamlFile_EmptyGlobWarning(t *testing.T) {
	// Create a minimal test scenario
	projectRoot := "test_data/virtual-file"
	entryFileContent := []byte(`
include:
  - local: '.gitlab/ci/non-existent/*.yml'
`)

	entryFile, err := NewCiYamlFile(entryFileContent)
	if err != nil {
		t.Fatalf("Failed to create entry CiYamlFile: %v", err)
	}

	virtualFile, err := CreateVirtualCiYamlFile(projectRoot, projectRoot+"/.gitlab-ci.yml", entryFile)
	if err != nil {
		t.Fatalf("CreateVirtualCiYamlFile() error = %v", err)
	}

	// Check that we got a warning for the empty glob
	if len(virtualFile.ResolveFindings) != 1 {
		t.Fatalf("Expected 1 warning, got %d", len(virtualFile.ResolveFindings))
	}

	if virtualFile.ResolveFindings[0].Code != 101 {
		t.Errorf("Expected code 101, got %d", virtualFile.ResolveFindings[0].Code)
	}

	if virtualFile.ResolveFindings[0].Severity != 1 {
		t.Errorf("Expected severity 1 (Warning), got %d", virtualFile.ResolveFindings[0].Severity)
	}

	expectedMessage := "Include pattern '.gitlab/ci/non-existent/*.yml' did not match any files"
	if virtualFile.ResolveFindings[0].Message != expectedMessage {
		t.Errorf("Expected '%s', got '%s'", expectedMessage, virtualFile.ResolveFindings[0].Message)
	}
}

func TestCreateVirtualCiYamlFile_FileLoadError(t *testing.T) {
	// Create a test scenario with a non-existent single file
	projectRoot := "test_data/virtual-file"
	entryFileContent := []byte(`
include:
  - local: '.gitlab/ci/non-existent-file.yml'
`)

	entryFile, err := NewCiYamlFile(entryFileContent)
	if err != nil {
		t.Fatalf("Failed to create entry CiYamlFile: %v", err)
	}

	virtualFile, err := CreateVirtualCiYamlFile(projectRoot, projectRoot+"/.gitlab-ci.yml", entryFile)
	if err != nil {
		t.Fatalf("CreateVirtualCiYamlFile() error = %v", err)
	}

	// Check that we got an error warning for the missing file
	if len(virtualFile.ResolveFindings) != 1 {
		t.Fatalf("Expected 1 warning, got %d", len(virtualFile.ResolveFindings))
	}

	if virtualFile.ResolveFindings[0].Code != 102 {
		t.Errorf("Expected code 102, got %d", virtualFile.ResolveFindings[0].Code)
	}

	if virtualFile.ResolveFindings[0].Severity != 0 {
		t.Errorf("Expected severity 0 (Error), got %d", virtualFile.ResolveFindings[0].Severity)
	}

	// Message should contain error details
	if !strings.Contains(virtualFile.ResolveFindings[0].Message, "Include file") || !strings.Contains(virtualFile.ResolveFindings[0].Message, "could not be loaded") {
		t.Errorf("Expected error message to contain file path and error details, got '%s'", virtualFile.ResolveFindings[0].Message)
	}
}

func TestCreateVirtualCiYamlFile_UnsupportedGlobChars(t *testing.T) {
	// Create a test scenario with unsupported glob chars (? and [])
	projectRoot := "test_data/virtual-file"
	entryFileContent := []byte(`
include:
  - local: '.gitlab/ci/pipelines/?.yml'
`)

	entryFile, err := NewCiYamlFile(entryFileContent)
	if err != nil {
		t.Fatalf("Failed to create entry CiYamlFile: %v", err)
	}

	virtualFile, err := CreateVirtualCiYamlFile(projectRoot, projectRoot+"/.gitlab-ci.yml", entryFile)
	if err != nil {
		t.Fatalf("CreateVirtualCiYamlFile() error = %v", err)
	}

	// Check that we got an error for unsupported glob chars
	if len(virtualFile.ResolveFindings) != 1 {
		t.Fatalf("Expected 1 finding, got %d", len(virtualFile.ResolveFindings))
	}

	if virtualFile.ResolveFindings[0].Code != 103 {
		t.Errorf("Expected code 103, got %d", virtualFile.ResolveFindings[0].Code)
	}

	if virtualFile.ResolveFindings[0].Severity != 0 {
		t.Errorf("Expected severity 0 (Error), got %d", virtualFile.ResolveFindings[0].Severity)
	}

	expectedMessage := "Include pattern '.gitlab/ci/pipelines/?.yml' uses unsupported glob syntax: GitLab only supports * and ** wildcards"
	if virtualFile.ResolveFindings[0].Message != expectedMessage {
		t.Errorf("Expected '%s', got '%s'", expectedMessage, virtualFile.ResolveFindings[0].Message)
	}
}

func TestGetIgnoredCodes(t *testing.T) {
	tests := []struct {
		name        string
		virtualFile *VirtualCiYamlFile
		line        int
		expected    []string
	}{
		{
			name: "file level ignore",
			virtualFile: &VirtualCiYamlFile{
				Parts: []*VirtualCiYamlFilePart{
					{
						CiYamlFile: &CiYamlFile{
							ParsedYamlDoc: &yaml.Node{
								Content: []*yaml.Node{
									{
										Content: []*yaml.Node{
											{HeadComment: "gitlab-ci-verify ignore:CODE1"},
										},
									},
								},
							},
						},
						StartLine: 0,
						EndLine:   10,
					},
				},
			},
			line:     1,
			expected: []string{"CODE1"},
		},
		{
			name: "line level ignore",
			virtualFile: &VirtualCiYamlFile{
				Parts: []*VirtualCiYamlFilePart{
					{
						CiYamlFile: &CiYamlFile{
							lineNumberMapping: yaml.LineNumberMapping{
								2: []*yaml.Node{
									{LineComment: "gitlab-ci-verify ignore:CODE2"},
								},
							},
							ParsedYamlDoc: &yaml.Node{},
						},
						StartLine: 1,
						EndLine:   10,
					},
				},
			},
			line:     2,
			expected: []string{"CODE2"},
		},
		{
			name: "file and line level ignore",
			virtualFile: &VirtualCiYamlFile{
				Parts: []*VirtualCiYamlFilePart{
					{
						CiYamlFile: &CiYamlFile{
							ParsedYamlDoc: &yaml.Node{
								Content: []*yaml.Node{
									{
										Content: []*yaml.Node{
											{HeadComment: "gitlab-ci-verify ignore:CODE1"},
										},
									},
								},
							},
							lineNumberMapping: yaml.LineNumberMapping{
								2: []*yaml.Node{
									{LineComment: "gitlab-ci-verify ignore:CODE2"},
								},
							},
						},
						StartLine: 1,
						EndLine:   10,
					},
				},
			},
			line:     2,
			expected: []string{"CODE1", "CODE2"},
		},
		{
			name: "no ignore",
			virtualFile: &VirtualCiYamlFile{
				Parts: []*VirtualCiYamlFilePart{
					{
						CiYamlFile: &CiYamlFile{
							ParsedYamlDoc: &yaml.Node{},
						},
						StartLine: 1,
						EndLine:   10,
					},
				},
			},
			line:     1,
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.virtualFile.GetIgnoredCodes(tt.line)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("GetIgnoredCodes(%d) = %v, want %v", tt.line, result, tt.expected)
			}
		})
	}
}

func TestCreateVirtualCiYamlFile_NoLocalIncludes(t *testing.T) {
	tests := map[string]string{
		"no includes": "job:\n  script: echo hello\n",
		"component":   "include:\n  - component: example.com/project/ci@main\n    inputs:\n      namespace: test\n",
		"project":     "include:\n  - project: group/project\n    file: /ci.yml\n",
		"remote":      "include:\n  - remote: https://example.com/ci.yml\n",
		"template":    "include:\n  - template: Jobs/Build.gitlab-ci.yml\n",
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			entry, err := NewCiYamlFile([]byte(content))
			if err != nil {
				t.Fatal(err)
			}
			virtual, err := CreateVirtualCiYamlFile(t.TempDir(), ".gitlab-ci.yml", entry)
			if err != nil {
				t.Fatal(err)
			}
			for _, actual := range []string{string(virtual.LintYaml), string(virtual.Combined.FileContent)} {
				if strings.TrimSpace(actual) != strings.TrimSpace(content) {
					t.Fatalf("unexpected virtual YAML:\n%s", actual)
				}
			}
		})
	}
}

func TestCreateVirtualCiYamlFile_MixedIncludes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(root+"/local.yml", []byte("job:\n  script: echo hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	entry, err := NewCiYamlFile([]byte(`include:
  - component: example.com/project/ci@main
    inputs:
      namespace: test
  - local: local.yml
    inputs:
      name: first
  - local: local.yml
    inputs:
      name: second
  - template: Jobs/Build.gitlab-ci.yml
`))
	if err != nil {
		t.Fatal(err)
	}
	virtual, err := CreateVirtualCiYamlFile(root, ".gitlab-ci.yml", entry)
	if err != nil {
		t.Fatal(err)
	}
	for _, actual := range []string{string(virtual.LintYaml), string(virtual.Combined.FileContent)} {
		_, generated, ok := strings.Cut(actual, "# Auto generated include block\n")
		if !ok {
			t.Fatalf("missing generated include block:\n%s", actual)
		}
		var want, got map[string]any
		if err := yaml.Unmarshal(entry.FileContent, &want); err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal([]byte(generated), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got["include"], want["include"]) {
			t.Fatalf("generated includes = %#v, want %#v", got["include"], want["include"])
		}
	}
}

func TestCreateVirtualCiYamlFile_IncludeAliases(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(root+"/local.yml", []byte("job:\n  script: echo hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		"alias within include": `include:
  - &a {remote: https://example.com/a.yml}
  - {remote: https://example.com/b.yml}
  - *a
  - {local: local.yml}
`,
		"alias outside include": `.remote: &a {remote: https://example.com/a.yml}
include:
  - *a
  - {remote: https://example.com/b.yml}
  - *a
  - {local: local.yml}
`,
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			entry, err := NewCiYamlFile([]byte(content))
			if err != nil {
				t.Fatal(err)
			}
			virtual, err := CreateVirtualCiYamlFile(root, ".gitlab-ci.yml", entry)
			if err != nil {
				t.Fatal(err)
			}
			for _, actual := range [][]byte{virtual.LintYaml, virtual.Combined.FileContent} {
				_, generated, ok := strings.Cut(string(actual), "# Auto generated include block\n")
				if !ok || !strings.Contains(generated, "*a") {
					t.Fatalf("generated include block lost alias:\n%s", actual)
				}
				// Parse the full document so aliases can resolve anchors outside the include block.
				parsed, err := NewCiYamlFile(actual)
				if err != nil {
					t.Fatal(err)
				}
				want := entry.ParsedYamlMap["include"]
				got := parsed.ParsedYamlMap["include"]
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("generated includes = %#v, want %#v", got, want)
				}
			}
		})
	}
}

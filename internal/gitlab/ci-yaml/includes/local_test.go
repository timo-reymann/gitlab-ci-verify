package includes

import (
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalInclude_Type(t *testing.T) {
	localInclude := &LocalInclude{}
	expectedType := "local"
	if localInclude.Type() != expectedType {
		t.Fatalf("Type() = %v, want %v", localInclude.Type(), expectedType)
	}
}

func TestLocalInclude_Equals(t *testing.T) {
	tests := []struct {
		name     string
		include1 *LocalInclude
		include2 Include
		expected bool
	}{
		{
			name: "equal includes",
			include1: &LocalInclude{
				Path: "test.yml",
			},
			include2: &LocalInclude{
				Path: "test.yml",
			},
			expected: true,
		},
		{
			name: "different paths",
			include1: &LocalInclude{
				Path: "test1.yml",
			},
			include2: &LocalInclude{
				Path: "test2.yml",
			},
			expected: false,
		},
		{
			name: "different types",
			include1: &LocalInclude{
				Path: "test.yml",
			},
			include2: &ProjectInclude{
				Project: "my-group/my-project",
				Files:   []string{"test.yml"},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.include1.Equals(tt.include2)
			if result != tt.expected {
				t.Fatalf("Equals() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNewLocalInclude(t *testing.T) {
	node := &yaml.Node{}
	path := "test.yml"
	localInclude := NewLocalInclude(node, path)

	if localInclude.Path != path {
		t.Fatalf("NewLocalInclude().Path = %v, want %v", localInclude.Path, path)
	}

	if localInclude.Node() != node {
		t.Fatalf("NewLocalInclude().Node() = %v, want %v", localInclude.Node(), node)
	}
}

func TestLocalInclude_IsGlobPattern(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "simple path",
			path:     "test.yml",
			expected: false,
		},
		{
			name:     "asterisk wildcard",
			path:     "*.yml",
			expected: true,
		},
		{
			name:     "directory with asterisk",
			path:     ".gitlab/ci/*.yml",
			expected: true,
		},
		{
			name:     "question mark is NOT a valid glob (GitLab only supports * and **)",
			path:     "test?.yml",
			expected: false,
		},
		{
			name:     "bracket is NOT a valid glob (GitLab only supports * and **)",
			path:     "test[0-9].yml",
			expected: false,
		},
		{
			name:     "double asterisk glob pattern",
			path:     ".gitlab/ci/**/*.yml",
			expected: true,
		},
		{
			name:     "path without wildcards",
			path:     "/absolute/path/test.yml",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localInclude := &LocalInclude{Path: tt.path}
			result := localInclude.IsGlobPattern()
			if result != tt.expected {
				t.Fatalf("IsGlobPattern() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestLocalInclude_HasUnsupportedGlobChars(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "simple path - no unsupported chars",
			path:     "test.yml",
			expected: false,
		},
		{
			name:     "asterisk wildcard - supported",
			path:     "*.yml",
			expected: false,
		},
		{
			name:     "double asterisk - supported",
			path:     ".gitlab/ci/**/*.yml",
			expected: false,
		},
		{
			name:     "question mark - unsupported",
			path:     "test?.yml",
			expected: true,
		},
		{
			name:     "bracket - unsupported",
			path:     "test[0-9].yml",
			expected: true,
		},
		{
			name:     "bracket range - unsupported",
			path:     "file[a-z].yml",
			expected: true,
		},
		{
			name:     "mixed supported and unsupported",
			path:     ".gitlab/ci/*.yml?",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localInclude := &LocalInclude{Path: tt.path}
			result := localInclude.HasUnsupportedGlobChars()
			if result != tt.expected {
				t.Fatalf("HasUnsupportedGlobChars() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestLocalInclude_ResolvePath(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		srcFile  string
		expected string
	}{
		{
			name:     "relative include with relative source file resolves from the project root",
			path:     "component.yml",
			srcFile:  ".gitlab-ci.yml",
			expected: "/project/root/component.yml",
		},
		{
			name:     "relative include with absolute source file resolves from the project root",
			path:     "component.yml",
			srcFile:  "/project/root/.gitlab-ci.yml",
			expected: "/project/root/component.yml",
		},
		{
			name:     "relative include from nested relative source file",
			path:     "component.yml",
			srcFile:  "templates/ci.test.yml",
			expected: "/project/root/component.yml",
		},
		{
			name:     "relative include from nested absolute source file",
			path:     "component.yml",
			srcFile:  "/project/root/templates/ci.test.yml",
			expected: "/project/root/component.yml",
		},
		{
			name:     "absolute include resolves from the project root",
			path:     "/.gitlab/ci/x.yml",
			srcFile:  "/project/root/.gitlab-ci.yml",
			expected: "/project/root/.gitlab/ci/x.yml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localInclude := &LocalInclude{Path: tt.path}
			result := localInclude.ResolvePath("/project/root", tt.srcFile)
			if result != tt.expected {
				t.Fatalf("ResolvePath() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestLocalInclude_ResolvePaths(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	ciDir := filepath.Join(tempDir, ".gitlab", "ci")
	err := os.MkdirAll(ciDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Create test files
	testFiles := []string{"a.yml", "b.yml", "c.yml"}
	for _, file := range testFiles {
		filePath := filepath.Join(ciDir, file)
		err := os.WriteFile(filePath, []byte("test: content"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	tests := []struct {
		name          string
		path          string
		srcFile       string
		expectedCount int
		expectError   bool
	}{
		{
			name:          "non-glob path",
			path:          ".gitlab/ci/a.yml",
			srcFile:       ".gitlab-ci.yml",
			expectedCount: 1,
			expectError:   false,
		},
		{
			name:          "glob pattern matching multiple files",
			path:          ".gitlab/ci/*.yml",
			srcFile:       ".gitlab-ci.yml",
			expectedCount: 3,
			expectError:   false,
		},
		{
			name:          "glob pattern matching no files",
			path:          ".gitlab/ci/*.json",
			srcFile:       ".gitlab-ci.yml",
			expectedCount: 0,
			expectError:   false,
		},
		{
			name:          "question mark treated as literal (not glob)",
			path:          ".gitlab/ci/?.yml",
			srcFile:       ".gitlab-ci.yml",
			expectedCount: 1, // Returns single path since ? is not a glob in GitLab
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localInclude := &LocalInclude{Path: tt.path}
			paths, err := localInclude.ResolvePaths(tempDir, tt.srcFile)

			if tt.expectError && err == nil {
				t.Fatalf("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(paths) != tt.expectedCount {
				t.Fatalf("ResolvePaths() returned %d paths, want %d", len(paths), tt.expectedCount)
			}

			// Verify paths are sorted
			for i := 1; i < len(paths); i++ {
				if paths[i-1] >= paths[i] {
					t.Fatalf("ResolvePaths() returned unsorted paths: %v", paths)
				}
			}
		})
	}
}

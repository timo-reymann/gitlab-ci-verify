package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestClient_LintCiYamlGraphQL(t *testing.T) {
	const content = "include:\n  - component: example.com/group/project/ci@$CI_COMMIT_SHA\n    inputs:\n      namespace: test\n"
	tests := []struct {
		name     string
		response string
		want     *CiLintResult
		wantErr  string
	}{
		{
			name:     "valid",
			response: `{"data":{"ciLint":{"errors":[],"config":{"status":"VALID","errors":[],"warnings":["warning"],"mergedYaml":"job: {}"}}}}`,
			want: &CiLintResult{
				Valid:      true,
				MergedYaml: "job: {}",
				Errors:     []string{},
				Warnings:   []string{"warning"},
			},
		},
		{
			name:     "invalid config",
			response: `{"data":{"ciLint":{"errors":[],"config":{"status":"INVALID","errors":["invalid YAML"],"warnings":[],"mergedYaml":null}}}}`,
			want: &CiLintResult{
				Errors:   []string{"invalid YAML"},
				Warnings: []string{},
			},
		},
		{
			name:     "GraphQL error",
			response: `{"errors":[{"message":"Field ciLint does not exist"}]}`,
			wantErr:  "Field ciLint does not exist",
		},
		{
			name:     "mutation error",
			response: `{"data":{"ciLint":{"errors":["Ref not found"],"config":null}}}`,
			wantErr:  "Ref not found",
		},
		{
			name:     "missing config",
			response: `{"data":{"ciLint":{"errors":[],"config":null}}}`,
			wantErr:  "missing config",
		},
		{
			name:     "unexpected status",
			response: `{"data":{"ciLint":{"errors":[],"config":{"status":"UNKNOWN"}}}}`,
			wantErr:  "unexpected GraphQL CI lint status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/graphql" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Private-Token") != "token" {
					t.Error("missing authentication token")
				}
				var payload struct {
					Query     string `json:"query"`
					Variables struct {
						Input map[string]any `json:"input"`
					} `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Errorf("decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				want := map[string]any{
					"projectPath": "group/project",
					"content":     content,
					"ref":         "feature-branch",
					"dryRun":      false,
				}
				if diff := cmp.Diff(want, payload.Variables.Input); diff != "" {
					t.Errorf("unexpected input (-want +got):\n%s", diff)
				}
				if payload.Query != ciLintMutation {
					t.Error("unexpected GraphQL query")
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()

			client := NewClient(server.URL, "token")
			got, err := client.LintCiYaml(context.Background(), "group/project", []byte(content), "feature-branch", false)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("unexpected result (-want +got):\n%s", diff)
			}
		})
	}
}

package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/format-conversion"
)

const ciLintMutation = `mutation Lint($input: CiLintInput!) {
  ciLint(input: $input) {
    errors
    config {
      status
      errors
      warnings
      mergedYaml
    }
  }
}`

// lintCiYamlGraphQL validates custom YAML in the context of a ref without simulating a pipeline.
func (g *Client) lintCiYamlGraphQL(ctx context.Context, projectSlug string, ciYaml []byte, ref string) (*CiLintResult, error) {
	payload, err := format_conversion.ToJson(map[string]any{
		"query": ciLintMutation,
		"variables": map[string]any{
			"input": map[string]any{
				"projectPath": projectSlug,
				"content":     string(ciYaml),
				"ref":         ref,
				"dryRun":      false,
			},
		},
	})
	if err != nil {
		return nil, err
	}

	req, err := g.NewRequestWithContext(ctx, http.MethodPost, "/api/graphql", payload)
	if err != nil {
		return nil, err
	}

	res, err := g.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err := res.CheckStatus(); err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("GraphQL CI lint request failed: HTTP %d", res.StatusCode)
	}

	var response struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
		Data struct {
			CiLint *struct {
				Errors []string `json:"errors"`
				Config *struct {
					Status     string   `json:"status"`
					Errors     []string `json:"errors"`
					Warnings   []string `json:"warnings"`
					MergedYaml string   `json:"mergedYaml"`
				} `json:"config"`
			} `json:"ciLint"`
		} `json:"data"`
	}
	if err := res.UnmarshalJson(&response); err != nil {
		return nil, fmt.Errorf("decode GraphQL CI lint response: %w", err)
	}

	if len(response.Errors) > 0 {
		messages := make([]string, 0, len(response.Errors))
		for _, e := range response.Errors {
			messages = append(messages, e.Message)
		}
		return nil, fmt.Errorf("GraphQL CI lint request failed: %s", strings.Join(messages, "; "))
	}
	if response.Data.CiLint == nil {
		return nil, fmt.Errorf("GraphQL CI lint response is missing ciLint")
	}
	lint := response.Data.CiLint
	if len(lint.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL CI lint mutation failed: %s", strings.Join(lint.Errors, "; "))
	}
	if lint.Config == nil {
		return nil, fmt.Errorf("GraphQL CI lint response is missing config")
	}
	config := lint.Config
	if config.Status != "VALID" && config.Status != "INVALID" {
		return nil, fmt.Errorf("unexpected GraphQL CI lint status: %q", config.Status)
	}

	return &CiLintResult{
		Valid:      config.Status == "VALID",
		MergedYaml: config.MergedYaml,
		Errors:     config.Errors,
		Warnings:   config.Warnings,
	}, nil
}

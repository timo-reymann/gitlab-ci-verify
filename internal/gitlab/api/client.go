package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/format-conversion"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/httputils"
	"github.com/timo-reymann/gitlab-ci-verify/v2/internal/logging"
)

// Client to access the gitlab api
type Client struct {
	apiBaseUrl string
	token      string
	httpClient *http.Client
}

// Do the http request to the gitlab api
func (g *Client) Do(r *Request) (*Response, error) {
	logging.Debug("perform gitlab api request", r.Method, r.path, "against API host", g.apiBaseUrl)
	res, err := g.httpClient.Do(r.Request)
	if err != nil {
		return nil, err
	}

	return &Response{res}, err
}

// NewRequest creates a new request prefixing it with the base url and adding the GitLab access token
func (g *Client) NewRequest(method, path string, payload []byte) (*Request, error) {
	return NewRequest(context.Background(), method, g.apiBaseUrl, path, g.token, payload)
}

// NewRequestWithContext creates a new request prefixing it with the base url and adding the GitLab access token bound to a context
func (g *Client) NewRequestWithContext(ctx context.Context, method, path string, payload []byte) (*Request, error) {
	return NewRequest(ctx, method, g.apiBaseUrl, path, g.token, payload)
}

// LintCiYaml against the api for a project
// When ref is not empty, the lint API validates the pipeline in the context of the given branch or tag instead of the
// default branch of the project. Use GraphQL for static validation with a ref, because the REST API
// only honors the ref during pipeline simulation.
func (g *Client) LintCiYaml(ctx context.Context, projectSlug string, ciYaml []byte, ref string, dryRun bool) (*CiLintResult, error) {
	if ref != "" && !dryRun {
		return g.lintCiYamlGraphQL(ctx, projectSlug, ciYaml, ref)
	}

	payload := map[string]any{
		"content": string(ciYaml),
	}
	if ref != "" && dryRun {
		payload["ref"] = ref
		payload["dry_run"] = true
	}

	wrapped, err := format_conversion.ToJson(payload)
	if err != nil {
		return nil, err
	}

	req, err := g.NewRequestWithContext(ctx, "POST", fmt.Sprintf("/api/v4/projects/%s/ci/lint", url.QueryEscape(projectSlug)), wrapped)
	if err != nil {
		return nil, err
	}

	query := req.URL.Query()
	query.Set("include_merged_yaml", "true")
	req.URL.RawQuery = query.Encode()

	res, err := g.Do(req)
	if err != nil {
		return nil, err
	}

	if err := res.CheckStatus(); err != nil {
		return nil, err
	}

	var lintResult = &CiLintResult{}
	if err = res.UnmarshalJson(lintResult); err != nil {
		if err == io.EOF {
			err = errors.New("unable to read response from lint API")
		}
		return nil, err
	}

	return lintResult, nil
}

// NewClient creates a new api client instance for the gitlab api
func NewClient(baseUrl string, token string) *Client {
	protocolPrefix := ""
	if !strings.HasPrefix(baseUrl, "http") {
		protocolPrefix = "https://"
	}

	return &Client{
		apiBaseUrl: protocolPrefix + strings.TrimSuffix(baseUrl, "/") + "/",
		token:      token,
		httpClient: httputils.NewRetryableClient(),
	}
}

// Prioritized list of token sources
var tokenSources = []TokenSource{
	NetRcTokenSource{},
	VaultTokenSource{},
	EnvVarTokenSource{},
}

// NewClientWithMultiTokenSources creates a new client instance for the gitlab api, taking multiple sources for the token
// The order is as following
// 1. The Token specified via parameter is non-empty
// 2. Try to look up tokenSources and use the first one without an error and return a non-empty string
func NewClientWithMultiTokenSources(baseUrl string, token string) *Client {
	if token != "" && !strings.Contains(token, "://") {
		return NewClient(baseUrl, token)
	}

	hints := TokenSourceLookupHints{
		ExistingToken: token,
		BaseUrl:       baseUrl,
	}

	for _, src := range tokenSources {
		token, err := src.Lookup(hints)
		if err != nil {
			logging.Debug(fmt.Sprintf("Failed to lookup token for token source %v: %s", reflect.TypeOf(src), err.Error()))
			continue
		}

		if token == "" {
			logging.Debug(fmt.Sprintf("Token for token source %v is empty", reflect.TypeOf(src)))
			continue
		}

		return NewClient(baseUrl, token)
	}

	// fallback is the GITLAB_TOKEN env var
	return NewClient(baseUrl, token)
}

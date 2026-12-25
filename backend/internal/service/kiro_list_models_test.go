//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestKiroListAvailableModelsPaginatesAndUsesProfileArn(t *testing.T) {
	account := &Account{
		ID:       7,
		Platform: PlatformKiro,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"api_region": "us-east-1",
		},
	}
	var requests []*http.Request
	var reqBodies []string
	do := func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req)
		rawBody, _ := io.ReadAll(req.Body)
		reqBodies = append(reqBodies, string(rawBody))
		body := `{"models":[{"modelId":"claude-opus-5.5"}],"nextToken":""}`
		if len(requests) == 1 {
			body = `{"models":[{"modelId":"claude-opus-5.5"},{"modelId":"gpt-5.6-sol"}],"nextToken":"page-2"}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	}

	ids, err := kiroListAvailableModelIDsWithDo(context.Background(), account, "token", do)
	require.NoError(t, err)
	require.Equal(t, []string{"claude-opus-5.5", "gpt-5.6-sol"}, ids)
	require.Len(t, requests, 2)

	first := requests[0].URL
	require.Equal(t, http.MethodPost, requests[0].Method)
	require.Equal(t, "management.us-east-1.kiro.dev", first.Host)
	require.Equal(t, "/", first.Path)
	require.Equal(t, "Bearer token", requests[0].Header.Get("Authorization"))
	require.Equal(t, "application/x-amz-json-1.0", requests[0].Header.Get("Content-Type"))
	require.Equal(t, "KiroControlPlaneBearerService.ListAvailableModels", requests[0].Header.Get("X-Amz-Target"))
	require.Contains(t, reqBodies[0], `"origin":"AI_EDITOR"`)
	require.Contains(t, reqBodies[0], kiroBuilderIDProfileARN)
	require.Contains(t, reqBodies[1], `"nextToken":"page-2"`)
	require.Equal(t, []string{"claude-opus-5-5", "claude-opus-5-5-thinking", "gpt-5.6-sol"}, kiroSyncPublicModelNames(ids))
	_, metadata := kiroPublicCatalog(ids)
	require.Equal(t, "claude-opus-5.5", metadata["claude-opus-5-5"].ID)
	require.Equal(t, "claude-opus-5.5", metadata["claude-opus-5-5-thinking"].ID)
	require.Equal(t, "gpt-5.6-sol", metadata["gpt-5.6-sol"].ID)
}

func TestKiroListAvailableModelsRetriesForbiddenRegion(t *testing.T) {
	account := &Account{
		Platform: PlatformKiro,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"api_region": "us-east-1",
		},
	}
	var hosts []string
	do := func(req *http.Request) (*http.Response, error) {
		hosts = append(hosts, req.URL.Host)
		if req.URL.Host == "management.us-east-1.kiro.dev" {
			return &http.Response{
				StatusCode: http.StatusForbidden,
				Body:       io.NopCloser(strings.NewReader(`{"message":"forbidden"}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"models":[{"modelId":"claude-sonnet-5"}]}`)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	}

	ids, err := kiroListAvailableModelIDsWithDo(context.Background(), account, "token", do)
	require.NoError(t, err)
	require.Equal(t, []string{"claude-sonnet-5"}, ids)
	require.Equal(t, []string{"management.us-east-1.kiro.dev", "management.eu-central-1.kiro.dev"}, hosts)
}

func TestKiroListAvailableModelsAPIKeyOmitsProfileArn(t *testing.T) {
	account := &Account{
		Platform: PlatformKiro,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key": "ksk_test",
		},
	}
	do := func(req *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "q.us-east-1.amazonaws.com", req.URL.Host)
		require.Empty(t, req.URL.Query().Get("profileArn"))
		require.Equal(t, []string{"API_KEY"}, req.Header["TokenType"])
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"models":[{"modelId":"claude-opus-5"}]}`)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	}

	ids, err := kiroListAvailableModelIDsWithDo(context.Background(), account, "ksk_test", do)
	require.NoError(t, err)
	require.Equal(t, []string{"claude-opus-5"}, ids)
	require.Equal(t, []string{"claude-opus-5", "claude-opus-5-thinking"}, kiroSyncPublicModelNames(ids))
}

func TestKiroListAvailableModelsStopsAfterTenPages(t *testing.T) {
	account := &Account{Platform: PlatformKiro, Type: AccountTypeOAuth}
	calls := 0
	do := func(req *http.Request) (*http.Response, error) {
		calls++
		body := `{"models":[{"modelId":"claude-opus-5"}],"nextToken":"more"}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	}

	ids, err := kiroListAvailableModelIDsWithDo(context.Background(), account, "token", do)
	require.NoError(t, err)
	require.Equal(t, kiroListModelsMaxPages, calls)
	require.Equal(t, []string{"claude-opus-5"}, ids)
}

func TestBuildKiroRelayModelsRequestUsesBaseURL(t *testing.T) {
	svc := &AccountTestService{cfg: &config.Config{Security: config.SecurityConfig{
		URLAllowlist: config.URLAllowlistConfig{Enabled: false},
	}}}
	account := &Account{
		Platform: PlatformKiro,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "relay-key",
			"base_url": "https://relay.example.com/v1",
		},
	}

	req, err := svc.buildKiroRelayModelsRequest(context.Background(), account)
	require.NoError(t, err)
	require.Equal(t, "https://relay.example.com/v1/models", req.URL.String())
	require.Equal(t, "relay-key", req.Header.Get("x-api-key"))
	require.Equal(t, "2023-06-01", req.Header.Get("anthropic-version"))
}

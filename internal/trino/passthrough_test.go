package trino

import (
	"context"
	"net/http"
	"testing"

	"github.com/tuannvm/mcp-trino/internal/config"
	oauth "github.com/tuannvm/oauth-mcp-proxy"
)

// captureRoundTripper records the last request instead of sending it.
type captureRoundTripper struct {
	lastReq *http.Request
}

func (c *captureRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	c.lastReq = req
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func doRequest(t *testing.T, cfg *config.TrinoConfig, ctx context.Context) *http.Request {
	t.Helper()
	capture := &captureRoundTripper{}
	rt := &headerRoundTripper{base: capture, config: cfg}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://trino:8080/v1/statement", nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}
	return capture.lastReq
}

func TestPassthroughInjectsBearerToken(t *testing.T) {
	cfg := &config.TrinoConfig{OAuthPassthrough: true}
	ctx := oauth.WithOAuthToken(context.Background(), "zitadel-jwt-token")
	got := doRequest(t, cfg, ctx).Header.Get("Authorization")
	if got != "Bearer zitadel-jwt-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer zitadel-jwt-token")
	}
}

func TestPassthroughDisabledDoesNotInject(t *testing.T) {
	cfg := &config.TrinoConfig{OAuthPassthrough: false}
	ctx := oauth.WithOAuthToken(context.Background(), "zitadel-jwt-token")
	if got := doRequest(t, cfg, ctx).Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, want empty when passthrough disabled", got)
	}
}

func TestPassthroughNoTokenNoHeader(t *testing.T) {
	cfg := &config.TrinoConfig{OAuthPassthrough: true}
	if got := doRequest(t, cfg, context.Background()).Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, want empty when no token in ctx", got)
	}
}

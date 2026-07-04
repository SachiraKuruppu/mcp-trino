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

	// Pre-set Basic auth header to verify it's replaced
	capture := &captureRoundTripper{}
	rt := &headerRoundTripper{base: capture, config: cfg}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://trino:8080/v1/statement", nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Authorization", "Basic stale-service-creds")
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}
	got := capture.lastReq.Header.Get("Authorization")
	if got != "Bearer zitadel-jwt-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer zitadel-jwt-token")
	}
}

func TestPassthroughDisabledDoesNotInject(t *testing.T) {
	cfg := &config.TrinoConfig{OAuthPassthrough: false}
	ctx := oauth.WithOAuthToken(context.Background(), "zitadel-jwt-token")

	// Pre-set Basic auth header to verify it's preserved when passthrough is disabled
	capture := &captureRoundTripper{}
	rt := &headerRoundTripper{base: capture, config: cfg}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://trino:8080/v1/statement", nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Authorization", "Basic stale-service-creds")
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}
	got := capture.lastReq.Header.Get("Authorization")
	if got != "Basic stale-service-creds" {
		t.Errorf("Authorization = %q, want %q when passthrough disabled", got, "Basic stale-service-creds")
	}
}

func TestPassthroughNoTokenNoHeader(t *testing.T) {
	cfg := &config.TrinoConfig{OAuthPassthrough: true}

	// Pre-set Basic auth header to verify it's deleted when no token available
	capture := &captureRoundTripper{}
	rt := &headerRoundTripper{base: capture, config: cfg}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://trino:8080/v1/statement", nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Authorization", "Basic stale-service-creds")
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}
	got := capture.lastReq.Header.Get("Authorization")
	if got != "" {
		t.Errorf("Authorization = %q, want empty when no token in ctx and passthrough enabled", got)
	}
}

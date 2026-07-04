package mcp

import (
	"testing"

	"github.com/tuannvm/mcp-trino/internal/config"
)

func TestOAuthConfigFixedRedirectURIFromEnv(t *testing.T) {
	t.Setenv("OAUTH_FIXED_REDIRECT_URI", "https://mcp.example.com/oauth/callback")
	cfg := trinoConfigToOAuthConfig(&config.TrinoConfig{})
	if cfg.FixedRedirectURI != "https://mcp.example.com/oauth/callback" {
		t.Errorf("FixedRedirectURI = %q, want env value", cfg.FixedRedirectURI)
	}
}

func TestOAuthConfigScopesFromEnv(t *testing.T) {
	t.Setenv("OAUTH_SCOPES", "openid,profile,email,offline_access")
	cfg := trinoConfigToOAuthConfig(&config.TrinoConfig{})
	want := []string{"openid", "profile", "email", "offline_access"}
	if len(cfg.Scopes) != len(want) {
		t.Fatalf("Scopes = %v, want %v", cfg.Scopes, want)
	}
	for i := range want {
		if cfg.Scopes[i] != want[i] {
			t.Errorf("Scopes[%d] = %q, want %q", i, cfg.Scopes[i], want[i])
		}
	}
}

func TestOAuthConfigScopesDefaultEmpty(t *testing.T) {
	cfg := trinoConfigToOAuthConfig(&config.TrinoConfig{})
	if len(cfg.Scopes) != 0 {
		t.Errorf("Scopes = %v, want empty (oauth-mcp-proxy applies its own default)", cfg.Scopes)
	}
}

package config

import "testing"

func TestOAuthPassthroughDefaultsFalse(t *testing.T) {
	cfg, err := NewTrinoConfig()
	if err != nil {
		t.Fatalf("NewTrinoConfig failed: %v", err)
	}
	if cfg.OAuthPassthrough {
		t.Error("OAuthPassthrough should default to false")
	}
}

func TestOAuthPassthroughEnabledFromEnv(t *testing.T) {
	t.Setenv("TRINO_OAUTH_PASSTHROUGH", "true")
	cfg, err := NewTrinoConfig()
	if err != nil {
		t.Fatalf("NewTrinoConfig failed: %v", err)
	}
	if !cfg.OAuthPassthrough {
		t.Error("OAuthPassthrough should be true when TRINO_OAUTH_PASSTHROUGH=true")
	}
}

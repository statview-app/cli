package config

import "testing"

func TestLoadFromDSN(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "https://statview.app/my-project/secret-key")
	// Ensure stray individual vars don't interfere.
	t.Setenv("STATVIEW_ENDPOINT", "")
	t.Setenv("STATVIEW_PROJECT_ID", "")
	t.Setenv("STATVIEW_API_KEY", "")
	t.Setenv("STATVIEW_VERIFY_SSL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Endpoint != "https://statview.app" {
		t.Errorf("Endpoint = %q, want https://statview.app", cfg.Endpoint)
	}
	if cfg.ProjectID != "my-project" {
		t.Errorf("ProjectID = %q, want my-project", cfg.ProjectID)
	}
	if cfg.APIKey != "secret-key" {
		t.Errorf("APIKey = %q, want secret-key", cfg.APIKey)
	}
	if !cfg.VerifySSL {
		t.Errorf("VerifySSL = false, want true (default)")
	}
}

func TestLoadFromDSNCustomHost(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "https://stats.example.com/proj/key")
	t.Setenv("STATVIEW_PROJECT_ID", "")
	t.Setenv("STATVIEW_API_KEY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Endpoint != "https://stats.example.com" {
		t.Errorf("Endpoint = %q, want https://stats.example.com", cfg.Endpoint)
	}
}

func TestLoadFromIndividualVars(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "")
	t.Setenv("STATVIEW_ENDPOINT", "https://statview.app")
	t.Setenv("STATVIEW_PROJECT_ID", "proj")
	t.Setenv("STATVIEW_API_KEY", "key")
	t.Setenv("STATVIEW_VERIFY_SSL", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ProjectID != "proj" || cfg.APIKey != "key" {
		t.Errorf("got project=%q key=%q, want proj/key", cfg.ProjectID, cfg.APIKey)
	}
	if cfg.VerifySSL {
		t.Errorf("VerifySSL = true, want false")
	}
}

func TestLoadDefaultsEndpoint(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "")
	t.Setenv("STATVIEW_ENDPOINT", "")
	t.Setenv("STATVIEW_PROJECT_ID", "proj")
	t.Setenv("STATVIEW_API_KEY", "key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Endpoint != defaultEndpoint {
		t.Errorf("Endpoint = %q, want %q", cfg.Endpoint, defaultEndpoint)
	}
}

func TestLoadMissingCredentials(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "")
	t.Setenv("STATVIEW_ENDPOINT", "")
	t.Setenv("STATVIEW_PROJECT_ID", "")
	t.Setenv("STATVIEW_API_KEY", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing credentials, got nil")
	}
}

func TestLoadInvalidDSN(t *testing.T) {
	t.Setenv("STATVIEW_DSN", "https://statview.app/only-project")
	t.Setenv("STATVIEW_PROJECT_ID", "")
	t.Setenv("STATVIEW_API_KEY", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for DSN without api_key, got nil")
	}
}

// Package config loads Statview credentials the same way the satellite package
// does: from environment variables (optionally seeded by a .env file in the
// current working directory), resolving either a combined STATVIEW_DSN or the
// individual STATVIEW_* variables.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const defaultEndpoint = "https://statview.app"

// Config holds the resolved connection details needed to talk to the Statview
// API.
type Config struct {
	Endpoint  string // e.g. https://statview.app (no trailing slash)
	ProjectID string
	APIKey    string // project setup token, used for the timeline endpoint
	APIToken  string // personal access token, used for the authenticated API (metrics, ...)
	VerifySSL bool
}

// Load reads ./.env (if present) into the environment, then resolves the
// configuration. Existing shell environment variables take precedence over
// values in the .env file, matching godotenv's non-overriding semantics.
func Load() (*Config, error) {
	// A missing .env file is not an error: credentials may come from real
	// environment variables (e.g. in CI).
	_ = godotenv.Load()

	cfg := &Config{
		Endpoint:  defaultEndpoint,
		VerifySSL: parseBool(os.Getenv("STATVIEW_VERIFY_SSL"), true),
	}

	if dsn := strings.TrimSpace(os.Getenv("STATVIEW_DSN")); dsn != "" {
		if err := applyDSN(cfg, dsn); err != nil {
			return nil, err
		}
	} else {
		if ep := strings.TrimSpace(os.Getenv("STATVIEW_ENDPOINT")); ep != "" {
			cfg.Endpoint = ep
		}
		cfg.ProjectID = strings.TrimSpace(os.Getenv("STATVIEW_PROJECT_ID"))
		cfg.APIKey = strings.TrimSpace(os.Getenv("STATVIEW_API_KEY"))
	}

	// The personal access token is only needed by the authenticated API
	// (metrics, ...), so it always comes from its own variable and never from
	// the project-scoped DSN.
	cfg.APIToken = strings.TrimSpace(os.Getenv("STATVIEW_API_TOKEN"))

	cfg.Endpoint = strings.TrimRight(cfg.Endpoint, "/")

	// Require a project plus at least one credential. Which credential a given
	// command needs is enforced by that command (timeline needs the project
	// key; metrics needs the personal token).
	if cfg.ProjectID == "" || (cfg.APIKey == "" && cfg.APIToken == "") {
		return nil, fmt.Errorf(
			"missing Statview credentials: set STATVIEW_DSN (https://endpoint/project_id/api_key) " +
				"or STATVIEW_PROJECT_ID with STATVIEW_API_KEY and/or STATVIEW_API_TOKEN, " +
				"e.g. in a .env file in this directory")
	}

	return cfg, nil
}

// applyDSN parses a DSN of the form scheme://host/project_id/api_key, mirroring
// registerDsn() in the satellite SatelliteServiceProvider.
func applyDSN(cfg *Config, dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("invalid STATVIEW_DSN: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid STATVIEW_DSN %q: expected https://endpoint/project_id/api_key", dsn)
	}

	// Path looks like "/project_id/api_key"; splitting on "/" yields
	// ["", "project_id", "api_key"], matching the PHP explode() indices [1] and [2].
	parts := strings.Split(u.Path, "/")
	if len(parts) < 3 || parts[1] == "" || parts[2] == "" {
		return fmt.Errorf("invalid STATVIEW_DSN %q: expected https://endpoint/project_id/api_key", dsn)
	}

	cfg.Endpoint = u.Scheme + "://" + u.Host
	cfg.ProjectID = parts[1]
	cfg.APIKey = parts[2]
	return nil
}

// parseBool interprets common truthy/falsey strings, falling back to def when
// the value is empty or unrecognised.
func parseBool(raw string, def bool) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}
	if b, err := strconv.ParseBool(raw); err == nil {
		return b
	}
	switch strings.ToLower(raw) {
	case "yes", "on":
		return true
	case "no", "off":
		return false
	}
	return def
}

// Package selfupdate replaces the running binary with the latest GitHub
// release asset for the current platform.
package selfupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const (
	repo   = "statview-app/cli"
	binary = "statview"
)

// Base URLs are package variables so tests can point them at a local server.
var (
	apiBaseURL     = "https://api.github.com"
	releaseBaseURL = "https://github.com"
)

// Release describes the subset of the GitHub release API we consume.
type Release struct {
	TagName string `json:"tag_name"`
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second}
}

// AssetName is the release asset for the current platform, e.g.
// "statview-linux-amd64".
func AssetName() string {
	return fmt.Sprintf("%s-%s-%s", binary, runtime.GOOS, runtime.GOARCH)
}

// DownloadURL builds the release asset URL for a specific tag.
func DownloadURL(tag string) string {
	return fmt.Sprintf("%s/%s/releases/download/%s/%s", releaseBaseURL, repo, tag, AssetName())
}

// LatestRelease returns the latest published release for the CLI repo.
func LatestRelease(ctx context.Context) (Release, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", apiBaseURL, repo)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := httpClient().Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("querying latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub API returned %s", resp.Status)
	}

	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return Release{}, fmt.Errorf("decoding release: %w", err)
	}
	if rel.TagName == "" {
		return Release{}, fmt.Errorf("latest release has no tag name")
	}

	return rel, nil
}

// Apply downloads the asset at url and atomically replaces the currently
// running executable with it. On Unix the running binary can be swapped via
// rename because the open inode is preserved.
func Apply(ctx context.Context, url string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locating current executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}

	return applyTo(ctx, url, exePath)
}

// applyTo downloads url and atomically replaces exePath with it.
func applyTo(ctx context.Context, url, exePath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("downloading %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s: %s", url, resp.Status)
	}

	// Stage the new binary next to the target so the final rename is atomic
	// (same filesystem). A failed download therefore never leaves a partially
	// written executable in place.
	dir := filepath.Dir(exePath)
	tmp, err := os.CreateTemp(dir, ".statview-update-*")
	if err != nil {
		return fmt.Errorf("cannot write to %s: %w (try re-running with sudo)", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath) // no-op once the rename succeeds

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return fmt.Errorf("writing update: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, exePath); err != nil {
		return fmt.Errorf("replacing %s: %w (try re-running with sudo)", exePath, err)
	}

	return nil
}

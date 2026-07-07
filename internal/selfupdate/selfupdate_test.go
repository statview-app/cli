package selfupdate

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAssetName(t *testing.T) {
	want := fmt.Sprintf("statview-%s-%s", runtime.GOOS, runtime.GOARCH)
	if got := AssetName(); got != want {
		t.Fatalf("AssetName() = %q, want %q", got, want)
	}
}

func TestDownloadURL(t *testing.T) {
	want := fmt.Sprintf("https://github.com/statview-app/cli/releases/download/v1.2.3/%s", AssetName())
	if got := DownloadURL("v1.2.3"); got != want {
		t.Fatalf("DownloadURL() = %q, want %q", got, want)
	}
}

func TestLatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/statview-app/cli/releases/latest" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		fmt.Fprint(w, `{"tag_name":"v9.9.9"}`)
	}))
	defer srv.Close()

	prev := apiBaseURL
	apiBaseURL = srv.URL
	defer func() { apiBaseURL = prev }()

	rel, err := LatestRelease(context.Background())
	if err != nil {
		t.Fatalf("LatestRelease() error: %v", err)
	}
	if rel.TagName != "v9.9.9" {
		t.Fatalf("TagName = %q, want v9.9.9", rel.TagName)
	}
}

func TestLatestReleaseHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	prev := apiBaseURL
	apiBaseURL = srv.URL
	defer func() { apiBaseURL = prev }()

	if _, err := LatestRelease(context.Background()); err == nil {
		t.Fatal("expected an error for a 404 response, got nil")
	}
}

// TestApply verifies the download-and-swap replaces a target file in place. It
// operates on a copy so it never touches the real test binary.
func TestApply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "new-binary-contents")
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "statview")
	if err := os.WriteFile(target, []byte("old-binary-contents"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := applyTo(context.Background(), srv.URL, target); err != nil {
		t.Fatalf("applyTo() error: %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new-binary-contents" {
		t.Fatalf("target contents = %q, want %q", got, "new-binary-contents")
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("target is not executable, mode = %v", info.Mode())
	}
}

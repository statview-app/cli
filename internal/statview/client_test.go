package statview

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/statview/cli/internal/config"
)

func TestPostTimelineRequest(t *testing.T) {
	var (
		gotPath   string
		gotAuth   string
		gotAccept string
		gotBody   map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAccept = r.Header.Get("Accept")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-1",
		APIKey:    "secret",
		VerifySSL: true,
	})

	err := client.PostTimeline(TimelinePayload{
		Title: "Deploy",
		Body:  "v1.2 is live",
		Type:  PostTypeSuccess,
		Icon:  "✅",
		Tags:  []string{"deploy", "backend"},
	})
	if err != nil {
		t.Fatalf("PostTimeline() error = %v", err)
	}

	if gotPath != "/api/timeline/proj-1" {
		t.Errorf("path = %q, want /api/timeline/proj-1", gotPath)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("auth = %q, want Bearer secret", gotAuth)
	}
	if gotAccept != "application/json" {
		t.Errorf("accept = %q, want application/json", gotAccept)
	}
	if gotBody["title"] != "Deploy" || gotBody["body"] != "v1.2 is live" {
		t.Errorf("unexpected body: %#v", gotBody)
	}
	if gotBody["type"] != "success" {
		t.Errorf("type = %v, want success", gotBody["type"])
	}
	if _, ok := gotBody["actions"].([]any); !ok {
		t.Errorf("actions should serialize as an array, got %#v", gotBody["actions"])
	}
	gotTags, ok := gotBody["tags"].([]any)
	if !ok || len(gotTags) != 2 || gotTags[0] != "deploy" || gotTags[1] != "backend" {
		t.Errorf("tags = %#v, want [deploy backend]", gotBody["tags"])
	}
}

func TestPostTimelineNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid api key"))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-1",
		APIKey:    "wrong",
		VerifySSL: true,
	})

	err := client.PostTimeline(TimelinePayload{Title: "x", Body: "y", Type: PostTypeDefault, Icon: "📣"})
	if err == nil {
		t.Fatal("expected error for 401 response, got nil")
	}
}

package statview

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/statview/cli/internal/config"
)

func TestPushMetrics(t *testing.T) {
	var gotAuth, gotPath string
	var gotBody metricsRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"recorded":2}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
		VerifySSL: true,
	})

	recorded, err := client.PushMetrics([]Metric{
		{Code: "orders.today", Value: 1280, Type: "gauge", Label: "Orders today"},
		{Code: "queue.depth", Value: 0, Unit: "ms"},
	})
	if err != nil {
		t.Fatalf("PushMetrics() error = %v", err)
	}

	if recorded != 2 {
		t.Errorf("recorded = %d, want 2", recorded)
	}
	if gotAuth != "Bearer personal-token" {
		t.Errorf("Authorization = %q, want Bearer personal-token", gotAuth)
	}
	if gotPath != "/api/projects/proj-123/metrics" {
		t.Errorf("path = %q, want /api/projects/proj-123/metrics", gotPath)
	}
	if len(gotBody.Metrics) != 2 {
		t.Fatalf("server received %d metrics, want 2", len(gotBody.Metrics))
	}
	// A legitimate zero value must be transmitted, not dropped by omitempty.
	if gotBody.Metrics[1].Value != 0 || gotBody.Metrics[1].Code != "queue.depth" {
		t.Errorf("second metric = %+v, want code=queue.depth value=0", gotBody.Metrics[1])
	}
}

func TestPushMetricsRequiresToken(t *testing.T) {
	client := NewClient(&config.Config{
		Endpoint:  "https://statview.app",
		ProjectID: "proj-123",
		APIToken:  "", // not set
	})

	_, err := client.PushMetrics([]Metric{{Code: "x", Value: 1}})
	if err == nil {
		t.Fatal("expected an error when STATVIEW_API_TOKEN is missing, got nil")
	}
	if !strings.Contains(err.Error(), "STATVIEW_API_TOKEN") {
		t.Errorf("error %q should mention STATVIEW_API_TOKEN", err)
	}
}

func TestPushMetricsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"message":"validation failed"}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
	})

	if _, err := client.PushMetrics([]Metric{{Code: "x", Value: 1}}); err == nil {
		t.Fatal("expected an error for a 422 response, got nil")
	}
}

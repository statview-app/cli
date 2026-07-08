package statview

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/statview/cli/internal/config"
)

func TestOpenIncident(t *testing.T) {
	var gotAuth, gotPath string
	var gotBody IncidentPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":7,"status":"open","severity":"high","assigned_to":"On Call"}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
		VerifySSL: true,
	})

	result, err := client.OpenIncident(IncidentPayload{
		Title:    "Queue backed up",
		Severity: "high",
		Assignee: "oncall@example.com",
	})
	if err != nil {
		t.Fatalf("OpenIncident() error = %v", err)
	}

	if result.ID != 7 || result.AssignedTo != "On Call" {
		t.Errorf("result = %+v, want id=7 assigned_to=On Call", result)
	}
	if gotAuth != "Bearer personal-token" {
		t.Errorf("Authorization = %q, want Bearer personal-token", gotAuth)
	}
	if gotPath != "/api/projects/proj-123/incidents" {
		t.Errorf("path = %q, want /api/projects/proj-123/incidents", gotPath)
	}
	if gotBody.Title != "Queue backed up" || gotBody.Severity != "high" || gotBody.Assignee != "oncall@example.com" {
		t.Errorf("body = %+v, want title/severity/assignee set", gotBody)
	}
}

func TestAssignIncident(t *testing.T) {
	var gotPath string
	var gotBody assignPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":42,"assigned_to":"On Call"}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
		VerifySSL: true,
	})

	result, err := client.AssignIncident(42, "On Call", false)
	if err != nil {
		t.Fatalf("AssignIncident() error = %v", err)
	}

	if result.ID != 42 || result.AssignedTo != "On Call" {
		t.Errorf("result = %+v, want id=42 assigned_to=On Call", result)
	}
	if gotPath != "/api/projects/proj-123/incidents/42/assign" {
		t.Errorf("path = %q, want /api/projects/proj-123/incidents/42/assign", gotPath)
	}
	if gotBody.Assignee != "On Call" || gotBody.Unassign {
		t.Errorf("body = %+v, want assignee=On Call unassign=false", gotBody)
	}
}

func TestUnassignIncident(t *testing.T) {
	var gotBody assignPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":42,"assigned_to":null}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
		VerifySSL: true,
	})

	if _, err := client.AssignIncident(42, "", true); err != nil {
		t.Fatalf("AssignIncident() error = %v", err)
	}

	if !gotBody.Unassign {
		t.Errorf("body = %+v, want unassign=true", gotBody)
	}
}

func TestOpenIncidentRequiresToken(t *testing.T) {
	client := NewClient(&config.Config{
		Endpoint:  "https://statview.app",
		ProjectID: "proj-123",
		APIToken:  "", // not set
	})

	if _, err := client.OpenIncident(IncidentPayload{Title: "x", Severity: "high"}); err == nil {
		t.Fatal("OpenIncident() expected an error when the API token is missing")
	}
}

func TestOpenIncidentSurfacesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"message":"No team member matches assignee [x]."}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Endpoint:  srv.URL,
		ProjectID: "proj-123",
		APIToken:  "personal-token",
		VerifySSL: true,
	})

	_, err := client.OpenIncident(IncidentPayload{Title: "x", Severity: "high", Assignee: "x"})
	if err == nil {
		t.Fatal("OpenIncident() expected an error for a 422 response")
	}
}

func TestValidSeverity(t *testing.T) {
	for _, s := range []string{"low", "medium", "high", "critical"} {
		if !ValidSeverity(s) {
			t.Errorf("ValidSeverity(%q) = false, want true", s)
		}
	}
	if ValidSeverity("nonsense") {
		t.Error("ValidSeverity(\"nonsense\") = true, want false")
	}
}

package statview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// severities lists the valid incident severities, ordered from least to most
// severe. Mirrors App\Enums\IncidentSeverity on the server.
var severities = []string{"low", "medium", "high", "critical"}

// ValidSeverity reports whether raw is one of the accepted incident severities.
func ValidSeverity(raw string) bool {
	for _, s := range severities {
		if raw == s {
			return true
		}
	}
	return false
}

// AllSeverities returns the valid severity values, for help text and validation
// messages.
func AllSeverities() []string {
	return append([]string(nil), severities...)
}

// IncidentPayload is the JSON body posted to open an incident. Assignee is an
// optional team member reference (email or exact name) resolved server-side.
type IncidentPayload struct {
	Title    string `json:"title"`
	Body     string `json:"body,omitempty"`
	Severity string `json:"severity"`
	Assignee string `json:"assignee,omitempty"`
}

// assignPayload is the JSON body posted to (re)assign an existing incident.
type assignPayload struct {
	Assignee string `json:"assignee,omitempty"`
	Unassign bool   `json:"unassign,omitempty"`
}

// IncidentResult is the API's response for an opened or assigned incident.
type IncidentResult struct {
	ID         int    `json:"id"`
	Status     string `json:"status"`
	Severity   string `json:"severity"`
	AssignedTo string `json:"assigned_to"`
}

// OpenIncident raises a manual incident on the project, optionally assigning it
// in the same call. Authenticated with the personal access token
// (STATVIEW_API_TOKEN), scoped to the token owner's team like PushMetrics.
func (c *Client) OpenIncident(payload IncidentPayload) (IncidentResult, error) {
	endpoint := fmt.Sprintf("%s/api/projects/%s/incidents", c.cfg.Endpoint, c.cfg.ProjectID)

	return c.postIncident(endpoint, payload)
}

// AssignIncident assigns an existing incident to a team member, or clears its
// assignment when unassign is true.
func (c *Client) AssignIncident(incidentID int, assignee string, unassign bool) (IncidentResult, error) {
	endpoint := fmt.Sprintf("%s/api/projects/%s/incidents/%d/assign", c.cfg.Endpoint, c.cfg.ProjectID, incidentID)

	return c.postIncident(endpoint, assignPayload{Assignee: assignee, Unassign: unassign})
}

// postIncident marshals the payload, sends it to the authenticated incidents
// endpoint and decodes the result, sharing the token guard and error handling
// across both incident operations.
func (c *Client) postIncident(endpoint string, payload any) (IncidentResult, error) {
	if c.cfg.APIToken == "" {
		return IncidentResult{}, fmt.Errorf(
			"missing personal API token: set STATVIEW_API_TOKEN to a token generated from " +
				"Profile → API tokens in Statview")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return IncidentResult{}, fmt.Errorf("encoding payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return IncidentResult{}, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return IncidentResult{}, fmt.Errorf("sending incident request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(respBody))
		if msg == "" {
			msg = resp.Status
		}
		return IncidentResult{}, fmt.Errorf("statview API returned %d: %s", resp.StatusCode, msg)
	}

	var parsed IncidentResult
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return IncidentResult{}, fmt.Errorf("decoding response: %w", err)
	}

	return parsed, nil
}

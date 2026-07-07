package statview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Metric is a single numeric value pushed to a project. The JSON keys match the
// metrics endpoint (POST /api/projects/{project}/metrics). Value has no
// omitempty so a legitimate zero is always sent.
type Metric struct {
	Code       string  `json:"code"`
	Value      float64 `json:"value"`
	Type       string  `json:"type,omitempty"`
	Label      string  `json:"label,omitempty"`
	Unit       string  `json:"unit,omitempty"`
	RecordedAt string  `json:"recorded_at,omitempty"`
}

// metricsRequest is the request envelope expected by the API.
type metricsRequest struct {
	Metrics []Metric `json:"metrics"`
}

// metricsResponse is the API's success payload.
type metricsResponse struct {
	Recorded int `json:"recorded"`
}

// PushMetrics posts one or more metrics to the project's metrics endpoint and
// returns the number of points recorded. Unlike the timeline endpoint, this is
// authenticated with the personal access token (STATVIEW_API_TOKEN), scoped to
// the token owner's current team.
func (c *Client) PushMetrics(metrics []Metric) (int, error) {
	if c.cfg.APIToken == "" {
		return 0, fmt.Errorf(
			"missing personal API token: set STATVIEW_API_TOKEN to a token generated from " +
				"Profile → API tokens in Statview")
	}

	body, err := json.Marshal(metricsRequest{Metrics: metrics})
	if err != nil {
		return 0, fmt.Errorf("encoding payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/api/projects/%s/metrics", c.cfg.Endpoint, c.cfg.ProjectID)

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("pushing metrics: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(respBody))
		if msg == "" {
			msg = resp.Status
		}
		return 0, fmt.Errorf("statview API returned %d: %s", resp.StatusCode, msg)
	}

	var parsed metricsResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		// A 2xx without a parseable body still means success; fall back to the
		// number we sent rather than failing the command.
		return len(metrics), nil
	}

	return parsed.Recorded, nil
}

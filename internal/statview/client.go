package statview

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/statview/cli/internal/config"
)

// Action mirrors the satellite Action widget attached to a timeline event.
// Kept here for forward compatibility; v1 always sends an empty slice.
type Action struct {
	Label string `json:"label,omitempty"`
	Icon  string `json:"icon,omitempty"`
	URL   string `json:"url,omitempty"`
}

// TimelinePayload is the JSON body posted to the timeline endpoint. The keys
// match what the satellite package sends in postToTimeline().
type TimelinePayload struct {
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Type    PostType `json:"type"`
	Icon    string   `json:"icon"`
	Actions []Action `json:"actions"`
	Tags    []string `json:"tags,omitempty"`
}

// Client posts events to the Statview API for a configured project.
type Client struct {
	cfg  *config.Config
	http *http.Client
}

// NewClient builds a Client from the resolved config, honouring VerifySSL.
func NewClient(cfg *config.Config) *Client {
	transport := http.DefaultTransport
	if !cfg.VerifySSL {
		transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
		},
	}
}

// PostTimeline sends a timeline event, mirroring the satellite call:
// POST {endpoint}/api/timeline/{project_id} with a Bearer token.
func (c *Client) PostTimeline(payload TimelinePayload) error {
	if payload.Actions == nil {
		payload.Actions = []Action{}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/api/timeline/%s", c.cfg.Endpoint, c.cfg.ProjectID)

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Statview-Client", "cli")
	req.Header.Set("User-Agent", "Statview-CLI")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("posting timeline event: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		msg := strings.TrimSpace(string(respBody))
		if msg == "" {
			msg = resp.Status
		}
		return fmt.Errorf("statview API returned %d: %s", resp.StatusCode, msg)
	}

	return nil
}

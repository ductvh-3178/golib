package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// HealthTimeout bounds a Health call, whatever deadline ctx carries.
const HealthTimeout = 2 * time.Second

// NewClient returns a client with its own copy of the default transport, so
// tuning it never changes http.DefaultTransport for the rest of the program.
func NewClient() *http.Client {
	return &http.Client{
		Transport: http.DefaultTransport.(*http.Transport).Clone(),
		Timeout:   5 * time.Second,
	}
}

// Health checks GET <baseURL>/health and fails unless it answers status ok
// within HealthTimeout.
func Health(ctx context.Context, client *http.Client, baseURL string) error {
	ctx, cancel := context.WithTimeout(ctx, HealthTimeout)
	defer cancel()
	target, err := url.JoinPath(baseURL, "health")
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", target, resp.Status)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&body); err != nil {
		return fmt.Errorf("GET %s: đọc JSON: %w", target, err)
	}
	if body.Status != "ok" {
		return fmt.Errorf("GET %s: status %q", target, body.Status)
	}
	return nil
}

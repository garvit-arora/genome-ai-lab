// Package graphprojection delivers MongoDB outbox observations to Relate.
package graphprojection

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
)

var ErrUnavailable = errors.New("graph service unavailable")

type Client struct {
	endpoint string
	token    string
	http     *http.Client
}

func NewClient(baseURL, token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("graph write token is required")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
		return nil, errors.New("graph URL must be loopback HTTP origin")
	}
	host := net.ParseIP(parsed.Hostname())
	if host == nil || !host.IsLoopback() || parsed.Port() == "" {
		return nil, errors.New("graph URL must be loopback HTTP origin")
	}
	return &Client{
		endpoint: strings.TrimSuffix(baseURL, "/") + "/v1/projections/publications",
		token:    token,
		http: &http.Client{Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *Client) Project(ctx context.Context, o mongostore.Observation) error {
	if err := o.Validate(); err != nil {
		return err
	}
	body, err := json.Marshal(o)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ErrUnavailable
	}
	var result struct {
		Status    string `json:"status"`
		VersionID string `json:"version_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ErrUnavailable
	}
	if result.Status != "projected" || result.VersionID != o.VersionID {
		return ErrUnavailable
	}
	return nil
}

func RetryDelay(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 8 {
		attempts = 8
	}
	return time.Duration(1<<(attempts-1)) * time.Minute
}

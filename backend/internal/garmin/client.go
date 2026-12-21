// Package garmin is a small client for the Garmin Connect Personal API
// (https://developer.garmin.com/gc-developer-program/personal/).
//
// Personal API access is self-serve: generate a key at
// https://connect.garmin.com/app/settings/personalApiToken. The key is
// exchanged for a short-lived bearer token, which this client refreshes
// automatically. The Personal tier is pull-only, so callers poll.
package garmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const tokenPath = "/personalapitoken-service/personal-api/personal-api-key/token"

// ErrUnauthorized is returned when Garmin rejects the credentials and they
// cannot be refreshed (e.g. a static access token has expired).
var ErrUnauthorized = errors.New("garmin: unauthorized")

type Client struct {
	baseURL     string
	apiKey      string
	staticToken string
	http        *http.Client

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

func NewClient(baseURL, apiKey, accessToken string) *Client {
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		apiKey:      apiKey,
		staticToken: accessToken,
		http:        &http.Client{Timeout: 30 * time.Second},
	}
}

// accessToken returns a valid bearer token, exchanging the API key if needed.
func (c *Client) accessToken(ctx context.Context, forceRefresh bool) (string, error) {
	if c.apiKey == "" {
		if c.staticToken == "" {
			return "", ErrUnauthorized
		}
		return c.staticToken, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if !forceRefresh && c.token != "" && time.Until(c.expiresAt) > time.Minute {
		return c.token, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+tokenPath, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "ApiKey "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("garmin token exchange: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", fmt.Errorf("%w: API key rejected (HTTP %d)", ErrUnauthorized, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("garmin token exchange: HTTP %d: %s", resp.StatusCode, snippet(body))
	}

	tok, ttl := parseTokenResponse(body)
	if tok == "" {
		return "", fmt.Errorf("garmin token exchange: no token in response")
	}
	c.token = tok
	c.expiresAt = time.Now().Add(ttl)
	return tok, nil
}

// parseTokenResponse accepts the common token response shapes. Garmin does not
// document the body, so be liberal: JSON with access_token/accessToken/token,
// or a bare token string.
func parseTokenResponse(body []byte) (string, time.Duration) {
	ttl := 30 * time.Minute // conservative default when no expiry is given
	var m map[string]any
	if err := json.Unmarshal(body, &m); err == nil {
		var tok string
		for _, k := range []string{"access_token", "accessToken", "token"} {
			if s, ok := m[k].(string); ok && s != "" {
				tok = s
				break
			}
		}
		for _, k := range []string{"expires_in", "expiresIn"} {
			if f, ok := m[k].(float64); ok && f > 0 {
				ttl = time.Duration(f) * time.Second
			}
		}
		return tok, ttl
	}
	var s string
	if err := json.Unmarshal(body, &s); err == nil {
		return s, ttl
	}
	return strings.TrimSpace(string(body)), ttl
}

// get performs an authenticated GET and decodes the JSON response into out.
// It retries once with a fresh token on 401.
func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	for attempt := 0; attempt < 2; attempt++ {
		tok, err := c.accessToken(ctx, attempt > 0)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("GET %s: %w", path, err)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("GET %s: %w", path, err)
		}

		switch {
		case resp.StatusCode == http.StatusUnauthorized && attempt == 0 && c.apiKey != "":
			continue // token expired early; refresh and retry once
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			return fmt.Errorf("%w: GET %s (HTTP %d)", ErrUnauthorized, path, resp.StatusCode)
		case resp.StatusCode == http.StatusNoContent || len(body) == 0:
			return nil
		case resp.StatusCode != http.StatusOK:
			return fmt.Errorf("GET %s: HTTP %d: %s", path, resp.StatusCode, snippet(body))
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("GET %s: decode: %w", path, err)
		}
		return nil
	}
	return ErrUnauthorized
}

func snippet(b []byte) string {
	if len(b) > 200 {
		b = b[:200]
	}
	return string(b)
}

func day(t time.Time) string { return t.Format("2006-01-02") }

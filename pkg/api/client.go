package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/roboalchemist/freshrss-cli/pkg/auth"
)

// Version is set from main via ldflags.
var Version = "dev"

// Client is the FreshRSS API client using the Google Reader compatible API.
type Client struct {
	httpClient *http.Client
	baseURL    string // e.g. https://freshrss.example.com
	apiBase    string // e.g. https://freshrss.example.com/api/greader.php
	authToken  string
	username   string
	password   string
	debug      func(string, ...interface{})
}

// NewClient creates a new FreshRSS API client.
func NewClient(baseURL, username, password, cachedToken string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:   baseURL,
		apiBase:   baseURL + "/api/greader.php",
		authToken: cachedToken,
		username:  username,
		password:  password,
	}
}

// SetDebug enables debug logging.
func (c *Client) SetDebug(fn func(string, ...interface{})) {
	c.debug = fn
}

func (c *Client) debugLog(format string, args ...interface{}) {
	if c.debug != nil {
		c.debug(format, args...)
	}
}

// Authenticate performs ClientLogin to obtain an auth token.
func (c *Client) Authenticate() error {
	endpoint := c.apiBase + "/accounts/ClientLogin"

	data := url.Values{
		"Email":  {c.username},
		"Passwd": {c.password},
	}

	c.debugLog("POST %s Email=%s", endpoint, c.username)

	resp, err := c.httpClient.PostForm(endpoint, data)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read auth response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("authentication failed (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	// Parse response - look for Auth=<token> line
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, "Auth=") {
			c.authToken = strings.TrimPrefix(line, "Auth=")
			c.authToken = strings.TrimSpace(c.authToken)
			c.debugLog("Authenticated, token: %s...", c.authToken[:min(20, len(c.authToken))])

			// Cache token to config file
			_ = auth.UpdateToken(c.authToken)

			return nil
		}
	}

	return fmt.Errorf("no Auth token found in login response")
}

// GetCSRFToken fetches a CSRF token needed for POST operations.
func (c *Client) GetCSRFToken(ctx context.Context) (string, error) {
	endpoint := c.apiBase + "/reader/api/0/token"
	c.debugLog("GET %s (CSRF token)", endpoint)

	body, err := c.doRawGET(ctx, endpoint)
	if err != nil {
		return "", fmt.Errorf("get CSRF token: %w", err)
	}

	token := strings.TrimSpace(string(body))
	if token == "" {
		return "", fmt.Errorf("empty CSRF token")
	}

	c.debugLog("CSRF token: %s", token)
	return token, nil
}

// doRawGET performs a GET request with auth header and returns raw body.
func (c *Client) doRawGET(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)
	req.Header.Set("User-Agent", "freshrss-cli/"+Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("status 401: unauthorized")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return body, nil
}

// DoGET performs an authenticated GET request with automatic 401 retry.
func (c *Client) DoGET(ctx context.Context, path string, params url.Values) ([]byte, error) {
	endpoint := c.apiBase + path
	if params != nil {
		endpoint += "?" + params.Encode()
	}

	c.debugLog("GET %s", endpoint)

	body, err := c.doRawGET(ctx, endpoint)
	if err != nil {
		if strings.Contains(err.Error(), "status 401") {
			c.debugLog("Got 401, re-authenticating...")
			if authErr := c.Authenticate(); authErr != nil {
				return nil, fmt.Errorf("re-authentication failed: %w", authErr)
			}
			return c.doRawGET(ctx, endpoint)
		}
		return nil, err
	}

	return body, nil
}

// DoPOST performs an authenticated POST request with CSRF token and automatic 401 retry.
func (c *Client) DoPOST(ctx context.Context, path string, data url.Values) ([]byte, error) {
	// Get CSRF token first
	csrfToken, err := c.GetCSRFToken(ctx)
	if err != nil {
		// On 401 for CSRF, re-auth and retry
		if strings.Contains(err.Error(), "status 401") {
			c.debugLog("Got 401 on CSRF, re-authenticating...")
			if authErr := c.Authenticate(); authErr != nil {
				return nil, fmt.Errorf("re-authentication failed: %w", authErr)
			}
			csrfToken, err = c.GetCSRFToken(ctx)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// Add CSRF token to form data
	if data == nil {
		data = url.Values{}
	}
	data.Set("T", csrfToken)

	return c.doRawPOST(ctx, c.apiBase+path, data)
}

func (c *Client) doRawPOST(ctx context.Context, endpoint string, data url.Values) ([]byte, error) {
	c.debugLog("POST %s data=%v", endpoint, data)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "freshrss-cli/"+Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		// Retry once after re-auth
		c.debugLog("Got 401 on POST, re-authenticating...")
		if authErr := c.Authenticate(); authErr != nil {
			return nil, fmt.Errorf("re-authentication failed: %w", authErr)
		}
		// Get new CSRF token after re-auth
		csrfToken, err := c.GetCSRFToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("get CSRF token after re-auth: %w", err)
		}
		data.Set("T", csrfToken)

		req2, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
		if err != nil {
			return nil, fmt.Errorf("create retry request: %w", err)
		}
		req2.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)
		req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req2.Header.Set("User-Agent", "freshrss-cli/"+Version)

		resp2, err := c.httpClient.Do(req2)
		if err != nil {
			return nil, fmt.Errorf("retry request failed: %w", err)
		}
		defer resp2.Body.Close()

		body, err = io.ReadAll(resp2.Body)
		if err != nil {
			return nil, fmt.Errorf("read retry response: %w", err)
		}

		if resp2.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("status %d after retry: %s", resp2.StatusCode, strings.TrimSpace(string(body)))
		}
		return body, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return body, nil
}

// EnsureAuth authenticates if no token is cached.
func (c *Client) EnsureAuth() error {
	if c.authToken != "" {
		return nil
	}
	return c.Authenticate()
}

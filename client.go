
package fastbi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	defaultBaseURL = "http://localhost:3050/api/v1"
	defaultTimeout = 30 * time.Second
	// Refresh the token 30 seconds before it actually expires.
	tokenRefreshBuffer = 30 * time.Second
)


type Config struct {
	
	BaseURL string
	
	ClientID string
	Secret   string
	
	HTTPClient *http.Client
	
	Timeout time.Duration
}


type tokenCache struct {
	mu        sync.Mutex
	value     string
	expiresAt time.Time
}

func (tc *tokenCache) get() (string, bool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.value == "" || time.Now().After(tc.expiresAt.Add(-tokenRefreshBuffer)) {
		return "", false
	}
	return tc.value, true
}

func (tc *tokenCache) set(token string, expiresAt time.Time) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.value = token
	tc.expiresAt = expiresAt
}


type Client struct {
	cfg   Config
	http  *http.Client
	token *tokenCache

	Auth          *AuthService
	Accounting    *AccountingService
	AI            *AIService
	Analytics     *AnalyticsService
	Connections   *ConnectionService
	Dashboards    *DashboardService
	Exports       *ExportService
	GrossMargin   *GrossMarginService
	KPIs          *KPIService
	MCP           *MCPService
	ML            *MLService
	Organizations *OrganizationService
	Reports       *ReportService
	Revenue       *RevenueService
	Sales         *SalesService
	Stream        *StreamService
}


func New(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}

	h := cfg.HTTPClient
	if h == nil {
		h = &http.Client{Timeout: cfg.Timeout}
	}

	c := &Client{
		cfg:   cfg,
		http:  h,
		token: &tokenCache{},
	}

	c.Auth = &AuthService{c: c}
	c.Accounting = &AccountingService{c: c}
	c.AI = &AIService{c: c}
	c.Analytics = &AnalyticsService{c: c}
	c.Connections = &ConnectionService{c: c}
	c.Dashboards = &DashboardService{c: c}
	c.Exports = &ExportService{c: c}
	c.GrossMargin = &GrossMarginService{c: c}
	c.KPIs = &KPIService{c: c}
	c.MCP = &MCPService{c: c}
	c.ML = &MLService{c: c}
	c.Organizations = &OrganizationService{c: c}
	c.Reports = &ReportService{c: c}
	c.Revenue = &RevenueService{c: c}
	c.Sales = &SalesService{c: c}
	c.Stream = &StreamService{c: c}

	return c
}


func (c *Client) ensureToken(ctx context.Context) (string, error) {
	if tok, ok := c.token.get(); ok {
		return tok, nil
	}

	resp, err := c.Auth.GenerateToken(ctx, c.cfg.ClientID, c.cfg.Secret)
	if err != nil {
		return "", fmt.Errorf("fastbi: failed to obtain token: %w", err)
	}

	exp, err := time.Parse(time.RFC3339, resp.ExpiresAt)
	if err != nil {
		exp = time.Now().Add(10 * time.Minute)
	}
	c.token.set(resp.Token, exp)
	return resp.Token, nil
}


func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	tok, err := c.ensureToken(ctx)
	if err != nil {
		return err
	}
	return c.doWithToken(ctx, method, path, tok, body, out)
}


func (c *Client) doPublic(ctx context.Context, method, path string, body, out any) error {
	return c.doWithToken(ctx, method, path, "", body, out)
}

func (c *Client) doWithToken(ctx context.Context, method, path, token string, body, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("fastbi: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("fastbi: build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("fastbi: send request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("fastbi: read response: %w", err)
	}

	if !isSuccess(resp.StatusCode) {
		return &APIError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Body:       string(raw),
		}
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("fastbi: decode response: %w", err)
		}
	}
	return nil
}


func (c *Client) url(path string, qp ...string) string {
	if len(qp) == 0 {
		return path
	}
	sep := "?"
	for i := 0; i+1 < len(qp); i += 2 {
		if qp[i+1] != "" {
			path += sep + qp[i] + "=" + qp[i+1]
			sep = "&"
		}
	}
	return path
}

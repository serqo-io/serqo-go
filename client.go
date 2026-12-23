// Package serqo provides a small client for the public Serqo Search API.
package serqo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.serqo.io"

// Client calls Serqo endpoints using the supplied API key and HTTP client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Options configures a Client. A nil HTTPClient uses a client with a 60-second timeout.
type Options struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a client. Keep API keys in server-side configuration.
func NewClient(options Options) (*Client, error) {
	if strings.TrimSpace(options.APIKey) == "" {
		return nil, fmt.Errorf("serqo: API key is required")
	}
	base := strings.TrimRight(options.BaseURL, "/")
	if base == "" {
		base = defaultBaseURL
	}
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	return &Client{apiKey: options.APIKey, baseURL: base, httpClient: httpClient}, nil
}

// Envelope preserves the API response envelope and request identifier.
type Envelope[T any] struct {
	Success   bool           `json:"success"`
	RequestID string         `json:"requestId"`
	Data      T              `json:"data"`
	Meta      map[string]any `json:"meta,omitempty"`
}

// SearchRequest contains the public fields accepted by POST /v1/search.
type SearchRequest struct {
	Q        string   `json:"q"`
	Engine   string   `json:"engine,omitempty"`
	Type     string   `json:"type,omitempty"`
	GL       string   `json:"gl,omitempty"`
	HL       string   `json:"hl,omitempty"`
	Device   string   `json:"device,omitempty"` // Only "desktop" is supported.
	Location string   `json:"location,omitempty"`
	Uule     string   `json:"uule,omitempty"`
	Start    *int     `json:"start,omitempty"`
	Cursor   string   `json:"cursor,omitempty"` // Opaque cursor; do not combine with Start.
	Safe     string   `json:"safe,omitempty"`
	TBS      string   `json:"tbs,omitempty"`
	Fields   []string `json:"fields,omitempty"`
	Mode     string   `json:"mode,omitempty"` // auto, fast, or rich for Google web.
}

// AutocompleteRequest contains the parameters for POST /v1/autocomplete.
type AutocompleteRequest struct {
	Q             string `json:"q"`
	Strategy      string `json:"strategy,omitempty"`
	GL            string `json:"gl,omitempty"`
	HL            string `json:"hl,omitempty"`
	Depth         *int   `json:"depth,omitempty"`
	Limit         *int   `json:"limit,omitempty"`
	Timeout       *int   `json:"timeout,omitempty"`
	IncludeGroups *bool  `json:"includeGroups,omitempty"`
	NoCache       *bool  `json:"noCache,omitempty"`
}

// AutocompleteSuggestion represents one suggestion entry.
type AutocompleteSuggestion struct {
	Keyword    string `json:"keyword"`
	Relevance  int    `json:"relevance"`
	Type       string `json:"type"`
	SourceType string `json:"sourceType,omitempty"`
	Group      string `json:"group,omitempty"`
	Round      int    `json:"round,omitempty"`
}

// AutocompleteData contains suggestions and optional grouped/tree results.
type AutocompleteData struct {
	SeedQuery   string                              `json:"seedQuery"`
	Suggestions []AutocompleteSuggestion            `json:"suggestions"`
	Groups      map[string][]AutocompleteSuggestion `json:"groups,omitempty"`
	Tree        map[string]any                      `json:"tree,omitempty"`
}

// SearchData contains stable search fields and keeps flexible results as JSON maps.
type SearchData struct {
	Engine            string           `json:"engine"`
	Type              string           `json:"type"`
	Query             map[string]any   `json:"query"`
	SearchInformation map[string]any   `json:"searchInformation"`
	Results           []map[string]any `json:"results"`
	Features          map[string]any   `json:"features"`
	Pagination        map[string]any   `json:"pagination"`
	Meta              map[string]any   `json:"meta"`
}

// EngineCapability describes an engine's currently available search types.
type EngineCapability struct {
	ID          string   `json:"id"`
	DisplayName string   `json:"displayName"`
	Verticals   []string `json:"verticals"`
	Pagination  string   `json:"pagination"`
}

// AccountData is the snapshot returned by `GET /v1/me`. Account email and role
// are deprecated fields kept for backward compatibility. Plan is nil when the
// account has no subscription; Bonus is nil when no unexpired bonus credits remain.
type AccountData struct {
	Account   map[string]any `json:"account"`
	Key       map[string]any `json:"key"`
	Plan      *PlanData      `json:"plan"`
	Credits   *CreditsData   `json:"credits"`
	Limits    *LimitsData    `json:"limits"`
	UpdatedAt string         `json:"updatedAt"`
}

// PlanData describes the current subscription plan.
type PlanData struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Status   string  `json:"status"`
	RenewsAt *string `json:"renewsAt"`
}

// CreditsData reports the credit snapshot: available and reserved hold counts
// plus per-source balances.
type CreditsData struct {
	Available    int              `json:"available"`
	Reserved     int              `json:"reserved"`
	Subscription SubscriptionData `json:"subscription"`
	Purchased    PurchasedData    `json:"purchased"`
	Bonus        *BonusData       `json:"bonus"`
}

// SubscriptionData describes the plan-credit portion of the balance.
type SubscriptionData struct {
	Included  int     `json:"included"`
	Used      *int    `json:"used"`
	Remaining int     `json:"remaining"`
	ExpiresAt *string `json:"expiresAt"`
}

// PurchasedData reports remaining purchased credits.
type PurchasedData struct {
	Remaining int `json:"remaining"`
}

// BonusData reports remaining bonus credits and their earliest expiry.
type BonusData struct {
	Remaining int     `json:"remaining"`
	ExpiresAt *string `json:"expiresAt"`
}

// LimitsData reports the effective search rate limit and maximum concurrency
// for the key used in the request.
type LimitsData struct {
	RequestsPerSecond int `json:"requestsPerSecond"`
	MaxConcurrency    int `json:"maxConcurrency"`
}

// HealthData is the minimal public health response.
type HealthData struct {
	Status string `json:"status"`
}

// APIError is returned for non-2xx responses.
type APIError struct {
	Status       int
	Code         string `json:"code"`
	Message      string `json:"message"`
	RequestID    string
	Retryable    bool `json:"retryable"`
	RetryAfterMs int  `json:"retryAfterMs,omitempty"`
	Details      any  `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("serqo: %s (HTTP %d): %s", e.Code, e.Status, e.Message)
}

// Search runs one search without an idempotency key.
func (c *Client) Search(ctx context.Context, query SearchRequest) (Envelope[SearchData], error) {
	return c.search(ctx, query, "")
}

// SearchWithIdempotencyKey runs a search with a key for safely retrying identical parameters.
func (c *Client) SearchWithIdempotencyKey(ctx context.Context, query SearchRequest, key string) (Envelope[SearchData], error) {
	return c.search(ctx, query, key)
}

func (c *Client) search(ctx context.Context, query SearchRequest, key string) (Envelope[SearchData], error) {
	return request[SearchData](ctx, c, http.MethodPost, "/v1/search", query, true, key)
}

// Autocomplete runs a real-time search suggestion or expansion query.
func (c *Client) Autocomplete(ctx context.Context, query AutocompleteRequest) (Envelope[AutocompleteData], error) {
	return request[AutocompleteData](ctx, c, http.MethodPost, "/v1/autocomplete", query, true, "")
}

// AutocompleteWithIdempotencyKey runs autocomplete with an idempotency key.
func (c *Client) AutocompleteWithIdempotencyKey(ctx context.Context, query AutocompleteRequest, key string) (Envelope[AutocompleteData], error) {
	return request[AutocompleteData](ctx, c, http.MethodPost, "/v1/autocomplete", query, true, key)
}

// Engines returns the current engine and search-type capability list.
func (c *Client) Engines(ctx context.Context) (Envelope[struct {
	Engines []EngineCapability `json:"engines"`
}], error) {
	return request[struct {
		Engines []EngineCapability `json:"engines"`
	}](ctx, c, http.MethodGet, "/v1/engines", nil, true, "")
}

// Me returns the account snapshot for this key (plan, credit balances and API
// limits) from `GET /v1/me`. The request is free and does not consume credits.
// This client returns parsed JSON and does not expose response headers; to read
// X-Credits-* headers, call the API directly with a raw HTTP client.
func (c *Client) Me(ctx context.Context) (Envelope[AccountData], error) {
	return request[AccountData](ctx, c, http.MethodGet, "/v1/me", nil, true, "")
}

// Health checks whether the product API responds. It does not send an API key.
func (c *Client) Health(ctx context.Context) (Envelope[HealthData], error) {
	return request[HealthData](ctx, c, http.MethodGet, "/v1/health", nil, false, "")
}

func request[T any](ctx context.Context, c *Client, method, path string, body any, authenticated bool, idempotencyKey string) (Envelope[T], error) {
	var result Envelope[T]
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return result, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return result, err
	}
	req.Header.Set("Accept", "application/json")
	if authenticated {
		req.Header.Set("x-api-key", c.apiKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	response, err := c.httpClient.Do(req)
	if err != nil {
		return result, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return result, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var body struct {
			RequestID string   `json:"requestId"`
			Error     APIError `json:"error"`
		}
		_ = json.Unmarshal(data, &body)
		body.Error.Status = response.StatusCode
		body.Error.RequestID = body.RequestID
		if body.Error.Code == "" {
			body.Error.Code = "UNKNOWN_ERROR"
		}
		if body.Error.Message == "" {
			body.Error.Message = "Serqo API request failed"
		}
		return result, &body.Error
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	if !result.Success {
		return result, fmt.Errorf("serqo: API returned an unsuccessful response")
	}
	return result, nil
}

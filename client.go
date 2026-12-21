// Package vps4you provides the official zero-dependency Go SDK for the VPS4You REST API v2.
package vps4you

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	tokenPatternRe       = regexp.MustCompile(`v4y_live_[0-9a-fA-F]{48}`)
	webhookItemPathRe    = regexp.MustCompile(`^/webhooks/[^/]+$`)
	orgInvitationsPathRe = regexp.MustCompile(`^/(?:organizations|orgs)/[^/]+/invitations$`)
)

const (
	// DefaultBaseURL is the production VPS4You REST API v2 base URL.
	DefaultBaseURL = "https://vps4you.hu/api/v2"
	// DefaultTimeout is the default per-request HTTP timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the default retry budget for idempotent or keyed requests.
	DefaultMaxRetries = 2
	// HardMaxRetries caps caller-configured retries.
	HardMaxRetries = 10
	// DefaultMaxRetryAfter caps Retry-After sleep durations to prevent DoS loops.
	DefaultMaxRetryAfter = 60 * time.Second
	// DefaultMaxResponseBytes caps read response body size (16 MiB).
	DefaultMaxResponseBytes = 16 * 1024 * 1024
	// SDKVersion is the semantic version of this SDK.
	SDKVersion = "2.2.0"

	maxRedirects = 5
)

// Client manages communication with the VPS4You REST API v2.
type Client struct {
	apiKey            string
	baseURL           string
	baseOrigin        string
	httpClient        *http.Client
	maxRetries        int
	maxRetryAfter     time.Duration
	maxResponseBytes  int64
	userAgent         string
	allowInsecureHTTP bool
	sleepFunc         func(context.Context, time.Duration) error

	Account       *AccountService
	VPS           *VPSService
	Domains       *DomainsService
	DNS           *DNSService
	Web           *WebService
	S3            *S3Service
	VPN           *VPNService
	SSHKeys       *SSHKeysService
	CloudInit     *CloudInitService
	Webhooks      *WebhooksService
	Tokens        *TokensService
	Billing       *BillingService
	Audit         *AuditService
	Catalog       *CatalogService
	Actions       *ActionsService
	Organizations *OrganizationsService
	Projects      *ProjectsService
	Snapshots     *SnapshotsService
	GoldenImages  *GoldenImagesService
	FloatingIPs   *FloatingIPsService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL.
func WithBaseURL(rawURL string) Option {
	return func(c *Client) { c.baseURL = rawURL }
}

// WithAllowInsecureHTTP explicitly permits http:// for non-localhost endpoints (testing only).
func WithAllowInsecureHTTP(allow bool) Option {
	return func(c *Client) { c.allowInsecureHTTP = allow }
}

// WithHTTPClient provides a custom *http.Client (cloned so CheckRedirect is installed safely).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			cloned := *hc
			c.httpClient = &cloned
		}
	}
}

// WithTimeout configures the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.httpClient.Timeout = d
		}
	}
}

// WithMaxRetries configures retry attempts for idempotent or Idempotency-Key-protected requests.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		if n > HardMaxRetries {
			n = HardMaxRetries
		}
		c.maxRetries = n
	}
}

// WithMaxRetryAfter caps Retry-After waits (never exceeds 60s).
func WithMaxRetryAfter(d time.Duration) Option {
	return func(c *Client) {
		if d < 0 {
			d = 0
		}
		if d > DefaultMaxRetryAfter {
			d = DefaultMaxRetryAfter
		}
		c.maxRetryAfter = d
	}
}

// WithMaxResponseBytes caps maximum decoded response body bytes.
func WithMaxResponseBytes(n int64) Option {
	return func(c *Client) {
		if n > 0 {
			c.maxResponseBytes = n
		}
	}
}

// WithUserAgent sets a custom User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if strings.TrimSpace(ua) != "" {
			c.userAgent = strings.TrimSpace(ua)
		}
	}
}

// WithSleepFunc overrides sleep timing (useful for deterministic unit tests).
func WithSleepFunc(fn func(context.Context, time.Duration) error) Option {
	return func(c *Client) {
		if fn != nil {
			c.sleepFunc = fn
		}
	}
}

// NewClient constructs a new VPS4You API v2 client.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	trimmed := strings.TrimSpace(apiKey)
	if trimmed == "" {
		return nil, &APIError{Code: "invalid_config", Message: "apiKey is required."}
	}
	if hasControlOrWhitespace(trimmed) {
		return nil, &APIError{Code: "invalid_config", Message: "apiKey contains invalid characters."}
	}

	c := &Client{
		apiKey:           trimmed,
		baseURL:          DefaultBaseURL,
		maxRetries:       DefaultMaxRetries,
		maxRetryAfter:    DefaultMaxRetryAfter,
		maxResponseBytes: DefaultMaxResponseBytes,
		userAgent:        "vps4you-go/" + SDKVersion,
		sleepFunc:        defaultSleep,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
			},
		},
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	normURL, origin, err := validateBaseURL(c.baseURL, c.allowInsecureHTTP)
	if err != nil {
		return nil, err
	}
	c.baseURL = normURL
	c.baseOrigin = origin
	if hasControlChar(c.userAgent) {
		return nil, &APIError{Code: "invalid_config", Message: "userAgent must not contain control characters."}
	}

	// Install safe redirect policy that blocks downgrades, embedded creds,
	// cross-origin mutating redirects, and strips sensitive headers across origins.
	userCheckRedirect := c.httpClient.CheckRedirect
	c.httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return &APIError{Code: "too_many_redirects", Message: "Too many HTTP redirects."}
		}
		if hasControlChar(req.URL.String()) {
			return &APIError{Code: "unsafe_redirect", Message: "Invalid redirect target URL."}
		}
		scheme := strings.ToLower(req.URL.Scheme)
		if scheme != "https" && scheme != "http" {
			return &APIError{Code: "unsafe_redirect", Message: "Unsupported redirect protocol."}
		}
		if len(via) > 0 && strings.EqualFold(via[len(via)-1].URL.Scheme, "https") && scheme == "http" {
			return &APIError{Code: "unsafe_redirect", Message: "Refusing insecure HTTPS-to-HTTP redirect."}
		}
		if scheme == "http" && !c.allowInsecureHTTP && !isLocalhost(req.URL.Hostname()) {
			return &APIError{Code: "unsafe_redirect", Message: "Refusing insecure redirect to non-localhost HTTP host."}
		}
		if req.URL.User != nil {
			return &APIError{Code: "unsafe_redirect", Message: "Refusing redirect URL containing embedded credentials."}
		}
		if originKey(req.URL) != c.baseOrigin {
			if req.Method != http.MethodGet && req.Method != http.MethodHead {
				return &APIError{Code: "unsafe_redirect", Message: "Refusing cross-origin redirect for non-GET/HEAD request."}
			}
			req.Header.Del("Authorization")
			req.Header.Del("Proxy-Authorization")
			req.Header.Del("Cookie")
			req.Header.Del("Idempotency-Key")
		}
		if userCheckRedirect != nil {
			return userCheckRedirect(req, via)
		}
		return nil
	}

	c.Account = &AccountService{client: c}
	c.VPS = &VPSService{client: c}
	c.Domains = &DomainsService{client: c}
	c.DNS = &DNSService{client: c}
	c.Web = &WebService{client: c}
	c.S3 = &S3Service{client: c}
	c.VPN = &VPNService{client: c}
	c.SSHKeys = &SSHKeysService{client: c}
	c.CloudInit = &CloudInitService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Tokens = &TokensService{client: c}
	c.Billing = &BillingService{client: c}
	c.Audit = &AuditService{client: c}
	c.Catalog = &CatalogService{client: c}
	c.Actions = &ActionsService{client: c}
	c.Organizations = &OrganizationsService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Snapshots = &SnapshotsService{client: c}
	c.GoldenImages = &GoldenImagesService{client: c}
	c.FloatingIPs = &FloatingIPsService{client: c}

	return c, nil
}

// String redacts the API key so logging a Client never leaks credentials.
func (c *Client) String() string {
	return fmt.Sprintf("vps4you.Client{baseURL:%q, apiKey:[REDACTED]}", c.baseURL)
}

// BaseURL returns the normalized base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

func hasControlOrWhitespace(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b <= 0x20 || b == 0x7f {
			return true
		}
	}
	return false
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x20 || b == 0x7f {
			return true
		}
	}
	return false
}

func isLocalhost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

func originKey(u *url.URL) string {
	port := u.Port()
	if port == "" {
		if strings.EqualFold(u.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Hostname()) + ":" + port
}

func redactString(value, apiKey string) string {
	out := value
	if apiKey != "" {
		out = strings.ReplaceAll(out, apiKey, "[REDACTED]")
	}
	return tokenPatternRe.ReplaceAllString(out, "[REDACTED]")
}

func redactValue(v any, apiKey string, depth int) any {
	if depth > 16 {
		return "[TRUNCATED]"
	}
	switch x := v.(type) {
	case string:
		return redactString(x, apiKey)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = redactValue(item, apiKey, depth+1)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, item := range x {
			out[k] = redactValue(item, apiKey, depth+1)
		}
		return out
	default:
		return v
	}
}

func isNoRetryRoute(method, path string) bool {
	clean := strings.SplitN(strings.SplitN(path, "?", 2)[0], "#", 2)[0]
	norm := strings.TrimRight("/"+strings.TrimLeft(clean, "/"), "/")
	if norm == "" {
		norm = "/"
	}
	if method == http.MethodPost && (norm == "/tokens" || norm == "/webhooks") {
		return true
	}
	if method == http.MethodPost && orgInvitationsPathRe.MatchString(norm) {
		return true
	}
	if method == http.MethodPatch && webhookItemPathRe.MatchString(norm) {
		return true
	}
	return false
}

func hasTraversalOrForbiddenPathChars(raw string) bool {
	if hasControlChar(raw) || strings.ContainsRune(raw, '\\') {
		return true
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == "." || seg == ".." {
			return true
		}
	}
	return false
}

func validateBaseURL(rawURL string, allowInsecure bool) (string, string, error) {
	if hasControlOrWhitespace(rawURL) {
		return "", "", &APIError{Code: "invalid_config", Message: "Invalid baseURL."}
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return "", "", &APIError{Code: "invalid_config", Message: "Invalid baseURL."}
	}
	if u.User != nil {
		return "", "", &APIError{Code: "invalid_config", Message: "baseURL must not contain embedded credentials."}
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "http" {
		if !allowInsecure && !isLocalhost(u.Hostname()) {
			return "", "", &APIError{Code: "insecure_transport", Message: "HTTPS is required for baseURL. Set WithAllowInsecureHTTP(true) only for local testing."}
		}
	} else if scheme != "https" {
		return "", "", &APIError{Code: "invalid_config", Message: "baseURL must use https:// (or http:// for localhost)."}
	}
	norm := strings.TrimRight(u.Scheme+"://"+u.Host+u.EscapedPath(), "/")
	return norm, originKey(u), nil
}

// EncodeSegment validates and URL-escapes a single path segment.
func EncodeSegment(value any, label string) (string, error) {
	if value == nil {
		return "", &APIError{Code: "invalid_parameter", Message: fmt.Sprintf("Invalid %s.", label)}
	}
	raw := fmt.Sprint(value)
	if raw == "" || hasTraversalOrForbiddenPathChars(raw) {
		return "", &APIError{Code: "invalid_parameter", Message: fmt.Sprintf("Invalid %s.", label)}
	}
	check := raw
	for i := 0; i < 3; i++ {
		decoded, err := url.PathUnescape(check)
		if err != nil || decoded == check {
			break
		}
		if hasTraversalOrForbiddenPathChars(decoded) {
			return "", &APIError{Code: "invalid_parameter", Message: fmt.Sprintf("Invalid %s.", label)}
		}
		check = decoded
	}
	return url.PathEscape(raw), nil
}

// ValidateIdempotencyKey validates the API v2 Idempotency-Key format.
func ValidateIdempotencyKey(key string) error {
	if len(key) < 8 || len(key) > 128 {
		return &APIError{Code: "invalid_idempotency_key", Message: "Idempotency-Key must be 8 to 128 printable ASCII characters without whitespace."}
	}
	for i := 0; i < len(key); i++ {
		b := key[i]
		if b < 0x21 || b > 0x7e {
			return &APIError{Code: "invalid_idempotency_key", Message: "Idempotency-Key must be 8 to 128 printable ASCII characters without whitespace."}
		}
	}
	return nil
}

func parseRetryAfter(val string, maxWait time.Duration) (time.Duration, bool) {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(trimmed); err == nil && secs >= 0 {
		d := time.Duration(secs) * time.Second
		if d > maxWait {
			d = maxWait
		}
		return d, true
	}
	if t, err := http.ParseTime(trimmed); err == nil {
		d := time.Until(t)
		if d < 0 {
			d = 0
		}
		if d > maxWait {
			d = maxWait
		}
		return d, true
	}
	return 0, false
}

func parseRetryAfterSeconds(val string) int {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return 0
	}
	if secs, err := strconv.Atoi(trimmed); err == nil && secs >= 0 {
		return secs
	}
	if t, err := http.ParseTime(trimmed); err == nil {
		d := time.Until(t)
		if d <= 0 {
			return 0
		}
		return int(math.Ceil(d.Seconds()))
	}
	return 0
}

func defaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableStatus(status int) bool {
	return status == 429 || status == 502 || status == 503 || status == 504
}

func isIdempotentMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	shift := attempt
	if shift > 10 {
		shift = 10
	}
	d := 500 * time.Millisecond * time.Duration(1<<shift)
	d += time.Duration(rand.Intn(150)) * time.Millisecond
	if d > c.maxRetryAfter {
		d = c.maxRetryAfter
	}
	return d
}

// Do executes an HTTP request against the VPS4You REST API v2.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any, out any, opts *RequestOptions, sendAuth bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	upperMethod := strings.ToUpper(method)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	q := url.Values{}
	for k, vals := range query {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	var idemKey string
	var customHeaders map[string]string
	if opts != nil {
		if opts.DryRun {
			q.Set("dry_run", "true")
		}
		if len(opts.Headers) > 0 {
			customHeaders = make(map[string]string, len(opts.Headers))
			for k, v := range opts.Headers {
				if hasControlChar(k) || hasControlChar(v) {
					return &APIError{Code: "invalid_header", Message: "Invalid HTTP header characters."}
				}
				lk := strings.ToLower(k)
				if lk == "authorization" {
					continue
				}
				if lk == "idempotency-key" {
					if err := ValidateIdempotencyKey(v); err != nil {
						return err
					}
					idemKey = v
					continue
				}
				customHeaders[k] = v
			}
		}
		if opts.IdempotencyKey != "" {
			if err := ValidateIdempotencyKey(opts.IdempotencyKey); err != nil {
				return err
			}
			idemKey = opts.IdempotencyKey
		}
	}

	fullURL := c.baseURL + path
	if encoded := q.Encode(); encoded != "" {
		fullURL += "?" + encoded
	}

	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return &APIError{Code: "encode_error", Message: "Failed to marshal request JSON."}
		}
		payload = b
	}

	allowedRetries := 0
	if !isNoRetryRoute(upperMethod, path) && (isIdempotentMethod(upperMethod) || idemKey != "") {
		allowedRetries = c.maxRetries
	}

	for attempt := 0; attempt <= allowedRetries; attempt++ {
		var bodyReader io.Reader
		if payload != nil {
			bodyReader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, upperMethod, fullURL, bodyReader)
		if err != nil {
			return &APIError{Code: "request_error", Message: redactString(err.Error(), c.apiKey)}
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		for k, v := range customHeaders {
			req.Header.Set(k, v)
		}
		if sendAuth {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}
		if idemKey != "" {
			req.Header.Set("Idempotency-Key", idemKey)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if redacted := redactString(err.Error(), c.apiKey); redacted != err.Error() {
				return &APIError{Code: "network_error", Message: redacted}
			}
			return err
		}

		if isRetryableStatus(resp.StatusCode) && attempt < allowedRetries {
			wait, ok := parseRetryAfter(resp.Header.Get("Retry-After"), c.maxRetryAfter)
			if !ok {
				wait = c.backoff(attempt)
			}
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			if err := c.sleepFunc(ctx, wait); err != nil {
				return err
			}
			continue
		}

		raw, readErr := readBounded(resp.Body, c.maxResponseBytes, resp.StatusCode)
		_ = resp.Body.Close()
		if readErr != nil {
			return readErr
		}

		if resp.StatusCode == http.StatusNoContent {
			return nil
		}

		if resp.StatusCode >= 400 {
			apiErr := &APIError{
				Status:     resp.StatusCode,
				Code:       "api_error",
				Message:    fmt.Sprintf("API request failed with status %d.", resp.StatusCode),
				RequestID:  resp.Header.Get("X-Request-Id"),
				RetryAfter: parseRetryAfterSeconds(resp.Header.Get("Retry-After")),
			}
			var envelope struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
					Details any    `json:"details"`
				} `json:"error"`
				RequestID string `json:"request_id"`
			}
			if json.Unmarshal(raw, &envelope) == nil {
				if envelope.Error.Code != "" {
					apiErr.Code = envelope.Error.Code
				}
				if envelope.Error.Message != "" {
					apiErr.Message = redactString(envelope.Error.Message, c.apiKey)
				}
				if envelope.Error.Details != nil {
					apiErr.Details = redactValue(envelope.Error.Details, c.apiKey, 0)
				}
				if envelope.RequestID != "" {
					apiErr.RequestID = envelope.RequestID
				}
			}
			return apiErr
		}

		if out == nil || len(bytes.TrimSpace(raw)) == 0 {
			return nil
		}
		if strOut, ok := out.(*string); ok {
			*strOut = string(raw)
			return nil
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return &APIError{
				Status:    resp.StatusCode,
				Code:      "decode_error",
				Message:   "Failed to decode API JSON response.",
				RequestID: resp.Header.Get("X-Request-Id"),
			}
		}
		return nil
	}

	return errors.New("request failed after exhausting retries")
}

func readBounded(r io.Reader, limit int64, status int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, &APIError{
			Status:  status,
			Code:    "response_too_large",
			Message: fmt.Sprintf("Response body exceeded maximum allowed size of %d bytes.", limit),
		}
	}
	return data, nil
}

func paginationQuery(opts *ListOptions) url.Values {
	q := url.Values{}
	if opts == nil {
		return q
	}
	if opts.Page > 0 {
		q.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		q.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	return q
}

// WaitForAction polls an async action until it reaches a terminal state.
func (c *Client) WaitForAction(ctx context.Context, actionID string, opts *WaitOptions) (*Action, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	poll := 2 * time.Second
	maxPoll := 10 * time.Second
	timeout := 5 * time.Minute
	var onProgress func(any)
	if opts != nil {
		if opts.PollInterval > 0 {
			poll = opts.PollInterval
		}
		if opts.MaxPollInterval > 0 {
			maxPoll = opts.MaxPollInterval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		onProgress = opts.OnProgress
	}
	if maxPoll < poll {
		maxPoll = poll
	}

	deadline := time.Now().Add(timeout)
	delay := poll
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		action, err := c.Actions.Get(ctx, actionID)
		if err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(action)
		}
		switch action.Status {
		case "completed":
			return action, nil
		case "failed", "cancelled":
			msg := fmt.Sprintf("Action %s ended with status %s.", action.ID, action.Status)
			code := "action_" + action.Status
			if action.Error != nil {
				if action.Error.Message != "" {
					msg = action.Error.Message
				}
				if action.Error.Code != "" {
					code = action.Error.Code
				}
			}
			return action, &APIError{Code: code, Message: msg, Details: action}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return action, &APIError{Code: "wait_timeout", Message: fmt.Sprintf("Timed out waiting for action %s.", actionID), Details: action}
		}
		wait := delay
		if wait > remaining {
			wait = remaining
		}
		if err := c.sleepFunc(ctx, wait); err != nil {
			return nil, err
		}
		delay = delay * 3 / 2
		if delay > maxPoll {
			delay = maxPoll
		}
	}
}

// WaitForVPSReady polls a VPS until it is active and running.
func (c *Client) WaitForVPSReady(ctx context.Context, vpsID any, opts *WaitOptions) (*VPS, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	poll := 2 * time.Second
	maxPoll := 10 * time.Second
	timeout := 5 * time.Minute
	var onProgress func(any)
	if opts != nil {
		if opts.PollInterval > 0 {
			poll = opts.PollInterval
		}
		if opts.MaxPollInterval > 0 {
			maxPoll = opts.MaxPollInterval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		onProgress = opts.OnProgress
	}
	if maxPoll < poll {
		maxPoll = poll
	}

	deadline := time.Now().Add(timeout)
	delay := poll
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		vps, err := c.VPS.Get(ctx, vpsID)
		if err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(vps)
		}
		if vps.Status == "active" && (vps.PowerStatus == nil || *vps.PowerStatus == "" || *vps.PowerStatus == "running") {
			return vps, nil
		}
		if vps.Status == "deleted" || vps.Status == "suspended" {
			return vps, &APIError{Code: "vps_" + vps.Status, Message: fmt.Sprintf("VPS %v entered terminal status %s.", vpsID, vps.Status), Details: vps}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return vps, &APIError{Code: "wait_timeout", Message: fmt.Sprintf("Timed out waiting for VPS %v.", vpsID), Details: vps}
		}
		wait := delay
		if wait > remaining {
			wait = remaining
		}
		if err := c.sleepFunc(ctx, wait); err != nil {
			return nil, err
		}
		delay = delay * 3 / 2
		if delay > maxPoll {
			delay = maxPoll
		}
	}
}

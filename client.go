// Package qeetai is the server-side Go SDK for Qeet AI — the identity, memory,
// knowledge, and agent-infrastructure layer for autonomous agents. It covers
// the two Qeet AI processes:
//
//   - The Go core (:4401): agent Identity (agents, delegations, tokens,
//     machines, revocations), agent Memory (facts, entities, edges, summaries),
//     Governance (policy, risk, AIBOM, attestations, threats, DPDP consent),
//     Evaluation (runs, outcomes, simulations, observability, usage), Workflow
//     (definitions, runs, triggers, approvals, notify-routes), the Developer
//     Platform & Marketplace, and the module inventory.
//   - The Python AI service (:4402), reached through client.AI: Knowledge
//     (retrieve, graph), Reasoning (intent), Runtime (agents), and the
//     crown-jewel Cross-Product Contextual Intelligence (context by entity).
//
// Authenticate with a secret API key; it is sent in the Authorization header as
// a Bearer token and must never ship to a browser or other client-side code.
// The package has no third-party dependencies — only the standard library —
// so it builds offline.
//
//	client := qeetai.New("", os.Getenv("QEETAI_API_KEY"))
//
//	agent, err := client.Identity.CreateAgent(ctx, qeetai.CreateAgentInput{
//		Name: "billing-copilot",
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(agent.ID)
//
// Resources are grouped under service fields — client.Identity, client.Memory,
// client.Governance, client.Evaluation, client.Workflow, client.DevPlatform,
// and client.AI — plus a client.Modules(ctx) call for the inventory. Every
// method takes a context.Context and returns (result, error); a non-2xx
// response becomes a typed *APIError carrying the HTTP status, error code, and
// message.
//
// Request and response field shapes track the OpenAPI specs in
// qeet-ai/api/openapi/. Where a schema is still being finalized, free-form
// fields are typed as the permissive Map (map[string]any) so new keys don't
// require an SDK release.
package qeetai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is the released version of this SDK. It is sent on every request in
// the User-Agent header so API-side observability can attribute traffic and
// spot outdated clients.
const Version = "0.1.0"

// DefaultBaseURL is used when New is called with an empty baseURL. Qeet AI has
// no hosted deployment yet, so it points at the conventional local dev port
// (4xxx back-end APIs — see the Qeet Group port map).
const DefaultBaseURL = "http://localhost:4401"

// DefaultAIBaseURL is the base URL of the Python AI service (Clusters C/D/E +
// Cross-Product Intelligence), reached through client.AI. It defaults to the
// conventional local dev port and can be overridden with WithAIBaseURL.
const DefaultAIBaseURL = "http://localhost:4402"

const (
	defaultTimeout  = 30 * time.Second
	maxResponseSize = 4 << 20 // 4 MiB
)

// Client is the Qeet AI API client. Construct it once with New and reuse it for
// the lifetime of your process; it is safe for concurrent use.
type Client struct {
	// Identity manages agents, delegations, tokens, machines, and revocations.
	Identity *IdentityService
	// Memory manages facts, entities, edges, and summaries.
	Memory *MemoryService
	// Governance manages policies, risk scores, AIBOMs, attestations, threat
	// findings, and the DPDP consent ledger (Cluster G).
	Governance *GovernanceService
	// Evaluation manages eval runs, business outcomes, simulation gates,
	// observability, and cost/usage analytics (Cluster H).
	Evaluation *EvaluationService
	// Workflow manages workflow definitions, runs, triggers, approval gates, and
	// Qeet Notify routing intents (Cluster F).
	Workflow *WorkflowService
	// DevPlatform manages developer keys, MCP plugins, marketplace listings and
	// their vetting, usage metering, Qeet Pay billing hand-off, and apps
	// (Cluster I).
	DevPlatform *DevPlatformService
	// AI reaches the Python AI service (:4402): Knowledge, Reasoning, Runtime,
	// and the crown-jewel Cross-Product Contextual Intelligence.
	AI *AIService

	baseURL    string
	aiBaseURL  string
	apiKey     string
	userAgent  string
	httpClient *http.Client
	timeout    time.Duration
	headers    http.Header
}

// Option customizes a Client at construction time.
type Option func(*Client)

// WithHTTPClient overrides the underlying *http.Client entirely (custom
// proxying, TLS config, instrumentation, etc.). When set, WithTimeout is
// ignored — configure the timeout on the client you provide.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithTimeout sets the per-request timeout used when no custom *http.Client is
// supplied (default 30s). Ignored if WithHTTPClient is also given.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

// WithUserAgent prepends a token to the SDK's own User-Agent string (e.g.
// "myapp/1.2.0") rather than replacing it, so API-side observability can still
// attribute traffic to this SDK version.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua + " " + c.userAgent
		}
	}
}

// WithHeader adds a header sent on every request — an escape hatch for tracing
// headers or forward-compatible options. It cannot override the reserved
// Authorization, Accept, Content-Type, or User-Agent headers.
func WithHeader(key, value string) Option {
	return func(c *Client) { c.headers.Add(key, value) }
}

// WithAIBaseURL overrides the base URL of the Python AI service reached through
// client.AI (default DefaultAIBaseURL, http://localhost:4402). A trailing slash
// is trimmed. The core (:4401) base URL is unaffected.
func WithAIBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.aiBaseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

// New builds a client. apiKey is required. Pass an empty baseURL to use
// DefaultBaseURL; a trailing slash is trimmed so paths never double up.
func New(baseURL, apiKey string, opts ...Option) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	c := &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		aiBaseURL: DefaultAIBaseURL,
		apiKey:    apiKey,
		userAgent: "qeet-ai-go/" + Version,
		timeout:   defaultTimeout,
		headers:   http.Header{},
	}
	for _, o := range opts {
		o(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
	}
	c.Identity = &IdentityService{c: c}
	c.Memory = &MemoryService{c: c}
	c.Governance = &GovernanceService{c: c}
	c.Evaluation = &EvaluationService{c: c}
	c.Workflow = &WorkflowService{c: c}
	c.DevPlatform = &DevPlatformService{c: c}
	c.AI = &AIService{
		Knowledge:    &AIKnowledgeService{c: c},
		Reasoning:    &AIReasoningService{c: c},
		Runtime:      &AIRuntimeService{c: c},
		Intelligence: &AIIntelligenceService{c: c},
	}
	return c
}

// BaseURL reports the configured core base URL (trailing slash trimmed).
func (c *Client) BaseURL() string { return c.baseURL }

// AIBaseURL reports the configured AI-service base URL (trailing slash trimmed).
func (c *Client) AIBaseURL() string { return c.aiBaseURL }

// Modules returns the Qeet AI module inventory (GET /v1/modules) — which
// platform modules are present and their status.
func (c *Client) Modules(ctx context.Context) (*ModuleList, error) {
	var out ModuleList
	err := c.do(ctx, http.MethodGet, "/v1/modules", nil, nil, &out)
	return &out, err
}

// do executes a request against the core base URL (:4401). See doURL.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	return c.doURL(ctx, c.baseURL, method, path, query, body, out)
}

// doAI executes a request against the AI-service base URL (:4402). See doURL.
func (c *Client) doAI(ctx context.Context, method, path string, query url.Values, body, out any) error {
	return c.doURL(ctx, c.aiBaseURL, method, path, query, body, out)
}

// doURL executes a single request against baseURL: it builds the URL (with
// optional query), JSON-encodes body when non-nil, injects the reserved
// headers, sends the request, and either decodes a 2xx body into out or maps a
// non-2xx response to an *APIError. A 204 (or empty body) leaves out untouched
// and returns nil. Both Qeet AI services share the same Bearer key and error
// envelope, so both bases reuse this one path.
func (c *Client) doURL(ctx context.Context, baseURL, method, path string, query url.Values, body, out any) error {
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reader io.Reader
	var hasBody bool
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("qeetai: marshal request body: %w", err)
		}
		reader = bytes.NewReader(b)
		hasBody = true
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return fmt.Errorf("qeetai: build request: %w", err)
	}

	// Client-wide custom headers first, then the reserved headers below, which
	// always win.
	for k, vv := range c.headers {
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("qeetai: %s %s: %w", method, path, err)
	}
	defer res.Body.Close()

	return readResponse(res, out)
}

// readResponse reads the (capped) body and either decodes a success payload
// into out or returns a mapped *APIError. A 204 short-circuits to nil.
func readResponse(res *http.Response, out any) error {
	if res.StatusCode == http.StatusNoContent {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(res.Body, maxResponseSize))
	if res.StatusCode >= 300 {
		return parseError(res.StatusCode, data)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("qeetai: decode response: %w", err)
		}
	}
	return nil
}

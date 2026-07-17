package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// DevPlatformService covers the Qeet AI Developer Platform & Marketplace API
// (/v1/devplatform, Cluster I): self-service developer API keys, MCP-native
// plugins, the marketplace with its mandatory security-vetting gate, usage
// metering handed off to Qeet Pay, and third-party developer apps.
type DevPlatformService struct{ c *Client }

// Discovery returns the platform discovery document (GET /v1/devplatform/) —
// where to find the generated SDKs, the CLI, the API version, and the cluster's
// headline policies.
func (s *DevPlatformService) Discovery(ctx context.Context) (Map, error) {
	var out Map
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/", nil, nil, &out)
	return out, err
}

// ---------------------------------------------------------------------------
// Developer keys (Modules 47/48)
// ---------------------------------------------------------------------------

// DeveloperKey is a self-service developer API key. The raw key is never in
// this projection — only a display prefix.
type DeveloperKey struct {
	ID         string   `json:"id"`
	TenantID   string   `json:"tenant_id,omitempty"`
	Name       string   `json:"name,omitempty"`
	KeyPrefix  string   `json:"key_prefix,omitempty"`
	Scopes     []string `json:"scopes,omitempty"`
	CreatedBy  string   `json:"created_by,omitempty"`
	CreatedAt  string   `json:"created_at,omitempty"`
	LastUsedAt string   `json:"last_used_at,omitempty"`
	RevokedAt  string   `json:"revoked_at,omitempty"`
}

// IssueKeyInput is the body of DevPlatform.IssueKey.
type IssueKeyInput struct {
	// Name labels the key. Required.
	Name string `json:"name"`
	// Scopes narrows the key's permissions.
	Scopes []string `json:"scopes,omitempty"`
	// CreatedBy records the issuing principal.
	CreatedBy string `json:"created_by,omitempty"`
}

// IssueKeyResult is the response of DevPlatform.IssueKey. Key is the raw
// developer key, returned exactly once and never stored.
type IssueKeyResult struct {
	DeveloperKey
	Key string `json:"key,omitempty"`
}

// DeveloperKeyList is the response of DevPlatform.ListKeys.
type DeveloperKeyList struct {
	Keys []DeveloperKey `json:"keys"`
}

// IssueKey mints a developer API key (POST /v1/devplatform/keys). The raw key is
// returned once in IssueKeyResult.Key.
func (s *DevPlatformService) IssueKey(ctx context.Context, in IssueKeyInput) (*IssueKeyResult, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	var out IssueKeyResult
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/keys", nil, in, &out)
	return &out, err
}

// ListKeys lists developer keys (GET /v1/devplatform/keys). The key hash is
// never in the projection and cannot leak here.
func (s *DevPlatformService) ListKeys(ctx context.Context) (*DeveloperKeyList, error) {
	var out DeveloperKeyList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/keys", nil, nil, &out)
	return &out, err
}

// RevokeKey revokes a developer key (POST /v1/devplatform/keys/{id}/revoke).
func (s *DevPlatformService) RevokeKey(ctx context.Context, id string) (*DeveloperKey, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out DeveloperKey
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/keys/"+url.PathEscape(id)+"/revoke", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Plugins (Module 49)
// ---------------------------------------------------------------------------

// Plugin is a registered MCP-native extension.
type Plugin struct {
	ID             string   `json:"id"`
	TenantID       string   `json:"tenant_id,omitempty"`
	Name           string   `json:"name,omitempty"`
	MCPEndpoint    string   `json:"mcp_endpoint,omitempty"`
	Capabilities   []string `json:"capabilities,omitempty"`
	Manifest       Map      `json:"manifest,omitempty"`
	LifecycleState string   `json:"lifecycle_state,omitempty"` // registered | disabled
	CreatedAt      string   `json:"created_at,omitempty"`
}

// RegisterPluginInput is the body of DevPlatform.RegisterPlugin.
type RegisterPluginInput struct {
	// Name labels the plugin. Required.
	Name string `json:"name"`
	// MCPEndpoint is the MCP server URL — mandatory (extensions are MCP-native).
	MCPEndpoint string `json:"mcp_endpoint"`
	// Capabilities enumerate the tools/resources/prompts exposed.
	Capabilities []string `json:"capabilities,omitempty"`
	// Manifest declares required permissions & data-access scope. Defaults to {}.
	Manifest Map `json:"manifest,omitempty"`
}

// PluginList is the response of DevPlatform.ListPlugins.
type PluginList struct {
	Plugins []Plugin `json:"plugins"`
}

// RegisterPlugin registers an MCP-native plugin (POST /v1/devplatform/plugins).
func (s *DevPlatformService) RegisterPlugin(ctx context.Context, in RegisterPluginInput) (*Plugin, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if err := requireField("mcp_endpoint", in.MCPEndpoint); err != nil {
		return nil, err
	}
	var out Plugin
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/plugins", nil, in, &out)
	return &out, err
}

// ListPlugins lists plugins (GET /v1/devplatform/plugins).
func (s *DevPlatformService) ListPlugins(ctx context.Context) (*PluginList, error) {
	var out PluginList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/plugins", nil, nil, &out)
	return &out, err
}

// GetPlugin fetches a plugin by ID (GET /v1/devplatform/plugins/{id}).
func (s *DevPlatformService) GetPlugin(ctx context.Context, id string) (*Plugin, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Plugin
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/plugins/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Marketplace (Module 50) + vetting (Module 50.1)
// ---------------------------------------------------------------------------

// MarketplaceListing is a marketplace submission. Only the approved state is
// publicly visible, and it can never be reached without a passing vetting review.
type MarketplaceListing struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id,omitempty"`
	PluginID    string `json:"plugin_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	Summary     string `json:"summary,omitempty"`
	ListingType string `json:"listing_type,omitempty"` // agent | plugin | mcp_server
	State       string `json:"state,omitempty"`        // submitted | under_review | approved | rejected | revoked
	SubmittedBy string `json:"submitted_by,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
}

// CreateListingInput is the body of DevPlatform.CreateListing.
type CreateListingInput struct {
	// Name labels the listing. Required.
	Name string `json:"name"`
	// Namespace is the reverse-DNS namespace preventing name-squatting. Required.
	Namespace string `json:"namespace"`
	// Summary describes the listing.
	Summary string `json:"summary,omitempty"`
	// ListingType is agent | plugin | mcp_server (default plugin).
	ListingType string `json:"listing_type,omitempty"`
	// PluginID links the listing to a registered plugin.
	PluginID string `json:"plugin_id,omitempty"`
	// SubmittedBy records the submitting principal.
	SubmittedBy string `json:"submitted_by,omitempty"`
}

// MarketplaceListingList is the response of DevPlatform.ListListings.
type MarketplaceListingList struct {
	Listings []MarketplaceListing `json:"listings"`
}

// ListingFilter narrows DevPlatform.ListListings.
type ListingFilter struct {
	// State filters to a single state (submitted | under_review | approved |
	// rejected | revoked).
	State string
	// Visibility "public" returns only publicly-visible (approved) listings.
	Visibility string
}

// VettingReview is one mandatory security-review record behind an approval.
type VettingReview struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id,omitempty"`
	ListingID string `json:"listing_id,omitempty"`
	Verdict   string `json:"verdict,omitempty"` // pass | fail
	Checks    Map    `json:"checks,omitempty"`
	Reviewer  string `json:"reviewer,omitempty"`
	Notes     string `json:"notes,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// RecordVettingInput is the body of DevPlatform.RecordVetting.
type RecordVettingInput struct {
	// Verdict is pass or fail. Required.
	Verdict string `json:"verdict"`
	// Checks holds scan results (capability match, dependency CVEs, …).
	Checks Map `json:"checks,omitempty"`
	// Reviewer records who ran the review.
	Reviewer string `json:"reviewer,omitempty"`
	// Notes is free-form commentary.
	Notes string `json:"notes,omitempty"`
}

// VettingResult is the response of DevPlatform.RecordVetting — the recorded
// review plus the updated listing.
type VettingResult struct {
	Review  VettingReview      `json:"review"`
	Listing MarketplaceListing `json:"listing"`
}

// VettingReviewList is the response of DevPlatform.ListVetting.
type VettingReviewList struct {
	Reviews []VettingReview `json:"reviews"`
}

// CreateListing submits a marketplace listing (state=submitted)
// (POST /v1/devplatform/marketplace/listings).
func (s *DevPlatformService) CreateListing(ctx context.Context, in CreateListingInput) (*MarketplaceListing, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if err := requireField("namespace", in.Namespace); err != nil {
		return nil, err
	}
	var out MarketplaceListing
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/marketplace/listings", nil, in, &out)
	return &out, err
}

// ListListings lists marketplace listings
// (GET /v1/devplatform/marketplace/listings). Pass nil for no filter.
func (s *DevPlatformService) ListListings(ctx context.Context, filter *ListingFilter) (*MarketplaceListingList, error) {
	q := url.Values{}
	if filter != nil {
		if filter.State != "" {
			q.Set("state", filter.State)
		}
		if filter.Visibility != "" {
			q.Set("visibility", filter.Visibility)
		}
	}
	var out MarketplaceListingList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/marketplace/listings", q, nil, &out)
	return &out, err
}

// SubmitListingForReview moves a listing into the mandatory vetting pipeline
// (POST /v1/devplatform/marketplace/listings/{id}/submit-for-review).
func (s *DevPlatformService) SubmitListingForReview(ctx context.Context, id string) (*MarketplaceListing, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out MarketplaceListing
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/marketplace/listings/"+url.PathEscape(id)+"/submit-for-review", nil, nil, &out)
	return &out, err
}

// RecordVetting records a mandatory security review
// (POST /v1/devplatform/marketplace/listings/{id}/vetting). Recording a review
// never itself approves the listing.
func (s *DevPlatformService) RecordVetting(ctx context.Context, listingID string, in RecordVettingInput) (*VettingResult, error) {
	if err := requireField("id", listingID); err != nil {
		return nil, err
	}
	if err := requireField("verdict", in.Verdict); err != nil {
		return nil, err
	}
	var out VettingResult
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/marketplace/listings/"+url.PathEscape(listingID)+"/vetting", nil, in, &out)
	return &out, err
}

// ListVetting lists a listing's vetting history, newest first
// (GET /v1/devplatform/marketplace/listings/{id}/vetting).
func (s *DevPlatformService) ListVetting(ctx context.Context, listingID string) (*VettingReviewList, error) {
	if err := requireField("id", listingID); err != nil {
		return nil, err
	}
	var out VettingReviewList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/marketplace/listings/"+url.PathEscape(listingID)+"/vetting", nil, nil, &out)
	return &out, err
}

// PublishListing approves (publishes) a listing — the Gap-5 gate
// (POST /v1/devplatform/marketplace/listings/{id}/publish). It succeeds only
// when the most recent vetting review passed; otherwise the API returns 409
// vetting_required.
func (s *DevPlatformService) PublishListing(ctx context.Context, id string) (*MarketplaceListing, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out MarketplaceListing
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/marketplace/listings/"+url.PathEscape(id)+"/publish", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Usage metering (Module 51) + Qeet Pay hand-off
// ---------------------------------------------------------------------------

// UsageMeter is a recorded metered usage event.
type UsageMeter struct {
	ID             string  `json:"id"`
	TenantID       string  `json:"tenant_id,omitempty"`
	Metric         string  `json:"metric,omitempty"`
	Quantity       float64 `json:"quantity,omitempty"`
	Unit           string  `json:"unit,omitempty"`
	IdempotencyKey string  `json:"idempotency_key,omitempty"`
	DeveloperKeyID string  `json:"developer_key_id,omitempty"`
	BilledAt       string  `json:"billed_at,omitempty"` // empty = unbilled
	HandoffID      string  `json:"handoff_id,omitempty"`
	RecordedAt     string  `json:"recorded_at,omitempty"`
}

// RecordUsageInput is the body of DevPlatform.RecordUsageMeter.
type RecordUsageInput struct {
	// Metric is api_call | agent_runtime_minutes | marketplace_txn (free text).
	// Required.
	Metric string `json:"metric"`
	// Quantity is the metered quantity. Required.
	Quantity float64 `json:"quantity"`
	// Unit is the quantity unit (default "count").
	Unit string `json:"unit,omitempty"`
	// IdempotencyKey makes a retried request return the original record rather
	// than double-metering.
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	// DeveloperKeyID attributes the usage to a developer key.
	DeveloperKeyID string `json:"developer_key_id,omitempty"`
}

// UsageMeterList is the response of DevPlatform.ListUsageMeters.
type UsageMeterList struct {
	UsageMeters []UsageMeter `json:"usage_meters"`
}

// HandoffLine is one aggregated line in a billing hand-off.
type HandoffLine struct {
	Metric     string  `json:"metric"`
	Unit       string  `json:"unit"`
	Quantity   float64 `json:"quantity"`
	MeterCount int     `json:"meter_count"`
}

// BillingHandoffResponse summarizes a Qeet Pay billing hand-off.
type BillingHandoffResponse struct {
	HandoffID      string        `json:"handoff_id,omitempty"`
	MeterCount     int           `json:"meter_count"`
	Lines          []HandoffLine `json:"lines,omitempty"`
	QeetPayBaseURL string        `json:"qeet_pay_base_url,omitempty"`
	Note           string        `json:"note,omitempty"`
}

// RecordUsageMeter records a metered usage event
// (POST /v1/devplatform/usage-meters).
func (s *DevPlatformService) RecordUsageMeter(ctx context.Context, in RecordUsageInput) (*UsageMeter, error) {
	if err := requireField("metric", in.Metric); err != nil {
		return nil, err
	}
	var out UsageMeter
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/usage-meters", nil, in, &out)
	return &out, err
}

// ListUsageMeters lists usage meters (GET /v1/devplatform/usage-meters). Pass
// unbilled=true to return only records not yet handed off to Qeet Pay.
func (s *DevPlatformService) ListUsageMeters(ctx context.Context, unbilled bool) (*UsageMeterList, error) {
	q := url.Values{}
	if unbilled {
		q.Set("unbilled", "true")
	}
	var out UsageMeterList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/usage-meters", q, nil, &out)
	return &out, err
}

// BillingHandoff hands off unbilled usage to Qeet Pay
// (POST /v1/devplatform/billing/handoff). A hand-off with nothing to bill is a
// no-op success.
func (s *DevPlatformService) BillingHandoff(ctx context.Context) (*BillingHandoffResponse, error) {
	var out BillingHandoffResponse
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/billing/handoff", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Developer apps (Module 52)
// ---------------------------------------------------------------------------

// DeveloperApp is a registered third-party developer app.
type DeveloperApp struct {
	ID               string   `json:"id"`
	TenantID         string   `json:"tenant_id,omitempty"`
	Name             string   `json:"name,omitempty"`
	Description      string   `json:"description,omitempty"`
	RedirectURIs     []string `json:"redirect_uris,omitempty"`
	OwnerPrincipalID string   `json:"owner_principal_id,omitempty"`
	Environment      string   `json:"environment,omitempty"` // sandbox | production
	CreatedAt        string   `json:"created_at,omitempty"`
}

// RegisterAppInput is the body of DevPlatform.RegisterApp.
type RegisterAppInput struct {
	// Name labels the app. Required.
	Name string `json:"name"`
	// Description describes the app.
	Description string `json:"description,omitempty"`
	// RedirectURIs are the app's OAuth redirect URIs.
	RedirectURIs []string `json:"redirect_uris,omitempty"`
	// OwnerPrincipalID records the owning principal.
	OwnerPrincipalID string `json:"owner_principal_id,omitempty"`
	// Environment is sandbox | production (default sandbox).
	Environment string `json:"environment,omitempty"`
}

// DeveloperAppList is the response of DevPlatform.ListApps.
type DeveloperAppList struct {
	Apps []DeveloperApp `json:"apps"`
}

// RegisterApp registers a developer app (POST /v1/devplatform/apps). It starts
// in the free, rate-limited sandbox environment.
func (s *DevPlatformService) RegisterApp(ctx context.Context, in RegisterAppInput) (*DeveloperApp, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	var out DeveloperApp
	err := s.c.do(ctx, http.MethodPost, "/v1/devplatform/apps", nil, in, &out)
	return &out, err
}

// ListApps lists developer apps (GET /v1/devplatform/apps).
func (s *DevPlatformService) ListApps(ctx context.Context) (*DeveloperAppList, error) {
	var out DeveloperAppList
	err := s.c.do(ctx, http.MethodGet, "/v1/devplatform/apps", nil, nil, &out)
	return &out, err
}

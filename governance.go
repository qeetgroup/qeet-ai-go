package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// GovernanceService covers the Qeet AI Governance, Security & Compliance API
// (/v1/governance, Cluster G): the policy-as-code engine and its real-time
// evaluator, transparent risk scoring, the AI Bill of Materials supply-chain
// gate, compliance attestations, runtime threat findings, and the India DPDP
// consent ledger.
type GovernanceService struct{ c *Client }

// ---------------------------------------------------------------------------
// Policies (Module 36)
// ---------------------------------------------------------------------------

// Clause is one comparison over a single evaluation-context key.
type Clause struct {
	// Key names the context key being compared. Required.
	Key string `json:"key"`
	// Op is the comparison operator: eq | in | prefix. Required.
	Op string `json:"op"`
	// Value is used by the eq and prefix operators.
	Value string `json:"value,omitempty"`
	// Values is used by the in operator.
	Values []string `json:"values,omitempty"`
}

// Condition is a declarative predicate over the evaluation context. All All
// clauses must hold (AND) and at least one Any clause must hold (OR). An empty
// condition matches every context.
type Condition struct {
	All []Clause `json:"all,omitempty"`
	Any []Clause `json:"any,omitempty"`
}

// PolicyRule is a stored policy-as-code rule.
type PolicyRule struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id,omitempty"`
	Name             string    `json:"name,omitempty"`
	Effect           string    `json:"effect,omitempty"` // allow | deny
	ActionPattern    string    `json:"action_pattern,omitempty"`
	When             Condition `json:"when,omitempty"`
	Precedence       int       `json:"precedence,omitempty"`
	FrameworkMapping []string  `json:"framework_mapping,omitempty"`
	Enabled          bool      `json:"enabled,omitempty"`
	CreatedAt        string    `json:"created_at,omitempty"`
}

// CreatePolicyInput is the body of Governance.CreatePolicy.
type CreatePolicyInput struct {
	// Name is a human-readable label for the rule. Required.
	Name string `json:"name"`
	// Effect is allow or deny. Required.
	Effect string `json:"effect"`
	// ActionPattern gates which actions the rule applies to (exact,
	// trailing-wildcard prefix like "model.route.*", or "*"). Defaults to "*".
	ActionPattern string `json:"action_pattern,omitempty"`
	// When is the declarative condition over the evaluation context.
	When *Condition `json:"when,omitempty"`
	// Precedence breaks conflicts within an effect; higher wins.
	Precedence int `json:"precedence,omitempty"`
	// FrameworkMapping ties the rule to compliance-framework controls.
	FrameworkMapping []string `json:"framework_mapping,omitempty"`
	// Enabled toggles the rule; defaults to true server-side.
	Enabled *bool `json:"enabled,omitempty"`
}

// PolicyList is the response of Governance.ListPolicies.
type PolicyList struct {
	Policies []PolicyRule `json:"policies"`
}

// EvaluateInput is the body of Governance.EvaluatePolicy.
type EvaluateInput struct {
	// Action is the action being gated. Required.
	Action string `json:"action"`
	// Context is an arbitrary key/value map; values may be scalars or lists.
	Context Map `json:"context,omitempty"`
}

// Decision is the verdict of Governance.EvaluatePolicy.
type Decision struct {
	Decision        string   `json:"decision"` // allow | deny
	MatchedPolicyID string   `json:"matched_policy_id,omitempty"`
	MatchedPolicy   string   `json:"matched_policy,omitempty"`
	Reason          string   `json:"reason"`
	Frameworks      []string `json:"frameworks,omitempty"`
}

// CreatePolicy stores a policy-as-code rule (POST /v1/governance/policies).
func (s *GovernanceService) CreatePolicy(ctx context.Context, in CreatePolicyInput) (*PolicyRule, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if err := requireField("effect", in.Effect); err != nil {
		return nil, err
	}
	var out PolicyRule
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/policies", nil, in, &out)
	return &out, err
}

// ListPolicies lists policy rules, highest precedence first
// (GET /v1/governance/policies).
func (s *GovernanceService) ListPolicies(ctx context.Context) (*PolicyList, error) {
	var out PolicyList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/policies", nil, nil, &out)
	return &out, err
}

// EvaluatePolicy resolves an action+context against the tenant's rules
// (POST /v1/governance/policies/evaluate). Resolution is most-restrictive-wins
// and fails closed (default-deny) when nothing matches.
func (s *GovernanceService) EvaluatePolicy(ctx context.Context, in EvaluateInput) (*Decision, error) {
	if err := requireField("action", in.Action); err != nil {
		return nil, err
	}
	var out Decision
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/policies/evaluate", nil, in, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Risk scoring (Module 37)
// ---------------------------------------------------------------------------

// RiskFactor is one weighted component of a composite risk score.
type RiskFactor struct {
	Name       string  `json:"name"`
	Weight     float64 `json:"weight"`
	Normalized float64 `json:"normalized"` // 0..1
	Points     float64 `json:"points"`     // weight*normalized*100
	Detail     string  `json:"detail"`
}

// RiskScoreInput is the body of Governance.ScoreRisk.
type RiskScoreInput struct {
	// SubjectType classifies what is being scored (e.g. "agent"). Required.
	SubjectType string `json:"subject_type"`
	// SubjectID identifies the scored subject. Required.
	SubjectID string `json:"subject_id"`
	// CapabilityCount is the breadth of capabilities the subject holds.
	CapabilityCount int `json:"capability_count,omitempty"`
	// DataSensitivity is one of none | low | internal | pii | regulated.
	DataSensitivity string `json:"data_sensitivity,omitempty"`
	// DelegationDepth is how deep the subject's delegation chain runs.
	DelegationDepth int `json:"delegation_depth,omitempty"`
	// ExternalAccess reports whether the subject can reach external systems.
	ExternalAccess bool `json:"external_access,omitempty"`
	// PolicyViolations counts observed policy violations.
	PolicyViolations int `json:"policy_violations,omitempty"`
	// HasHistory: when false the score is provisional and floored conservatively.
	HasHistory bool `json:"has_history,omitempty"`
}

// RiskScore is a recorded, transparent 0–100 composite score.
type RiskScore struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id,omitempty"`
	SubjectType string       `json:"subject_type,omitempty"`
	SubjectID   string       `json:"subject_id,omitempty"`
	Score       int          `json:"score"`
	Band        string       `json:"band,omitempty"` // low | medium | high
	Provisional bool         `json:"provisional"`
	Factors     []RiskFactor `json:"factors,omitempty"`
	CreatedAt   string       `json:"created_at,omitempty"`
}

// RiskScoreList is the response of Governance.ListRiskScores.
type RiskScoreList struct {
	RiskScores []RiskScore `json:"risk_scores"`
}

// ScoreRisk computes and stores a risk score (POST /v1/governance/risk-score).
func (s *GovernanceService) ScoreRisk(ctx context.Context, in RiskScoreInput) (*RiskScore, error) {
	if err := requireField("subject_type", in.SubjectType); err != nil {
		return nil, err
	}
	if err := requireField("subject_id", in.SubjectID); err != nil {
		return nil, err
	}
	var out RiskScore
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/risk-score", nil, in, &out)
	return &out, err
}

// ListRiskScores lists recorded risk scores, most recent first
// (GET /v1/governance/risk-scores).
func (s *GovernanceService) ListRiskScores(ctx context.Context) (*RiskScoreList, error) {
	var out RiskScoreList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/risk-scores", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Dashboard (Module 38)
// ---------------------------------------------------------------------------

// DashboardStats is the governance posture aggregate.
type DashboardStats struct {
	Policies         int      `json:"policies"`
	Attestations     int      `json:"attestations"`
	OpenThreats      int      `json:"open_threats"`
	AvgRiskScore     *float64 `json:"avg_risk_score"` // null when no scores recorded yet
	HighRiskSubjects int      `json:"high_risk_subjects"`
	ConsentRecords   int      `json:"consent_records"`
	Note             string   `json:"note"`
}

// Dashboard returns the governance posture aggregate
// (GET /v1/governance/dashboard).
func (s *GovernanceService) Dashboard(ctx context.Context) (*DashboardStats, error) {
	var out DashboardStats
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/dashboard", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// AIBOM (Module 39)
// ---------------------------------------------------------------------------

// AIBOMComponent is one entry in an AI Bill of Materials.
type AIBOMComponent struct {
	// Type is model | mcp_server | prompt_template | dataset | tool | plugin.
	Type string `json:"type"`
	// ID identifies the component (e.g. "acme-crm-connector@2.4.1"). Required.
	ID string `json:"id"`
	// Provenance is verified-vendor | signed | internal | unverified.
	Provenance string `json:"provenance,omitempty"`
	// TrustTier is first-party | vetted-third-party | untrusted.
	TrustTier string `json:"trust_tier,omitempty"`
	// CVEStatus is clean | vulnerable | unscanned.
	CVEStatus string `json:"cve_status,omitempty"`
}

// CreateAIBOMInput is the body of Governance.GenerateAIBOM.
type CreateAIBOMInput struct {
	// AgentRef references the agent the AIBOM is for. Required.
	AgentRef string `json:"agent_ref"`
	// Components is the capability manifest; at least one is required.
	Components []AIBOMComponent `json:"components"`
}

// AIBOMRecord is a generated, gated AI Bill of Materials.
type AIBOMRecord struct {
	ID             string           `json:"id"`
	TenantID       string           `json:"tenant_id,omitempty"`
	AgentRef       string           `json:"agent_ref,omitempty"`
	Components     []AIBOMComponent `json:"components,omitempty"`
	ComponentCount int              `json:"component_count,omitempty"`
	GateStatus     string           `json:"gate_status,omitempty"` // pass | review | fail
	GateReasons    []string         `json:"gate_reasons,omitempty"`
	GeneratedAt    string           `json:"generated_at,omitempty"`
	CreatedAt      string           `json:"created_at,omitempty"`
}

// AIBOMList is the response of Governance.ListAIBOM.
type AIBOMList struct {
	AIBOMRecords []AIBOMRecord `json:"aibom_records"`
}

// GenerateAIBOM generates and gates an AIBOM (POST /v1/governance/aibom).
func (s *GovernanceService) GenerateAIBOM(ctx context.Context, in CreateAIBOMInput) (*AIBOMRecord, error) {
	if err := requireField("agent_ref", in.AgentRef); err != nil {
		return nil, err
	}
	if len(in.Components) == 0 {
		return nil, requireField("components", "")
	}
	var out AIBOMRecord
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/aibom", nil, in, &out)
	return &out, err
}

// ListAIBOM lists AIBOM records, most recent first (GET /v1/governance/aibom).
func (s *GovernanceService) ListAIBOM(ctx context.Context) (*AIBOMList, error) {
	var out AIBOMList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/aibom", nil, nil, &out)
	return &out, err
}

// GetAIBOM fetches a single AIBOM record by ID
// (GET /v1/governance/aibom/{id}).
func (s *GovernanceService) GetAIBOM(ctx context.Context, id string) (*AIBOMRecord, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out AIBOMRecord
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/aibom/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Attestations (Module 40)
// ---------------------------------------------------------------------------

// CreateAttestationInput is the body of Governance.CreateAttestation.
type CreateAttestationInput struct {
	// Framework names the certification track (e.g. "SOC2"). Required.
	Framework string `json:"framework"`
	// Status is not_started | in_progress | attested | expired.
	Status string `json:"status,omitempty"`
	// EvidenceURL links to the attestation evidence.
	EvidenceURL string `json:"evidence_url,omitempty"`
	// ValidFrom is the RFC 3339 start of the validity window.
	ValidFrom string `json:"valid_from,omitempty"`
	// ValidUntil is the RFC 3339 end of the validity window.
	ValidUntil string `json:"valid_until,omitempty"`
	// Notes is free-form commentary.
	Notes string `json:"notes,omitempty"`
}

// Attestation tracks a certification track's status.
type Attestation struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id,omitempty"`
	Framework string `json:"framework,omitempty"`
	Status    string `json:"status,omitempty"`
	// EffectiveStatus is derived; "expired" when an attested record is past
	// valid_until, so a stored value never over-claims currency.
	EffectiveStatus string `json:"effective_status,omitempty"`
	EvidenceURL     string `json:"evidence_url,omitempty"`
	ValidFrom       string `json:"valid_from,omitempty"`
	ValidUntil      string `json:"valid_until,omitempty"`
	Notes           string `json:"notes,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

// AttestationList is the response of Governance.ListAttestations.
type AttestationList struct {
	Attestations []Attestation `json:"attestations"`
}

// CreateAttestation records a compliance attestation
// (POST /v1/governance/attestations).
func (s *GovernanceService) CreateAttestation(ctx context.Context, in CreateAttestationInput) (*Attestation, error) {
	if err := requireField("framework", in.Framework); err != nil {
		return nil, err
	}
	var out Attestation
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/attestations", nil, in, &out)
	return &out, err
}

// ListAttestations lists compliance attestations
// (GET /v1/governance/attestations).
func (s *GovernanceService) ListAttestations(ctx context.Context) (*AttestationList, error) {
	var out AttestationList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/attestations", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Threat findings (Module 41)
// ---------------------------------------------------------------------------

// CreateThreatInput is the body of Governance.CreateThreat.
type CreateThreatInput struct {
	// Category classifies the finding (e.g. "prompt_injection"). Required.
	// High-risk categories are auto-elevated to at least high severity.
	Category string `json:"category"`
	// Severity is low | medium | high | critical; auto-classified when omitted.
	Severity string `json:"severity,omitempty"`
	// Status is open | investigating | resolved | false_positive.
	Status string `json:"status,omitempty"`
	// SubjectRef references the subject the finding concerns.
	SubjectRef string `json:"subject_ref,omitempty"`
	// Detail is free-form structured detail about the finding.
	Detail Map `json:"detail,omitempty"`
}

// ThreatFinding is a recorded runtime threat.
type ThreatFinding struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenant_id,omitempty"`
	Category     string `json:"category,omitempty"`
	Severity     string `json:"severity,omitempty"`
	Status       string `json:"status,omitempty"`
	SubjectRef   string `json:"subject_ref,omitempty"`
	Detail       Map    `json:"detail,omitempty"`
	AutoElevated bool   `json:"auto_elevated"`
	CreatedAt    string `json:"created_at,omitempty"`
	ResolvedAt   string `json:"resolved_at,omitempty"`
}

// ThreatList is the response of Governance.ListThreats.
type ThreatList struct {
	Threats []ThreatFinding `json:"threats"`
}

// CreateThreat records a threat finding (POST /v1/governance/threats).
func (s *GovernanceService) CreateThreat(ctx context.Context, in CreateThreatInput) (*ThreatFinding, error) {
	if err := requireField("category", in.Category); err != nil {
		return nil, err
	}
	var out ThreatFinding
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/threats", nil, in, &out)
	return &out, err
}

// ListThreats lists threat findings, most recent first
// (GET /v1/governance/threats). Pass a non-empty status to filter by
// investigation status (open | investigating | resolved | false_positive).
func (s *GovernanceService) ListThreats(ctx context.Context, status string) (*ThreatList, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	var out ThreatList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/threats", q, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// DPDP consent ledger (Module 42)
// ---------------------------------------------------------------------------

// CreateConsentInput is the body of Governance.RecordConsent.
type CreateConsentInput struct {
	// DataSubjectID identifies the data subject. Required.
	DataSubjectID string `json:"data_subject_id"`
	// Purpose names why the data is processed (e.g. "memory"). Required.
	Purpose string `json:"purpose"`
	// ConsentStatus is granted or withdrawn (append-only ledger).
	ConsentStatus string `json:"consent_status,omitempty"`
	// ResidencyRegion defaults to the deployment's configured region when omitted.
	ResidencyRegion string `json:"residency_region,omitempty"`
	// SourceProduct records which product captured the consent.
	SourceProduct string `json:"source_product,omitempty"`
}

// ConsentRecord is one append-only DPDP consent-ledger entry.
type ConsentRecord struct {
	ID              string `json:"id"`
	TenantID        string `json:"tenant_id,omitempty"`
	DataSubjectID   string `json:"data_subject_id,omitempty"`
	Purpose         string `json:"purpose,omitempty"`
	ConsentStatus   string `json:"consent_status,omitempty"` // granted | withdrawn
	ResidencyRegion string `json:"residency_region,omitempty"`
	SourceProduct   string `json:"source_product,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

// ConsentList is the response of Governance.ListConsent. ResidencyRegion is the
// deployment's configured region.
type ConsentList struct {
	ConsentRecords  []ConsentRecord `json:"consent_records"`
	ResidencyRegion string          `json:"residency_region,omitempty"`
}

// RecordConsent appends a DPDP consent-ledger entry
// (POST /v1/governance/dpdp/consent).
func (s *GovernanceService) RecordConsent(ctx context.Context, in CreateConsentInput) (*ConsentRecord, error) {
	if err := requireField("data_subject_id", in.DataSubjectID); err != nil {
		return nil, err
	}
	if err := requireField("purpose", in.Purpose); err != nil {
		return nil, err
	}
	var out ConsentRecord
	err := s.c.do(ctx, http.MethodPost, "/v1/governance/dpdp/consent", nil, in, &out)
	return &out, err
}

// ListConsent retrieves consent records (GET /v1/governance/dpdp/consent). Pass
// a non-empty dataSubjectID to filter to one data subject's consent history.
func (s *GovernanceService) ListConsent(ctx context.Context, dataSubjectID string) (*ConsentList, error) {
	q := url.Values{}
	if dataSubjectID != "" {
		q.Set("data_subject_id", dataSubjectID)
	}
	var out ConsentList
	err := s.c.do(ctx, http.MethodGet, "/v1/governance/dpdp/consent", q, nil, &out)
	return &out, err
}

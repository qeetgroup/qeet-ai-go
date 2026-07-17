package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// EvaluationService covers the Qeet AI Evaluation & Observability API
// (/v1/evaluation, Cluster H): outcome-grounded evaluation runs, business-
// outcome linking and score-vs-outcome correlation, the CI/CD pre-deployment
// simulation gate, the in-process observability rollup, and cost/usage
// analytics.
type EvaluationService struct{ c *Client }

// ---------------------------------------------------------------------------
// Evaluation runs (Module 43)
// ---------------------------------------------------------------------------

// CaseInput is one scored case in a CreateRunInput.
type CaseInput struct {
	// Input is the case input (recorded, not scored).
	Input string `json:"input,omitempty"`
	// Expected is the expected output. Required.
	Expected string `json:"expected"`
	// Actual is the produced output. Required.
	Actual string `json:"actual"`
	// Weight is the case's relative weight in the run's weighted_score.
	Weight float64 `json:"weight,omitempty"`
	// MatchMode overrides the run default for this case: exact | normalized |
	// numeric.
	MatchMode string `json:"match_mode,omitempty"`
}

// CreateRunInput is the body of Evaluation.CreateRun.
type CreateRunInput struct {
	// Name labels the run. Required.
	Name string `json:"name"`
	// AgentID is the candidate agent under test.
	AgentID string `json:"agent_id,omitempty"`
	// AgentVersion is the candidate agent version (e.g. "v1.2.0").
	AgentVersion string `json:"agent_version,omitempty"`
	// MatchMode is the run default: exact | normalized | numeric (default
	// normalized).
	MatchMode string `json:"match_mode,omitempty"`
	// Tolerance is the numeric-match tolerance.
	Tolerance float64 `json:"tolerance,omitempty"`
	// ProxyMetrics are optional baseline proxy metrics (latency_ms, cost_usd, …).
	ProxyMetrics Map `json:"proxy_metrics,omitempty"`
	// Cases are the cases to score; at least one is required.
	Cases []CaseInput `json:"cases"`
}

// EvaluationRun is a scored evaluation run with its aggregate metrics.
type EvaluationRun struct {
	ID            string  `json:"id"`
	TenantID      string  `json:"tenant_id,omitempty"`
	Name          string  `json:"name,omitempty"`
	AgentID       string  `json:"agent_id,omitempty"`
	AgentVersion  string  `json:"agent_version,omitempty"`
	MatchMode     string  `json:"match_mode,omitempty"`
	Tolerance     float64 `json:"tolerance,omitempty"`
	TotalCases    int     `json:"total_cases"`
	PassedCases   int     `json:"passed_cases"`
	PassRate      float64 `json:"pass_rate"`      // passed / total (unweighted)
	WeightedScore float64 `json:"weighted_score"` // sum(weight*score)/sum(weight)
	ProxyMetrics  Map     `json:"proxy_metrics,omitempty"`
	Status        string  `json:"status,omitempty"`
	CreatedAt     string  `json:"created_at,omitempty"`
}

// Case is a scored case within an evaluation run.
type Case struct {
	ID              string  `json:"id"`
	TenantID        string  `json:"tenant_id,omitempty"`
	EvaluationRunID string  `json:"evaluation_run_id,omitempty"`
	Ordinal         int     `json:"ordinal"`
	Input           string  `json:"input,omitempty"`
	Expected        string  `json:"expected,omitempty"`
	Actual          string  `json:"actual,omitempty"`
	Weight          float64 `json:"weight,omitempty"`
	MatchMode       string  `json:"match_mode,omitempty"`
	Passed          bool    `json:"passed"`
	Score           float64 `json:"score"` // 0..1
	CreatedAt       string  `json:"created_at,omitempty"`
}

// RunWithCases pairs a run with its per-case verdicts.
type RunWithCases struct {
	Run   EvaluationRun `json:"run"`
	Cases []Case        `json:"cases"`
}

// EvaluationRunList is the response of Evaluation.ListRuns.
type EvaluationRunList struct {
	Runs []EvaluationRun `json:"runs"`
}

// CreateRun creates and scores an evaluation run
// (POST /v1/evaluation/evaluations).
func (s *EvaluationService) CreateRun(ctx context.Context, in CreateRunInput) (*RunWithCases, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if len(in.Cases) == 0 {
		return nil, requireField("cases", "")
	}
	var out RunWithCases
	err := s.c.do(ctx, http.MethodPost, "/v1/evaluation/evaluations", nil, in, &out)
	return &out, err
}

// ListRuns lists evaluation runs, most recent first
// (GET /v1/evaluation/evaluations). Pass nil for defaults.
func (s *EvaluationService) ListRuns(ctx context.Context, params *ListParams) (*EvaluationRunList, error) {
	q := url.Values{}
	params.apply(q)
	var out EvaluationRunList
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/evaluations", q, nil, &out)
	return &out, err
}

// GetRun fetches a run with its scored cases
// (GET /v1/evaluation/evaluations/{id}).
func (s *EvaluationService) GetRun(ctx context.Context, id string) (*RunWithCases, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out RunWithCases
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/evaluations/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Business outcomes (Module 43.1)
// ---------------------------------------------------------------------------

// LinkOutcomeInput is the body of Evaluation.LinkOutcome.
type LinkOutcomeInput struct {
	// Product is the originating product (e.g. "qeet-tasks"). Required.
	Product string `json:"product"`
	// Metric names the downstream metric (e.g. "tasks_auto_completed"). Required.
	Metric string `json:"metric"`
	// Value is the observed downstream outcome value. Required.
	Value float64 `json:"value"`
	// AttributedConfidence (0..1) distinguishes "occurred" from "caused by this
	// action".
	AttributedConfidence float64 `json:"attributed_confidence,omitempty"`
	// ObservedAt defaults to now.
	ObservedAt string `json:"observed_at,omitempty"`
}

// Outcome is a real downstream business outcome linked to a run.
type Outcome struct {
	ID                   string   `json:"id"`
	TenantID             string   `json:"tenant_id,omitempty"`
	EvaluationRunID      string   `json:"evaluation_run_id,omitempty"`
	Product              string   `json:"product,omitempty"`
	Metric               string   `json:"metric,omitempty"`
	Value                float64  `json:"value"`
	AttributedConfidence *float64 `json:"attributed_confidence,omitempty"`
	ObservedAt           string   `json:"observed_at,omitempty"`
	CreatedAt            string   `json:"created_at,omitempty"`
}

// OutcomeList is the response of Evaluation.ListOutcomes.
type OutcomeList struct {
	Outcomes []Outcome `json:"outcomes"`
}

// CorrelationSummary is the score-vs-outcome correlation across linked runs.
type CorrelationSummary struct {
	SampleSize     int     `json:"sample_size"`
	Coefficient    float64 `json:"coefficient"` // Pearson, -1..1
	Interpretation string  `json:"interpretation"`
}

// LinkOutcome links a business outcome to a run
// (POST /v1/evaluation/evaluations/{id}/outcomes).
func (s *EvaluationService) LinkOutcome(ctx context.Context, runID string, in LinkOutcomeInput) (*Outcome, error) {
	if err := requireField("id", runID); err != nil {
		return nil, err
	}
	if err := requireField("product", in.Product); err != nil {
		return nil, err
	}
	if err := requireField("metric", in.Metric); err != nil {
		return nil, err
	}
	var out Outcome
	err := s.c.do(ctx, http.MethodPost, "/v1/evaluation/evaluations/"+url.PathEscape(runID)+"/outcomes", nil, in, &out)
	return &out, err
}

// ListOutcomes lists a run's linked business outcomes
// (GET /v1/evaluation/evaluations/{id}/outcomes).
func (s *EvaluationService) ListOutcomes(ctx context.Context, runID string) (*OutcomeList, error) {
	if err := requireField("id", runID); err != nil {
		return nil, err
	}
	var out OutcomeList
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/evaluations/"+url.PathEscape(runID)+"/outcomes", nil, nil, &out)
	return &out, err
}

// OutcomeCorrelation returns the score-vs-outcome correlation summary across all
// linked runs (GET /v1/evaluation/outcomes/correlation).
func (s *EvaluationService) OutcomeCorrelation(ctx context.Context) (*CorrelationSummary, error) {
	var out CorrelationSummary
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/outcomes/correlation", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Simulations (Module 44)
// ---------------------------------------------------------------------------

// CreateSimulationInput is the body of Evaluation.CreateSimulation.
type CreateSimulationInput struct {
	// EvaluationRunID is the stored eval set to gate on. Required.
	EvaluationRunID string `json:"evaluation_run_id"`
	// Threshold is the weighted score below which promotion is blocked. Required.
	Threshold float64 `json:"threshold"`
	// AgentID is the candidate agent.
	AgentID string `json:"agent_id,omitempty"`
	// AgentVersion is the candidate agent version.
	AgentVersion string `json:"agent_version,omitempty"`
}

// Simulation is a recorded pre-deployment gate verdict.
type Simulation struct {
	ID              string  `json:"id"`
	TenantID        string  `json:"tenant_id,omitempty"`
	EvaluationRunID string  `json:"evaluation_run_id,omitempty"`
	AgentID         string  `json:"agent_id,omitempty"`
	AgentVersion    string  `json:"agent_version,omitempty"`
	Threshold       float64 `json:"threshold"`
	Score           float64 `json:"score"`
	Passed          bool    `json:"passed"`
	Gate            string  `json:"gate,omitempty"` // pass | block
	CreatedAt       string  `json:"created_at,omitempty"`
}

// SimulationList is the response of Evaluation.ListSimulations.
type SimulationList struct {
	Simulations []Simulation `json:"simulations"`
}

// CreateSimulation runs a pre-deployment simulation gate
// (POST /v1/evaluation/simulations).
func (s *EvaluationService) CreateSimulation(ctx context.Context, in CreateSimulationInput) (*Simulation, error) {
	if err := requireField("evaluation_run_id", in.EvaluationRunID); err != nil {
		return nil, err
	}
	var out Simulation
	err := s.c.do(ctx, http.MethodPost, "/v1/evaluation/simulations", nil, in, &out)
	return &out, err
}

// ListSimulations lists simulation gate results, most recent first
// (GET /v1/evaluation/simulations). Pass nil for defaults.
func (s *EvaluationService) ListSimulations(ctx context.Context, params *ListParams) (*SimulationList, error) {
	q := url.Values{}
	params.apply(q)
	var out SimulationList
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/simulations", q, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Observability (Module 45)
// ---------------------------------------------------------------------------

// Observability is the in-process aggregate observability snapshot.
type Observability struct {
	RunCount         int             `json:"run_count"`
	AvgPassRate      float64         `json:"avg_pass_rate"`
	AvgWeightedScore float64         `json:"avg_weighted_score"`
	SimulationCount  int             `json:"simulation_count"`
	BlockedGates     int             `json:"blocked_gates"`
	RecentRuns       []EvaluationRun `json:"recent_runs"`
}

// Observability returns the aggregate observability snapshot
// (GET /v1/evaluation/observability).
func (s *EvaluationService) Observability(ctx context.Context) (*Observability, error) {
	var out Observability
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/observability", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Cost & usage analytics (Module 46)
// ---------------------------------------------------------------------------

// IngestUsageInput is the body of Evaluation.IngestUsage.
type IngestUsageInput struct {
	// AgentID attributes the call to an agent.
	AgentID string `json:"agent_id,omitempty"`
	// ModelProvider names the provider (e.g. "anthropic"). Required.
	ModelProvider string `json:"model_provider"`
	// Model names the model (e.g. "claude").
	Model string `json:"model,omitempty"`
	// TokensIn is the prompt token count.
	TokensIn int64 `json:"tokens_in,omitempty"`
	// TokensOut is the completion token count.
	TokensOut int64 `json:"tokens_out,omitempty"`
	// CostMicros is the cost in micros (integer money, never a float).
	CostMicros int64 `json:"cost_micros,omitempty"`
	// OccurredAt defaults to now.
	OccurredAt string `json:"occurred_at,omitempty"`
}

// UsageRecord is one metered model call.
type UsageRecord struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id,omitempty"`
	AgentID       string `json:"agent_id,omitempty"`
	ModelProvider string `json:"model_provider,omitempty"`
	Model         string `json:"model,omitempty"`
	TokensIn      int64  `json:"tokens_in"`
	TokensOut     int64  `json:"tokens_out"`
	CostMicros    int64  `json:"cost_micros"`
	OccurredAt    string `json:"occurred_at,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
}

// UsageList is the response of Evaluation.ListUsage.
type UsageList struct {
	Usage []UsageRecord `json:"usage"`
}

// ProviderUsage is a per-provider usage rollup.
type ProviderUsage struct {
	Provider   string `json:"provider"`
	Records    int    `json:"records"`
	TokensIn   int64  `json:"tokens_in"`
	TokensOut  int64  `json:"tokens_out"`
	CostMicros int64  `json:"cost_micros"`
}

// AgentUsage is a per-agent usage rollup.
type AgentUsage struct {
	AgentID    string `json:"agent_id"`
	Records    int    `json:"records"`
	TokensIn   int64  `json:"tokens_in"`
	TokensOut  int64  `json:"tokens_out"`
	CostMicros int64  `json:"cost_micros"`
}

// UsageSummary aggregates usage into totals plus per-provider/per-agent
// breakdowns. Cost is always integer micros.
type UsageSummary struct {
	TotalRecords    int             `json:"total_records"`
	TotalTokensIn   int64           `json:"total_tokens_in"`
	TotalTokensOut  int64           `json:"total_tokens_out"`
	TotalCostMicros int64           `json:"total_cost_micros"`
	ByProvider      []ProviderUsage `json:"by_provider"`
	ByAgent         []AgentUsage    `json:"by_agent"`
}

// IngestUsage records one metered model call (POST /v1/evaluation/usage).
func (s *EvaluationService) IngestUsage(ctx context.Context, in IngestUsageInput) (*UsageRecord, error) {
	if err := requireField("model_provider", in.ModelProvider); err != nil {
		return nil, err
	}
	var out UsageRecord
	err := s.c.do(ctx, http.MethodPost, "/v1/evaluation/usage", nil, in, &out)
	return &out, err
}

// ListUsage lists usage records, most recent first (GET /v1/evaluation/usage).
// Pass nil for defaults.
func (s *EvaluationService) ListUsage(ctx context.Context, params *ListParams) (*UsageList, error) {
	q := url.Values{}
	params.apply(q)
	var out UsageList
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/usage", q, nil, &out)
	return &out, err
}

// UsageSummary returns the aggregate cost & usage summary
// (GET /v1/evaluation/usage/summary).
func (s *EvaluationService) UsageSummary(ctx context.Context) (*UsageSummary, error) {
	var out UsageSummary
	err := s.c.do(ctx, http.MethodGet, "/v1/evaluation/usage/summary", nil, nil, &out)
	return &out, err
}

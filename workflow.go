package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// WorkflowService covers the Qeet AI Workflow & Automation API (/v1/workflow,
// Cluster F): the dual-mode workflow builder (definition storage), the
// sequential executor and its per-step run history, cross-product automation
// triggers, human-in-the-loop approval gates, and Qeet Notify routing intents.
type WorkflowService struct{ c *Client }

// ---------------------------------------------------------------------------
// Workflow definitions (Module 31)
// ---------------------------------------------------------------------------

// Step is one node in a workflow's directed step list.
type Step struct {
	// ID is the step's unique id within the workflow. Required.
	ID string `json:"id"`
	// Type is noop | log | publish_event | approval | notify. Required.
	Type string `json:"type"`
	// Config holds per-type parameters (e.g. log→{message}).
	Config Map `json:"config,omitempty"`
	// Next is the following node id (visual graph representation).
	Next string `json:"next,omitempty"`
}

// Workflow is a stored workflow definition.
type Workflow struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id,omitempty"`
	Name      string `json:"name,omitempty"`
	Version   int    `json:"version,omitempty"`
	Steps     []Step `json:"steps,omitempty"`
	Status    string `json:"status,omitempty"` // draft | active | archived
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CreateWorkflowInput is the body of Workflow.CreateWorkflow and
// Workflow.UpdateWorkflow.
type CreateWorkflowInput struct {
	// Name labels the workflow. Required.
	Name string `json:"name"`
	// Steps is the workflow's step graph; at least one is required.
	Steps []Step `json:"steps"`
}

// WorkflowList is the response of Workflow.ListWorkflows.
type WorkflowList struct {
	Workflows []Workflow `json:"workflows"`
}

// CreateWorkflow stores a workflow definition (POST /v1/workflow/workflows).
func (s *WorkflowService) CreateWorkflow(ctx context.Context, in CreateWorkflowInput) (*Workflow, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if len(in.Steps) == 0 {
		return nil, requireField("steps", "")
	}
	var out Workflow
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/workflows", nil, in, &out)
	return &out, err
}

// ListWorkflows lists workflow definitions (GET /v1/workflow/workflows). Pass
// nil for defaults.
func (s *WorkflowService) ListWorkflows(ctx context.Context, params *ListParams) (*WorkflowList, error) {
	q := url.Values{}
	params.apply(q)
	var out WorkflowList
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/workflows", q, nil, &out)
	return &out, err
}

// GetWorkflow fetches a workflow definition (GET /v1/workflow/workflows/{id}).
func (s *WorkflowService) GetWorkflow(ctx context.Context, id string) (*Workflow, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Workflow
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/workflows/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// UpdateWorkflow replaces a definition's name + step graph and bumps its version
// (PUT /v1/workflow/workflows/{id}).
func (s *WorkflowService) UpdateWorkflow(ctx context.Context, id string, in CreateWorkflowInput) (*Workflow, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	if len(in.Steps) == 0 {
		return nil, requireField("steps", "")
	}
	var out Workflow
	err := s.c.do(ctx, http.MethodPut, "/v1/workflow/workflows/"+url.PathEscape(id), nil, in, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Runs (Module 31)
// ---------------------------------------------------------------------------

// WorkflowStepRun is one recorded step execution within a run.
type WorkflowStepRun struct {
	ID         string `json:"id"`
	RunID      string `json:"run_id,omitempty"`
	StepID     string `json:"step_id,omitempty"`
	StepType   string `json:"step_type,omitempty"`
	Seq        int    `json:"seq"`
	Status     string `json:"status,omitempty"` // pending | running | succeeded | failed | skipped
	Output     Map    `json:"output,omitempty"`
	Error      string `json:"error,omitempty"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
}

// WorkflowRun is a workflow execution with its ordered step runs.
type WorkflowRun struct {
	ID                   string            `json:"id"`
	TenantID             string            `json:"tenant_id,omitempty"`
	WorkflowDefinitionID string            `json:"workflow_definition_id,omitempty"`
	Status               string            `json:"status,omitempty"` // pending | running | succeeded | failed | awaiting_approval | aborted
	TriggerSource        string            `json:"trigger_source,omitempty"`
	Error                string            `json:"error,omitempty"`
	StartedAt            string            `json:"started_at,omitempty"`
	FinishedAt           string            `json:"finished_at,omitempty"`
	CreatedAt            string            `json:"created_at,omitempty"`
	Steps                []WorkflowStepRun `json:"steps,omitempty"`
}

// WorkflowRunList is the response of Workflow.ListRuns.
type WorkflowRunList struct {
	Runs []WorkflowRun `json:"runs"`
}

// RunWorkflow executes a workflow (POST /v1/workflow/workflows/{id}/run). The
// returned run may be terminal, failed, or parked at an approval gate.
func (s *WorkflowService) RunWorkflow(ctx context.Context, id string) (*WorkflowRun, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out WorkflowRun
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/workflows/"+url.PathEscape(id)+"/run", nil, nil, &out)
	return &out, err
}

// ListRuns lists workflow runs, newest first (GET /v1/workflow/runs). Pass nil
// for defaults.
func (s *WorkflowService) ListRuns(ctx context.Context, params *ListParams) (*WorkflowRunList, error) {
	q := url.Values{}
	params.apply(q)
	var out WorkflowRunList
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/runs", q, nil, &out)
	return &out, err
}

// GetRun fetches a run with its step-run history (GET /v1/workflow/runs/{id}).
func (s *WorkflowService) GetRun(ctx context.Context, id string) (*WorkflowRun, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out WorkflowRun
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/runs/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Triggers (Module 33)
// ---------------------------------------------------------------------------

// Trigger subscribes a workflow to an event-bus subject.
type Trigger struct {
	ID                   string `json:"id"`
	TenantID             string `json:"tenant_id,omitempty"`
	WorkflowDefinitionID string `json:"workflow_definition_id,omitempty"`
	Subject              string `json:"subject,omitempty"`
	Enabled              bool   `json:"enabled"`
	CreatedAt            string `json:"created_at,omitempty"`
}

// CreateTriggerInput is the body of Workflow.CreateTrigger.
type CreateTriggerInput struct {
	// WorkflowDefinitionID is the workflow to run when the subject fires. Required.
	WorkflowDefinitionID string `json:"workflow_definition_id"`
	// Subject is the bus subject to subscribe to (e.g. "memory.fact.written").
	// Required.
	Subject string `json:"subject"`
	// Enabled toggles the trigger; defaults to true server-side.
	Enabled *bool `json:"enabled,omitempty"`
}

// TriggerList is the response of Workflow.ListTriggers.
type TriggerList struct {
	Triggers []Trigger `json:"triggers"`
}

// CreateTrigger subscribes a workflow to a bus subject
// (POST /v1/workflow/triggers).
func (s *WorkflowService) CreateTrigger(ctx context.Context, in CreateTriggerInput) (*Trigger, error) {
	if err := requireField("workflow_definition_id", in.WorkflowDefinitionID); err != nil {
		return nil, err
	}
	if err := requireField("subject", in.Subject); err != nil {
		return nil, err
	}
	var out Trigger
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/triggers", nil, in, &out)
	return &out, err
}

// ListTriggers lists automation triggers (GET /v1/workflow/triggers). Pass nil
// for defaults.
func (s *WorkflowService) ListTriggers(ctx context.Context, params *ListParams) (*TriggerList, error) {
	q := url.Values{}
	params.apply(q)
	var out TriggerList
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/triggers", q, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Approval gates (Module 34)
// ---------------------------------------------------------------------------

// Approval is a human-in-the-loop gate on a paused run.
type Approval struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id,omitempty"`
	RunID     string `json:"run_id,omitempty"`
	StepID    string `json:"step_id,omitempty"`
	Status    string `json:"status,omitempty"` // pending | approved | rejected
	Context   Map    `json:"context,omitempty"`
	DecidedBy string `json:"decided_by,omitempty"`
	DecidedAt string `json:"decided_at,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// DecisionInput is the optional body of Workflow.ApproveGate / RejectGate.
type DecisionInput struct {
	// DecidedBy records who made the decision.
	DecidedBy string `json:"decided_by,omitempty"`
	// Reason is recorded on the step when rejecting.
	Reason string `json:"reason,omitempty"`
}

// DecisionResponse pairs the decided gate with its (resumed or aborted) run.
type DecisionResponse struct {
	Approval Approval    `json:"approval"`
	Run      WorkflowRun `json:"run"`
}

// ApproveGate approves a gate and resumes its run
// (POST /v1/workflow/approvals/{id}/approve). Pass nil to omit the decision
// body.
func (s *WorkflowService) ApproveGate(ctx context.Context, id string, in *DecisionInput) (*DecisionResponse, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var body any
	if in != nil {
		body = in
	}
	var out DecisionResponse
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/approvals/"+url.PathEscape(id)+"/approve", nil, body, &out)
	return &out, err
}

// RejectGate rejects a gate and aborts its run
// (POST /v1/workflow/approvals/{id}/reject). Pass nil to omit the decision body.
func (s *WorkflowService) RejectGate(ctx context.Context, id string, in *DecisionInput) (*DecisionResponse, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var body any
	if in != nil {
		body = in
	}
	var out DecisionResponse
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/approvals/"+url.PathEscape(id)+"/reject", nil, body, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Notify routes (Module 35)
// ---------------------------------------------------------------------------

// NotificationRoute is a recorded Qeet Notify routing intent.
type NotificationRoute struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id,omitempty"`
	RunID       string `json:"run_id,omitempty"`
	StepID      string `json:"step_id,omitempty"`
	ChannelHint string `json:"channel_hint,omitempty"`
	Urgency     string `json:"urgency,omitempty"`
	Recipient   string `json:"recipient,omitempty"`
	Payload     Map    `json:"payload,omitempty"`
	Status      string `json:"status,omitempty"` // requested | handed_off | failed
	CreatedAt   string `json:"created_at,omitempty"`
}

// CreateNotifyRouteInput is the body of Workflow.CreateNotifyRoute. At least one
// of Recipient or ChannelHint is required.
type CreateNotifyRouteInput struct {
	RunID       string `json:"run_id,omitempty"`
	StepID      string `json:"step_id,omitempty"`
	ChannelHint string `json:"channel_hint,omitempty"`
	Urgency     string `json:"urgency,omitempty"`
	Recipient   string `json:"recipient,omitempty"`
	// Payload is structured data only — never a pre-rendered message.
	Payload Map `json:"payload,omitempty"`
}

// NotifyRouteList is the response of Workflow.ListNotifyRoutes.
type NotifyRouteList struct {
	NotifyRoutes []NotificationRoute `json:"notify_routes"`
}

// CreateNotifyRoute records a routing intent and hands it off to Qeet Notify
// (POST /v1/workflow/notify-routes).
func (s *WorkflowService) CreateNotifyRoute(ctx context.Context, in CreateNotifyRouteInput) (*NotificationRoute, error) {
	if in.Recipient == "" && in.ChannelHint == "" {
		return nil, requireField("recipient or channel_hint", "")
	}
	var out NotificationRoute
	err := s.c.do(ctx, http.MethodPost, "/v1/workflow/notify-routes", nil, in, &out)
	return &out, err
}

// ListNotifyRoutes lists recorded routing intents
// (GET /v1/workflow/notify-routes). Pass nil for defaults.
func (s *WorkflowService) ListNotifyRoutes(ctx context.Context, params *ListParams) (*NotifyRouteList, error) {
	q := url.Values{}
	params.apply(q)
	var out NotifyRouteList
	err := s.c.do(ctx, http.MethodGet, "/v1/workflow/notify-routes", q, nil, &out)
	return &out, err
}

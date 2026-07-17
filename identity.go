package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// IdentityService covers the Qeet AI Identity API (/v1/identity): the lifecycle
// of agents, the delegations between them, the short-lived tokens they act
// with, the machines they run on, and the revocation ledger.
type IdentityService struct{ c *Client }

// ---------------------------------------------------------------------------
// Agents
// ---------------------------------------------------------------------------

// Agent is an autonomous actor with its own identity in Qeet AI.
type Agent struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Status    string `json:"status,omitempty"` // active | suspended | retired
	OwnerID   string `json:"owner_id,omitempty"`
	MachineID string `json:"machine_id,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Metadata  Map    `json:"metadata,omitempty"`
}

// CreateAgentInput is the body of Identity.CreateAgent.
type CreateAgentInput struct {
	// Name is a human-readable label for the agent. Required.
	Name string `json:"name"`
	// OwnerID optionally ties the agent to a Qeet ID principal.
	OwnerID string `json:"owner_id,omitempty"`
	// MachineID optionally binds the agent to a registered machine.
	MachineID string `json:"machine_id,omitempty"`
	// Metadata is free-form data stored with the agent.
	Metadata Map `json:"metadata,omitempty"`
}

// AgentList is the response of Identity.ListAgents.
type AgentList struct {
	Agents []Agent `json:"agents"`
	Total  int     `json:"total,omitempty"`
}

// CreateAgent registers a new agent (POST /v1/identity/agents).
func (s *IdentityService) CreateAgent(ctx context.Context, in CreateAgentInput) (*Agent, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	var out Agent
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/agents", nil, in, &out)
	return &out, err
}

// ListAgents lists agents (GET /v1/identity/agents). Pass nil for defaults.
func (s *IdentityService) ListAgents(ctx context.Context, params *ListParams) (*AgentList, error) {
	q := url.Values{}
	params.apply(q)
	var out AgentList
	err := s.c.do(ctx, http.MethodGet, "/v1/identity/agents", q, nil, &out)
	return &out, err
}

// GetAgent fetches a single agent by ID (GET /v1/identity/agents/{id}).
func (s *IdentityService) GetAgent(ctx context.Context, id string) (*Agent, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Agent
	err := s.c.do(ctx, http.MethodGet, "/v1/identity/agents/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// SuspendAgent temporarily disables an agent
// (POST /v1/identity/agents/{id}/suspend). A suspended agent can be reactivated
// by the platform; a retired one cannot.
func (s *IdentityService) SuspendAgent(ctx context.Context, id string) (*Agent, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Agent
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/agents/"+url.PathEscape(id)+"/suspend", nil, nil, &out)
	return &out, err
}

// RetireAgent permanently decommissions an agent
// (POST /v1/identity/agents/{id}/retire). This is terminal.
func (s *IdentityService) RetireAgent(ctx context.Context, id string) (*Agent, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Agent
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/agents/"+url.PathEscape(id)+"/retire", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Delegations
// ---------------------------------------------------------------------------

// Delegation is a scoped grant letting one agent act on behalf of another.
type Delegation struct {
	ID          string   `json:"id"`
	Status      string   `json:"status,omitempty"` // active | revoked | expired
	FromAgentID string   `json:"from_agent_id,omitempty"`
	ToAgentID   string   `json:"to_agent_id,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
	ExpiresAt   string   `json:"expires_at,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	Metadata    Map      `json:"metadata,omitempty"`
}

// CreateDelegationInput is the body of Identity.CreateDelegation.
type CreateDelegationInput struct {
	// FromAgentID is the delegating agent. Required.
	FromAgentID string `json:"from_agent_id"`
	// ToAgentID is the agent receiving the grant. Required.
	ToAgentID string `json:"to_agent_id"`
	// Scopes are the permissions granted.
	Scopes []string `json:"scopes,omitempty"`
	// ExpiresAt is an optional RFC 3339 expiry timestamp.
	ExpiresAt string `json:"expires_at,omitempty"`
	// Metadata is free-form data stored with the delegation.
	Metadata Map `json:"metadata,omitempty"`
}

// DelegationList is the response of Identity.ListDelegations.
type DelegationList struct {
	Delegations []Delegation `json:"delegations"`
	Total       int          `json:"total,omitempty"`
}

// CreateDelegation creates a delegation (POST /v1/identity/delegations).
func (s *IdentityService) CreateDelegation(ctx context.Context, in CreateDelegationInput) (*Delegation, error) {
	if err := requireField("from_agent_id", in.FromAgentID); err != nil {
		return nil, err
	}
	if err := requireField("to_agent_id", in.ToAgentID); err != nil {
		return nil, err
	}
	var out Delegation
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/delegations", nil, in, &out)
	return &out, err
}

// ListDelegations lists delegations (GET /v1/identity/delegations).
func (s *IdentityService) ListDelegations(ctx context.Context, params *ListParams) (*DelegationList, error) {
	q := url.Values{}
	params.apply(q)
	var out DelegationList
	err := s.c.do(ctx, http.MethodGet, "/v1/identity/delegations", q, nil, &out)
	return &out, err
}

// RevokeDelegation revokes a delegation
// (POST /v1/identity/delegations/{id}/revoke).
func (s *IdentityService) RevokeDelegation(ctx context.Context, id string) (*Delegation, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Delegation
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/delegations/"+url.PathEscape(id)+"/revoke", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Tokens
// ---------------------------------------------------------------------------

// Token is a short-lived credential an agent presents to act.
type Token struct {
	ID          string   `json:"id"`
	AccessToken string   `json:"access_token,omitempty"`
	TokenType   string   `json:"token_type,omitempty"`
	AgentID     string   `json:"agent_id,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
	ExpiresAt   string   `json:"expires_at,omitempty"`
	IssuedAt    string   `json:"issued_at,omitempty"`
}

// IssueTokenInput is the body of Identity.IssueToken.
type IssueTokenInput struct {
	// AgentID is the agent the token is minted for. Required.
	AgentID string `json:"agent_id"`
	// DelegationID optionally scopes the token to a delegation grant.
	DelegationID string `json:"delegation_id,omitempty"`
	// Scopes narrows the token's permissions.
	Scopes []string `json:"scopes,omitempty"`
	// TTLSeconds is the requested lifetime; the server may cap it.
	TTLSeconds int `json:"ttl_seconds,omitempty"`
}

// IntrospectTokenInput is the body of Identity.IntrospectToken.
type IntrospectTokenInput struct {
	// Token is the raw token string to introspect. Required.
	Token string `json:"token"`
}

// TokenIntrospection is the result of Identity.IntrospectToken (RFC 7662-style).
type TokenIntrospection struct {
	Active    bool     `json:"active"`
	AgentID   string   `json:"agent_id,omitempty"`
	TokenID   string   `json:"token_id,omitempty"`
	Scopes    []string `json:"scopes,omitempty"`
	ExpiresAt string   `json:"expires_at,omitempty"`
	IssuedAt  string   `json:"issued_at,omitempty"`
	Metadata  Map      `json:"metadata,omitempty"`
}

// IssueToken mints a token (POST /v1/identity/tokens).
func (s *IdentityService) IssueToken(ctx context.Context, in IssueTokenInput) (*Token, error) {
	if err := requireField("agent_id", in.AgentID); err != nil {
		return nil, err
	}
	var out Token
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/tokens", nil, in, &out)
	return &out, err
}

// IntrospectToken checks whether a token is active and returns its claims
// (POST /v1/identity/tokens/introspect).
func (s *IdentityService) IntrospectToken(ctx context.Context, in IntrospectTokenInput) (*TokenIntrospection, error) {
	if err := requireField("token", in.Token); err != nil {
		return nil, err
	}
	var out TokenIntrospection
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/tokens/introspect", nil, in, &out)
	return &out, err
}

// RevokeToken revokes a token by ID (POST /v1/identity/tokens/{id}/revoke).
func (s *IdentityService) RevokeToken(ctx context.Context, id string) error {
	if err := requireField("id", id); err != nil {
		return err
	}
	return s.c.do(ctx, http.MethodPost, "/v1/identity/tokens/"+url.PathEscape(id)+"/revoke", nil, nil, nil)
}

// ---------------------------------------------------------------------------
// Machines
// ---------------------------------------------------------------------------

// Machine is a host or runtime environment an agent runs on.
type Machine struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Status    string `json:"status,omitempty"` // active | decommissioned
	Platform  string `json:"platform,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	Metadata  Map    `json:"metadata,omitempty"`
}

// RegisterMachineInput is the body of Identity.RegisterMachine.
type RegisterMachineInput struct {
	// Name is a human-readable label for the machine. Required.
	Name string `json:"name"`
	// Platform describes the host (e.g. "linux/amd64", "k8s").
	Platform string `json:"platform,omitempty"`
	// Metadata is free-form data stored with the machine.
	Metadata Map `json:"metadata,omitempty"`
}

// MachineList is the response of Identity.ListMachines.
type MachineList struct {
	Machines []Machine `json:"machines"`
	Total    int       `json:"total,omitempty"`
}

// RegisterMachine registers a machine (POST /v1/identity/machines).
func (s *IdentityService) RegisterMachine(ctx context.Context, in RegisterMachineInput) (*Machine, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	var out Machine
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/machines", nil, in, &out)
	return &out, err
}

// ListMachines lists machines (GET /v1/identity/machines).
func (s *IdentityService) ListMachines(ctx context.Context, params *ListParams) (*MachineList, error) {
	q := url.Values{}
	params.apply(q)
	var out MachineList
	err := s.c.do(ctx, http.MethodGet, "/v1/identity/machines", q, nil, &out)
	return &out, err
}

// DecommissionMachine retires a machine
// (POST /v1/identity/machines/{id}/decommission).
func (s *IdentityService) DecommissionMachine(ctx context.Context, id string) (*Machine, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Machine
	err := s.c.do(ctx, http.MethodPost, "/v1/identity/machines/"+url.PathEscape(id)+"/decommission", nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Revocations
// ---------------------------------------------------------------------------

// Revocation is one entry in the identity revocation ledger — a token,
// delegation, agent, or machine that has been invalidated.
type Revocation struct {
	ID        string `json:"id"`
	SubjectID string `json:"subject_id,omitempty"`
	Type      string `json:"type,omitempty"` // token | delegation | agent | machine
	Reason    string `json:"reason,omitempty"`
	RevokedAt string `json:"revoked_at,omitempty"`
}

// RevocationList is the response of Identity.ListRevocations.
type RevocationList struct {
	Revocations []Revocation `json:"revocations"`
	Total       int          `json:"total,omitempty"`
}

// ListRevocations returns the revocation ledger (GET /v1/identity/revocations).
func (s *IdentityService) ListRevocations(ctx context.Context, params *ListParams) (*RevocationList, error) {
	q := url.Values{}
	params.apply(q)
	var out RevocationList
	err := s.c.do(ctx, http.MethodGet, "/v1/identity/revocations", q, nil, &out)
	return &out, err
}

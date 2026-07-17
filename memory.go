package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// MemoryService covers the Qeet AI Memory API (/v1/memory): the facts an agent
// knows, the entities those facts are about, the temporal edges between
// entities, and the rolled-up summaries.
type MemoryService struct{ c *Client }

// ---------------------------------------------------------------------------
// Facts
// ---------------------------------------------------------------------------

// Fact is a single observed statement about an entity.
type Fact struct {
	ID         string  `json:"id"`
	EntityID   string  `json:"entity_id,omitempty"`
	Predicate  string  `json:"predicate,omitempty"`
	Value      any     `json:"value,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Source     string  `json:"source,omitempty"`
	ObservedAt string  `json:"observed_at,omitempty"`
	CreatedAt  string  `json:"created_at,omitempty"`
	Metadata   Map     `json:"metadata,omitempty"`
}

// WriteFactInput is the body of Memory.WriteFact.
type WriteFactInput struct {
	// EntityID is the entity the fact is about. Required.
	EntityID string `json:"entity_id"`
	// Predicate names the attribute or relation being asserted. Required.
	Predicate string `json:"predicate"`
	// Value is the asserted value (any JSON type).
	Value any `json:"value,omitempty"`
	// Confidence is an optional 0..1 certainty score.
	Confidence float64 `json:"confidence,omitempty"`
	// Source records where the fact came from.
	Source string `json:"source,omitempty"`
	// Metadata is free-form data stored with the fact.
	Metadata Map `json:"metadata,omitempty"`
}

// FactList is the response of Memory.ListFacts.
type FactList struct {
	Facts []Fact `json:"facts"`
	Total int    `json:"total,omitempty"`
}

// WriteFact records a fact (POST /v1/memory/facts).
func (s *MemoryService) WriteFact(ctx context.Context, in WriteFactInput) (*Fact, error) {
	if err := requireField("entity_id", in.EntityID); err != nil {
		return nil, err
	}
	if err := requireField("predicate", in.Predicate); err != nil {
		return nil, err
	}
	var out Fact
	err := s.c.do(ctx, http.MethodPost, "/v1/memory/facts", nil, in, &out)
	return &out, err
}

// ListFacts lists the facts recorded for an entity
// (GET /v1/memory/facts?entity_id=). entityID is required.
func (s *MemoryService) ListFacts(ctx context.Context, entityID string, params *ListParams) (*FactList, error) {
	if err := requireField("entity_id", entityID); err != nil {
		return nil, err
	}
	q := url.Values{"entity_id": {entityID}}
	params.apply(q)
	var out FactList
	err := s.c.do(ctx, http.MethodGet, "/v1/memory/facts", q, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Entities
// ---------------------------------------------------------------------------

// Entity is a node in the knowledge graph — a person, org, resource, or concept
// that facts and edges attach to.
type Entity struct {
	ID        string `json:"id"`
	Type      string `json:"type,omitempty"`
	Name      string `json:"name,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Metadata  Map    `json:"metadata,omitempty"`
}

// CreateEntityInput is the body of Memory.CreateEntity.
type CreateEntityInput struct {
	// Type classifies the entity (e.g. "person", "org", "document"). Required.
	Type string `json:"type"`
	// Name is a human-readable label.
	Name string `json:"name,omitempty"`
	// Metadata is free-form data stored with the entity.
	Metadata Map `json:"metadata,omitempty"`
}

// EntityList is the response of Memory.ListEntities.
type EntityList struct {
	Entities []Entity `json:"entities"`
	Total    int      `json:"total,omitempty"`
}

// CreateEntity creates an entity (POST /v1/memory/entities).
func (s *MemoryService) CreateEntity(ctx context.Context, in CreateEntityInput) (*Entity, error) {
	if err := requireField("type", in.Type); err != nil {
		return nil, err
	}
	var out Entity
	err := s.c.do(ctx, http.MethodPost, "/v1/memory/entities", nil, in, &out)
	return &out, err
}

// ListEntities lists entities (GET /v1/memory/entities).
func (s *MemoryService) ListEntities(ctx context.Context, params *ListParams) (*EntityList, error) {
	q := url.Values{}
	params.apply(q)
	var out EntityList
	err := s.c.do(ctx, http.MethodGet, "/v1/memory/entities", q, nil, &out)
	return &out, err
}

// GetEntity fetches a single entity by ID (GET /v1/memory/entities/{id}).
func (s *MemoryService) GetEntity(ctx context.Context, id string) (*Entity, error) {
	if err := requireField("id", id); err != nil {
		return nil, err
	}
	var out Entity
	err := s.c.do(ctx, http.MethodGet, "/v1/memory/entities/"+url.PathEscape(id), nil, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Edges
// ---------------------------------------------------------------------------

// Edge is a directed, time-bounded relationship between two entities.
type Edge struct {
	ID        string `json:"id"`
	FromID    string `json:"from_id,omitempty"`
	ToID      string `json:"to_id,omitempty"`
	Relation  string `json:"relation,omitempty"`
	ValidFrom string `json:"valid_from,omitempty"`
	ValidTo   string `json:"valid_to,omitempty"`
	Metadata  Map    `json:"metadata,omitempty"`
}

// EdgeList is the response of Memory.ListEdges.
type EdgeList struct {
	Edges []Edge `json:"edges"`
	Total int    `json:"total,omitempty"`
}

// ListEdgesInput are the query parameters of Memory.ListEdges.
type ListEdgesInput struct {
	// EntityID scopes edges to those touching this entity. Required.
	EntityID string
	// AsOf is an optional RFC 3339 timestamp for a point-in-time (temporal)
	// view of the graph — only edges valid at that instant are returned.
	AsOf string
}

// ListEdges lists the edges touching an entity, optionally as of a point in
// time (GET /v1/memory/edges?entity_id=&as_of=). in.EntityID is required.
func (s *MemoryService) ListEdges(ctx context.Context, in ListEdgesInput) (*EdgeList, error) {
	if err := requireField("entity_id", in.EntityID); err != nil {
		return nil, err
	}
	q := url.Values{"entity_id": {in.EntityID}}
	if in.AsOf != "" {
		q.Set("as_of", in.AsOf)
	}
	var out EdgeList
	err := s.c.do(ctx, http.MethodGet, "/v1/memory/edges", q, nil, &out)
	return &out, err
}

// ---------------------------------------------------------------------------
// Summaries
// ---------------------------------------------------------------------------

// Summary is a rolled-up, natural-language digest of memory for an entity or
// scope.
type Summary struct {
	ID        string `json:"id"`
	EntityID  string `json:"entity_id,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Content   string `json:"content,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	Metadata  Map    `json:"metadata,omitempty"`
}

// WriteSummaryInput is the body of Memory.WriteSummary.
type WriteSummaryInput struct {
	// Content is the summary text. Required.
	Content string `json:"content"`
	// EntityID optionally attaches the summary to an entity.
	EntityID string `json:"entity_id,omitempty"`
	// Scope optionally names the summary's scope (e.g. "session", "profile").
	Scope string `json:"scope,omitempty"`
	// Metadata is free-form data stored with the summary.
	Metadata Map `json:"metadata,omitempty"`
}

// SummaryList is the response of Memory.ListSummaries.
type SummaryList struct {
	Summaries []Summary `json:"summaries"`
	Total     int       `json:"total,omitempty"`
}

// WriteSummary records a summary (POST /v1/memory/summaries).
func (s *MemoryService) WriteSummary(ctx context.Context, in WriteSummaryInput) (*Summary, error) {
	if err := requireField("content", in.Content); err != nil {
		return nil, err
	}
	var out Summary
	err := s.c.do(ctx, http.MethodPost, "/v1/memory/summaries", nil, in, &out)
	return &out, err
}

// ListSummaries lists summaries (GET /v1/memory/summaries).
func (s *MemoryService) ListSummaries(ctx context.Context, params *ListParams) (*SummaryList, error) {
	q := url.Values{}
	params.apply(q)
	var out SummaryList
	err := s.c.do(ctx, http.MethodGet, "/v1/memory/summaries", q, nil, &out)
	return &out, err
}

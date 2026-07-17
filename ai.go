package qeetai

import (
	"context"
	"net/http"
	"net/url"
)

// AIService reaches the Python AI service (:4402) — the AI-heavy clusters that
// intentionally do not live in the Go core. It groups the Knowledge (Cluster C),
// Reasoning (Cluster D), and Runtime (Cluster E) clusters, plus the crown-jewel
// Cross-Product Contextual Intelligence feature.
//
// Its base URL defaults to DefaultAIBaseURL (http://localhost:4402) and is set
// with WithAIBaseURL. It shares the client's Bearer key, headers, and HTTP
// client. Responses from the AI clusters are intentionally schema-flexible, so
// most are returned as the permissive Map; the Intelligence context is typed.
type AIService struct {
	// Knowledge covers ranked retrieval and the knowledge/architecture graph.
	Knowledge *AIKnowledgeService
	// Reasoning covers grounded intent resolution.
	Reasoning *AIReasoningService
	// Runtime covers agent registration and listing.
	Runtime *AIRuntimeService
	// Intelligence covers the crown-jewel cross-product context view.
	Intelligence *AIIntelligenceService
}

// ---------------------------------------------------------------------------
// Knowledge (Cluster C)
// ---------------------------------------------------------------------------

// AIKnowledgeService covers the Knowledge & Context cluster
// (/v1/knowledge on the AI service).
type AIKnowledgeService struct{ c *Client }

// RetrieveInput is the body of AI.Knowledge.Retrieve.
type RetrieveInput struct {
	// Query is the retrieval query. Required.
	Query string `json:"query"`
	// K caps the number of ranked results (1..50; default 5 server-side).
	K int `json:"k,omitempty"`
	// Hops is the graph-expansion depth (0..4; default 1 server-side).
	Hops int `json:"hops,omitempty"`
}

// Retrieve runs deterministic ranked retrieval
// (POST /v1/knowledge/retrieve). The ranked result set is schema-flexible and
// returned as a Map.
func (s *AIKnowledgeService) Retrieve(ctx context.Context, in RetrieveInput) (Map, error) {
	if err := requireField("query", in.Query); err != nil {
		return nil, err
	}
	var out Map
	err := s.c.doAI(ctx, http.MethodPost, "/v1/knowledge/retrieve", nil, in, &out)
	return out, err
}

// Graph returns the company/product architecture (knowledge) graph
// (GET /v1/knowledge/architecture) — nodes are products, edges are platform
// dependencies. The graph view is schema-flexible and returned as a Map.
func (s *AIKnowledgeService) Graph(ctx context.Context) (Map, error) {
	var out Map
	err := s.c.doAI(ctx, http.MethodGet, "/v1/knowledge/architecture", nil, nil, &out)
	return out, err
}

// ---------------------------------------------------------------------------
// Reasoning (Cluster D)
// ---------------------------------------------------------------------------

// AIReasoningService covers the Reasoning & Planning cluster
// (/v1/reasoning on the AI service).
type AIReasoningService struct{ c *Client }

// Intent resolves a natural-language request into a grounded intent
// (POST /v1/reasoning/intent). text is required. The classified intent is
// schema-flexible and returned as a Map.
func (s *AIReasoningService) Intent(ctx context.Context, text string) (Map, error) {
	if err := requireField("text", text); err != nil {
		return nil, err
	}
	var out Map
	err := s.c.doAI(ctx, http.MethodPost, "/v1/reasoning/intent", nil, Map{"text": text}, &out)
	return out, err
}

// ---------------------------------------------------------------------------
// Runtime (Cluster E)
// ---------------------------------------------------------------------------

// AIRuntimeService covers the Agent Runtime cluster
// (/v1/runtime on the AI service).
type AIRuntimeService struct{ c *Client }

// RegisterRuntimeAgentInput is the body of AI.Runtime.RegisterAgent.
type RegisterRuntimeAgentInput struct {
	// Name labels the runtime agent. Required.
	Name string `json:"name"`
	// Version is the agent version (default "1.0.0" server-side).
	Version string `json:"version,omitempty"`
	// Manifest declares the agent's capabilities/permissions.
	Manifest Map `json:"manifest,omitempty"`
}

// RegisterAgent registers a runtime agent (POST /v1/runtime/agents). The agent
// record is schema-flexible and returned as a Map.
func (s *AIRuntimeService) RegisterAgent(ctx context.Context, in RegisterRuntimeAgentInput) (Map, error) {
	if err := requireField("name", in.Name); err != nil {
		return nil, err
	}
	var out Map
	err := s.c.doAI(ctx, http.MethodPost, "/v1/runtime/agents", nil, in, &out)
	return out, err
}

// ListAgents lists runtime agents (GET /v1/runtime/agents). The listing is
// schema-flexible and returned as a Map with an "agents" array.
func (s *AIRuntimeService) ListAgents(ctx context.Context) (Map, error) {
	var out Map
	err := s.c.doAI(ctx, http.MethodGet, "/v1/runtime/agents", nil, nil, &out)
	return out, err
}

// ---------------------------------------------------------------------------
// Cross-Product Contextual Intelligence (the crown jewel)
// ---------------------------------------------------------------------------

// AIIntelligenceService covers the Cross-Product Contextual Intelligence feature
// (/v1/intelligence on the AI service).
type AIIntelligenceService struct{ c *Client }

// RelatedEntity is one graph neighbour of the subject entity in an
// IntelligenceContext.
type RelatedEntity struct {
	NodeID       string  `json:"node_id"`
	Name         string  `json:"name,omitempty"`
	EntityType   string  `json:"entity_type,omitempty"`
	Relationship string  `json:"relationship,omitempty"`
	Weight       float64 `json:"weight,omitempty"`
}

// IntelligenceContext is the unified, ranked cross-product context for an
// entity, assembled from the Universal Memory Engine and the knowledge graph.
// It degrades gracefully: when the memory core is unreachable Degraded is true
// and the view is served from whatever was previously ingested locally.
type IntelligenceContext struct {
	EntityID        string           `json:"entity_id"`
	NodeID          string           `json:"node_id,omitempty"`
	EntityType      string           `json:"entity_type,omitempty"`
	Degraded        bool             `json:"degraded"`
	DegradedReason  string           `json:"degraded_reason,omitempty"`
	SourceProducts  []string         `json:"source_products,omitempty"`
	FactCount       int              `json:"fact_count,omitempty"`
	FactsByProduct  map[string][]Map `json:"facts_by_product,omitempty"`
	RankedContext   []Map            `json:"ranked_context,omitempty"`
	RelatedEntities []RelatedEntity  `json:"related_entities,omitempty"`
}

// Context returns the unified, ranked cross-product context for an entity
// (GET /v1/intelligence/context?entity_id=). entityID is required.
func (s *AIIntelligenceService) Context(ctx context.Context, entityID string) (*IntelligenceContext, error) {
	if err := requireField("entity_id", entityID); err != nil {
		return nil, err
	}
	q := url.Values{"entity_id": {entityID}}
	var out IntelligenceContext
	err := s.c.doAI(ctx, http.MethodGet, "/v1/intelligence/context", q, nil, &out)
	return &out, err
}

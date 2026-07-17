package qeetai_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	qa "github.com/qeetgroup/qeet-ai-go"
)

func TestClientInjectsBearerAndUserAgent(t *testing.T) {
	var gotAuth, gotUA, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		_, _ = w.Write([]byte(`{"modules":[]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test_abc", qa.WithUserAgent("myapp/1.0"))
	if _, err := client.Modules(context.Background()); err != nil {
		t.Fatalf("Modules: %v", err)
	}
	if gotAuth != "Bearer sk_test_abc" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer sk_test_abc")
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept = %q, want application/json", gotAccept)
	}
	if !strings.HasPrefix(gotUA, "myapp/1.0 qeet-ai-go/") {
		t.Errorf("User-Agent = %q, want prefix 'myapp/1.0 qeet-ai-go/'", gotUA)
	}
}

func TestDefaultBaseURL(t *testing.T) {
	client := qa.New("", "sk_test")
	if client.BaseURL() != qa.DefaultBaseURL {
		t.Errorf("BaseURL() = %q, want %q", client.BaseURL(), qa.DefaultBaseURL)
	}
}

func TestBaseURLTrailingSlashTrimmedAndPathCorrect(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"modules":[]}`))
	}))
	defer srv.Close()

	// A trailing slash on baseURL must be trimmed so paths don't double up.
	client := qa.New(srv.URL+"/", "sk_test")
	if _, err := client.Modules(context.Background()); err != nil {
		t.Fatalf("Modules: %v", err)
	}
	if gotPath != "/v1/modules" {
		t.Errorf("path = %q, want /v1/modules", gotPath)
	}
}

func TestCreateAgentRequestShaping(t *testing.T) {
	var gotMethod, gotPath, gotContentType string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"agt_123","name":"billing-copilot","status":"active"}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	agent, err := client.Identity.CreateAgent(context.Background(), qa.CreateAgentInput{
		Name:     "billing-copilot",
		Metadata: qa.Map{"team": "finance"},
	})
	if err != nil {
		t.Fatalf("CreateAgent: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/identity/agents" {
		t.Errorf("request = %s %s, want POST /v1/identity/agents", gotMethod, gotPath)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if body["name"] != "billing-copilot" {
		t.Errorf("body.name = %v, want billing-copilot", body["name"])
	}
	if md, _ := body["metadata"].(map[string]any); md["team"] != "finance" {
		t.Errorf("body.metadata.team = %v, want finance", md["team"])
	}
	if agent.ID != "agt_123" || agent.Status != "active" {
		t.Errorf("agent = %+v, want id=agt_123 status=active", agent)
	}
}

func TestNestedErrorEnvelopeDecoding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"agent_not_found","message":"no such agent"}}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	_, err := client.Identity.GetAgent(context.Background(), "agt_missing")
	if err == nil {
		t.Fatal("expected an error")
	}
	var e *qa.APIError
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetai.APIError, got %T", err)
	}
	if !e.IsNotFound() {
		t.Errorf("IsNotFound() = false, status = %d", e.Status)
	}
	if e.Code != "agent_not_found" {
		t.Errorf("Code = %q, want agent_not_found", e.Code)
	}
	if e.Message != "no such agent" {
		t.Errorf("Message = %q, want 'no such agent'", e.Message)
	}
}

func TestErrorFallbackForNonJSONBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	_, err := client.Modules(context.Background())
	var e *qa.APIError
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetai.APIError, got %T (%v)", err, err)
	}
	if e.Status != http.StatusBadGateway {
		t.Errorf("Status = %d, want 502", e.Status)
	}
	if e.Code != "http_502" {
		t.Errorf("Code = %q, want http_502", e.Code)
	}
	if e.Message != "bad gateway" {
		t.Errorf("Message = %q, want 'bad gateway'", e.Message)
	}
}

func TestListFactsSendsEntityIDQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"facts":[{"id":"fct_1","predicate":"role"}],"total":1}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	list, err := client.Memory.ListFacts(context.Background(), "ent_1", &qa.ListParams{Limit: 10})
	if err != nil {
		t.Fatalf("ListFacts: %v", err)
	}
	if !strings.Contains(gotQuery, "entity_id=ent_1") {
		t.Errorf("query = %q, want it to contain entity_id=ent_1", gotQuery)
	}
	if !strings.Contains(gotQuery, "limit=10") {
		t.Errorf("query = %q, want it to contain limit=10", gotQuery)
	}
	if len(list.Facts) != 1 || list.Facts[0].ID != "fct_1" {
		t.Errorf("facts = %+v, want one fact fct_1", list.Facts)
	}
}

func TestListEdgesSendsAsOfQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"edges":[]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	if _, err := client.Memory.ListEdges(context.Background(), qa.ListEdgesInput{
		EntityID: "ent_1",
		AsOf:     "2026-07-16T00:00:00Z",
	}); err != nil {
		t.Fatalf("ListEdges: %v", err)
	}
	if !strings.Contains(gotQuery, "entity_id=ent_1") || !strings.Contains(gotQuery, "as_of=") {
		t.Errorf("query = %q, want entity_id and as_of", gotQuery)
	}
}

func TestRevokeTokenHandlesNoContent(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	if err := client.Identity.RevokeToken(context.Background(), "tok_1"); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if gotPath != "/v1/identity/tokens/tok_1/revoke" {
		t.Errorf("path = %q, want /v1/identity/tokens/tok_1/revoke", gotPath)
	}
}

func TestClientSideValidation(t *testing.T) {
	// A server that would fail the test if it were ever called.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s — validation should short-circuit", r.URL.Path)
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	ctx := context.Background()
	if _, err := client.Identity.CreateAgent(ctx, qa.CreateAgentInput{}); err == nil {
		t.Error("want error for missing name")
	}
	if _, err := client.Memory.WriteFact(ctx, qa.WriteFactInput{EntityID: "ent_1"}); err == nil {
		t.Error("want error for missing predicate")
	}
	if _, err := client.Memory.ListFacts(ctx, "", nil); err == nil {
		t.Error("want error for missing entity_id")
	}
}

func TestGovernanceCreatePolicyRequestShaping(t *testing.T) {
	var gotMethod, gotPath string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"pol_1","name":"no-deepseek","effect":"deny","enabled":true}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	pol, err := client.Governance.CreatePolicy(context.Background(), qa.CreatePolicyInput{
		Name:          "no-deepseek",
		Effect:        "deny",
		ActionPattern: "model.route.*",
		When:          &qa.Condition{All: []qa.Clause{{Key: "provider", Op: "eq", Value: "deepseek"}}},
	})
	if err != nil {
		t.Fatalf("CreatePolicy: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/governance/policies" {
		t.Errorf("request = %s %s, want POST /v1/governance/policies", gotMethod, gotPath)
	}
	if body["effect"] != "deny" || body["action_pattern"] != "model.route.*" {
		t.Errorf("body = %v, want effect=deny action_pattern=model.route.*", body)
	}
	if pol.ID != "pol_1" || pol.Effect != "deny" {
		t.Errorf("policy = %+v, want id=pol_1 effect=deny", pol)
	}
}

func TestGovernanceEvaluatePolicyDecision(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/governance/policies/evaluate" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"decision":"deny","matched_policy":"no-deepseek","reason":"blocked"}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	dec, err := client.Governance.EvaluatePolicy(context.Background(), qa.EvaluateInput{
		Action:  "model.route",
		Context: qa.Map{"provider": "deepseek"},
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy: %v", err)
	}
	if dec.Decision != "deny" || dec.Reason != "blocked" {
		t.Errorf("decision = %+v, want deny/blocked", dec)
	}
}

func TestGovernanceListThreatsStatusFilter(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"threats":[{"id":"thr_1","category":"jailbreak","severity":"high","auto_elevated":true}]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	list, err := client.Governance.ListThreats(context.Background(), "open")
	if err != nil {
		t.Fatalf("ListThreats: %v", err)
	}
	if !strings.Contains(gotQuery, "status=open") {
		t.Errorf("query = %q, want status=open", gotQuery)
	}
	if len(list.Threats) != 1 || !list.Threats[0].AutoElevated {
		t.Errorf("threats = %+v, want one auto-elevated finding", list.Threats)
	}
}

func TestEvaluationCreateRunScoresCases(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"run":{"id":"run_1","total_cases":2,"passed_cases":2,"pass_rate":1,"weighted_score":1},"cases":[{"id":"c1","passed":true,"score":1}]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	res, err := client.Evaluation.CreateRun(context.Background(), qa.CreateRunInput{
		Name:  "nightly",
		Cases: []qa.CaseInput{{Expected: "a", Actual: "a"}, {Expected: "b", Actual: "b"}},
	})
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if gotPath != "/v1/evaluation/evaluations" {
		t.Errorf("path = %q, want /v1/evaluation/evaluations", gotPath)
	}
	if res.Run.ID != "run_1" || res.Run.WeightedScore != 1 || len(res.Cases) != 1 {
		t.Errorf("run = %+v, cases = %+v", res.Run, res.Cases)
	}
}

func TestWorkflowRunWorkflowPath(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.EscapedPath() // keep %2F escaped so we can verify encoding
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"wr_1","status":"awaiting_approval","steps":[{"id":"sr_1","seq":0,"status":"succeeded"}]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	run, err := client.Workflow.RunWorkflow(context.Background(), "wf/1")
	if err != nil {
		t.Fatalf("RunWorkflow: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/workflow/workflows/wf%2F1/run" {
		t.Errorf("request = %s %s, want POST /v1/workflow/workflows/wf%%2F1/run", gotMethod, gotPath)
	}
	if run.Status != "awaiting_approval" || len(run.Steps) != 1 {
		t.Errorf("run = %+v, want awaiting_approval with one step", run)
	}
}

func TestDevPlatformIssueKeyReturnsRawKeyOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/devplatform/keys" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"key_1","name":"ci","key_prefix":"qeet-ai-dev","key":"qeet-ai-dev-RAWSECRET"}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test")
	res, err := client.DevPlatform.IssueKey(context.Background(), qa.IssueKeyInput{Name: "ci"})
	if err != nil {
		t.Fatalf("IssueKey: %v", err)
	}
	if res.ID != "key_1" || res.Key != "qeet-ai-dev-RAWSECRET" || res.KeyPrefix != "qeet-ai-dev" {
		t.Errorf("key = %+v, want raw key + prefix carried through", res)
	}
}

func TestAIDefaultBaseURLAndOverride(t *testing.T) {
	def := qa.New("", "sk_test")
	if def.AIBaseURL() != qa.DefaultAIBaseURL {
		t.Errorf("AIBaseURL() = %q, want %q", def.AIBaseURL(), qa.DefaultAIBaseURL)
	}
	custom := qa.New("", "sk_test", qa.WithAIBaseURL("https://ai.svc.internal/"))
	if custom.AIBaseURL() != "https://ai.svc.internal" {
		t.Errorf("AIBaseURL() = %q, want trailing slash trimmed", custom.AIBaseURL())
	}
}

func TestAIIntelligenceContextHitsAIBase(t *testing.T) {
	// A core server that must NOT be called, and a separate AI server that must.
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("core received %s — AI calls must go to the AI base", r.URL.Path)
	}))
	defer core.Close()

	var gotPath, gotQuery string
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"entity_id":"ent_1","degraded":false,"source_products":["qeet-mail","qeet-tasks"],"fact_count":2,"related_entities":[{"node_id":"n2","name":"Acme","relationship":"works_at","weight":0.9}]}`))
	}))
	defer ai.Close()

	client := qa.New(core.URL, "sk_test", qa.WithAIBaseURL(ai.URL))
	cx, err := client.AI.Intelligence.Context(context.Background(), "ent_1")
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	if gotPath != "/v1/intelligence/context" || !strings.Contains(gotQuery, "entity_id=ent_1") {
		t.Errorf("request = %s?%s, want /v1/intelligence/context?entity_id=ent_1", gotPath, gotQuery)
	}
	if cx.EntityID != "ent_1" || cx.Degraded || cx.FactCount != 2 {
		t.Errorf("context = %+v, want ent_1 not-degraded fact_count=2", cx)
	}
	if len(cx.RelatedEntities) != 1 || cx.RelatedEntities[0].Relationship != "works_at" {
		t.Errorf("related = %+v, want one works_at edge", cx.RelatedEntities)
	}
}

func TestAIReasoningIntentSendsTextBody(t *testing.T) {
	var body map[string]any
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"intent":"create_task","confidence":0.82}`))
	}))
	defer ai.Close()

	client := qa.New("", "sk_test", qa.WithAIBaseURL(ai.URL))
	out, err := client.AI.Reasoning.Intent(context.Background(), "make me a task")
	if err != nil {
		t.Fatalf("Intent: %v", err)
	}
	if body["text"] != "make me a task" {
		t.Errorf("body.text = %v, want 'make me a task'", body["text"])
	}
	if out["intent"] != "create_task" {
		t.Errorf("intent = %v, want create_task", out["intent"])
	}
}

func TestFastAPIDetailErrorEnvelopeDecoding(t *testing.T) {
	// The Python AI service (:4402) wraps HTTPException details under "detail".
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":{"code":"not_found","message":"agent not found"}}`))
	}))
	defer ai.Close()

	client := qa.New("", "sk_test", qa.WithAIBaseURL(ai.URL))
	_, err := client.AI.Runtime.ListAgents(context.Background())
	var e *qa.APIError
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetai.APIError, got %T (%v)", err, err)
	}
	if !e.IsNotFound() || e.Code != "not_found" || e.Message != "agent not found" {
		t.Errorf("error = %+v, want 404 not_found 'agent not found'", e)
	}
}

func TestNewGroupsClientSideValidation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s — validation should short-circuit", r.URL.Path)
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_test", qa.WithAIBaseURL(srv.URL))
	ctx := context.Background()
	if _, err := client.Governance.CreatePolicy(ctx, qa.CreatePolicyInput{Name: "x"}); err == nil {
		t.Error("want error for missing effect")
	}
	if _, err := client.Evaluation.CreateRun(ctx, qa.CreateRunInput{Name: "x"}); err == nil {
		t.Error("want error for missing cases")
	}
	if _, err := client.Workflow.CreateNotifyRoute(ctx, qa.CreateNotifyRouteInput{}); err == nil {
		t.Error("want error for missing recipient/channel_hint")
	}
	if _, err := client.DevPlatform.RegisterPlugin(ctx, qa.RegisterPluginInput{Name: "x"}); err == nil {
		t.Error("want error for missing mcp_endpoint")
	}
	if _, err := client.AI.Knowledge.Retrieve(ctx, qa.RetrieveInput{}); err == nil {
		t.Error("want error for missing query")
	}
	if _, err := client.AI.Intelligence.Context(ctx, ""); err == nil {
		t.Error("want error for missing entity_id")
	}
}

func TestCustomHeaderCannotOverrideReserved(t *testing.T) {
	var gotAuth, gotTrace string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotTrace = r.Header.Get("X-Trace-Id")
		_, _ = w.Write([]byte(`{"modules":[]}`))
	}))
	defer srv.Close()

	client := qa.New(srv.URL, "sk_real",
		qa.WithHeader("X-Trace-Id", "trace-123"),
		qa.WithHeader("Authorization", "Bearer sk_fake"),
	)
	if _, err := client.Modules(context.Background()); err != nil {
		t.Fatalf("Modules: %v", err)
	}
	if gotAuth != "Bearer sk_real" {
		t.Errorf("Authorization = %q, want reserved header to win (Bearer sk_real)", gotAuth)
	}
	if gotTrace != "trace-123" {
		t.Errorf("X-Trace-Id = %q, want trace-123", gotTrace)
	}
}

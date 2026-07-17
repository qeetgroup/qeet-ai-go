# qeet-ai-go

[![Go Version](https://img.shields.io/badge/go-1.25%2B-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

The official server-side Go SDK for **Qeet AI** — the identity, memory, knowledge, and agent-infrastructure layer for autonomous agents. One client, typed methods across the Go core (`:4401`) — agent **Identity**, agent **Memory**, **Governance** (policy/risk/AIBOM/attestations/threats/DPDP), **Evaluation** (runs/outcomes/simulations/observability/usage), **Workflow** (definitions/runs/triggers/approvals/notify-routes), and the **Developer Platform & Marketplace** — plus the Python **AI service** (`:4402`, `client.AI`): Knowledge, Reasoning, Runtime, and the crown-jewel Cross-Product Contextual Intelligence. Zero third-party dependencies (standard library only), so it builds offline.

```go
client := qeetai.New("", os.Getenv("QEETAI_API_KEY")) // "" → http://localhost:4401

agent, err := client.Identity.CreateAgent(ctx, qeetai.CreateAgentInput{
	Name: "billing-copilot",
})
```

> Request/response field shapes track the OpenAPI specs in `qeet-ai/api/openapi/` (and the AI service's routes); where a schema is still being finalized, free-form fields are typed as the permissive `qeetai.Map` (`map[string]any`) so new keys don't require an SDK release.

---

## Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Resource reference](#resource-reference)
- [Error handling](#error-handling)
- [Testing your integration](#testing-your-integration)
- [License](#license)

## Requirements

- **Go 1.25+**
- A Qeet AI API key. It is sent as `Authorization: Bearer <key>` — a **server-side secret**; never embed it in a browser, mobile app, or other client.

## Installation

```bash
go get github.com/qeetgroup/qeet-ai-go
```

```go
import "github.com/qeetgroup/qeet-ai-go"
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/qeetgroup/qeet-ai-go"
)

func main() {
	// One client, reused for the lifetime of your process — safe for concurrent
	// use. An empty base URL defaults to http://localhost:4401.
	client := qeetai.New("", os.Getenv("QEETAI_API_KEY"))

	ctx := context.Background()

	// 1. Register an agent identity.
	agent, err := client.Identity.CreateAgent(ctx, qeetai.CreateAgentInput{
		Name:     "billing-copilot",
		Metadata: qeetai.Map{"team": "finance"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("agent:", agent.ID, agent.Status)

	// 2. Give it a memory: an entity and a fact about it.
	entity, err := client.Memory.CreateEntity(ctx, qeetai.CreateEntityInput{
		Type: "customer",
		Name: "Acme Corp",
	})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := client.Memory.WriteFact(ctx, qeetai.WriteFactInput{
		EntityID:   entity.ID,
		Predicate:  "plan",
		Value:      "enterprise",
		Confidence: 0.98,
		Source:     "crm-sync",
	}); err != nil {
		log.Fatal(err)
	}

	// 3. Read it back.
	facts, err := client.Memory.ListFacts(ctx, entity.ID, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s has %d fact(s)\n", entity.Name, len(facts.Facts))

	// 4. Inspect which platform modules are available.
	mods, err := client.Modules(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("modules:", len(mods.Modules))
}
```

> [!WARNING]
> **Never** embed an API key in client-side code. This SDK is for servers, workers, and CLIs — it authenticates with a secret Bearer key that must never leave your backend.

## Configuration

`New(baseURL, apiKey string, opts ...Option)` — pass an empty `baseURL` to use `qeetai.DefaultBaseURL` (`http://localhost:4401`). A trailing slash is trimmed automatically.

| Option | Purpose |
|---|---|
| `WithHTTPClient(*http.Client)` | Replace the underlying HTTP client entirely (proxying, custom TLS, instrumentation). Overrides `WithTimeout`. |
| `WithTimeout(time.Duration)` | Per-request timeout when no custom client is set (default 30s). |
| `WithUserAgent(string)` | Prepend a token to the SDK's `User-Agent` (e.g. `"myapp/1.2.0"`) rather than replacing it. |
| `WithHeader(key, value string)` | Add a header sent on every request. Cannot override the reserved `Authorization`, `Accept`, `Content-Type`, or `User-Agent` headers. |
| `WithAIBaseURL(string)` | Override the AI-service base URL used by `client.AI` (default `http://localhost:4402`). The core (`:4401`) base is unaffected. |

```go
client := qeetai.New(
	"https://ai.api.qeet.in",
	os.Getenv("QEETAI_API_KEY"),
	qeetai.WithTimeout(15*time.Second),
	qeetai.WithUserAgent("acme-agent/2.0"),
)
```

## Resource reference

Every method takes a `context.Context` and returns `(result, error)`.

**`client.Modules(ctx)`** — `GET /v1/modules`, the module inventory.

**`client.Identity`** (`/v1/identity`):

| Method | Endpoint |
|---|---|
| `CreateAgent`, `ListAgents`, `GetAgent` | `POST`/`GET /agents`, `GET /agents/{id}` |
| `SuspendAgent`, `RetireAgent` | `POST /agents/{id}/suspend`, `/retire` |
| `CreateDelegation`, `ListDelegations`, `RevokeDelegation` | `POST`/`GET /delegations`, `POST /delegations/{id}/revoke` |
| `IssueToken`, `IntrospectToken`, `RevokeToken` | `POST /tokens`, `/tokens/introspect`, `/tokens/{id}/revoke` |
| `RegisterMachine`, `ListMachines`, `DecommissionMachine` | `POST`/`GET /machines`, `POST /machines/{id}/decommission` |
| `ListRevocations` | `GET /revocations` |

**`client.Memory`** (`/v1/memory`):

| Method | Endpoint |
|---|---|
| `WriteFact`, `ListFacts` | `POST /facts`, `GET /facts?entity_id=` |
| `CreateEntity`, `ListEntities`, `GetEntity` | `POST`/`GET /entities`, `GET /entities/{id}` |
| `ListEdges` | `GET /edges?entity_id=&as_of=` |
| `WriteSummary`, `ListSummaries` | `POST`/`GET /summaries` |

**`client.Governance`** (`/v1/governance`, Cluster G):

| Method | Endpoint |
|---|---|
| `CreatePolicy`, `ListPolicies`, `EvaluatePolicy` | `POST`/`GET /policies`, `POST /policies/evaluate` |
| `ScoreRisk`, `ListRiskScores` | `POST /risk-score`, `GET /risk-scores` |
| `Dashboard` | `GET /dashboard` |
| `GenerateAIBOM`, `ListAIBOM`, `GetAIBOM` | `POST`/`GET /aibom`, `GET /aibom/{id}` |
| `CreateAttestation`, `ListAttestations` | `POST`/`GET /attestations` |
| `CreateThreat`, `ListThreats` | `POST`/`GET /threats` (`ListThreats(ctx, status)`) |
| `RecordConsent`, `ListConsent` | `POST`/`GET /dpdp/consent` (`ListConsent(ctx, dataSubjectID)`) |

```go
dec, _ := client.Governance.EvaluatePolicy(ctx, qeetai.EvaluateInput{
	Action:  "model.route",
	Context: qeetai.Map{"provider": "deepseek", "data_classification": "pii"},
})
fmt.Println(dec.Decision, dec.Reason) // most-restrictive-wins, fails closed
```

**`client.Evaluation`** (`/v1/evaluation`, Cluster H):

| Method | Endpoint |
|---|---|
| `CreateRun`, `ListRuns`, `GetRun` | `POST`/`GET /evaluations`, `GET /evaluations/{id}` |
| `LinkOutcome`, `ListOutcomes`, `OutcomeCorrelation` | `POST`/`GET /evaluations/{id}/outcomes`, `GET /outcomes/correlation` |
| `CreateSimulation`, `ListSimulations` | `POST`/`GET /simulations` |
| `Observability` | `GET /observability` |
| `IngestUsage`, `ListUsage`, `UsageSummary` | `POST`/`GET /usage`, `GET /usage/summary` |

```go
res, _ := client.Evaluation.CreateRun(ctx, qeetai.CreateRunInput{
	Name:  "nightly-agent-eval",
	Cases: []qeetai.CaseInput{{Expected: "42", Actual: "42"}},
})
fmt.Println(res.Run.WeightedScore) // real computed score, not a proxy
```

**`client.Workflow`** (`/v1/workflow`, Cluster F):

| Method | Endpoint |
|---|---|
| `CreateWorkflow`, `ListWorkflows`, `GetWorkflow`, `UpdateWorkflow` | `POST`/`GET /workflows`, `GET`/`PUT /workflows/{id}` |
| `RunWorkflow` | `POST /workflows/{id}/run` |
| `ListRuns`, `GetRun` | `GET /runs`, `GET /runs/{id}` |
| `CreateTrigger`, `ListTriggers` | `POST`/`GET /triggers` |
| `ApproveGate`, `RejectGate` | `POST /approvals/{id}/approve`, `/reject` |
| `CreateNotifyRoute`, `ListNotifyRoutes` | `POST`/`GET /notify-routes` |

```go
run, _ := client.Workflow.RunWorkflow(ctx, workflowID)
if run.Status == "awaiting_approval" {
	client.Workflow.ApproveGate(ctx, gateID, &qeetai.DecisionInput{DecidedBy: "owner@example.com"})
}
```

**`client.DevPlatform`** (`/v1/devplatform`, Cluster I):

| Method | Endpoint |
|---|---|
| `IssueKey`, `ListKeys`, `RevokeKey` | `POST`/`GET /keys`, `POST /keys/{id}/revoke` |
| `RegisterPlugin`, `ListPlugins`, `GetPlugin` | `POST`/`GET /plugins`, `GET /plugins/{id}` |
| `CreateListing`, `ListListings` | `POST`/`GET /marketplace/listings` |
| `SubmitListingForReview`, `RecordVetting`, `ListVetting`, `PublishListing` | `POST /marketplace/listings/{id}/{submit-for-review,vetting,publish}`, `GET …/vetting` |
| `RecordUsageMeter`, `ListUsageMeters`, `BillingHandoff` | `POST`/`GET /usage-meters`, `POST /billing/handoff` |
| `RegisterApp`, `ListApps` | `POST`/`GET /apps` |
| `Discovery` | `GET /` |

```go
key, _ := client.DevPlatform.IssueKey(ctx, qeetai.IssueKeyInput{Name: "ci"})
fmt.Println(key.Key) // raw key — returned exactly once, never stored
```

**`client.AI`** — the Python AI service (`:4402`, override with `qeetai.WithAIBaseURL`):

| Method | Endpoint |
|---|---|
| `AI.Knowledge.Retrieve`, `AI.Knowledge.Graph` | `POST /v1/knowledge/retrieve`, `GET /v1/knowledge/architecture` |
| `AI.Reasoning.Intent` | `POST /v1/reasoning/intent` |
| `AI.Runtime.RegisterAgent`, `AI.Runtime.ListAgents` | `POST`/`GET /v1/runtime/agents` |
| `AI.Intelligence.Context` | `GET /v1/intelligence/context?entity_id=` |

```go
// The crown jewel: one unified, ranked cross-product context for an entity.
cx, _ := client.AI.Intelligence.Context(ctx, entityID)
fmt.Println(cx.SourceProducts, cx.FactCount, len(cx.RelatedEntities))
```

List methods on the core services take a `*ListParams` (`Limit`, `Offset`); pass `nil` for server defaults. (Governance list methods take no pagination; `ListThreats`/`ListConsent` take a filter string.)

## Error handling

A non-2xx response becomes a typed `*qeetai.APIError` carrying the HTTP `Status`, `Code`, and `Message` from the `{"error":{"code","message"}}` envelope. Client-side validation of required fields fails before a request is sent.

```go
agent, err := client.Identity.GetAgent(ctx, id)
if err != nil {
	var apiErr *qeetai.APIError
	if errors.As(err, &apiErr) {
		if apiErr.IsNotFound() {
			// handle 404
		}
		log.Printf("qeet ai error %s (status %d): %s", apiErr.Code, apiErr.Status, apiErr.Message)
	}
	return err
}
```

Predicates: `IsUnauthorized` (401), `IsForbidden` (403), `IsNotFound` (404), `IsConflict` (409), `IsRateLimited` (429).

## Testing your integration

The client talks to any `http.Handler`, so `net/http/httptest` is all you need — no network required. See [`client_test.go`](client_test.go) for the pattern used to verify request shaping and error decoding.

## License

[MIT](LICENSE) © Qeet Group

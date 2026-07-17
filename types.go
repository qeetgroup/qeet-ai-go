package qeetai

import (
	"fmt"
	"net/url"
	"strconv"
)

// Map is a free-form JSON object. Several request and response fields carry
// forward-compatible, schema-flexible data (labels, metadata, claims) and are
// typed as Map so new keys added by the API don't require an SDK release. The
// precise shapes track the OpenAPI specs in qeet-ai/api/openapi/.
type Map = map[string]any

// ListParams are the common pagination parameters accepted by the list
// endpoints. A nil *ListParams (or zero values) uses the server defaults.
type ListParams struct {
	// Limit caps the page size. Zero means the server default.
	Limit int
	// Offset skips this many items from the start of the result set.
	Offset int
}

// apply writes the non-zero list parameters onto q. It is a no-op when p is nil.
func (p *ListParams) apply(q url.Values) {
	if p == nil {
		return
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
}

// Module is one entry in the Qeet AI module inventory (GET /v1/modules).
type Module struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Status      string `json:"status,omitempty"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
}

// ModuleList is the response of Client.Modules.
type ModuleList struct {
	Modules []Module `json:"modules"`
}

// requireField returns a client-side validation error for a missing required
// field, so a bad request fails before it is ever sent.
func requireField(field, value string) error {
	if value == "" {
		return fmt.Errorf("qeetai: %s is required", field)
	}
	return nil
}

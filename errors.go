package qeetai

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// APIError is returned by every failed API call. Inspect Status or use the Is*
// helpers; errors.As(err, &qeetai.APIError{}) unwraps it.
//
// Qeet AI uses a nested error envelope — {"error":{"code":"…","message":"…"}} —
// which this type carries directly. Status is the HTTP status code.
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	return fmt.Sprintf("qeetai: %s (status %d, code %q)", e.Message, e.Status, e.Code)
}

// IsUnauthorized reports whether the request failed authentication (401).
func (e *APIError) IsUnauthorized() bool { return e.Status == 401 }

// IsForbidden reports whether the API key lacked permission for the call (403).
func (e *APIError) IsForbidden() bool { return e.Status == 403 }

// IsNotFound reports whether the addressed resource does not exist (404).
func (e *APIError) IsNotFound() bool { return e.Status == 404 }

// IsConflict reports a state conflict, e.g. acting on an already-retired agent
// (409).
func (e *APIError) IsConflict() bool { return e.Status == 409 }

// IsRateLimited reports whether the request was throttled (429).
func (e *APIError) IsRateLimited() bool { return e.Status == 429 }

// parseError maps a non-2xx body to an *APIError. It understands two envelopes:
// the Go core's nested {"error":{"code","message"}} and the Python AI service's
// FastAPI {"detail": …} (either a {"code","message"} object or a bare string).
// It degrades gracefully: a body that is not JSON (a proxy's HTML/text error
// page) still yields a usable error from the trimmed raw bytes, and a missing
// code falls back to "http_<status>".
func parseError(status int, body []byte) *APIError {
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Detail json.RawMessage `json:"detail"`
	}
	_ = json.Unmarshal(body, &env)

	code := env.Error.Code
	msg := env.Error.Message

	// FastAPI (:4402) nests under "detail": an HTTPException dict detail decodes
	// as {"code","message"}; a plain-string detail decodes as the message.
	if code == "" && msg == "" && len(env.Detail) > 0 {
		var d struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal(env.Detail, &d) == nil && (d.Code != "" || d.Message != "") {
			code, msg = d.Code, d.Message
		} else {
			var s string
			if json.Unmarshal(env.Detail, &s) == nil {
				msg = s
			}
		}
	}

	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if msg == "" {
		msg = "request failed with status " + strconv.Itoa(status)
	}
	if code == "" {
		code = "http_" + strconv.Itoa(status)
	}
	return &APIError{Status: status, Code: code, Message: msg}
}

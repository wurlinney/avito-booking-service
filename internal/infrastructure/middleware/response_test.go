package middleware

import (
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, 200, `{"ok":true}`)

	if rr.Code != 200 {
		t.Errorf("status: got %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}
	if rr.Body.String() != `{"ok":true}` {
		t.Errorf("body: got %q, want %q", rr.Body.String(), `{"ok":true}`)
	}
}

func TestWriteJSON_ErrorStatus(t *testing.T) {
	rr := httptest.NewRecorder()
	writeJSON(rr, 403, `{"error":"forbidden"}`)

	if rr.Code != 403 {
		t.Errorf("status: got %d, want 403", rr.Code)
	}
}

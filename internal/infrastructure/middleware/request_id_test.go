package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/middleware"
)

func TestRequestID_GeneratesUUID(t *testing.T) {
	var capturedID string
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = middleware.RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID == "" {
		t.Fatal("expected request_id in context")
	}
	if _, err := uuid.Parse(capturedID); err != nil {
		t.Errorf("request_id is not a valid UUID: %v", err)
	}
	if rec.Header().Get(middleware.RequestIDHeader) != capturedID {
		t.Errorf("response header mismatch: got %q, want %q",
			rec.Header().Get(middleware.RequestIDHeader), capturedID)
	}
}

func TestRequestID_AcceptsValidUUID(t *testing.T) {
	wantID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	var capturedID string
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = middleware.RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(middleware.RequestIDHeader, wantID)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID != wantID {
		t.Errorf("expected %q, got %q", wantID, capturedID)
	}
}

func TestRequestID_RejectsInvalidUUID(t *testing.T) {
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := middleware.RequestIDFromContext(r.Context())
		if id == "not-a-uuid" {
			t.Error("should not use invalid UUID from header")
		}
		if _, err := uuid.Parse(id); err != nil {
			t.Errorf("generated id is not a valid UUID: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(middleware.RequestIDHeader, "not-a-uuid")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

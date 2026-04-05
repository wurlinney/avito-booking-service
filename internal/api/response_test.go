package api_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wurlinney/test-backend-wurlinney/internal/api"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

func TestRespondJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	api.RespondJSON(rec, http.StatusOK, map[string]string{"key": "value"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected application/json, got %v", ct)
	}

	var resp map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["key"] != "value" {
		t.Errorf("expected value, got %v", resp["key"])
	}
}

func TestRespondError_AllCodes(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"InvalidRequest", domain.ErrInvalidRequest, 400, "INVALID_REQUEST"},
		{"SlotInPast", domain.ErrSlotInPast, 400, "INVALID_REQUEST"},
		{"EmailTaken", domain.ErrEmailTaken, 400, "INVALID_REQUEST"},
		{"Unauthorized", domain.ErrUnauthorized, 401, "UNAUTHORIZED"},
		{"Forbidden", domain.ErrForbidden, 403, "FORBIDDEN"},
		{"NotFound", domain.ErrNotFound, 404, "NOT_FOUND"},
		{"SlotAlreadyBooked", domain.ErrSlotAlreadyBooked, 409, "SLOT_ALREADY_BOOKED"},
		{"ScheduleExists", domain.ErrScheduleExists, 409, "SCHEDULE_EXISTS"},
		{"Unknown", errors.New("random error"), 500, "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			api.RespondError(rec, tt.err)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			var resp struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if resp.Error.Code != tt.wantCode {
				t.Errorf("expected code %v, got %v", tt.wantCode, resp.Error.Code)
			}
		})
	}
}

func TestRespondError_WrappedErrors(t *testing.T) {
	wrapped := fmt.Errorf("room repo: get by id: %w", domain.ErrNotFound)

	rec := httptest.NewRecorder()
	api.RespondError(rec, wrapped)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for wrapped ErrNotFound, got %d", rec.Code)
	}
}

func TestRespondErrorMessage(t *testing.T) {
	rec := httptest.NewRecorder()
	api.RespondErrorMessage(rec, http.StatusBadRequest, api.CodeInvalidRequest, "test message")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	var resp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Error.Code != "INVALID_REQUEST" {
		t.Errorf("expected INVALID_REQUEST, got %v", resp.Error.Code)
	}
	if resp.Error.Message != "test message" {
		t.Errorf("expected test message, got %v", resp.Error.Message)
	}
}

func TestRespondErrorNotFound_WithNotFoundError(t *testing.T) {
	rec := httptest.NewRecorder()
	err := fmt.Errorf("slot repo: %w", domain.ErrNotFound)
	api.RespondErrorNotFound(rec, err, api.CodeSlotNotFound)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	var resp struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Error.Code != "SLOT_NOT_FOUND" {
		t.Errorf("expected SLOT_NOT_FOUND, got %v", resp.Error.Code)
	}
}

func TestRespondErrorNotFound_WithOtherError(t *testing.T) {
	rec := httptest.NewRecorder()
	api.RespondErrorNotFound(rec, domain.ErrForbidden, api.CodeSlotNotFound)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

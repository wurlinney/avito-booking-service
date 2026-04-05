package info_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/info"
)

func TestServeHTTP_ReturnsOK(t *testing.T) {
	h := info.New()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/_info", nil)

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

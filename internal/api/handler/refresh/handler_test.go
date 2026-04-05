package refresh_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/refresh"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

const testSecret = "test-secret-key"

func TestRefresh_Success(t *testing.T) {
	pair, _ := auth.GenerateTokenPair(uuid.New(), user.RoleUser, testSecret)

	h := refresh.New(testSecret)
	body := strings.NewReader(`{"refreshToken":"` + pair.RefreshToken + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/refresh", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.RefreshToken == "" {
		t.Error("expected non-empty refreshToken")
	}
}

func TestRefresh_EmptyBody(t *testing.T) {
	h := refresh.New(testSecret)
	body := strings.NewReader(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/refresh", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRefresh_InvalidToken(t *testing.T) {
	h := refresh.New(testSecret)
	body := strings.NewReader(`{"refreshToken":"invalid-token"}`)
	req := httptest.NewRequest(http.MethodPost, "/refresh", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRefresh_AccessTokenRejected(t *testing.T) {
	pair, _ := auth.GenerateTokenPair(uuid.New(), user.RoleAdmin, testSecret)

	h := refresh.New(testSecret)
	body := strings.NewReader(`{"refreshToken":"` + pair.AccessToken + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/refresh", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for access token used as refresh, got %d", rec.Code)
	}
}

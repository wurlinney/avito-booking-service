package dummy_login_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/dummy_login"
	mockDummyLogin "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/dummy_login"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockDummyLogin.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(auth.TokenPair{
		AccessToken: "access-123", RefreshToken: "refresh-123",
	}, nil)

	h := dummy_login.New(uc)
	body := strings.NewReader(`{"role":"admin"}`)
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Token != "access-123" {
		t.Errorf("expected access-123, got %v", resp.Token)
	}
	if resp.RefreshToken != "refresh-123" {
		t.Errorf("expected refresh-123, got %v", resp.RefreshToken)
	}
}

func TestHandler_InvalidBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockDummyLogin.NewMockUseCase(ctrl)

	h := dummy_login.New(uc)
	body := strings.NewReader(`{invalid`)
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_InvalidRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockDummyLogin.NewMockUseCase(ctrl)

	h := dummy_login.New(uc)
	body := strings.NewReader(`{"role":"superadmin"}`)
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

package login_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/login"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	mockLogin "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/login"
	"github.com/wurlinney/test-backend-wurlinney/internal/usecase/auth"
)

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockLogin.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(auth.TokenPair{
		AccessToken: "access-token", RefreshToken: "refresh-token",
	}, nil)

	h := login.New(uc)
	body := strings.NewReader(`{"email":"test@example.com","password":"pass123"}`)
	req := httptest.NewRequest(http.MethodPost, "/login", body)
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
		t.Fatalf("decode: %v", err)
	}
	if resp.Token != "access-token" {
		t.Errorf("expected access-token, got %v", resp.Token)
	}
	if resp.RefreshToken != "refresh-token" {
		t.Errorf("expected refresh-token, got %v", resp.RefreshToken)
	}
}

func TestHandler_EmptyFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockLogin.NewMockUseCase(ctrl)

	h := login.New(uc)
	body := strings.NewReader(`{"email":"","password":""}`)
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_WrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockLogin.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any(), gomock.Any()).Return(auth.TokenPair{}, domain.ErrUnauthorized)

	h := login.New(uc)
	body := strings.NewReader(`{"email":"test@example.com","password":"wrong"}`)
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

package register_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/wurlinney/test-backend-wurlinney/internal/api/handler/register"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
	mockRegister "github.com/wurlinney/test-backend-wurlinney/internal/mocks/handler/register"
)

func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

func TestHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockRegister.NewMockUseCase(ctrl)

	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(user.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Role:      user.RoleUser,
		CreatedAt: time.Now(),
	}, nil)

	body := jsonBody(t, map[string]any{
		"email":    "test@example.com",
		"password": "strongpassword",
		"role":     "user",
	})

	h := register.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("expected test@example.com, got %q", resp.User.Email)
	}
}

func TestHandler_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockRegister.NewMockUseCase(ctrl)

	h := register.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandler_EmailTaken(t *testing.T) {
	ctrl := gomock.NewController(t)
	uc := mockRegister.NewMockUseCase(ctrl)
	uc.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(user.User{}, domain.ErrEmailTaken)

	body := jsonBody(t, map[string]any{
		"email":    "taken@example.com",
		"password": "strongpassword",
		"role":     "user",
	})

	h := register.New(uc)
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

package room

import (
	"errors"
	"testing"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

func ptr(v int) *int { return &v }

func TestValidateCapacity(t *testing.T) {
	tests := []struct {
		name     string
		capacity *int
		wantErr  bool
	}{
		{"nil", nil, false},
		{"valid 5", ptr(5), false},
		{"valid 1", ptr(1), false},
		{"valid max", ptr(MaxCapacity), false},
		{"zero", ptr(0), true},
		{"negative", ptr(-1), true},
		{"over max", ptr(MaxCapacity + 1), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCapacity(tt.capacity)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				if !errors.Is(err, domain.ErrInvalidRequest) {
					t.Errorf("expected ErrInvalidRequest, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

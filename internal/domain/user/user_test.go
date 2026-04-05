package user

import (
	"errors"
	"testing"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain"
)

func TestRole_IsValid(t *testing.T) {
	tests := []struct {
		role Role
		want bool
	}{
		{RoleAdmin, true},
		{RoleUser, true},
		{"superadmin", false},
		{"", false},
		{"ADMIN", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			if got := tt.role.IsValid(); got != tt.want {
				t.Errorf("Role(%q).IsValid() = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		pass    string
		wantErr bool
	}{
		{"too short", "abc", true},
		{"empty", "", true},
		{"7 chars", "1234567", true},
		{"exactly 8", "12345678", false},
		{"long password", "abcdefghijklmnop", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.pass)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for password %q", tt.pass)
				}
				if !errors.Is(err, domain.ErrInvalidRequest) {
					t.Errorf("expected error wrapping ErrInvalidRequest, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

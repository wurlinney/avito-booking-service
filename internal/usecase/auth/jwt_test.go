package auth

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/domain/user"
)

func TestGenerateTokenPair_Valid(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	secret := "my-test-secret"

	pair, err := GenerateTokenPair(userID, user.RoleAdmin, secret)
	if err != nil {
		t.Fatalf("GenerateTokenPair returned error: %v", err)
	}
	if pair.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}
	if pair.RefreshToken == "" {
		t.Fatal("expected non-empty refresh token")
	}

	token, err := jwt.Parse(pair.AccessToken, func(_ *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("failed to parse access token: %v", err)
	}
	if !token.Valid {
		t.Fatal("access token is not valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("could not cast claims")
	}
	if claims["user_id"] != userID.String() {
		t.Errorf("user_id = %v, want %v", claims["user_id"], userID.String())
	}
	if claims["role"] != string(user.RoleAdmin) {
		t.Errorf("role = %v, want %v", claims["role"], user.RoleAdmin)
	}
	if claims["type"] != "access" {
		t.Errorf("type = %v, want access", claims["type"])
	}

	refreshToken, err := jwt.Parse(pair.RefreshToken, func(_ *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("failed to parse refresh token: %v", err)
	}
	refreshClaims, _ := refreshToken.Claims.(jwt.MapClaims)
	if refreshClaims["type"] != "refresh" {
		t.Errorf("refresh type = %v, want refresh", refreshClaims["type"])
	}
}

func TestGenerateTokenPair_EmptySecret(t *testing.T) {
	userID := uuid.New()
	pair, err := GenerateTokenPair(userID, user.RoleUser, "")
	if err != nil {
		t.Fatalf("empty secret should not cause error, got: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected non-empty tokens")
	}
}

func TestParseRefreshToken_Valid(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	secret := "test-secret"

	pair, _ := GenerateTokenPair(userID, user.RoleAdmin, secret)

	claims, err := ParseRefreshToken(pair.RefreshToken, secret)
	if err != nil {
		t.Fatalf("ParseRefreshToken error: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("user_id = %v, want %v", claims.UserID, userID)
	}
	if claims.Role != user.RoleAdmin {
		t.Errorf("role = %v, want %v", claims.Role, user.RoleAdmin)
	}
}

func TestParseRefreshToken_RejectsAccessToken(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	pair, _ := GenerateTokenPair(userID, user.RoleUser, secret)

	_, err := ParseRefreshToken(pair.AccessToken, secret)
	if err == nil {
		t.Fatal("expected error when parsing access token as refresh")
	}
}

func TestParseRefreshToken_InvalidSecret(t *testing.T) {
	userID := uuid.New()

	pair, _ := GenerateTokenPair(userID, user.RoleUser, "secret1")

	_, err := ParseRefreshToken(pair.RefreshToken, "secret2")
	if err == nil {
		t.Fatal("expected error with wrong secret")
	}
}

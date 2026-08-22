package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWT(t *testing.T) {
	userID := uuid.New()
	secret := "SECRET-TEST-STRING-123"
	expiresIn := time.Hour

	tokenString, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("expected no error making JWT, got: %v", err)
	}
	if tokenString == "" {
		t.Fatal("expected a non-empty token string")
	}

	parsedID, err := ValidateJWT(tokenString, secret)
	if err != nil {
		t.Fatalf("expected valid JWT, got error: %v", err)
	}

	if parsedID != userID {
		t.Errorf("expected userID %s, got %s", userID, parsedID)
	}
}

func TestBadSecret(t *testing.T) {
	userID := uuid.New()
	secret := "wasd"
	expiresIn := time.Hour

	tokenString, _ := MakeJWT(userID, secret, expiresIn)

	_, err := ValidateJWT(tokenString, "wrong-secret")
	if err == nil {
		t.Error("expected error when validating with wrong secret, got nil")
	}
}

func TestExpired(t *testing.T) {
	userID := uuid.New()
	secret := "abcdefg"
	expiresIn := -time.Hour

	tokenString, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("unexpected error")
	}

	_, err = ValidateJWT(tokenString, secret)
	if err == nil {
		t.Error("expected error when validating expired token, got nil")
	}
}

func TestGetBearer(t *testing.T) {
	headers := make(http.Header)
	tokenString := "ABCDEFG"
	headers.Set("Authorization", "Bearer "+tokenString)

	testToken, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if testToken != tokenString {
		t.Errorf("expected %s, got %s", tokenString, testToken)
	}
}

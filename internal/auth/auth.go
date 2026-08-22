package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	// empty claims struct to hold payload
	claimsStruct := &jwt.RegisteredClaims{}

	// parse and validate the token signature & expiration
	token, err := jwt.ParseWithClaims(
		tokenString,
		claimsStruct,
		// takes a callback, this is used when needed by ParseWithClaims which supplies the token pointer
		func(token *jwt.Token) (any, error) {
			// ensure the signing method matches what we expect (HMAC / HS256)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// return value is also used by ParseWithClaims to finally validate
			return []byte(tokenSecret), nil
		},
	)
	if err != nil {
		return uuid.Nil, err
	}

	// extract the subject (user ID string) from the claims
	userIDString, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, err
	}

	// parse the string into a uuid.UUID
	userID, err := uuid.Parse(userIDString)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID in token subject: %w", err)
	}

	return userID, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()

	// user info or payload, the center section of the JWT
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		Subject:   userID.String(),
	}

	// create header, first section of JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// sign header and payload using the secret, return all 3 parts - Header.Payload.Signature
	signedToken, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return signedToken, err
}

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("Missing auth header")
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", errors.New("malformed auth header")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == "" {
		return "", errors.New("Malformed auth header")
	}
	return strings.TrimSpace(tokenString), nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)
	return hex.EncodeToString(key)
}

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("Error on Get()")
	}

	if !strings.HasPrefix(authHeader, "ApiKey ") {
		return "", errors.New("Error on prefix check")
	}

	tokenString := strings.TrimPrefix(authHeader, "ApiKey ")
	if tokenString == "" {
		return "", errors.New("Error, empty key")
	}
	return strings.TrimSpace(tokenString), nil
}

// Package service provides business logic layer implementations.
package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
)

// hashPassword hashes a plaintext password using Argon2id with default parameters.
func hashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

// issueTokens generates a JWT access token and refresh token for a user.
// Returns the signed JWT, refresh token, and any error.
func issueTokens(userId uint64) (string, string, error) {
	signedJwt, err := createJwtToken(userId)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := generateRefreshToken(32)
	if err != nil {
		return "", "", err
	}
	return signedJwt, refreshToken, nil
}

// createJwtToken generates a signed JWT access token for a user.
// Token contains obfuscated user ID and expires after 15 minutes.
// Signed using HS512 algorithm with secret from config.
func createJwtToken(userId uint64) (string, error) {
	cfg := config.Get()
	obfuscatedUserId := obfuscation.GetObfuscator().Obfuscate(userId)
	jwtToken := jwt.NewWithClaims(
		jwt.SigningMethodHS512,
		domain.AuthClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				NotBefore: jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * time.Duration(cfg.Security.JWTExpirationInMinutes))),
			},
			UserId: fmt.Sprintf("%d", obfuscatedUserId),
		},
	)
	signedJwt, err := jwtToken.SignedString([]byte(cfg.Security.JWTSecret))
	if err != nil {
		return "", err
	}
	return signedJwt, nil
}

// generateRefreshToken creates a cryptographically secure random refresh token.
// Token is base64 URL-encoded and has the specified length in bytes.
func generateRefreshToken(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(b), nil
}

// hashToken hashes a token using SHA-256.
// Used for hashing refresh tokens before database storage.
// Returns base64 URL-encoded hash.
func hashToken(token string) string {
	hasher := sha256.New()
	hasher.Write([]byte(token))
	hashBytes := hasher.Sum(nil)
	return base64.URLEncoding.EncodeToString(hashBytes)
}

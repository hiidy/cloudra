package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType represents the type of JWT token.
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// Claims represents the JWT claims.
type Claims struct {
	UserID    uint      `json:"user_id"`
	Email     string    `json:"email"`
	StateHash string    `json:"state_hash"`
	TokenType TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

// TokenPair contains access and refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// generateToken creates a JWT token.
func generateToken(userID uint, email, stateHash string, tokenType TokenType, expireMinutes int, secret, issuer string) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID:    userID,
		Email:     email,
		StateHash: stateHash,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireMinutes) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return tokenString, nil
}

// parseToken parses and validates a JWT token.
func parseToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// Deprecated: GenerateTokenPair is kept for compatibility.
// Use Manager.GenerateTokenPair() instead.
func GenerateTokenPair(userID uint, email, password string) (*TokenPair, error) {
	// This function requires config access, which we're removing.
	// It's kept as a stub for compilation but should not be used.
	return nil, errors.New("use auth.Manager.GenerateTokenPair() instead")
}

// Deprecated: ParseToken is kept for compatibility.
// Use Manager.ParseToken() instead.
func ParseToken(tokenString string) (*Claims, error) {
	return nil, errors.New("use auth.Manager.ParseToken() instead")
}

// Deprecated: ValidateStateHash is kept for compatibility.
// Use Manager.ValidateStateHash() instead.
func ValidateStateHash(claims *Claims, password string) bool {
	return false
}

// Deprecated: RefreshAccessToken is kept for compatibility.
func RefreshAccessToken(refreshTokenString string, password string) (*TokenPair, error) {
	return nil, errors.New("use auth.Manager methods instead")
}

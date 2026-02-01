package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost = 12
	// bcryptPrefix identifies bcrypt hashes.
	bcryptPrefix = "$2"
)

// hashPasswordBcrypt hashes a password using bcrypt.
func hashPasswordBcrypt(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("bcrypt hash: %w", err)
	}
	return string(hash), nil
}

// verifyPassword verifies a password against a hash.
// Supports both bcrypt and legacy SHA256 formats for migration.
func verifyPassword(password, hashedPassword string) bool {
	if strings.HasPrefix(hashedPassword, bcryptPrefix) {
		return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) == nil
	}
	return verifySHA256Password(password, hashedPassword)
}

// verifySHA256Password verifies password against legacy SHA256 hash.
func verifySHA256Password(password, hashedPassword string) bool {
	parts := strings.SplitN(hashedPassword, ":", 2)
	if len(parts) != 2 {
		return false
	}

	salt := parts[0]
	storedDigest := parts[1]

	hash := sha256.Sum256([]byte(password + salt))
	digest := hex.EncodeToString(hash[:])

	return digest == storedDigest
}

// needsMigration returns true if the password is in legacy SHA256 format.
func needsMigration(hashedPassword string) bool {
	return !strings.HasPrefix(hashedPassword, bcryptPrefix)
}

// generateStateHash creates a state hash for JWT invalidation.
func generateStateHash(email, password, siteID string) string {
	data := email + ":" + password + ":" + siteID
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// validatePassword validates password requirements.
func validatePassword(password string) error {
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

// Deprecated: HashPassword uses SHA256 and is kept for compatibility.
// Use Manager.HashPassword() which uses bcrypt.
func HashPassword(password string) (string, error) {
	return hashPasswordBcrypt(password)
}

// Deprecated: VerifyPassword is kept for compatibility.
// Use Manager.VerifyPassword() instead.
func VerifyPassword(password, hashedPassword string) bool {
	return verifyPassword(password, hashedPassword)
}

// GenerateStateHash is kept for compatibility.
// Use Manager.GenerateTokenPair() instead.
func GenerateStateHash(email, password, siteID string) string {
	return generateStateHash(email, password, siteID)
}

// ValidatePassword is kept for compatibility.
// Use Manager.ValidatePassword() instead.
func ValidatePassword(password string) error {
	return validatePassword(password)
}

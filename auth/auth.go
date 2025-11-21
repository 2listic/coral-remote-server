package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// JWTSecret is the secret key used to sign JWT tokens
// In a production environment, this should be loaded from environment variables or a secure configuration
var JWTSecret = []byte("your-secret-key-change-this-in-production")

// Claims represents the JWT claims structure
// This contains the user information that will be embedded in the JWT token
type Claims struct {
	UserID               int64  `json:"user_id"`  // Unique identifier of the user
	Username             string `json:"username"` // Username of the user
	Email                string `json:"email"`    // Email of the user
	jwt.RegisteredClaims        // Standard JWT claims (exp, iat, etc.)
}

// HashPassword hashes a plain text password using bcrypt
// bcrypt is used because it's designed to be slow and resistant to brute force attacks
// The default cost factor of 10 provides a good balance between security and performance
func HashPassword(password string) (string, error) {
	// Generate a bcrypt hash of the password
	// The second parameter is the cost factor (higher = more secure but slower)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("error hashing password: %w", err)
	}
	return string(hashedPassword), nil
}

// CheckPassword verifies a plain text password against a bcrypt hash
// This function is used during login to verify the user's credentials
func CheckPassword(password, hashedPassword string) error {
	// Compare the plain text password with the stored hash
	// bcrypt.CompareHashAndPassword returns nil if they match, error otherwise
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return fmt.Errorf("password does not match: %w", err)
	}
	return nil
}

// GenerateToken creates a new JWT token for a user
// This token will be used to authenticate subsequent requests
func GenerateToken(userID int64, username, email string) (string, error) {
	// Create the claims with user information and expiration time
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			// Set the token to expire in 24 hours
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			// Set the issued at time to now
			IssuedAt: jwt.NewNumericDate(time.Now()),
			// Set the not before time to now (token is valid immediately)
			NotBefore: jwt.NewNumericDate(time.Now()),
			// Set the issuer (optional but good practice)
			Issuer: "coral-remote-server",
		},
	}

	// Create the token with the claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with our secret key
	tokenString, err := token.SignedString(JWTSecret)
	if err != nil {
		return "", fmt.Errorf("error generating token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims
// This function is used to authenticate requests to protected endpoints
func ValidateToken(tokenString string) (*Claims, error) {
	// Parse the token with our secret key
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify the signing method is HMAC (what we used to sign)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return JWTSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("error parsing token: %w", err)
	}

	// Extract the claims from the token
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Check if the token has expired
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token has expired")
	}

	return claims, nil
}

// RefreshToken generates a new token with extended expiration
// This can be used to implement token refresh functionality
func RefreshToken(claims *Claims) (string, error) {
	// Create new claims with the same user information but new expiration
	newClaims := &Claims{
		UserID:   claims.UserID,
		Username: claims.Username,
		Email:    claims.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "coral-remote-server",
		},
	}

	// Create and sign the new token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims)
	tokenString, err := token.SignedString(JWTSecret)
	if err != nil {
		return "", fmt.Errorf("error refreshing token: %w", err)
	}

	return tokenString, nil
}

// SetJWTSecret allows setting a custom JWT secret
// This should be called during application initialization with a secure secret
func SetJWTSecret(secret string) {
	JWTSecret = []byte(secret)
}

package security

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrExpiredToken is returned when a JWT is expired.
	ErrExpiredToken = errors.New("token has expired")
)

type Claims struct {
	Kind      string `json:"kind"`
	SessionID string `json:"sid"`
	Sub       string `json:"sub"` // account_id
	jwt.RegisteredClaims
}

func NewAccessToken(secret string, kind string, accountID, sessionID string, ttl time.Duration) (token string, exp time.Time, err error) {
	now := time.Now()
	exp = now.Add(ttl)

	claims := Claims{
		Kind:      kind,
		SessionID: sessionID,
		Sub:       accountID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString([]byte(secret))
	return
}

func NewOpaqueRefreshToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

// ParseToken parses and validates a JWT string.
func ParseToken(tokenString string, secret []byte) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	}, jwt.WithTimeFunc(func() time.Time {
		return time.Now()
	}))

	if err != nil {
		// Check if the error is due to an expired token.
		if strings.Contains(err.Error(), "token is expired") || strings.Contains(err.Error(), "expired") {
			return nil, ErrExpiredToken
		}
		// Return a general error for other validation issues.
		return nil, err
	}

	return token, nil
}

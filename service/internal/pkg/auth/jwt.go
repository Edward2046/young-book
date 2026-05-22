package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenExpiry  = 24 * time.Hour
	RefreshTokenExpiry = 7 * 24 * time.Hour
	TokenTypeAccess    = "access"
	TokenTypeRefresh   = "refresh"
)

type Claims struct {
	UserID    uint64 `json:"user_id"`
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

var jwtSecret = []byte("young-book-secret-key-change-in-production")

func GenerateAccessToken(userID uint64, role string) (string, error) {
	return generateToken(userID, role, TokenTypeAccess, AccessTokenExpiry)
}

func GenerateRefreshToken(userID uint64, role string) (string, error) {
	return generateToken(userID, role, TokenTypeRefresh, RefreshTokenExpiry)
}

func ParseToken(tokenStr string) (*Claims, error) {
	return parseToken(tokenStr, "")
}

func ParseAccessToken(tokenStr string) (*Claims, error) {
	return parseToken(tokenStr, TokenTypeAccess)
}

func ParseRefreshToken(tokenStr string) (*Claims, error) {
	return parseToken(tokenStr, TokenTypeRefresh)
}

func generateToken(userID uint64, role, tokenType string, expiry time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:    userID,
		Role:      role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func parseToken(tokenStr, expectedType string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if expectedType != "" && claims.TokenType != expectedType {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}

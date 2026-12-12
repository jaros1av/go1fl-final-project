package api

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const ttl = 8 * time.Hour

type Claims struct {
	Hash string `json:"hash"`
	jwt.RegisteredClaims
}

func generateHashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", sum)
}

func GenerateToken(password string) (string, error) {
	claims := Claims{
		Hash: generateHashPassword(password),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return jwtToken.SignedString([]byte(password))
}

func ValidateToken(token, password string) bool {
	claims := &Claims{}

	jwtToken, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return []byte(password), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !jwtToken.Valid {
		return false
	}

	return claims.Hash == generateHashPassword(password)
}

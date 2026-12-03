package main

import (
	"os"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	id := uuid.New()

	tok, err := generateAccessToken(id, "Pai Teste")
	if err != nil {
		t.Fatalf("generateAccessToken: %v", err)
	}

	parsed, err := jwt.Parse(tok, func(t *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("token inválido: %v", err)
	}

	claims := parsed.Claims.(jwt.MapClaims)
	if claims["user_id"] != id.String() {
		t.Fatalf("user_id errado: %v", claims["user_id"])
	}
	if claims["user_name"] != "Pai Teste" {
		t.Fatalf("user_name errado: %v", claims["user_name"])
	}
}

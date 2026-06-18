package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "test-secret"

func TestGenerateAccessToken_ThreeParts(t *testing.T) {
	tok, err := GenerateAccessToken(uuid.New(), testSecret)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(strings.Split(tok, ".")); n != 3 {
		t.Fatalf("JWT deve ter 3 segmentos, tem %d", n)
	}
}

func TestValidateAccessToken_RoundTrip(t *testing.T) {
	uid := uuid.New()
	tok, _ := GenerateAccessToken(uid, testSecret)
	c, err := ValidateAccessToken(tok, testSecret)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != uid {
		t.Fatalf("uid esperado %v, veio %v", uid, c.UserID)
	}
}

func TestValidateAccessToken_WrongSecret(t *testing.T) {
	tok, _ := GenerateAccessToken(uuid.New(), "secretA")
	if _, err := ValidateAccessToken(tok, "secretB"); err == nil {
		t.Fatal("esperava erro com segredo diferente")
	}
}

func TestValidateAccessToken_Expired(t *testing.T) {
	uid := uuid.New()
	claims := Claims{UserID: uid, RegisteredClaims: jwt.RegisteredClaims{
		Subject:   uid.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
	}}
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if _, err := ValidateAccessToken(tok, testSecret); err == nil {
		t.Fatal("esperava erro de token expirado")
	}
}

func TestValidateAccessToken_AlgNone(t *testing.T) {
	uid := uuid.New()
	claims := Claims{UserID: uid, RegisteredClaims: jwt.RegisteredClaims{Subject: uid.String()}}
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := ValidateAccessToken(tok, testSecret); err == nil {
		t.Fatal("alg:none deve ser rejeitado")
	}
}

func TestRefreshToken_HashAndUniqueness(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		tok, err := GenerateRefreshToken()
		if err != nil {
			t.Fatal(err)
		}
		if seen[tok] {
			t.Fatal("colisão de refresh token")
		}
		seen[tok] = true
	}
	tok, _ := GenerateRefreshToken()
	if HashRefreshToken(tok) == tok {
		t.Fatal("o hash não pode ser igual ao token original")
	}
	if len(HashRefreshToken(tok)) != 64 {
		t.Fatalf("SHA-256 em hex deve ter 64 chars, tem %d", len(HashRefreshToken(tok)))
	}
}

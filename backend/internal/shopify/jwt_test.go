package shopify

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func signTestToken(t *testing.T, secret, aud, dest string, exp time.Time) string {
	t.Helper()
	claims := rawSessionClaims{
		Dest: dest,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{aud},
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(exp),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-10 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return s
}

func TestVerifySessionToken(t *testing.T) {
	apiKey := "test_api_key"
	apiSecret := "test_api_secret"

	valid := signTestToken(t, apiSecret, apiKey, "https://cool-shop.myshopify.com", time.Now().Add(5*time.Minute))
	claims, err := VerifySessionToken(valid, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("expected valid token, got error: %v", err)
	}
	if claims.Shop != "cool-shop.myshopify.com" {
		t.Fatalf("expected shop cool-shop.myshopify.com, got %q", claims.Shop)
	}

	expired := signTestToken(t, apiSecret, apiKey, "https://cool-shop.myshopify.com", time.Now().Add(-5*time.Minute))
	if _, err := VerifySessionToken(expired, apiKey, apiSecret); err == nil {
		t.Fatal("expected expired token to fail")
	}

	wrongAud := signTestToken(t, apiSecret, "other_key", "https://cool-shop.myshopify.com", time.Now().Add(5*time.Minute))
	if _, err := VerifySessionToken(wrongAud, apiKey, apiSecret); err == nil {
		t.Fatal("expected wrong audience token to fail")
	}

	wrongSecret := signTestToken(t, "wrong_secret", apiKey, "https://cool-shop.myshopify.com", time.Now().Add(5*time.Minute))
	if _, err := VerifySessionToken(wrongSecret, apiKey, apiSecret); err == nil {
		t.Fatal("expected wrong secret token to fail")
	}
}

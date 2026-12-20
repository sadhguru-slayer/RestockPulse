package shopify

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SessionClaims represents verified Shopify App Bridge session token claims.
type SessionClaims struct {
	Shop   string
	Dest   string
	UserID string
	jwt.RegisteredClaims
}

type rawSessionClaims struct {
	Dest string `json:"dest"`
	jwt.RegisteredClaims
}

// VerifySessionToken validates a Shopify App Bridge HS256 session JWT.
func VerifySessionToken(tokenStr, apiKey, apiSecret string) (*SessionClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("missing session token")
	}
	if apiSecret == "" {
		return nil, errors.New("missing SHOPIFY_API_SECRET")
	}

	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(5 * time.Second),
	}
	if apiKey != "" {
		opts = append(opts, jwt.WithAudience(apiKey))
	}

	var raw rawSessionClaims
	token, err := jwt.ParseWithClaims(tokenStr, &raw, func(t *jwt.Token) (any, error) {
		return []byte(apiSecret), nil
	}, opts...)
	if err != nil {
		return nil, fmt.Errorf("invalid session token: %w", err)
	}
	if !token.Valid {
		return nil, errors.New("session token is not valid")
	}

	shop, err := extractShopHost(raw.Dest)
	if err != nil {
		return nil, err
	}

	return &SessionClaims{
		Shop:             shop,
		Dest:             raw.Dest,
		UserID:           raw.Subject,
		RegisteredClaims: raw.RegisteredClaims,
	}, nil
}

func extractShopHost(dest string) (string, error) {
	if dest == "" {
		return "", errors.New("missing dest claim")
	}
	u, err := url.Parse(dest)
	if err != nil || u.Host == "" {
		return "", errors.New("invalid dest claim")
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return "", errors.New("empty shop host in dest")
	}
	return host, nil
}

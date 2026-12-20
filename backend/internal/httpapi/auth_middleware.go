package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

type contextKey string

const shopContextKey contextKey = "shop"

// ShopFromContext returns the authenticated shop domain from request context.
func ShopFromContext(ctx context.Context) string {
	v, _ := ctx.Value(shopContextKey).(string)
	return v
}

// AuthMiddleware verifies App Bridge Bearer JWTs, resolves the shop, and ensures an offline access token is cached.
func AuthMiddleware(cfg config.Config, store *db.Store, next http.Handler) http.Handler {
	httpClient := &http.Client{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing bearer token"})
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		claims, err := shopify.VerifySessionToken(tokenStr, cfg.ShopifyAPIKey, cfg.ShopifyAPISecret)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
			return
		}

		shopRec, err := store.GetShop(r.Context(), claims.Shop)
		if err != nil || shopRec.AccessToken == "" {
			if cfg.ShopifyAPIKey != "" && cfg.ShopifyAPISecret != "" {
				if accessToken, exErr := shopify.ExchangeToken(
					r.Context(), httpClient, claims.Shop,
					cfg.ShopifyAPIKey, cfg.ShopifyAPISecret, tokenStr,
				); exErr == nil && accessToken != "" {
					_, _ = store.EnsureShop(r.Context(), claims.Shop, accessToken)
				} else {
					_, _ = store.EnsureShop(r.Context(), claims.Shop, "")
				}
			} else {
				_, _ = store.EnsureShop(r.Context(), claims.Shop, "")
			}
		}

		ctx := context.WithValue(r.Context(), shopContextKey, claims.Shop)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

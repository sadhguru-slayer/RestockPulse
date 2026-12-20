package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

func TestPublicRoutesAndAuthCallback(t *testing.T) {
	store, err := db.ConnectStore(t.Context(), "sqlite://"+filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatalf("ConnectStore failed: %v", err)
	}
	defer store.Close()

	cfg := config.Config{
		ShopifyAPIKey: "test_key",
		AppURL:        "https://app.example.com",
	}
	router := NewRouter(cfg, store, shopify.NewClient())

	for _, tc := range []struct {
		path string
		want string
	}{
		{"/privacy", "RestockPulse Privacy Policy"},
		{"/terms", "RestockPulse Terms of Service"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d, want 200", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("GET %s body missing %q", tc.path, tc.want)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?shop=demo-shop.myshopify.com", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /auth/callback status=%d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://demo-shop.myshopify.com/admin/apps/test_key" {
		t.Fatalf("unexpected Location: %q", loc)
	}
}

func TestWebhookFailClosedOnHTTPSWithoutSecret(t *testing.T) {
	store, err := db.ConnectStore(t.Context(), "sqlite://"+filepath.Join(t.TempDir(), "wh.db"))
	if err != nil {
		t.Fatalf("ConnectStore failed: %v", err)
	}
	defer store.Close()

	cfg := config.Config{
		AppURL:           "https://restockpulse.onrender.com",
		ShopifyAPISecret: "",
	}
	router := NewRouter(cfg, store, shopify.NewClient())

	req := httptest.NewRequest(http.MethodPost, "/webhooks/inventory/update", strings.NewReader(`{"inventory_item_id":1,"available":5}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when SHOPIFY_API_SECRET missing on HTTPS APP_URL, got %d", rec.Code)
	}
}

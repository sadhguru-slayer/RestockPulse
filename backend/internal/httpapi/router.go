package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

// NewRouter builds the HTTP router for API, App Proxy, Webhooks, Click Tracking, and SPA static files.
func NewRouter(cfg config.Config, store *db.Store, shopifyClient *shopify.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"app":    "RestockPulse",
		})
	})
	mux.HandleFunc("GET /privacy", handlePrivacyPage)
	mux.HandleFunc("GET /terms", handleTermsPage)
	mux.HandleFunc("GET /auth/callback", handleAuthCallback(cfg))

	api := NewAPIHandler(cfg, store, shopifyClient)
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/dashboard", api.HandleDashboard)
	apiMux.HandleFunc("POST /api/onboarding/complete", api.HandleOnboardingComplete)
	apiMux.HandleFunc("GET /api/subscribers", api.HandleListSubscribers)
	apiMux.HandleFunc("GET /api/subscribers/export", api.HandleExportSubscribers)
	apiMux.HandleFunc("DELETE /api/subscribers/{id}", api.HandleDeleteSubscriber)
	apiMux.HandleFunc("GET /api/settings", api.HandleGetSettings)
	apiMux.HandleFunc("PUT /api/settings", api.HandleUpdateSettings)
	apiMux.HandleFunc("GET /api/billing/status", api.HandleBillingStatus)
	apiMux.HandleFunc("POST /api/billing/subscribe", api.HandleBillingSubscribe)
	mux.Handle("/api/", AuthMiddleware(cfg, store, apiMux))

	proxy := NewProxyHandler(cfg, store, shopifyClient)
	mux.HandleFunc("POST /proxy/subscribe", proxy.HandleSubscribe)
	mux.HandleFunc("POST /apps/restockpulse/subscribe", proxy.HandleSubscribe)

	webhooks := NewWebhookHandler(cfg, store)
	mux.HandleFunc("POST /webhooks/inventory/update", webhooks.HandleInventoryUpdate)
	mux.HandleFunc("POST /webhooks/orders/create", webhooks.HandleOrdersCreate)
	mux.HandleFunc("POST /webhooks/app/uninstalled", webhooks.HandleAppUninstalled)
	mux.HandleFunc("POST /webhooks/app/subscriptions", webhooks.HandleAppSubscriptions)
	mux.HandleFunc("POST /webhooks/compliance", webhooks.HandleCompliance)

	tracking := NewTrackingHandler(store)
	mux.HandleFunc("GET /r/{token}", tracking.HandleRedirect)

	if cfg.FrontendDist != "" {
		mux.Handle("/", spaHandler(cfg.FrontendDist, cfg.ShopifyAPIKey))
	}

	return withCORS(mux)
}

func spaHandler(distDir, apiKey string) http.Handler {
	fileServer := http.FileServer(http.Dir(distDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}

		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if cleanPath != "." && cleanPath != "index.html" {
			target := filepath.Join(distDir, cleanPath)
			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		indexPath := filepath.Join(distDir, "index.html")
		raw, err := os.ReadFile(indexPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		rendered := strings.ReplaceAll(string(raw), "%VITE_SHOPIFY_API_KEY%", apiKey)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(rendered))
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

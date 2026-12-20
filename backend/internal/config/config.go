package config

import (
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port             string
	DatabaseURL      string
	ShopifyAPIKey    string
	ShopifyAPISecret string
	AppURL           string
	ResendAPIKey     string
	FromEmail        string
	FrontendDist     string
	BillingTest      bool
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")

	fromEmail := strings.TrimSpace(os.Getenv("FROM_EMAIL"))
	if fromEmail == "" {
		fromEmail = "RestockPulse <alerts@restockpulse.app>"
	}

	frontendDist := strings.TrimSpace(os.Getenv("FRONTEND_DIST"))
	if frontendDist == "" {
		frontendDist = "./frontend/dist"
	}

	billingTest := !strings.EqualFold(strings.TrimSpace(os.Getenv("SHOPIFY_BILLING_TEST")), "false")

	return Config{
		Port:             port,
		DatabaseURL:      strings.TrimSpace(os.Getenv("DATABASE_URL")),
		ShopifyAPIKey:    strings.TrimSpace(os.Getenv("SHOPIFY_API_KEY")),
		ShopifyAPISecret: strings.TrimSpace(os.Getenv("SHOPIFY_API_SECRET")),
		AppURL:           appURL,
		ResendAPIKey:     strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		FromEmail:        fromEmail,
		FrontendDist:     frontendDist,
		BillingTest:      billingTest,
	}
}

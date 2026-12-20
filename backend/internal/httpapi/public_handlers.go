package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
)

func handleAuthCallback(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		shop := strings.ToLower(strings.TrimSpace(q.Get("shop")))
		host := strings.TrimSpace(q.Get("host"))

		if shop != "" && strings.HasSuffix(shop, ".myshopify.com") && cfg.ShopifyAPIKey != "" {
			target := fmt.Sprintf("https://%s/admin/apps/%s", shop, url.PathEscape(cfg.ShopifyAPIKey))
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		target := "/"
		if shop != "" || host != "" {
			params := url.Values{}
			if shop != "" {
				params.Set("shop", shop)
			}
			if host != "" {
				params.Set("host", host)
			}
			target = "/?" + params.Encode()
		}
		http.Redirect(w, r, target, http.StatusFound)
	}
}

func handlePrivacyPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(privacyHTML))
}

func handleTermsPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(termsHTML))
}

const privacyHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Privacy Policy — RestockPulse</title>
  <style>
    body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;max-width:760px;margin:48px auto;padding:0 20px;line-height:1.65;color:#1f2937}
    h1{font-size:28px;margin-bottom:8px;color:#111827}
    h2{font-size:18px;margin-top:28px;color:#111827}
    .muted{color:#6b7280;font-size:14px;margin-bottom:24px}
  </style>
</head>
<body>
  <h1>RestockPulse Privacy Policy</h1>
  <p class="muted">Last updated: December 2026</p>
  <p>RestockPulse (&ldquo;the App&rdquo;) provides back-in-stock notifications and revenue attribution for Shopify merchants.</p>
  <h2>1. Information We Collect</h2>
  <ul>
    <li><strong>Merchant data:</strong> Shopify store domain, offline OAuth access token, email template preferences, and billing plan status.</li>
    <li><strong>Shopper alert requests:</strong> Email address and the product/variant selected for restock alerts.</li>
    <li><strong>Attribution &amp; engagement:</strong> Email link click timestamps and order line-item attribution for notified shoppers.</li>
  </ul>
  <h2>2. How We Use Information</h2>
  <p>Data is used solely to deliver requested restock alert emails, display analytics to the merchant, and enforce plan limits. We never sell or rent personal data.</p>
  <h2>3. Data Retention &amp; GDPR Compliance</h2>
  <p>RestockPulse processes Shopify mandatory compliance webhooks (<code>customers/data_request</code>, <code>customers/redact</code>, and <code>shop/redact</code>) and removes merchant data upon app uninstallation or redaction request.</p>
</body>
</html>`

const termsHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Terms of Service — RestockPulse</title>
  <style>
    body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;max-width:760px;margin:48px auto;padding:0 20px;line-height:1.65;color:#1f2937}
    h1{font-size:28px;margin-bottom:8px;color:#111827}
    h2{font-size:18px;margin-top:28px;color:#111827}
    .muted{color:#6b7280;font-size:14px;margin-bottom:24px}
  </style>
</head>
<body>
  <h1>RestockPulse Terms of Service</h1>
  <p class="muted">Last updated: December 2026</p>
  <h2>1. Service Description</h2>
  <p>RestockPulse enables Shopify merchants to collect back-in-stock alert signups and automatically notify shoppers when inventory is replenished.</p>
  <h2>2. Plans &amp; Billing</h2>
  <p>The Free plan includes up to 50 restock alerts per calendar month. The Pro plan ($19/month with a 7-day free trial) provides unlimited alerts and is billed directly through Shopify Billing.</p>
  <h2>3. Acceptable Use</h2>
  <p>Merchants must only send restock alerts to shoppers who explicitly opted in via the storefront widget and must comply with applicable anti-spam and privacy laws.</p>
  <h2>4. Disclaimer</h2>
  <p>The App is provided &ldquo;as is&rdquo; without warranties of uninterrupted delivery or specific revenue outcomes.</p>
</body>
</html>`

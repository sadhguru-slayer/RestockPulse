package shopify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"testing"
)

func TestVerifyWebhookHMAC(t *testing.T) {
	secret := "shpss_test_secret"
	body := []byte(`{"inventory_item_id":123,"available":5}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	validSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	if !VerifyWebhookHMAC(body, validSig, secret) {
		t.Fatal("expected valid webhook HMAC to pass")
	}
	if VerifyWebhookHMAC(body, "invalid-sig", secret) {
		t.Fatal("expected invalid webhook HMAC to fail")
	}
	if VerifyWebhookHMAC(body, validSig, "") {
		t.Fatal("expected empty secret to fail")
	}
	if VerifyWebhookHMAC(body, "", secret) {
		t.Fatal("expected empty header to fail")
	}
}

func TestVerifyAppProxySignature(t *testing.T) {
	secret := "shpss_proxy_secret"
	canonical := "logged_in_customer_id=path_prefix=/apps/restockpulseshop=demo.myshopify.comtimestamp=1700000000"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(canonical))
	validSig := hex.EncodeToString(mac.Sum(nil))

	q := url.Values{
		"shop":                  {"demo.myshopify.com"},
		"timestamp":             {"1700000000"},
		"path_prefix":           {"/apps/restockpulse"},
		"logged_in_customer_id": {""},
		"signature":             {validSig},
	}

	if !VerifyAppProxySignature(q, secret) {
		t.Fatal("expected valid App Proxy signature to pass")
	}

	q.Set("shop", "evil.myshopify.com")
	if VerifyAppProxySignature(q, secret) {
		t.Fatal("expected tampered query param to fail App Proxy verification")
	}

	q.Set("shop", "demo.myshopify.com")
	q.Del("signature")
	if VerifyAppProxySignature(q, secret) {
		t.Fatal("expected missing signature to fail")
	}
}

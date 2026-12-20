package shopify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
)

// VerifyWebhookHMAC verifies the X-Shopify-Hmac-Sha256 header against the raw request body.
func VerifyWebhookHMAC(body []byte, hmacHeader, secret string) bool {
	if secret == "" || hmacHeader == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(hmacHeader))
}

// VerifyAppProxySignature verifies Shopify App Proxy query parameters using the shared secret.
// Canonical string: sorted query parameters (excluding "signature") formatted as key=value concatenated with no separator.
func VerifyAppProxySignature(query url.Values, secret string) bool {
	if secret == "" {
		return false
	}
	sig := query.Get("signature")
	if sig == "" {
		return false
	}

	keys := make([]string, 0, len(query))
	for k := range query {
		if k == "signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		vals := query[k]
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(strings.Join(vals, ","))
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(b.String()))
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(strings.ToLower(sig)))
}

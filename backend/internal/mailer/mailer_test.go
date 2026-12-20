package mailer

import (
	"context"
	"strings"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	subj, textBody, htmlBody := RenderTemplate(
		"{{product_title}} is back at {{shop_name}}!",
		"Hi! {{product_title}} ({{variant_title}}) is available now: {{product_url}}",
		TemplateData{
			ProductTitle: "Cloud <Sneaker>",
			VariantTitle: "Size 10",
			ShopName:     "Acme Store",
			ProductURL:   "https://app.example.com/r/abc123",
			BrandColor:   "#2563eb",
			ButtonText:   "Buy Now",
			ShowBranding: true,
		},
	)

	if subj != "Cloud <Sneaker> is back at Acme Store!" {
		t.Fatalf("unexpected subject: %q", subj)
	}
	if !strings.Contains(textBody, "Cloud <Sneaker> (Size 10)") || !strings.Contains(textBody, "https://app.example.com/r/abc123") {
		t.Fatalf("unexpected textBody: %q", textBody)
	}
	if strings.Contains(htmlBody, "<Sneaker>") {
		t.Fatalf("expected HTML escaping in htmlBody, got: %s", htmlBody)
	}
	if !strings.Contains(htmlBody, "Cloud &lt;Sneaker&gt;") {
		t.Fatalf("expected escaped product title in htmlBody, got: %s", htmlBody)
	}
	if !strings.Contains(htmlBody, "Powered by RestockPulse") {
		t.Fatalf("expected branding footer in htmlBody")
	}
}

func TestLogMailerFallback(t *testing.T) {
	m := New("")
	if _, ok := m.(*LogMailer); !ok {
		t.Fatalf("expected LogMailer when RESEND_API_KEY is empty")
	}
	err := m.Send(context.Background(), EmailMessage{
		From:     "test@example.com",
		To:       "buyer@example.com",
		Subject:  "Back in stock",
		TextBody: "Now available",
	})
	if err != nil {
		t.Fatalf("expected LogMailer.Send to succeed, got: %v", err)
	}
}

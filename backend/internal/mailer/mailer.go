package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// EmailMessage represents an outbound restock notification email.
type EmailMessage struct {
	From     string
	ReplyTo  string
	To       string
	Subject  string
	TextBody string
	HTMLBody string
}

// Mailer sends transactional emails.
type Mailer interface {
	Send(ctx context.Context, msg EmailMessage) error
}

// New returns a ResendMailer when apiKey is configured, or a LogMailer fallback otherwise.
func New(apiKey string) Mailer {
	if strings.TrimSpace(apiKey) != "" {
		return &ResendMailer{
			apiKey:     strings.TrimSpace(apiKey),
			httpClient: &http.Client{Timeout: 10 * time.Second},
		}
	}
	return &LogMailer{}
}

// ResendMailer sends emails via the Resend HTTP API.
type ResendMailer struct {
	apiKey     string
	httpClient *http.Client
	endpoint   string
}

func (m *ResendMailer) Send(ctx context.Context, msg EmailMessage) error {
	endpoint := m.endpoint
	if endpoint == "" {
		endpoint = "https://api.resend.com/emails"
	}

	payload := map[string]any{
		"from":    msg.From,
		"to":      []string{msg.To},
		"subject": msg.Subject,
		"text":    msg.TextBody,
		"html":    msg.HTMLBody,
	}
	if msg.ReplyTo != "" {
		payload["reply_to"] = msg.ReplyTo
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("resend request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend error (status %d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// LogMailer logs outbound emails to stdout when no email provider key is configured.
type LogMailer struct{}

func (m *LogMailer) Send(_ context.Context, msg EmailMessage) error {
	log.Printf("[MAILER FALLBACK] to=%s from=%s subject=%q text=%q", msg.To, msg.From, msg.Subject, msg.TextBody)
	return nil
}

// TemplateData holds merge tag values and styling options for restock emails.
type TemplateData struct {
	ProductTitle string
	VariantTitle string
	ShopName     string
	ProductURL   string
	BrandColor   string
	ButtonText   string
	ShowBranding bool
}

// RenderTemplate renders subject, plain-text, and HTML email bodies with safe HTML escaping.
func RenderTemplate(subjectTmpl, bodyTmpl string, data TemplateData) (subject, textBody, htmlBody string) {
	if strings.TrimSpace(subjectTmpl) == "" {
		subjectTmpl = "{{product_title}} is back in stock!"
	}
	if strings.TrimSpace(bodyTmpl) == "" {
		bodyTmpl = "Good news! {{product_title}} ({{variant_title}}) at {{shop_name}} is back in stock: {{product_url}}"
	}

	brandColor := strings.TrimSpace(data.BrandColor)
	if brandColor == "" {
		brandColor = "#111827"
	}
	buttonText := strings.TrimSpace(data.ButtonText)
	if buttonText == "" {
		buttonText = "Shop Now"
	}

	textReplacer := strings.NewReplacer(
		"{{product_title}}", data.ProductTitle,
		"{{variant_title}}", data.VariantTitle,
		"{{shop_name}}", data.ShopName,
		"{{product_url}}", data.ProductURL,
	)

	subject = textReplacer.Replace(subjectTmpl)
	textBody = textReplacer.Replace(bodyTmpl)

	htmlReplacer := strings.NewReplacer(
		"{{product_title}}", html.EscapeString(data.ProductTitle),
		"{{variant_title}}", html.EscapeString(data.VariantTitle),
		"{{shop_name}}", html.EscapeString(data.ShopName),
		"{{product_url}}", html.EscapeString(data.ProductURL),
	)
	escapedBody := htmlReplacer.Replace(html.EscapeString(bodyTmpl))
	escapedBody = strings.ReplaceAll(escapedBody, "\n", "<br>")

	brandingHTML := ""
	if data.ShowBranding {
		brandingHTML = `<p style="margin-top:24px;font-size:12px;color:#6b7280;">Powered by RestockPulse</p>`
	}

	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f9fafb;padding:24px;color:#111827;">
  <div style="max-width:560px;margin:0 auto;background:#ffffff;border-radius:8px;padding:32px;border:1px solid #e5e7eb;">
    <h2 style="margin-top:0;font-size:20px;">%s</h2>
    <p style="font-size:15px;line-height:1.6;color:#374151;">%s</p>
    <p style="margin:24px 0;">
      <a href="%s" style="display:inline-block;background:%s;color:#ffffff;text-decoration:none;padding:12px 24px;border-radius:6px;font-weight:600;">%s</a>
    </p>
    %s
  </div>
</body>
</html>`,
		html.EscapeString(subject),
		escapedBody,
		html.EscapeString(data.ProductURL),
		html.EscapeString(brandColor),
		html.EscapeString(buttonText),
		brandingHTML,
	)

	return subject, textBody, htmlBody
}

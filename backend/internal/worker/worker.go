package worker

import (
	"context"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/mailer"
)

// Worker polls Postgres alert_jobs using FOR UPDATE SKIP LOCKED and dispatches restock emails.
type Worker struct {
	store     *db.Store
	mailer    mailer.Mailer
	appURL    string
	fromEmail string
}

func New(store *db.Store, m mailer.Mailer, appURL, fromEmail string) *Worker {
	return &Worker{
		store:     store,
		mailer:    m,
		appURL:    strings.TrimRight(appURL, "/"),
		fromEmail: fromEmail,
	}
}

// Start runs the background worker loop until ctx is canceled.
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		w.drainBatch(ctx, 20)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) drainBatch(ctx context.Context, maxJobs int) {
	for i := 0; i < maxJobs; i++ {
		if ctx.Err() != nil {
			return
		}
		processed, err := w.processOne(ctx)
		if err != nil {
			log.Printf("worker process error: %v", err)
			return
		}
		if !processed {
			return
		}
	}
}

func (w *Worker) processOne(ctx context.Context) (bool, error) {
	job, err := w.store.ClaimNextAlertJob(ctx)
	if err != nil {
		return false, err
	}
	if job == nil {
		return false, nil
	}

	if job.Plan != "pro" {
		used, err := w.store.CountMonthlyAlertsSent(ctx, job.Shop)
		if err != nil {
			return true, w.reschedule(ctx, job, err)
		}
		if used >= db.FreeTierMonthlyLimit {
			quotaErr := fmt.Errorf("free tier monthly limit (%d) reached", db.FreeTierMonthlyLimit)
			exhausted := job.Attempts >= job.MaxAttempts
			nextRun := time.Now().UTC().Add(6 * time.Hour)
			_ = w.store.MarkAlertJobRetry(ctx, job.JobID, job.SubscriberID, quotaErr.Error(), nextRun, exhausted)
			return true, nil
		}
	}

	productURL := fmt.Sprintf("https://%s", job.Shop)
	if job.ProductHandle != "" {
		productURL = fmt.Sprintf("https://%s/products/%s", job.Shop, job.ProductHandle)
	}
	if w.appURL != "" && job.TrackingToken != "" {
		productURL = fmt.Sprintf("%s/r/%s", w.appURL, job.TrackingToken)
	}

	shopName := strings.TrimSuffix(job.Shop, ".myshopify.com")
	if job.Settings.SenderName != "" && job.Settings.SenderName != "Store Team" {
		shopName = job.Settings.SenderName
	}

	subject, textBody, htmlBody := mailer.RenderTemplate(
		job.Settings.EmailSubject,
		job.Settings.EmailBody,
		mailer.TemplateData{
			ProductTitle: job.ProductTitle,
			VariantTitle: job.VariantTitle,
			ShopName:     shopName,
			ProductURL:   productURL,
			BrandColor:   job.Settings.BrandColor,
			ButtonText:   job.Settings.ButtonText,
			ShowBranding: job.Settings.ShowBranding,
		},
	)

	from := w.fromEmail
	if safeSender := sanitizeHeaderValue(job.Settings.SenderName); safeSender != "" {
		addr := w.fromEmail
		if idx := strings.Index(addr, "<"); idx >= 0 {
			addr = strings.TrimSpace(addr[idx:])
			from = fmt.Sprintf("%s %s", safeSender, addr)
		}
	}

	msg := mailer.EmailMessage{
		From:     from,
		ReplyTo:  job.Settings.ReplyToEmail,
		To:       job.Email,
		Subject:  subject,
		TextBody: textBody,
		HTMLBody: htmlBody,
	}

	if err := w.mailer.Send(ctx, msg); err != nil {
		return true, w.reschedule(ctx, job, err)
	}

	if err := w.store.MarkAlertJobSent(ctx, job.JobID, job.SubscriberID); err != nil {
		return true, err
	}
	return true, nil
}

func (w *Worker) reschedule(ctx context.Context, job *db.ClaimedAlertJob, sendErr error) error {
	backoffSecs := 30 * math.Pow(2, float64(max(0, job.Attempts-1)))
	nextRun := time.Now().UTC().Add(time.Duration(backoffSecs) * time.Second)
	exhausted := job.Attempts >= job.MaxAttempts
	return w.store.MarkAlertJobRetry(ctx, job.JobID, job.SubscriberID, sendErr.Error(), nextRun, exhausted)
}

func sanitizeHeaderValue(v string) string {
	r := strings.NewReplacer("\r", "", "\n", "", "<", "", ">", "", `"`, "")
	return strings.TrimSpace(r.Replace(v))
}

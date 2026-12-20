package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestResolveSQLiteDSN(t *testing.T) {
	if got := resolveSQLiteDSN(""); got != "restockpulse.db" {
		t.Fatalf("expected restockpulse.db, got %q", got)
	}
	if got := resolveSQLiteDSN("sqlite://local.db"); got != "local.db" {
		t.Fatalf("expected local.db, got %q", got)
	}
	if got := resolveSQLiteDSN("file:memdb1?mode=memory&cache=shared"); got != "file:memdb1?mode=memory&cache=shared" {
		t.Fatalf("unexpected file DSN: %q", got)
	}
}

func TestSQLiteStoreEndToEndSmoke(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nested", "data", "smoke.db")

	store, err := ConnectStore(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("ConnectStore failed: %v", err)
	}
	defer store.Close()

	shop := "smoke-shop.myshopify.com"
	if _, err := store.EnsureShop(ctx, shop, "shpat_test"); err != nil {
		t.Fatalf("EnsureShop failed: %v", err)
	}

	sub, err := store.CreateSubscriber(ctx, Subscriber{
		Shop:            shop,
		ProductID:       "100",
		VariantID:       "200",
		InventoryItemID: "300",
		ProductTitle:    "Cloud Sneaker",
		VariantTitle:    "Size 10",
		ProductHandle:   "cloud-sneaker",
		Email:           "Buyer@Example.com",
	})
	if err != nil {
		t.Fatalf("CreateSubscriber failed: %v", err)
	}
	if sub.Email != "buyer@example.com" || sub.Status != "waiting" {
		t.Fatalf("unexpected subscriber: %+v", sub)
	}

	enqueued, err := store.EnqueueRestockAlerts(ctx, shop, "300")
	if err != nil || enqueued != 1 {
		t.Fatalf("expected 1 enqueued alert, got %d (err=%v)", enqueued, err)
	}

	job, err := store.ClaimNextAlertJob(ctx)
	if err != nil || job == nil {
		t.Fatalf("ClaimNextAlertJob failed: job=%v err=%v", job, err)
	}
	if job.Email != "buyer@example.com" || job.Attempts != 1 {
		t.Fatalf("unexpected claimed job: %+v", job)
	}

	if err := store.MarkAlertJobSent(ctx, job.JobID, job.SubscriberID); err != nil {
		t.Fatalf("MarkAlertJobSent failed: %v", err)
	}

	gotShop, handle, vid, err := store.RecordClickByToken(ctx, job.TrackingToken)
	if err != nil || gotShop != shop || handle != "cloud-sneaker" || vid != "200" {
		t.Fatalf("RecordClickByToken failed: shop=%q handle=%q vid=%q err=%v", gotShop, handle, vid, err)
	}

	if err := store.AttributeOrderConversion(ctx, shop, "buyer@example.com", "999", map[string]int64{"200": 4500}); err != nil {
		t.Fatalf("AttributeOrderConversion failed: %v", err)
	}

	dash, err := store.GetDashboard(ctx, shop)
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}
	if dash.KPIs.AlertsSent30d != 1 || dash.KPIs.RecoveredCents != 4500 || dash.KPIs.ClickRate != 100.0 {
		t.Fatalf("unexpected dashboard KPIs: %+v", dash.KPIs)
	}

	billing, err := store.GetBillingStatus(ctx, shop)
	if err != nil {
		t.Fatalf("GetBillingStatus failed: %v", err)
	}
	if billing.AlertsUsedMonth != 1 || billing.AlertsLimit != FreeTierMonthlyLimit {
		t.Fatalf("unexpected billing status: %+v", billing)
	}

	if err := store.RedactCustomer(ctx, shop, "buyer@example.com"); err != nil {
		t.Fatalf("RedactCustomer failed: %v", err)
	}
	subs, err := store.ListSubscribers(ctx, shop, "all", "")
	if err != nil || len(subs) != 0 {
		t.Fatalf("expected 0 subscribers after redact, got %d (err=%v)", len(subs), err)
	}
}

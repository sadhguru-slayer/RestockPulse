package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const FreeTierMonthlyLimit = 50

var ErrNotFound = errors.New("not found")

type Shop struct {
	Shop                string     `json:"shop"`
	AccessToken         string     `json:"-"`
	Plan                string     `json:"plan"`
	SubscriptionID      string     `json:"subscription_id"`
	SubscriptionStatus  string     `json:"subscription_status"`
	InstalledAt         time.Time  `json:"installed_at"`
	UninstalledAt       *time.Time `json:"uninstalled_at,omitempty"`
	OnboardingCompleted bool       `json:"onboarding_completed"`
}

type ShopSettings struct {
	Shop         string    `json:"shop"`
	SenderName   string    `json:"sender_name"`
	ReplyToEmail string    `json:"reply_to_email"`
	EmailSubject string    `json:"email_subject"`
	EmailBody    string    `json:"email_body"`
	BrandColor   string    `json:"brand_color"`
	ButtonText   string    `json:"button_text"`
	ShowBranding bool      `json:"show_branding"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Subscriber struct {
	ID               int64      `json:"id"`
	Shop             string     `json:"shop"`
	ProductID        string     `json:"product_id"`
	VariantID        string     `json:"variant_id"`
	InventoryItemID  string     `json:"inventory_item_id"`
	ProductTitle     string     `json:"product_title"`
	VariantTitle     string     `json:"variant_title"`
	ProductHandle    string     `json:"product_handle"`
	VariantImageURL  string     `json:"variant_image_url"`
	Email            string     `json:"email"`
	Status           string     `json:"status"`
	TrackingToken    string     `json:"tracking_token"`
	NotifiedAt       *time.Time `json:"notified_at,omitempty"`
	ClickedAt        *time.Time `json:"clicked_at,omitempty"`
	ConvertedOrderID string     `json:"converted_order_id,omitempty"`
	RecoveredCents   int64      `json:"recovered_cents"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ClaimedAlertJob struct {
	JobID         int64
	SubscriberID  int64
	Shop          string
	Attempts      int
	MaxAttempts   int
	Plan          string
	Email         string
	ProductTitle  string
	VariantTitle  string
	ProductHandle string
	VariantID     string
	TrackingToken string
	Settings      ShopSettings
}

type DashboardKPIs struct {
	WaitingSubscribers int     `json:"waiting_subscribers"`
	AlertsSent30d      int     `json:"alerts_sent_30d"`
	ClickRate          float64 `json:"click_rate"`
	RecoveredCents     int64   `json:"recovered_cents"`
}

type OnboardingState struct {
	ThemeEmbedEnabled  bool `json:"theme_embed_enabled"`
	SettingsConfigured bool `json:"settings_configured"`
	PlanSelected       bool `json:"plan_selected"`
}

type RecentEvent struct {
	ID             int64      `json:"id"`
	Email          string     `json:"email"`
	ProductTitle   string     `json:"product_title"`
	VariantTitle   string     `json:"variant_title"`
	Status         string     `json:"status"`
	RecoveredCents int64      `json:"recovered_cents"`
	NotifiedAt     *time.Time `json:"notified_at,omitempty"`
	ClickedAt      *time.Time `json:"clicked_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type DashboardData struct {
	KPIs         DashboardKPIs   `json:"kpis"`
	Onboarding   OnboardingState `json:"onboarding"`
	RecentEvents []RecentEvent   `json:"recent_events"`
}

type BillingStatus struct {
	Plan               string `json:"plan"`
	SubscriptionID     string `json:"subscription_id"`
	SubscriptionStatus string `json:"subscription_status"`
	AlertsUsedMonth    int    `json:"alerts_used_month"`
	AlertsLimit        int    `json:"alerts_limit"`
}

// Store provides data access backed by either PostgreSQL (pgxpool) or SQLite (database/sql).
type Store struct {
	pool  *pgxpool.Pool
	sqldb *sql.DB
	mu    sync.Mutex
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func NewSQLiteStore(sqldb *sql.DB) *Store {
	return &Store{sqldb: sqldb}
}

func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
	if s.sqldb != nil {
		_ = s.sqldb.Close()
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

type rowsIterator interface {
	Next() bool
	Scan(dest ...any) error
	Close()
	Err() error
}

type txHandle interface {
	Exec(ctx context.Context, query string, args ...any) (int64, error)
	QueryRow(ctx context.Context, query string, args ...any) rowScanner
	Query(ctx context.Context, query string, args ...any) (rowsIterator, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type pgxRowsWrap struct{ rows pgx.Rows }

func (r pgxRowsWrap) Next() bool             { return r.rows.Next() }
func (r pgxRowsWrap) Scan(dest ...any) error { return r.rows.Scan(dest...) }
func (r pgxRowsWrap) Close()                 { r.rows.Close() }
func (r pgxRowsWrap) Err() error             { return r.rows.Err() }

type sqlRowsWrap struct{ rows *sql.Rows }

func (r sqlRowsWrap) Next() bool             { return r.rows.Next() }
func (r sqlRowsWrap) Scan(dest ...any) error { return r.rows.Scan(dest...) }
func (r sqlRowsWrap) Close()                 { _ = r.rows.Close() }
func (r sqlRowsWrap) Err() error             { return r.rows.Err() }

type pgxTxWrap struct{ tx pgx.Tx }

func (t pgxTxWrap) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	tag, err := t.tx.Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
func (t pgxTxWrap) QueryRow(ctx context.Context, query string, args ...any) rowScanner {
	return t.tx.QueryRow(ctx, query, args...)
}
func (t pgxTxWrap) Query(ctx context.Context, query string, args ...any) (rowsIterator, error) {
	rows, err := t.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgxRowsWrap{rows}, nil
}
func (t pgxTxWrap) Commit(ctx context.Context) error   { return t.tx.Commit(ctx) }
func (t pgxTxWrap) Rollback(ctx context.Context) error { return t.tx.Rollback(ctx) }

type sqlTxWrap struct{ tx *sql.Tx }

func (t sqlTxWrap) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	res, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
func (t sqlTxWrap) QueryRow(ctx context.Context, query string, args ...any) rowScanner {
	return t.tx.QueryRowContext(ctx, query, args...)
}
func (t sqlTxWrap) Query(ctx context.Context, query string, args ...any) (rowsIterator, error) {
	rows, err := t.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlRowsWrap{rows}, nil
}
func (t sqlTxWrap) Commit(ctx context.Context) error   { return t.tx.Commit() }
func (t sqlTxWrap) Rollback(ctx context.Context) error { return t.tx.Rollback() }

func (s *Store) exec(ctx context.Context, query string, args ...any) (int64, error) {
	if s.pool != nil {
		tag, err := s.pool.Exec(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		return tag.RowsAffected(), nil
	}
	res, err := s.sqldb.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) queryRow(ctx context.Context, query string, args ...any) rowScanner {
	if s.pool != nil {
		return s.pool.QueryRow(ctx, query, args...)
	}
	return s.sqldb.QueryRowContext(ctx, query, args...)
}

func (s *Store) query(ctx context.Context, query string, args ...any) (rowsIterator, error) {
	if s.pool != nil {
		rows, err := s.pool.Query(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		return pgxRowsWrap{rows}, nil
	}
	rows, err := s.sqldb.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlRowsWrap{rows}, nil
}

func (s *Store) beginTx(ctx context.Context) (txHandle, error) {
	if s.pool != nil {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		return pgxTxWrap{tx}, nil
	}
	tx, err := s.sqldb.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return sqlTxWrap{tx}, nil
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

func generateToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// EnsureShop upserts a shop record and ensures default shop_settings exist.
func (s *Store) EnsureShop(ctx context.Context, shop, accessToken string) (*Shop, error) {
	tx, err := s.beginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var out Shop
	err = tx.QueryRow(ctx, `
		INSERT INTO shops (shop, access_token, uninstalled_at)
		VALUES ($1, $2, NULL)
		ON CONFLICT (shop) DO UPDATE SET
			access_token = CASE WHEN EXCLUDED.access_token <> '' THEN EXCLUDED.access_token ELSE shops.access_token END,
			uninstalled_at = NULL
		RETURNING shop, access_token, plan, subscription_id, subscription_status, installed_at, uninstalled_at, onboarding_completed
	`, shop, accessToken).Scan(
		&out.Shop, &out.AccessToken, &out.Plan, &out.SubscriptionID,
		&out.SubscriptionStatus, &out.InstalledAt, &out.UninstalledAt, &out.OnboardingCompleted,
	)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO shop_settings (shop)
		VALUES ($1)
		ON CONFLICT (shop) DO NOTHING
	`, shop); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) GetShop(ctx context.Context, shop string) (*Shop, error) {
	var out Shop
	err := s.queryRow(ctx, `
		SELECT shop, access_token, plan, subscription_id, subscription_status, installed_at, uninstalled_at, onboarding_completed
		FROM shops WHERE shop = $1
	`, shop).Scan(
		&out.Shop, &out.AccessToken, &out.Plan, &out.SubscriptionID,
		&out.SubscriptionStatus, &out.InstalledAt, &out.UninstalledAt, &out.OnboardingCompleted,
	)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) MarkShopUninstalled(ctx context.Context, shop string) error {
	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		UPDATE shops
		SET access_token = '', uninstalled_at = CURRENT_TIMESTAMP
		WHERE shop = $1
	`, shop); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE alert_jobs
		SET status = 'failed', last_error = 'shop uninstalled', updated_at = CURRENT_TIMESTAMP
		WHERE shop = $1 AND status IN ('pending', 'processing')
	`, shop); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Store) CompleteOnboarding(ctx context.Context, shop string) error {
	_, err := s.exec(ctx, `
		UPDATE shops SET onboarding_completed = TRUE WHERE shop = $1
	`, shop)
	return err
}

func (s *Store) GetSettings(ctx context.Context, shop string) (*ShopSettings, error) {
	if _, err := s.EnsureShop(ctx, shop, ""); err != nil {
		return nil, err
	}
	var out ShopSettings
	err := s.queryRow(ctx, `
		SELECT shop, sender_name, reply_to_email, email_subject, email_body, brand_color, button_text, show_branding, updated_at
		FROM shop_settings WHERE shop = $1
	`, shop).Scan(
		&out.Shop, &out.SenderName, &out.ReplyToEmail, &out.EmailSubject,
		&out.EmailBody, &out.BrandColor, &out.ButtonText, &out.ShowBranding, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) UpdateSettings(ctx context.Context, shop string, in ShopSettings) (*ShopSettings, error) {
	if _, err := s.EnsureShop(ctx, shop, ""); err != nil {
		return nil, err
	}
	var out ShopSettings
	err := s.queryRow(ctx, `
		UPDATE shop_settings
		SET sender_name = $2,
			reply_to_email = $3,
			email_subject = $4,
			email_body = $5,
			brand_color = $6,
			button_text = $7,
			show_branding = $8,
			updated_at = CURRENT_TIMESTAMP
		WHERE shop = $1
		RETURNING shop, sender_name, reply_to_email, email_subject, email_body, brand_color, button_text, show_branding, updated_at
	`, shop, in.SenderName, in.ReplyToEmail, in.EmailSubject, in.EmailBody, in.BrandColor, in.ButtonText, in.ShowBranding).Scan(
		&out.Shop, &out.SenderName, &out.ReplyToEmail, &out.EmailSubject,
		&out.EmailBody, &out.BrandColor, &out.ButtonText, &out.ShowBranding, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateSubscriber inserts a waiting subscriber or returns the existing active subscription.
func (s *Store) CreateSubscriber(ctx context.Context, in Subscriber) (*Subscriber, error) {
	if _, err := s.EnsureShop(ctx, in.Shop, ""); err != nil {
		return nil, err
	}
	token := in.TrackingToken
	if token == "" {
		var err error
		token, err = generateToken()
		if err != nil {
			return nil, fmt.Errorf("generate tracking token: %w", err)
		}
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	var out Subscriber
	err := s.queryRow(ctx, `
		INSERT INTO subscribers (
			shop, product_id, variant_id, inventory_item_id,
			product_title, variant_title, product_handle, variant_image_url,
			email, status, tracking_token
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'waiting', $10)
		ON CONFLICT (shop, variant_id, lower(email)) WHERE status IN ('waiting', 'queued')
		DO UPDATE SET
			product_id = COALESCE(NULLIF(EXCLUDED.product_id, ''), subscribers.product_id),
			inventory_item_id = COALESCE(NULLIF(EXCLUDED.inventory_item_id, ''), subscribers.inventory_item_id),
			product_title = COALESCE(NULLIF(EXCLUDED.product_title, ''), subscribers.product_title),
			variant_title = COALESCE(NULLIF(EXCLUDED.variant_title, ''), subscribers.variant_title),
			product_handle = COALESCE(NULLIF(EXCLUDED.product_handle, ''), subscribers.product_handle),
			variant_image_url = COALESCE(NULLIF(EXCLUDED.variant_image_url, ''), subscribers.variant_image_url)
		RETURNING id, shop, product_id, variant_id, inventory_item_id,
			product_title, variant_title, product_handle, variant_image_url,
			email, status, tracking_token, notified_at, clicked_at, converted_order_id, recovered_cents, created_at
	`, in.Shop, in.ProductID, in.VariantID, in.InventoryItemID,
		in.ProductTitle, in.VariantTitle, in.ProductHandle, in.VariantImageURL,
		email, token,
	).Scan(
		&out.ID, &out.Shop, &out.ProductID, &out.VariantID, &out.InventoryItemID,
		&out.ProductTitle, &out.VariantTitle, &out.ProductHandle, &out.VariantImageURL,
		&out.Email, &out.Status, &out.TrackingToken, &out.NotifiedAt, &out.ClickedAt,
		&out.ConvertedOrderID, &out.RecoveredCents, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) ListSubscribers(ctx context.Context, shop, status, query string) ([]Subscriber, error) {
	sqlStr := `
		SELECT id, shop, product_id, variant_id, inventory_item_id,
			product_title, variant_title, product_handle, variant_image_url,
			email, status, tracking_token, notified_at, clicked_at, converted_order_id, recovered_cents, created_at
		FROM subscribers
		WHERE shop = $1
	`
	args := []any{shop}
	argIdx := 2

	if status != "" && status != "all" {
		sqlStr += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	if q := strings.TrimSpace(query); q != "" {
		sqlStr += fmt.Sprintf(" AND (lower(email) LIKE lower($%d) OR lower(product_title) LIKE lower($%d) OR lower(variant_title) LIKE lower($%d))", argIdx, argIdx, argIdx)
		args = append(args, "%"+q+"%")
		argIdx++
	}

	sqlStr += " ORDER BY created_at DESC LIMIT 500"

	rows, err := s.query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]Subscriber, 0)
	for rows.Next() {
		var sub Subscriber
		if err := rows.Scan(
			&sub.ID, &sub.Shop, &sub.ProductID, &sub.VariantID, &sub.InventoryItemID,
			&sub.ProductTitle, &sub.VariantTitle, &sub.ProductHandle, &sub.VariantImageURL,
			&sub.Email, &sub.Status, &sub.TrackingToken, &sub.NotifiedAt, &sub.ClickedAt,
			&sub.ConvertedOrderID, &sub.RecoveredCents, &sub.CreatedAt,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

func (s *Store) DeleteSubscriber(ctx context.Context, shop string, id int64) error {
	affected, err := s.exec(ctx, `DELETE FROM subscribers WHERE id = $1 AND shop = $2`, id, shop)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// RecordWebhookEvent inserts a webhook_id for idempotency. Returns true if inserted, false if duplicate.
func (s *Store) RecordWebhookEvent(ctx context.Context, webhookID, topic, shop string) (bool, error) {
	if webhookID == "" {
		return true, nil
	}
	affected, err := s.exec(ctx, `
		INSERT INTO webhook_events (webhook_id, topic, shop)
		VALUES ($1, $2, $3)
		ON CONFLICT (webhook_id) DO NOTHING
	`, webhookID, topic, shop)
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// EnqueueRestockAlerts atomically moves waiting subscribers for (shop, inventoryItemID) to queued and creates alert_jobs.
func (s *Store) EnqueueRestockAlerts(ctx context.Context, shop, inventoryItemID string) (int, error) {
	if shop == "" || inventoryItemID == "" {
		return 0, nil
	}
	tx, err := s.beginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		UPDATE subscribers
		SET status = 'queued'
		WHERE shop = $1 AND inventory_item_id = $2 AND status = 'waiting'
		RETURNING id
	`, shop, inventoryItemID)
	if err != nil {
		return 0, err
	}

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, id := range ids {
		if _, err := tx.Exec(ctx, `
			INSERT INTO alert_jobs (subscriber_id, shop, status)
			VALUES ($1, $2, 'pending')
		`, id, shop); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(ids), nil
}

// ClaimNextAlertJob claims one pending job (FOR UPDATE SKIP LOCKED on Postgres, mutex-serialized on SQLite).
func (s *Store) ClaimNextAlertJob(ctx context.Context) (*ClaimedAlertJob, error) {
	if s.sqldb != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
	}

	tx, err := s.beginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var jobID, subscriberID int64
	var shop string
	var attempts, maxAttempts int

	selectSQL := `
		SELECT id, subscriber_id, shop, attempts, max_attempts
		FROM alert_jobs
		WHERE status = 'pending' AND next_run_at <= $1
		ORDER BY next_run_at ASC, id ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`
	if s.sqldb != nil {
		selectSQL = `
			SELECT id, subscriber_id, shop, attempts, max_attempts
			FROM alert_jobs
			WHERE status = 'pending' AND next_run_at <= $1
			ORDER BY next_run_at ASC, id ASC
			LIMIT 1
		`
	}

	err = tx.QueryRow(ctx, selectSQL, time.Now().UTC()).Scan(&jobID, &subscriberID, &shop, &attempts, &maxAttempts)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	attempts++
	if _, err := tx.Exec(ctx, `
		UPDATE alert_jobs
		SET status = 'processing', attempts = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, jobID, attempts); err != nil {
		return nil, err
	}

	var out ClaimedAlertJob
	out.JobID = jobID
	out.SubscriberID = subscriberID
	out.Shop = shop
	out.Attempts = attempts
	out.MaxAttempts = maxAttempts

	err = tx.QueryRow(ctx, `
		SELECT
			sub.email, sub.product_title, sub.variant_title, sub.product_handle, sub.variant_id, sub.tracking_token,
			sh.plan,
			ss.sender_name, ss.reply_to_email, ss.email_subject, ss.email_body, ss.brand_color, ss.button_text, ss.show_branding
		FROM subscribers sub
		JOIN shops sh ON sh.shop = sub.shop
		LEFT JOIN shop_settings ss ON ss.shop = sub.shop
		WHERE sub.id = $1
	`, subscriberID).Scan(
		&out.Email, &out.ProductTitle, &out.VariantTitle, &out.ProductHandle, &out.VariantID, &out.TrackingToken,
		&out.Plan,
		&out.Settings.SenderName, &out.Settings.ReplyToEmail, &out.Settings.EmailSubject,
		&out.Settings.EmailBody, &out.Settings.BrandColor, &out.Settings.ButtonText, &out.Settings.ShowBranding,
	)
	if err != nil {
		return nil, err
	}
	out.Settings.Shop = shop

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) CountMonthlyAlertsSent(ctx context.Context, shop string) (int, error) {
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	var count int
	err := s.queryRow(ctx, `
		SELECT COUNT(*)
		FROM alert_jobs
		WHERE shop = $1
		  AND status = 'sent'
		  AND updated_at >= $2
	`, shop, monthStart).Scan(&count)
	return count, err
}

func (s *Store) MarkAlertJobSent(ctx context.Context, jobID, subscriberID int64) error {
	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		UPDATE alert_jobs
		SET status = 'sent', last_error = '', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, jobID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE subscribers
		SET status = 'notified', notified_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status IN ('waiting', 'queued')
	`, subscriberID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Store) MarkAlertJobRetry(ctx context.Context, jobID, subscriberID int64, errMsg string, nextRunAt time.Time, exhausted bool) error {
	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	status := "pending"
	if exhausted {
		status = "failed"
	}

	if _, err := tx.Exec(ctx, `
		UPDATE alert_jobs
		SET status = $2, last_error = $3, next_run_at = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, jobID, status, errMsg, nextRunAt); err != nil {
		return err
	}

	if exhausted {
		if _, err := tx.Exec(ctx, `
			UPDATE subscribers
			SET status = 'waiting'
			WHERE id = $1 AND status = 'queued'
		`, subscriberID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) RecordClickByToken(ctx context.Context, token string) (shop, productHandle, variantID string, err error) {
	err = s.queryRow(ctx, `
		UPDATE subscribers
		SET clicked_at = COALESCE(clicked_at, CURRENT_TIMESTAMP)
		WHERE tracking_token = $1
		RETURNING shop, product_handle, variant_id
	`, token).Scan(&shop, &productHandle, &variantID)
	if isNoRows(err) {
		return "", "", "", ErrNotFound
	}
	return shop, productHandle, variantID, err
}

func (s *Store) AttributeOrderConversion(ctx context.Context, shop, email, orderID string, variantTotalsCents map[string]int64) error {
	if email == "" || len(variantTotalsCents) == 0 {
		return nil
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	since7d := time.Now().UTC().AddDate(0, 0, -7)

	tx, err := s.beginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for variantID, cents := range variantTotalsCents {
		if _, err := tx.Exec(ctx, `
			UPDATE subscribers
			SET status = 'converted',
				converted_order_id = $4,
				recovered_cents = recovered_cents + $5
			WHERE id IN (
				SELECT id FROM subscribers
				WHERE shop = $1
				  AND lower(email) = $2
				  AND variant_id = $3
				  AND status = 'notified'
				  AND notified_at >= $6
				ORDER BY notified_at DESC
				LIMIT 1
			)
		`, shop, cleanEmail, variantID, orderID, cents, since7d); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) GetDashboard(ctx context.Context, shop string) (*DashboardData, error) {
	sh, err := s.EnsureShop(ctx, shop, "")
	if err != nil {
		return nil, err
	}

	var kpis DashboardKPIs
	var notified30d, clicked30d int
	since30d := time.Now().UTC().AddDate(0, 0, -30)

	err = s.queryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'waiting' THEN 1 ELSE 0 END), 0) AS waiting_subscribers,
			COALESCE(SUM(CASE WHEN notified_at >= $2 THEN 1 ELSE 0 END), 0) AS alerts_sent_30d,
			COALESCE(SUM(CASE WHEN notified_at >= $2 AND clicked_at IS NOT NULL THEN 1 ELSE 0 END), 0) AS clicked_30d,
			COALESCE(SUM(recovered_cents), 0) AS recovered_cents
		FROM subscribers
		WHERE shop = $1
	`, shop, since30d).Scan(&kpis.WaitingSubscribers, &notified30d, &clicked30d, &kpis.RecoveredCents)
	if err != nil {
		return nil, err
	}
	kpis.AlertsSent30d = notified30d
	if notified30d > 0 {
		kpis.ClickRate = float64(clicked30d) / float64(notified30d) * 100.0
	}

	var settingsUpdated bool
	_ = s.queryRow(ctx, `
		SELECT (email_subject <> '{{product_title}} is back in stock!' OR reply_to_email <> '' OR sender_name <> 'Store Team')
		FROM shop_settings WHERE shop = $1
	`, shop).Scan(&settingsUpdated)

	onboarding := OnboardingState{
		ThemeEmbedEnabled:  sh.OnboardingCompleted,
		SettingsConfigured: settingsUpdated || sh.OnboardingCompleted,
		PlanSelected:       sh.Plan == "pro" || sh.OnboardingCompleted,
	}

	rows, err := s.query(ctx, `
		SELECT id, email, product_title, variant_title, status, recovered_cents, notified_at, clicked_at, created_at
		FROM subscribers
		WHERE shop = $1
		ORDER BY COALESCE(notified_at, created_at) DESC
		LIMIT 15
	`, shop)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]RecentEvent, 0)
	for rows.Next() {
		var ev RecentEvent
		if err := rows.Scan(
			&ev.ID, &ev.Email, &ev.ProductTitle, &ev.VariantTitle,
			&ev.Status, &ev.RecoveredCents, &ev.NotifiedAt, &ev.ClickedAt, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &DashboardData{
		KPIs:         kpis,
		Onboarding:   onboarding,
		RecentEvents: events,
	}, nil
}

func (s *Store) GetBillingStatus(ctx context.Context, shop string) (*BillingStatus, error) {
	sh, err := s.EnsureShop(ctx, shop, "")
	if err != nil {
		return nil, err
	}
	used, err := s.CountMonthlyAlertsSent(ctx, shop)
	if err != nil {
		return nil, err
	}
	limit := FreeTierMonthlyLimit
	if sh.Plan == "pro" {
		limit = 0
	}
	return &BillingStatus{
		Plan:               sh.Plan,
		SubscriptionID:     sh.SubscriptionID,
		SubscriptionStatus: sh.SubscriptionStatus,
		AlertsUsedMonth:    used,
		AlertsLimit:        limit,
	}, nil
}

func (s *Store) UpdateShopSubscription(ctx context.Context, shop, plan, subID, status string) error {
	_, err := s.exec(ctx, `
		UPDATE shops
		SET plan = $2, subscription_id = $3, subscription_status = $4
		WHERE shop = $1
	`, shop, plan, subID, status)
	return err
}

func (s *Store) RedactCustomer(ctx context.Context, shop, email string) error {
	if email == "" {
		return nil
	}
	_, err := s.exec(ctx, `
		DELETE FROM subscribers WHERE shop = $1 AND lower(email) = $2
	`, shop, strings.ToLower(strings.TrimSpace(email)))
	return err
}

func (s *Store) RedactShop(ctx context.Context, shop string) error {
	_, err := s.exec(ctx, `DELETE FROM shops WHERE shop = $1`, shop)
	return err
}

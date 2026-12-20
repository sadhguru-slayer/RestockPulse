CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS shops (
    shop TEXT PRIMARY KEY,
    access_token TEXT NOT NULL DEFAULT '',
    plan TEXT NOT NULL DEFAULT 'free',
    subscription_id TEXT NOT NULL DEFAULT '',
    subscription_status TEXT NOT NULL DEFAULT 'inactive',
    installed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    uninstalled_at DATETIME,
    onboarding_completed BOOLEAN NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS shop_settings (
    shop TEXT PRIMARY KEY REFERENCES shops(shop) ON DELETE CASCADE,
    sender_name TEXT NOT NULL DEFAULT 'Store Team',
    reply_to_email TEXT NOT NULL DEFAULT '',
    email_subject TEXT NOT NULL DEFAULT '{{product_title}} is back in stock!',
    email_body TEXT NOT NULL DEFAULT 'Good news! {{product_title}} ({{variant_title}}) at {{shop_name}} is back in stock. Grab yours before it sells out again: {{product_url}}',
    brand_color TEXT NOT NULL DEFAULT '#111827',
    button_text TEXT NOT NULL DEFAULT 'Shop Now',
    show_branding BOOLEAN NOT NULL DEFAULT 1,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS subscribers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    shop TEXT NOT NULL REFERENCES shops(shop) ON DELETE CASCADE,
    product_id TEXT NOT NULL DEFAULT '',
    variant_id TEXT NOT NULL,
    inventory_item_id TEXT NOT NULL DEFAULT '',
    product_title TEXT NOT NULL DEFAULT '',
    variant_title TEXT NOT NULL DEFAULT '',
    product_handle TEXT NOT NULL DEFAULT '',
    variant_image_url TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'waiting',
    tracking_token TEXT NOT NULL UNIQUE,
    notified_at DATETIME,
    clicked_at DATETIME,
    converted_order_id TEXT NOT NULL DEFAULT '',
    recovered_cents INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_subscribers_unique_active
    ON subscribers (shop, variant_id, lower(email))
    WHERE status IN ('waiting', 'queued');

CREATE INDEX IF NOT EXISTS idx_subscribers_shop_status
    ON subscribers (shop, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_subscribers_inventory
    ON subscribers (shop, inventory_item_id)
    WHERE status = 'waiting';

CREATE TABLE IF NOT EXISTS alert_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subscriber_id INTEGER NOT NULL REFERENCES subscribers(id) ON DELETE CASCADE,
    shop TEXT NOT NULL REFERENCES shops(shop) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 5,
    next_run_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_error TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_alert_jobs_poll
    ON alert_jobs (status, next_run_at)
    WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS webhook_events (
    webhook_id TEXT PRIMARY KEY,
    topic TEXT NOT NULL,
    shop TEXT NOT NULL,
    received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

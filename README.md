# RestockPulse

**RestockPulse** is a Back-in-Stock Alerts Shopify embedded app built with a Go backend, PostgreSQL durable job queue, Vite + React + Polaris embedded admin UI, and an Online Store 2.0 Theme App Extension.

## Architecture

- **Backend (`backend/`)**: Go single binary serving the Admin REST API, App Bridge v4 JWT authentication & token exchange, HMAC-verified webhooks (`app/uninstalled`, `inventory_levels/update`, `orders/create`, `app_subscriptions/update`, GDPR compliance), App Proxy (`/proxy/subscribe`), click tracking (`/r/{token}`), background alert worker (`FOR UPDATE SKIP LOCKED`), and the compiled React SPA.
- **Database**: PostgreSQL (`pgx/v5`) with embedded SQL migrations.
- **Frontend (`frontend/`)**: Vite + React + TypeScript + Shopify Polaris + App Bridge v4.
- **Storefront Extension (`extensions/restock-widget/`)**: Online Store 2.0 product app block (`notify-button.liquid`) and app embed (`notify-embed.liquid`).

---

## Required Environment Variables

> **Note:** Do not commit or store secrets in `.env` files. Pass environment variables via your shell locally or `railway variables set` in production.

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `SHOPIFY_API_KEY` | Yes | Shopify App Client ID |
| `SHOPIFY_API_SECRET` | Yes | Shopify App Client Secret (HMAC & JWT verification) |
| `APP_URL` | Yes | Public HTTPS base URL of the deployed app (used for tracking links & redirects) |
| `PORT` | No | HTTP listen port (default `8080`) |
| `RESEND_API_KEY` | No | Resend API key for sending emails; if unset, emails are logged to stdout |
| `RESEND_FROM_EMAIL` | No | Verified sender email address for Resend |

---

## Local Development

1. **Install root & frontend dependencies:**
   ```powershell
   npm install
   npm --prefix frontend install
   ```

2. **Set shell environment variables (PowerShell example):**
   ```powershell
   $env:DATABASE_URL="postgres://postgres:postgres@localhost:5432/restockpulse?sslmode=disable"
   $env:SHOPIFY_API_KEY="<your-client-id>"
   $env:SHOPIFY_API_SECRET="<your-client-secret>"
   $env:APP_URL="http://localhost:8080"
   ```

3. **Run backend and frontend dev servers:**
   ```powershell
   npm run dev:backend
   npm run dev:frontend
   ```

4. **Check Shopify CLI:**
   ```powershell
   npx shopify version
   ```

---

## Test & Build Commands

- **Backend tests:**
  ```powershell
  npm run test:backend
  ```
- **Frontend typecheck & build:**
  ```powershell
  npm --prefix frontend run typecheck
  npm run build:frontend
  ```
- **Docker build:**
  ```powershell
  docker build -t restockpulse:latest .
  ```

---

## Production Deployment Runbook (Railway + Shopify CLI)

1. **Authenticate with Railway:**
   ```powershell
   railway login
   railway init
   railway add --database postgres
   ```

2. **Set production environment variables:**
   ```powershell
   railway variables set SHOPIFY_API_KEY="<client_id>" SHOPIFY_API_SECRET="<client_secret>" APP_URL="https://<your-domain>.up.railway.app"
   ```

3. **Deploy container to Railway:**
   ```powershell
   railway up --detach
   ```
   Verify `GET https://<your-domain>.up.railway.app/health` returns HTTP `200 OK`.

4. **Update `shopify.app.toml`:**
   Set `client_id`, `application_url`, `[auth].redirect_urls`, and `[app_proxy].url` (`https://<your-domain>.up.railway.app/proxy`) to match your live Railway domain.

5. **Deploy app configuration & Theme App Extension:**
   ```powershell
   npx shopify app config link
   npx shopify app deploy
   ```
# RestockPulse

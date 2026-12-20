# RestockPulse

**RestockPulse** is a Back-in-Stock Alerts Shopify embedded app built with a Go backend, PostgreSQL/SQLite durable job queue, Vite + React + Polaris embedded admin UI, and an Online Store 2.0 Theme App Extension.

## Architecture

- **Backend (`backend/`)**: Go single binary serving the Admin REST API, App Bridge v4 JWT authentication & token exchange, `/auth/callback`, public `/privacy` and `/terms` pages, HMAC-verified webhooks (`app/uninstalled`, `inventory_levels/update`, `orders/create`, `app_subscriptions/update`, GDPR compliance), App Proxy (`/proxy/subscribe`), click tracking (`/r/{token}`), background alert worker, and the compiled React SPA.
- **Database**:
  - **Local / Single-Node Production (Render Persistent Disk)**: Pure-Go SQLite (`modernc.org/sqlite`) when `DATABASE_URL` is empty, `sqlite://...`, or `file:...` (defaults to `restockpulse.db`).
  - **Managed Postgres**: PostgreSQL (`pgx/v5`) with `FOR UPDATE SKIP LOCKED` when `DATABASE_URL` starts with `postgres://` or `postgresql://`.
- **Frontend (`frontend/`)**: Vite + React + TypeScript + Shopify Polaris + App Bridge v4.
- **Storefront Extension (`extensions/restock-widget/`)**: Online Store 2.0 product app block (`notify-button.liquid`) and app embed (`notify-embed.liquid`).

---

## Required Environment Variables

> **Note:** Do not commit or store secrets in `.env` files. Pass environment variables via your shell locally or via your hosting provider's dashboard/CLI in production.

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | No | `postgres://...` for PostgreSQL, or `file:/data/restockpulse.db` for SQLite (defaults to `restockpulse.db`) |
| `SHOPIFY_API_KEY` | Yes | Shopify App Client ID |
| `SHOPIFY_API_SECRET` | Yes | Shopify App Client Secret (HMAC & JWT verification) |
| `APP_URL` | Yes | Public HTTPS base URL of the deployed app (used for tracking links & redirects) |
| `PORT` | No | HTTP listen port (default `8080`) |
| `RESEND_API_KEY` | No | Resend API key for sending emails; if unset, emails are logged to stdout |
| `FROM_EMAIL` | No | Verified sender email address for Resend (e.g. `RestockPulse <alerts@example.com>`) |
| `FRONTEND_DIST` | No | Path to built frontend assets (default `frontend/dist`) |

---

## Local Development

1. **Install root & frontend dependencies:**
   ```powershell
   npm install
   npm --prefix frontend install
   ```

2. **Set shell environment variables (PowerShell example):**
   ```powershell
   $env:SHOPIFY_API_KEY="<your-client-id>"
   $env:SHOPIFY_API_SECRET="<your-client-secret>"
   $env:APP_URL="http://localhost:8080"
   # Optional: omit DATABASE_URL to use local SQLite (restockpulse.db)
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

## Production Deployment Runbook (Render + Shopify CLI)

`render.yaml` configures a Docker web service with a persistent disk mounted at `/data` and `DATABASE_URL=file:/data/restockpulse.db` (SQLite), plus `/health` healthchecks.

1. **Create the Render Blueprint / Web Service:**
   - Connect your repository in Render using `render.yaml`.
   - Render attaches the `restockpulse-data` persistent disk at `/data` and builds via `Dockerfile`.

2. **Set secret environment variables in Render:**
   - `APP_URL`: `https://<your-service>.onrender.com`
   - `SHOPIFY_API_KEY`: `<client_id>`
   - `SHOPIFY_API_SECRET`: `<client_secret>`
   - `RESEND_API_KEY` (optional) and `FROM_EMAIL`

3. **Verify health & compliance endpoints:**
   - `GET https://<your-service>.onrender.com/health` → `200 OK`
   - `GET https://<your-service>.onrender.com/privacy` → Privacy Policy page
   - `GET https://<your-service>.onrender.com/terms` → Terms of Service page
   - `GET https://<your-service>.onrender.com/auth/callback` → OAuth/App callback redirect

4. **Update `shopify.app.toml`:**
   Set `client_id`, `application_url`, `[auth].redirect_urls` (`https://<your-service>.onrender.com/auth/callback`), and `[app_proxy].url` (`https://<your-service>.onrender.com/proxy`) to match your live Render URL.

5. **Deploy app configuration & Theme App Extension:**
   ```powershell
   npx shopify app config link
   npx shopify app deploy
   ```

> **Alternative (Railway):** `railway.json` is also included as an optional/alternative deployment configuration for Railway (Docker build + `/health` healthcheck + `ON_FAILURE` restart policy).

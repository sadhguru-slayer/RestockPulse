package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/httpapi"
	"github.com/sadguru/restockpulse/backend/internal/mailer"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
	"github.com/sadguru/restockpulse/backend/internal/worker"
)

func main() {
	cfg := config.Load()
	if cfg.ShopifyAPISecret == "" {
		log.Println("WARNING: SHOPIFY_API_SECRET is empty; HMAC/JWT verification is disabled for local dev and will fail closed if APP_URL uses https://")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := db.ConnectStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer store.Close()

	shopifyClient := shopify.NewClient()
	mailClient := mailer.New(cfg.ResendAPIKey)

	alertWorker := worker.New(store, mailClient, cfg.AppURL, cfg.FromEmail)
	go alertWorker.Start(ctx)

	router := httpapi.NewRouter(cfg, store, shopifyClient)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("RestockPulse Go backend listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down RestockPulse backend...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}

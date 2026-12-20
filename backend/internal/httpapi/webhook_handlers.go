package httpapi

import (
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

type WebhookHandler struct {
	cfg   config.Config
	store *db.Store
}

func NewWebhookHandler(cfg config.Config, store *db.Store) *WebhookHandler {
	return &WebhookHandler{cfg: cfg, store: store}
}

func (h *WebhookHandler) verifyAndRead(w http.ResponseWriter, r *http.Request) ([]byte, string, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return nil, "", false
	}

	if h.cfg.ShopifyAPISecret != "" {
		sig := r.Header.Get("X-Shopify-Hmac-Sha256")
		if !shopify.VerifyWebhookHMAC(body, sig, h.cfg.ShopifyAPISecret) {
			http.Error(w, "invalid webhook signature", http.StatusUnauthorized)
			return nil, "", false
		}
	} else if strings.HasPrefix(h.cfg.AppURL, "https://") {
		log.Printf("ERROR: SHOPIFY_API_SECRET is not set in HTTPS environment; rejecting webhook")
		http.Error(w, "webhook verification misconfigured", http.StatusUnauthorized)
		return nil, "", false
	}

	shop := strings.TrimSpace(r.Header.Get("X-Shopify-Shop-Domain"))
	webhookID := strings.TrimSpace(r.Header.Get("X-Shopify-Webhook-Id"))
	topic := strings.TrimSpace(r.Header.Get("X-Shopify-Topic"))

	if webhookID != "" {
		isNew, err := h.store.RecordWebhookEvent(r.Context(), webhookID, topic, shop)
		if err != nil {
			log.Printf("webhook dedupe error: %v", err)
		} else if !isNew {
			w.WriteHeader(http.StatusOK)
			return nil, "", false
		}
	}

	return body, shop, true
}

func (h *WebhookHandler) HandleInventoryUpdate(w http.ResponseWriter, r *http.Request) {
	body, shop, ok := h.verifyAndRead(w, r)
	if !ok {
		return
	}

	var payload struct {
		InventoryItemID int64 `json:"inventory_item_id"`
		Available       int   `json:"available"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if shop != "" && payload.InventoryItemID > 0 && payload.Available > 0 {
		itemID := strconv.FormatInt(payload.InventoryItemID, 10)
		count, err := h.store.EnqueueRestockAlerts(r.Context(), shop, itemID)
		if err != nil {
			log.Printf("enqueue restock alerts error (shop=%s item=%s): %v", shop, itemID, err)
		} else if count > 0 {
			log.Printf("enqueued %d restock alerts for shop=%s item=%s", count, shop, itemID)
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) HandleOrdersCreate(w http.ResponseWriter, r *http.Request) {
	body, shop, ok := h.verifyAndRead(w, r)
	if !ok {
		return
	}

	var payload struct {
		ID       int64  `json:"id"`
		Email    string `json:"email"`
		Customer struct {
			Email string `json:"email"`
		} `json:"customer"`
		LineItems []struct {
			VariantID int64  `json:"variant_id"`
			Price     string `json:"price"`
			Quantity  int64  `json:"quantity"`
		} `json:"line_items"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(payload.Email)
	if email == "" {
		email = strings.TrimSpace(payload.Customer.Email)
	}
	if shop == "" || email == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	variantTotals := make(map[string]int64)
	for _, li := range payload.LineItems {
		if li.VariantID <= 0 {
			continue
		}
		priceFloat, err := strconv.ParseFloat(li.Price, 64)
		if err != nil {
			continue
		}
		qty := li.Quantity
		if qty <= 0 {
			qty = 1
		}
		cents := int64(math.Round(priceFloat*100)) * qty
		vid := strconv.FormatInt(li.VariantID, 10)
		variantTotals[vid] += cents
	}

	if len(variantTotals) > 0 {
		orderID := strconv.FormatInt(payload.ID, 10)
		if err := h.store.AttributeOrderConversion(r.Context(), shop, email, orderID, variantTotals); err != nil {
			log.Printf("attribute order conversion error (shop=%s order=%s): %v", shop, orderID, err)
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) HandleAppUninstalled(w http.ResponseWriter, r *http.Request) {
	_, shop, ok := h.verifyAndRead(w, r)
	if !ok {
		return
	}
	if shop != "" {
		if err := h.store.MarkShopUninstalled(r.Context(), shop); err != nil {
			log.Printf("mark shop uninstalled error (shop=%s): %v", shop, err)
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) HandleAppSubscriptions(w http.ResponseWriter, r *http.Request) {
	body, shop, ok := h.verifyAndRead(w, r)
	if !ok {
		return
	}

	var payload struct {
		AppSubscription struct {
			AdminGraphqlAPIID string `json:"admin_graphql_api_id"`
			Status            string `json:"status"`
			Name              string `json:"name"`
		} `json:"app_subscription"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && shop != "" {
		plan := "free"
		if strings.EqualFold(payload.AppSubscription.Status, "ACTIVE") {
			plan = "pro"
		}
		if err := h.store.UpdateShopSubscription(
			r.Context(), shop, plan,
			payload.AppSubscription.AdminGraphqlAPIID,
			strings.ToLower(payload.AppSubscription.Status),
		); err != nil {
			log.Printf("update shop subscription error (shop=%s): %v", shop, err)
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) HandleCompliance(w http.ResponseWriter, r *http.Request) {
	body, shop, ok := h.verifyAndRead(w, r)
	if !ok {
		return
	}

	topic := strings.TrimSpace(r.Header.Get("X-Shopify-Topic"))
	var payload struct {
		ShopDomain string `json:"shop_domain"`
		Customer   struct {
			Email string `json:"email"`
		} `json:"customer"`
	}
	_ = json.Unmarshal(body, &payload)
	if shop == "" {
		shop = payload.ShopDomain
	}

	switch topic {
	case "customers/data_request":
		log.Printf("[GDPR] customers/data_request shop=%s email=%s", shop, payload.Customer.Email)
	case "customers/redact":
		if shop != "" && payload.Customer.Email != "" {
			if err := h.store.RedactCustomer(r.Context(), shop, payload.Customer.Email); err != nil {
				log.Printf("[GDPR] customers/redact error: %v", err)
			}
		}
	case "shop/redact":
		if shop != "" {
			if err := h.store.RedactShop(r.Context(), shop); err != nil {
				log.Printf("[GDPR] shop/redact error: %v", err)
			}
		}
	}

	w.WriteHeader(http.StatusOK)
}

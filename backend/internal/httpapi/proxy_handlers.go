package httpapi

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

type ProxyHandler struct {
	cfg     config.Config
	store   *db.Store
	shopify *shopify.Client
}

func NewProxyHandler(cfg config.Config, store *db.Store, shopifyClient *shopify.Client) *ProxyHandler {
	return &ProxyHandler{cfg: cfg, store: store, shopify: shopifyClient}
}

func (h *ProxyHandler) HandleSubscribe(w http.ResponseWriter, r *http.Request) {
	if h.cfg.ShopifyAPISecret != "" {
		if !shopify.VerifyAppProxySignature(r.URL.Query(), h.cfg.ShopifyAPISecret) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid app proxy signature"})
			return
		}
	} else if strings.HasPrefix(h.cfg.AppURL, "https://") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "app proxy verification misconfigured"})
		return
	}

	var req struct {
		Shop            string `json:"shop"`
		ProductID       string `json:"product_id"`
		VariantID       string `json:"variant_id"`
		InventoryItemID string `json:"inventory_item_id"`
		ProductTitle    string `json:"product_title"`
		VariantTitle    string `json:"variant_title"`
		ProductHandle   string `json:"product_handle"`
		VariantImageURL string `json:"variant_image_url"`
		Email           string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	shop := strings.TrimSpace(r.URL.Query().Get("shop"))
	if shop == "" {
		shop = strings.TrimSpace(req.Shop)
	}
	if shop == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "shop is required"})
		return
	}

	addr, err := mail.ParseAddress(strings.TrimSpace(req.Email))
	if err != nil || addr.Address == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid email is required"})
		return
	}

	variantID := strings.TrimSpace(req.VariantID)
	if variantID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "variant_id is required"})
		return
	}

	subIn := db.Subscriber{
		Shop:            shop,
		ProductID:       shopify.ExtractNumericID(strings.TrimSpace(req.ProductID)),
		VariantID:       shopify.ExtractNumericID(variantID),
		InventoryItemID: shopify.ExtractNumericID(strings.TrimSpace(req.InventoryItemID)),
		ProductTitle:    strings.TrimSpace(req.ProductTitle),
		VariantTitle:    strings.TrimSpace(req.VariantTitle),
		ProductHandle:   strings.TrimSpace(req.ProductHandle),
		VariantImageURL: strings.TrimSpace(req.VariantImageURL),
		Email:           addr.Address,
	}

	if subIn.InventoryItemID == "" {
		if shopRec, sErr := h.store.GetShop(r.Context(), shop); sErr == nil && shopRec.AccessToken != "" {
			if info, gErr := h.shopify.GetVariantByID(r.Context(), shop, shopRec.AccessToken, subIn.VariantID); gErr == nil {
				if subIn.ProductID == "" {
					subIn.ProductID = info.ProductID
				}
				if subIn.InventoryItemID == "" {
					subIn.InventoryItemID = info.InventoryItemID
				}
				if subIn.ProductTitle == "" {
					subIn.ProductTitle = info.ProductTitle
				}
				if subIn.VariantTitle == "" {
					subIn.VariantTitle = info.VariantTitle
				}
				if subIn.ProductHandle == "" {
					subIn.ProductHandle = info.ProductHandle
				}
				if subIn.VariantImageURL == "" {
					subIn.VariantImageURL = info.ImageURL
				}
			}
		}
	}

	sub, err := h.store.CreateSubscriber(r.Context(), subIn)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":         true,
		"subscriber": sub,
	})
}

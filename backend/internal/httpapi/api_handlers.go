package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/sadguru/restockpulse/backend/internal/config"
	"github.com/sadguru/restockpulse/backend/internal/db"
	"github.com/sadguru/restockpulse/backend/internal/shopify"
)

type APIHandler struct {
	cfg     config.Config
	store   *db.Store
	shopify *shopify.Client
}

func NewAPIHandler(cfg config.Config, store *db.Store, shopifyClient *shopify.Client) *APIHandler {
	return &APIHandler{cfg: cfg, store: store, shopify: shopifyClient}
}

func (h *APIHandler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	data, err := h.store.GetDashboard(r.Context(), shop)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (h *APIHandler) HandleOnboardingComplete(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	if err := h.store.CompleteOnboarding(r.Context(), shop); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"onboarding_completed": true})
}

func (h *APIHandler) HandleListSubscribers(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	status := r.URL.Query().Get("status")
	q := r.URL.Query().Get("q")

	subs, err := h.store.ListSubscribers(r.Context(), shop, status, q)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"subscribers": subs,
		"total":       len(subs),
	})
}

func (h *APIHandler) HandleDeleteSubscriber(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid subscriber id"})
		return
	}

	if err := h.store.DeleteSubscriber(r.Context(), shop, id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "subscriber not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandler) HandleExportSubscribers(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	status := r.URL.Query().Get("status")
	q := r.URL.Query().Get("q")

	subs, err := h.store.ListSubscribers(r.Context(), shop, status, q)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="restockpulse-subscribers.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "email", "product_title", "variant_title", "variant_id", "status", "recovered_cents", "created_at"})
	for _, s := range subs {
		_ = cw.Write([]string{
			strconv.FormatInt(s.ID, 10),
			s.Email,
			s.ProductTitle,
			s.VariantTitle,
			s.VariantID,
			s.Status,
			strconv.FormatInt(s.RecoveredCents, 10),
			s.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}
	cw.Flush()
}

func (h *APIHandler) HandleGetSettings(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	settings, err := h.store.GetSettings(r.Context(), shop)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (h *APIHandler) HandleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	var in db.ShopSettings
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if strings.TrimSpace(in.EmailSubject) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email_subject is required"})
		return
	}

	updated, err := h.store.UpdateSettings(r.Context(), shop, in)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *APIHandler) HandleBillingStatus(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	shopRec, err := h.store.GetShop(r.Context(), shop)
	if err == nil && shopRec.AccessToken != "" {
		if activeSubs, gErr := h.shopify.GetActiveSubscriptions(r.Context(), shop, shopRec.AccessToken); gErr == nil {
			if len(activeSubs) > 0 {
				sub := activeSubs[0]
				plan := "free"
				if strings.EqualFold(sub.Status, "ACTIVE") {
					plan = "pro"
				}
				_ = h.store.UpdateShopSubscription(r.Context(), shop, plan, sub.ID, strings.ToLower(sub.Status))
			} else if shopRec.Plan == "pro" {
				_ = h.store.UpdateShopSubscription(r.Context(), shop, "free", "", "cancelled")
			}
		}
	}

	status, err := h.store.GetBillingStatus(r.Context(), shop)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *APIHandler) HandleBillingSubscribe(w http.ResponseWriter, r *http.Request) {
	shop := ShopFromContext(r.Context())
	shopRec, err := h.store.GetShop(r.Context(), shop)
	if err != nil || shopRec.AccessToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "shop access token unavailable; reload app in Shopify Admin"})
		return
	}

	returnURL := fmt.Sprintf("https://%s/admin/apps/%s", shop, h.cfg.ShopifyAPIKey)
	if h.cfg.AppURL != "" && h.cfg.ShopifyAPIKey == "" {
		returnURL = h.cfg.AppURL
	}

	confirmURL, subID, err := h.shopify.CreateAppSubscription(r.Context(), shop, shopRec.AccessToken, returnURL, h.cfg.BillingTest)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	if subID != "" {
		_ = h.store.UpdateShopSubscription(r.Context(), shop, shopRec.Plan, subID, "pending")
	}
	writeJSON(w, http.StatusOK, map[string]string{"confirmation_url": confirmURL})
}

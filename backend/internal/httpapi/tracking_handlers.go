package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sadguru/restockpulse/backend/internal/db"
)

type TrackingHandler struct {
	store *db.Store
}

func NewTrackingHandler(store *db.Store) *TrackingHandler {
	return &TrackingHandler{store: store}
}

func (h *TrackingHandler) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	shop, handle, variantID, err := h.store.RecordClickByToken(r.Context(), token)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	target := fmt.Sprintf("https://%s", shop)
	if handle != "" {
		target = fmt.Sprintf("https://%s/products/%s", shop, handle)
		if variantID != "" {
			target += "?variant=" + variantID
		}
	}
	http.Redirect(w, r, target, http.StatusFound)
}

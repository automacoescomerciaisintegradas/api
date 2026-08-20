package group

import (
	"encoding/json"
	"net/http"

	"api-iau2/internal/common/legacy"
)

type Handler struct {
	legacyClient *legacy.HTTPClient
}

func NewHandler(legacyClient *legacy.HTTPClient) *Handler {
	return &Handler{legacyClient: legacyClient}
}

func (h *Handler) ProxyGroup(w http.ResponseWriter, r *http.Request) {
	if h.legacyClient == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error":   "legacy_unavailable",
			"message": "Legacy API not configured",
		})
		return
	}

	path := r.URL.Path

	respBody, status, err := h.legacyClient.DoJSON(r.Context(), r.Method, path, nil)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(respBody)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

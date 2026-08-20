package message

import (
	"encoding/json"
	"io"
	"net/http"

	"api-iau2/internal/common/legacy"
)

type Handler struct {
	legacyClient *legacy.HTTPClient
}

func NewHandler(legacyClient *legacy.HTTPClient) *Handler {
	return &Handler{legacyClient: legacyClient}
}

func (h *Handler) ProxyMessage(w http.ResponseWriter, r *http.Request) {
	if h.legacyClient == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error":   "legacy_unavailable",
			"message": "Legacy API not configured",
		})
		return
	}

	// r.URL.Path will be something like /v1/message/sendText/instanceName
	path := r.URL.Path

	var body any
	if r.Method == http.MethodPost {
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil && err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
			return
		}
	}

	respBody, status, err := h.legacyClient.DoJSON(r.Context(), r.Method, path, body)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(respBody)
}

func (h *Handler) ResolveLinks(w http.ResponseWriter, r *http.Request) {
	if h.legacyClient == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error":   "legacy_unavailable",
			"message": "Legacy API not configured",
		})
		return
	}

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	var body any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}

	respBody, status, err := h.legacyClient.DoJSON(r.Context(), http.MethodPost, "/api/iau2-api/channels/resolve-links", body)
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

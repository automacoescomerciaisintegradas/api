package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"api-iau2/internal/common/legacy"
)

type Handler struct {
	legacyClient    *legacy.HTTPClient
	legacyCRMClient *legacy.HTTPClient
}

func NewHandler(legacyClient, legacyCRMClient *legacy.HTTPClient) *Handler {
	return &Handler{
		legacyClient:    legacyClient,
		legacyCRMClient: legacyCRMClient,
	}
}

func (h *Handler) ProxyRequest(w http.ResponseWriter, r *http.Request) {
	client := h.legacyClient
	path := r.URL.Path

	// Route specific CRM paths to the CRM backend
	if strings.HasPrefix(path, "/api/crm") || strings.HasPrefix(path, "/v1/crm/leads") {
		if h.legacyCRMClient != nil {
			client = h.legacyCRMClient
		}
	}

	if client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error":   "legacy_unavailable",
			"message": "Legacy API not configured",
		})
		return
	}

	var body any
	if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil && err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
			return
		}
	}

	// Forward all headers from the original request
	headers := make(http.Header)
	for key, values := range r.Header {
		// Skip hop-by-hop headers if needed, but for a simple proxy this is usually fine
		if key == "Content-Length" || key == "Connection" || key == "Host" {
			continue
		}
		for _, value := range values {
			headers.Add(key, value)
		}
	}

	respBody, status, err := client.DoJSONWithHeaders(r.Context(), r.Method, path, body, headers)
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

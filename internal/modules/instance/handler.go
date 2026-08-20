package instance

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Handler struct {
	service *Service
}

type createRequest struct {
	InstanceName string `json:"instanceName"`
}

type pairPhoneRequest struct {
	PhoneNumber string `json:"phoneNumber"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) FetchInstances(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"error": "method_not_allowed",
		})
		return
	}

	items, err := h.service.FetchInstances(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error":   "fetch_instances_failed",
			"message": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}

	item, err := h.service.CreateInstance(r.Context(), req.InstanceName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error":   "create_instance_failed",
			"message": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) ConnectionState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := extractParam(r.URL.Path, "/v1/instance/connectionState/")
	item, err := h.service.GetConnectionState(r.Context(), name)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) LegacyConnectionState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := extractParam(r.URL.Path, "/api/instance/connectionState/")
	item, err := h.service.GetConnectionState(r.Context(), name)
	if err != nil {
		handleError(w, err)
		return
	}

	state := "disconnected"
	if item.Instance.Status == "connected" {
		state = "open"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"instance": item.Instance.InstanceName,
		"state":    state,
	})
}

func extractParam(path, prefix string) string {
	return strings.TrimPrefix(path, prefix)
}

func handleError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrNotFound) {
		status = http.StatusNotFound
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func (h *Handler) LogoutInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/v1/instance/logout/")
	item, err := h.service.LogoutInstance(r.Context(), name)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) LegacyLogoutInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/api/instance/logout/")
	item, err := h.service.LogoutInstance(r.Context(), name)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"instance": item.Instance.InstanceName,
		"message":  "Logged out successfully",
		"state":    "close",
	})
}

func (h *Handler) DeleteInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/v1/instance/delete/")
	if err := h.service.DeleteInstance(r.Context(), name); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) PairPhone(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/api/instance/pairPhone/")

	var payload pairPhoneRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}

	response, status, err := h.service.PairPhone(r.Context(), name, payload.PhoneNumber)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, status, response)
}

func (h *Handler) GetSIP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/instance/sip/")
	inst, err := h.service.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "instance_not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	if inst.SIPHost == "" && inst.SIPUser == "" {
		writeJSON(w, http.StatusOK, map[string]any{"sipConfig": nil})
		return
	}

	provider := "telnyx"
	if inst.SIPHost != "" && inst.SIPHost != "sip.telnyx.com" {
		provider = "custom"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sipConfig": map[string]any{
			"provider":    provider,
			"mode":        provider,
			"host":        inst.SIPHost,
			"username":    inst.SIPUser,
			"password":    inst.SIPPassword,
			"destination": inst.SIPDestination,
		},
	})
}

func (h *Handler) GetWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/instance/webhook/")
	inst, err := h.service.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "instance_not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"webhookUrl":     inst.WebhookURL,
		"webhookToken":   inst.WebhookToken,
		"sipDestination": inst.SIPDestination,
	})
}

func (h *Handler) UpdateInstance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/instance/update/")

	// Fetch existing record first
	inst, err := h.service.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "instance_not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	var req struct {
		WebhookURL     *string `json:"webhookUrl"`
		WebhookToken   *string `json:"webhookToken"`
		SIPDestination *string `json:"sipDestination"`
		SIPProvider    *string `json:"sipProvider"`
		SIPHost        *string `json:"sipHost"`
		SIPUser        *string `json:"sipUser"`
		SIPPassword    *string `json:"sipPassword"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}

	// Determine fields to update
	webhookURL := inst.WebhookURL
	if req.WebhookURL != nil {
		webhookURL = *req.WebhookURL
	}
	webhookToken := inst.WebhookToken
	if req.WebhookToken != nil {
		webhookToken = *req.WebhookToken
	}
	sipDest := inst.SIPDestination
	if req.SIPDestination != nil {
		sipDest = *req.SIPDestination
	}

	var updated Record
	// Check if this is a SIP update or a webhook update
	if req.SIPHost != nil || req.SIPUser != nil || req.SIPPassword != nil || (req.SIPProvider != nil && *req.SIPProvider == "custom") {
		host := inst.SIPHost
		if req.SIPHost != nil {
			host = *req.SIPHost
		}
		user := inst.SIPUser
		if req.SIPUser != nil {
			user = *req.SIPUser
		}
		pass := inst.SIPPassword
		if req.SIPPassword != nil {
			pass = *req.SIPPassword
		}
		updated, err = h.service.UpdateSIPConfig(r.Context(), id, host, user, pass, sipDest)
	} else {
		// Just Webhook/Destination update
		updated, err = h.service.UpdateWebhookConfig(r.Context(), id, webhookURL, webhookToken, sipDest)
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success":  true,
		"instance": updated.InstanceName,
	})
}

func (h *Handler) SetupSIP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	// Path is /api/instance/sip/{id}/setup
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/instance/sip/")
	id := strings.TrimSuffix(path, "/setup")

	updated, err := h.service.SetupSIP(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "instance_not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"sipConfig": map[string]any{
			"provider":    "telnyx",
			"mode":        "telnyx",
			"host":        updated.SIPHost,
			"username":    updated.SIPUser,
			"password":    updated.SIPPassword,
			"destination": updated.SIPDestination,
		},
	})
}

func (h *Handler) GetQRCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	path := r.URL.Path
	name := path
	for _, prefix := range []string{
		"/v1/instance/connect/",
		"/v1/instance/qrcode/",
		"/api/instance/qrcode/",
		"/api/instance/connect/",
	} {
		if strings.HasPrefix(path, prefix) {
			name = strings.TrimPrefix(path, prefix)
			break
		}
	}
	name = strings.Trim(name, "/")

	response, status, err := h.service.GetQRCode(r.Context(), name)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, status, response)
}

func (h *Handler) HandleEventWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}

	path := r.URL.Path
	var instanceName string
	for _, prefix := range []string{
		"/api/instance/events/",
		"/v1/instance/events/",
		"/api/instance/webhook/events/",
	} {
		if strings.HasPrefix(path, prefix) {
			instanceName = strings.TrimPrefix(path, prefix)
			break
		}
	}

	if instanceName == "" {
		if val, ok := payload["instance"].(string); ok && val != "" {
			instanceName = val
		} else if val, ok := payload["instanceName"].(string); ok && val != "" {
			instanceName = val
		} else if val, ok := payload["sender"].(string); ok && val != "" {
			instanceName = val
		}
	}

	var eventType string
	if val, ok := payload["event"].(string); ok && val != "" {
		eventType = val
	} else if val, ok := payload["type"].(string); ok && val != "" {
		eventType = val
	} else if val, ok := payload["action"].(string); ok && val != "" {
		eventType = val
	} else {
		eventType = "unknown"
	}

	if err := h.service.ProcessWebhookEvent(r.Context(), instanceName, eventType, payload); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error":   "process_event_failed",
			"message": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"status":   "received",
		"event":    eventType,
		"instance": instanceName,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}


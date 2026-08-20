package kanban

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxUploadMemory = 32 << 20 // 32 MB

type Attachment struct {
	OriginalName string `json:"originalName"`
	Path         string `json:"path"`
	MimeType     string `json:"mimeType"`
	Size         int64  `json:"size"`
}

type Handler struct {
	store          *Store
	attachmentsDir string
}

func NewHandler(store *Store, attachmentsDir string) *Handler {
	return &Handler{store: store, attachmentsDir: attachmentsDir}
}

func (h *Handler) setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, access-token, token-type, client, expiry, uid")
}

func (h *Handler) handlePreflight(w http.ResponseWriter, r *http.Request) bool {
	h.setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func pathID(r *http.Request, name string) (int, error) {
	id, err := strconv.Atoi(r.PathValue(name))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid path id %q", r.PathValue(name))
	}
	return id, nil
}

// ── Funnels ───────────────────────────────────────────────────────────────

func (h *Handler) ListFunnels(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	funnels, err := h.store.ListFunnels(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": funnels})
}

// ── Conversation ↔ Stage ──────────────────────────────────────────────────

func (h *Handler) GetConversationStage(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}

	stage, err := h.store.GetConversationStage(r.Context(), conversationID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if errors.Is(err, ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"data": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": stage})
}

func (h *Handler) MoveToStage(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPatch {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}

	var req struct {
		StageID int `json:"stageId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json"})
		return
	}
	if req.StageID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_stage_id"})
		return
	}

	stage, err := h.store.SetConversationStage(r.Context(), conversationID, req.StageID)
	if err != nil {
		if errors.Is(err, ErrStageNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "stage_not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": stage})
}

func (h *Handler) RemoveFromKanban(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}

	if err := h.store.RemoveConversationStage(r.Context(), conversationID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

// ── Scheduled Messages ────────────────────────────────────────────────────

func (h *Handler) ListScheduledMessages(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}

	messages, err := h.store.ListScheduledMessages(r.Context(), conversationID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": messages})
}

func (h *Handler) CreateScheduledMessage(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}

	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_form_data"})
		return
	}

	message := strings.TrimSpace(r.FormValue("message"))
	scheduledAt, err := parseScheduledAt(r.FormValue("scheduledAt"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_scheduled_at"})
		return
	}

	attachments, hasAttachment, err := h.saveAttachment(r)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if message == "" && !hasAttachment {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "message_or_attachment_required"})
		return
	}

	msg, err := h.store.CreateScheduledMessage(r.Context(), conversationID, message, scheduledAt, attachments)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": msg})
}

func (h *Handler) UpdateScheduledMessage(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPatch {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}
	msgID, err := pathID(r, "msgId")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_message_id"})
		return
	}

	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_form_data"})
		return
	}

	existing, err := h.store.FindScheduledMessage(r.Context(), msgID, conversationID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	message := strings.TrimSpace(r.FormValue("message"))
	scheduledAt, err := parseScheduledAt(r.FormValue("scheduledAt"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_scheduled_at"})
		return
	}

	removeAttachment := r.FormValue("removeAttachment") == "true"
	newAttachments, hasNewAttachment, err := h.saveAttachment(r)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	attachments := existing.Attachments
	switch {
	case hasNewAttachment:
		attachments = newAttachments
	case removeAttachment:
		attachments = "[]"
	}

	if message == "" && attachments == "[]" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "message_or_attachment_required"})
		return
	}

	msg, err := h.store.UpdateScheduledMessage(r.Context(), msgID, conversationID, message, scheduledAt, attachments)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": msg})
}

func (h *Handler) CancelScheduledMessage(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if h.handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}

	conversationID, err := pathID(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_conversation_id"})
		return
	}
	msgID, err := pathID(r, "msgId")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_message_id"})
		return
	}

	if err := h.store.CancelScheduledMessage(r.Context(), msgID, conversationID); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not_found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

// ── Dispatchers (caminhos compartilhados GET/POST e PATCH/DELETE) ────────

func (h *Handler) ScheduledMessages(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	switch r.Method {
	case http.MethodGet:
		h.ListScheduledMessages(w, r)
	case http.MethodPost:
		h.CreateScheduledMessage(w, r)
	case http.MethodOptions:
		w.WriteHeader(http.StatusOK)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
	}
}

func (h *Handler) ScheduledMessageItem(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	switch r.Method {
	case http.MethodPatch:
		h.UpdateScheduledMessage(w, r)
	case http.MethodDelete:
		h.CancelScheduledMessage(w, r)
	case http.MethodOptions:
		w.WriteHeader(http.StatusOK)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────

func parseScheduledAt(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// saveAttachment persiste o arquivo do FormData e retorna a string JSON de
// metadados + se havia arquivo. Sem anexo retorna "[]", false, nil.
func (h *Handler) saveAttachment(r *http.Request) (string, bool, error) {
	file, header, err := r.FormFile("attachment")
	if errors.Is(err, http.ErrMissingFile) {
		return "[]", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer file.Close()

	if err := os.MkdirAll(h.attachmentsDir, 0o755); err != nil {
		return "", false, fmt.Errorf("create attachments dir: %w", err)
	}

	filename := uuid.NewString() + "_" + filepath.Base(header.Filename)
	dst := filepath.Join(h.attachmentsDir, filename)

	out, err := os.Create(dst)
	if err != nil {
		return "", false, fmt.Errorf("create attachment file: %w", err)
	}
	defer out.Close()

	size, err := io.Copy(out, file)
	if err != nil {
		return "", false, fmt.Errorf("write attachment file: %w", err)
	}

	attachments := []Attachment{
		{
			OriginalName: header.Filename,
			Path:         dst,
			MimeType:     header.Header.Get("Content-Type"),
			Size:         size,
		},
	}
	raw, err := json.Marshal(attachments)
	if err != nil {
		return "", false, fmt.Errorf("marshal attachments: %w", err)
	}
	return string(raw), true, nil
}

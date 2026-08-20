package instance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("instance_not_found")
	ErrAlreadyExists = errors.New("instance_already_exists")
)

type Record struct {
	InstanceName   string
	InstanceID     string
	Owner          string
	ProfileName    string
	ProfilePicURL  string
	Integration    string
	Status         string
	UpdatedAt      *time.Time
	WebhookURL     string
	WebhookToken   string
	SIPHost        string
	SIPUser        string
	SIPPassword    string
	SIPDestination string
}

type Envelope struct {
	Instance Payload `json:"instance"`
}

type Payload struct {
	InstanceName  string `json:"instanceName"`
	InstanceID    string `json:"instanceId"`
	Owner         string `json:"owner"`
	ProfileName   string `json:"profileName"`
	ProfilePicURL string `json:"profilePicUrl"`
	Integration   string `json:"integration"`
	Status        string `json:"status"`
	UpdatedAt     string `json:"updatedAt,omitempty"`
}

type Repository interface {
	List(ctx context.Context) ([]Record, error)
	Create(ctx context.Context, name string) (Record, error)
	UpdateStatusByName(ctx context.Context, name, status string) (Record, error)
	UpdateInfoByName(ctx context.Context, name, status, phoneNumber, profileName, profilePic string) (Record, error)
	DeleteByName(ctx context.Context, name string) error
	FindByName(ctx context.Context, name string) (Record, error)
	FindByID(ctx context.Context, id string) (Record, error)
	UpdateSIP(ctx context.Context, id string, host, username, password, destination string) (Record, error)
	UpdateWebhook(ctx context.Context, id string, webhookURL, webhookToken, destination string) (Record, error)
	Upsert(ctx context.Context, item Record) (Record, error)
}

type LegacyClient interface {
	CreateInstance(ctx context.Context, name string) (Record, error)
	ConnectionState(ctx context.Context, name string) (LegacyStateResponse, error)
	LogoutInstance(ctx context.Context, name string) (LegacyStateResponse, error)
	DeleteInstance(ctx context.Context, id string) error
	PairPhone(ctx context.Context, name, phoneNumber string) (map[string]any, int, error)
	GetQRCode(ctx context.Context, name string) (map[string]any, int, error)
}

type LegacyStateResponse struct {
	Instance string `json:"instance"`
	State    string `json:"state"`
	Message  string `json:"message,omitempty"`
}

type Service struct {
	repo   Repository
	legacy LegacyClient
}

func NewService(repo Repository, legacy LegacyClient) *Service {
	return &Service{repo: repo, legacy: legacy}
}

func (s *Service) FetchInstances(ctx context.Context) ([]Envelope, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	response := make([]Envelope, 0, len(items))
	for _, item := range items {
		response = append(response, toEnvelope(item))
	}

	return response, nil
}

func (s *Service) CreateInstance(ctx context.Context, name string) (Envelope, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" {
		return Envelope{}, errors.New("instance_name_required")
	}

	if s.legacy != nil {
		item, err := s.legacy.CreateInstance(ctx, normalized)
		if err != nil {
			return Envelope{}, err
		}

		saved, err := s.repo.Upsert(ctx, item)
		if err != nil {
			return Envelope{}, err
		}

		return toEnvelope(saved), nil
	}

	item, err := s.repo.Create(ctx, normalized)
	if err != nil {
		return Envelope{}, err
	}

	return toEnvelope(item), nil
}

func (s *Service) LogoutInstance(ctx context.Context, name string) (Envelope, error) {
	if s.legacy != nil {
		state, err := s.legacy.LogoutInstance(ctx, strings.TrimSpace(name))
		if err != nil {
			return Envelope{}, err
		}

		status := legacyStateToStatus(state.State)
		item, err := s.repo.UpdateStatusByName(ctx, strings.TrimSpace(name), status)
		if err != nil {
			return Envelope{}, err
		}

		return toEnvelope(item), nil
	}

	item, err := s.repo.UpdateStatusByName(ctx, strings.TrimSpace(name), "disconnected")
	if err != nil {
		return Envelope{}, err
	}

	return toEnvelope(item), nil
}

func (s *Service) GetConnectionState(ctx context.Context, name string) (Envelope, error) {
	if s.legacy != nil {
		state, err := s.legacy.ConnectionState(ctx, strings.TrimSpace(name))
		if err != nil {
			return Envelope{}, err
		}

		item, err := s.repo.UpdateStatusByName(ctx, strings.TrimSpace(name), legacyStateToStatus(state.State))
		if err == nil {
			return toEnvelope(item), nil
		}
	}

	item, err := s.repo.FindByName(ctx, strings.TrimSpace(name))
	if err != nil {
		return Envelope{}, err
	}

	return toEnvelope(item), nil
}

func (s *Service) DeleteInstance(ctx context.Context, name string) error {
	if s.legacy != nil {
		item, err := s.repo.FindByName(ctx, strings.TrimSpace(name))
		if err != nil {
			return err
		}
		if item.InstanceID != "" {
			if err := s.legacy.DeleteInstance(ctx, item.InstanceID); err != nil {
				return err
			}
		}
	}

	return s.repo.DeleteByName(ctx, strings.TrimSpace(name))
}

func (s *Service) PairPhone(ctx context.Context, name, phoneNumber string) (map[string]any, int, error) {
	if s.legacy == nil {
		return map[string]any{
			"error":   "legacy_pairing_unavailable",
			"message": "Compatibility layer not configured",
		}, 503, nil
	}

	return s.legacy.PairPhone(ctx, strings.TrimSpace(name), strings.TrimSpace(phoneNumber))
}

func (s *Service) GetQRCode(ctx context.Context, name string) (map[string]any, int, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" {
		return map[string]any{"error": "instance_name_required"}, http.StatusBadRequest, nil
	}

	if s.legacy == nil {
		return map[string]any{
			"error":   "legacy_connect_unavailable",
			"message": "Compatibility layer not configured",
		}, http.StatusServiceUnavailable, nil
	}

	return s.legacy.GetQRCode(ctx, normalized)
}

func (s *Service) ProcessWebhookEvent(ctx context.Context, instanceName, eventType string, payload map[string]any) error {
	normalizedName := strings.TrimSpace(instanceName)
	log.Printf("[INSTANCE WEBHOOK] Received event='%s' instance='%s'", eventType, normalizedName)

	var inst Record
	var err error
	if normalizedName != "" {
		inst, err = s.repo.FindByName(ctx, normalizedName)
		if err != nil && errors.Is(err, ErrNotFound) {
			inst, err = s.repo.FindByID(ctx, normalizedName)
		}
	}

	// Handle status updates if event indicates connection change
	if normalizedName != "" && err == nil {
		var newStatus string
		var phoneNumber string
		var profileName string
		var profilePic string

		eventLower := strings.ToLower(eventType)
		if strings.Contains(eventLower, "connection") || strings.Contains(eventLower, "state") {
			if data, ok := payload["data"].(map[string]any); ok {
				if state, ok := data["state"].(string); ok {
					newStatus = legacyStateToStatus(state)
				}
				if phone, ok := data["phoneNumber"].(string); ok {
					phoneNumber = phone
				}
				if name, ok := data["profileName"].(string); ok {
					profileName = name
				}
				if pic, ok := data["profilePicUrl"].(string); ok {
					profilePic = pic
				}
			} else if state, ok := payload["state"].(string); ok {
				newStatus = legacyStateToStatus(state)
			}
		}

		if newStatus != "" || phoneNumber != "" || profileName != "" || profilePic != "" {
			_, updateErr := s.repo.UpdateInfoByName(ctx, inst.InstanceName, newStatus, phoneNumber, profileName, profilePic)
			if updateErr != nil {
				log.Printf("[INSTANCE WEBHOOK] Failed to update instance '%s' in DB: %v", inst.InstanceName, updateErr)
			} else {
				log.Printf("[INSTANCE WEBHOOK] Instance '%s' state updated to '%s'", inst.InstanceName, newStatus)
			}
		}

		// Forward to client webhook if configured
		if inst.WebhookURL != "" {
			webhookURL := inst.WebhookURL
			webhookToken := inst.WebhookToken
			go func(url, token string, body map[string]any) {
				forwardWebhook(url, token, body)
			}(webhookURL, webhookToken, payload)
		}
	}

	return nil
}

func forwardWebhook(webhookURL, webhookToken string, payload map[string]any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[INSTANCE WEBHOOK] Failed to marshal payload for dispatch: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(data))
	if err != nil {
		log.Printf("[INSTANCE WEBHOOK] Failed to build forward request to %s: %v", webhookURL, err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	if webhookToken != "" {
		req.Header.Set("apikey", webhookToken)
		req.Header.Set("X-Webhook-Token", webhookToken)
		req.Header.Set("Authorization", "Bearer "+webhookToken)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[INSTANCE WEBHOOK] Error dispatching to %s: %v", webhookURL, err)
		return
	}
	defer resp.Body.Close()

	log.Printf("[INSTANCE WEBHOOK] Dispatched event to %s (Status: %d)", webhookURL, resp.StatusCode)
}

func toEnvelope(item Record) Envelope {
	payload := Payload{
		InstanceName:  item.InstanceName,
		InstanceID:    item.InstanceID,
		Owner:         item.Owner,
		ProfileName:   item.ProfileName,
		ProfilePicURL: item.ProfilePicURL,
		Integration:   item.Integration,
		Status:        item.Status,
	}
	if item.UpdatedAt != nil {
		payload.UpdatedAt = item.UpdatedAt.Format(time.RFC3339)
	}

	return Envelope{Instance: payload}
}

func legacyStateToStatus(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "open", "connected":
		return "connected"
	default:
		return "disconnected"
	}
}

func (s *Service) FindByID(ctx context.Context, id string) (Record, error) {
	return s.repo.FindByID(ctx, strings.TrimSpace(id))
}

func (s *Service) UpdateSIPConfig(ctx context.Context, id, host, username, password, destination string) (Record, error) {
	return s.repo.UpdateSIP(ctx, strings.TrimSpace(id), strings.TrimSpace(host), strings.TrimSpace(username), strings.TrimSpace(password), strings.TrimSpace(destination))
}

func (s *Service) UpdateWebhookConfig(ctx context.Context, id, webhookURL, webhookToken, destination string) (Record, error) {
	return s.repo.UpdateWebhook(ctx, strings.TrimSpace(id), strings.TrimSpace(webhookURL), strings.TrimSpace(webhookToken), strings.TrimSpace(destination))
}

func (s *Service) SetupSIP(ctx context.Context, id string) (Record, error) {
	inst, err := s.repo.FindByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return Record{}, err
	}

	randomHex := strings.ReplaceAll(uuid.NewString(), "-", "")
	sipUser := "iau2_" + randomHex[:8]
	sipPassword := randomHex[8:24]
	sipHost := "sip.telnyx.com"

	return s.repo.UpdateSIP(ctx, inst.InstanceID, sipHost, sipUser, sipPassword, inst.SIPDestination)
}



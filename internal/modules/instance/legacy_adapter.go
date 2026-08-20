package instance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"api-iau2/internal/common/legacy"
)

type legacyAdapter struct {
	client *legacy.HTTPClient
}

type legacyCreateResponse struct {
	Instance Payload `json:"instance"`
}

func NewLegacyAdapter(client *legacy.HTTPClient) LegacyClient {
	if client == nil {
		return nil
	}
	return &legacyAdapter{client: client}
}

func (a *legacyAdapter) CreateInstance(ctx context.Context, name string) (Record, error) {
	payload := map[string]string{"instanceName": name}
	body, status, err := a.client.DoJSON(ctx, http.MethodPost, "/v1/instance/create", payload)
	if err != nil {
		return Record{}, err
	}
	if status >= 400 {
		return Record{}, fmt.Errorf("legacy create failed: %s", legacy.CompactMessage(body))
	}

	var response legacyCreateResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return Record{}, fmt.Errorf("decode legacy create: %w", err)
	}

	return Record{
		InstanceName:  response.Instance.InstanceName,
		InstanceID:    response.Instance.InstanceID,
		Owner:         response.Instance.Owner,
		ProfileName:   response.Instance.ProfileName,
		ProfilePicURL: response.Instance.ProfilePicURL,
		Integration:   response.Instance.Integration,
		Status:        response.Instance.Status,
	}, nil
}

func (a *legacyAdapter) ConnectionState(ctx context.Context, name string) (LegacyStateResponse, error) {
	body, status, err := a.client.DoJSON(ctx, http.MethodGet, "/v1/instance/connectionState/"+legacy.URLPathEscape(name), nil)
	if err != nil {
		return LegacyStateResponse{}, err
	}
	if status >= 400 {
		return LegacyStateResponse{}, fmt.Errorf("legacy connectionState failed: %s", legacy.CompactMessage(body))
	}

	var response LegacyStateResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return LegacyStateResponse{}, fmt.Errorf("decode legacy connectionState: %w", err)
	}

	return response, nil
}

func (a *legacyAdapter) LogoutInstance(ctx context.Context, name string) (LegacyStateResponse, error) {
	body, status, err := a.client.DoJSON(ctx, http.MethodDelete, "/v1/instance/logout/"+legacy.URLPathEscape(name), nil)
	if err != nil {
		return LegacyStateResponse{}, err
	}
	if status >= 400 {
		return LegacyStateResponse{}, fmt.Errorf("legacy logout failed: %s", legacy.CompactMessage(body))
	}

	var response LegacyStateResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return LegacyStateResponse{}, fmt.Errorf("decode legacy logout: %w", err)
	}

	return response, nil
}

func (a *legacyAdapter) DeleteInstance(ctx context.Context, id string) error {
	body, status, err := a.client.DoJSON(ctx, http.MethodDelete, "/v1/instance/delete/"+legacy.URLPathEscape(id), nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("legacy delete failed: %s", legacy.CompactMessage(body))
	}

	return nil
}

func (a *legacyAdapter) PairPhone(ctx context.Context, name, phoneNumber string) (map[string]any, int, error) {
	payload := map[string]string{"phoneNumber": phoneNumber}

	var (
		body   []byte
		status int
		err    error
	)

	for attempt := 0; attempt < 4; attempt++ {
		body, status, err = a.client.DoJSON(ctx, http.MethodPost, "/v1/instance/pairPhone/"+legacy.URLPathEscape(name), payload)
		if err != nil {
			return nil, 0, err
		}
		if status != http.StatusNotFound || !strings.Contains(strings.ToLower(string(body)), "instance not found") {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	response := legacy.DecodeMap(body)
	return response, status, nil
}

func (a *legacyAdapter) GetQRCode(ctx context.Context, name string) (map[string]any, int, error) {
	body, status, err := a.client.DoJSON(ctx, http.MethodGet, "/v1/instance/connect/"+legacy.URLPathEscape(name), nil)
	if err != nil {
		return nil, 0, err
	}

	response := legacy.DecodeMap(body)
	return response, status, nil
}


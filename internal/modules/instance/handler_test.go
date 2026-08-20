package instance

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockRepo struct {
	items map[string]Record
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: make(map[string]Record)}
}

func (m *mockRepo) List(ctx context.Context) ([]Record, error) {
	var list []Record
	for _, v := range m.items {
		list = append(list, v)
	}
	return list, nil
}

func (m *mockRepo) Create(ctx context.Context, name string) (Record, error) {
	rec := Record{InstanceName: name, Status: "disconnected"}
	m.items[name] = rec
	return rec, nil
}

func (m *mockRepo) UpdateStatusByName(ctx context.Context, name, status string) (Record, error) {
	rec, ok := m.items[name]
	if !ok {
		return Record{}, ErrNotFound
	}
	rec.Status = status
	m.items[name] = rec
	return rec, nil
}

func (m *mockRepo) UpdateInfoByName(ctx context.Context, name, status, phoneNumber, profileName, profilePic string) (Record, error) {
	rec, ok := m.items[name]
	if !ok {
		return Record{}, ErrNotFound
	}
	if status != "" {
		rec.Status = status
	}
	if phoneNumber != "" {
		rec.Owner = phoneNumber
	}
	if profileName != "" {
		rec.ProfileName = profileName
	}
	if profilePic != "" {
		rec.ProfilePicURL = profilePic
	}
	m.items[name] = rec
	return rec, nil
}

func (m *mockRepo) DeleteByName(ctx context.Context, name string) error {
	delete(m.items, name)
	return nil
}

func (m *mockRepo) FindByName(ctx context.Context, name string) (Record, error) {
	rec, ok := m.items[name]
	if !ok {
		return Record{}, ErrNotFound
	}
	return rec, nil
}

func (m *mockRepo) FindByID(ctx context.Context, id string) (Record, error) {
	for _, rec := range m.items {
		if rec.InstanceID == id || rec.InstanceName == id {
			return rec, nil
		}
	}
	return Record{}, ErrNotFound
}

func (m *mockRepo) UpdateSIP(ctx context.Context, id, host, username, password, destination string) (Record, error) {
	rec, err := m.FindByID(ctx, id)
	if err != nil {
		return Record{}, err
	}
	rec.SIPHost = host
	rec.SIPUser = username
	rec.SIPPassword = password
	rec.SIPDestination = destination
	m.items[rec.InstanceName] = rec
	return rec, nil
}

func (m *mockRepo) UpdateWebhook(ctx context.Context, id, webhookURL, webhookToken, destination string) (Record, error) {
	rec, err := m.FindByID(ctx, id)
	if err != nil {
		return Record{}, err
	}
	rec.WebhookURL = webhookURL
	rec.WebhookToken = webhookToken
	rec.SIPDestination = destination
	m.items[rec.InstanceName] = rec
	return rec, nil
}

func (m *mockRepo) Upsert(ctx context.Context, item Record) (Record, error) {
	m.items[item.InstanceName] = item
	return item, nil
}

type mockLegacy struct {
	qrCodeResp map[string]any
	qrCodeStat int
}

func (l *mockLegacy) CreateInstance(ctx context.Context, name string) (Record, error) {
	return Record{InstanceName: name, Status: "disconnected"}, nil
}

func (l *mockLegacy) ConnectionState(ctx context.Context, name string) (LegacyStateResponse, error) {
	return LegacyStateResponse{Instance: name, State: "open"}, nil
}

func (l *mockLegacy) LogoutInstance(ctx context.Context, name string) (LegacyStateResponse, error) {
	return LegacyStateResponse{Instance: name, State: "close"}, nil
}

func (l *mockLegacy) DeleteInstance(ctx context.Context, id string) error {
	return nil
}

func (l *mockLegacy) PairPhone(ctx context.Context, name, phoneNumber string) (map[string]any, int, error) {
	return map[string]any{"code": "123-456"}, 200, nil
}

func (l *mockLegacy) GetQRCode(ctx context.Context, name string) (map[string]any, int, error) {
	if l.qrCodeResp != nil {
		return l.qrCodeResp, l.qrCodeStat, nil
	}
	return map[string]any{
		"instance": name,
		"code":     "2@mockqrcode...",
		"base64":   "data:image/png;base64,mockbase64",
	}, 200, nil
}

func TestGetQRCode(t *testing.T) {
	repo := newMockRepo()
	legacy := &mockLegacy{}
	svc := NewService(repo, legacy)
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/v1/instance/qrcode/test-inst", nil)
	rr := httptest.NewRecorder()

	handler.GetQRCode(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["instance"] != "test-inst" {
		t.Fatalf("expected instance 'test-inst', got %v", resp["instance"])
	}
	if resp["code"] != "2@mockqrcode..." {
		t.Fatalf("expected code '2@mockqrcode...', got %v", resp["code"])
	}
}

func TestHandleEventWebhook(t *testing.T) {
	repo := newMockRepo()
	_, _ = repo.Create(context.Background(), "my-bot")
	legacy := &mockLegacy{}
	svc := NewService(repo, legacy)
	handler := NewHandler(svc)

	eventPayload := map[string]any{
		"event":    "connection.update",
		"instance": "my-bot",
		"data": map[string]any{
			"state":       "open",
			"phoneNumber": "5511999999999",
			"profileName": "WhatsMiau Bot",
		},
	}
	body, _ := json.Marshal(eventPayload)

	req := httptest.NewRequest(http.MethodPost, "/api/instance/webhook/events", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	handler.HandleEventWebhook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// Verify status in repository updated to "connected"
	inst, err := repo.FindByName(context.Background(), "my-bot")
	if err != nil {
		t.Fatalf("failed to find instance: %v", err)
	}

	if inst.Status != "connected" {
		t.Fatalf("expected status 'connected', got '%s'", inst.Status)
	}
	if inst.Owner != "5511999999999" {
		t.Fatalf("expected owner '5511999999999', got '%s'", inst.Owner)
	}
	if inst.ProfileName != "WhatsMiau Bot" {
		t.Fatalf("expected profile name 'WhatsMiau Bot', got '%s'", inst.ProfileName)
	}
}

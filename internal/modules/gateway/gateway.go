package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// MessagePayload define a estrutura comum de envio de texto na IAU2.
type MessagePayload struct {
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

// GatewayProvider define a interface unificada de envio do ecossistema IAU2.
type GatewayProvider interface {
	SendTextMessage(to string, text string) error
}

// IAU2ExternalConfig armazena credenciais para gateways externos integrados da IAU2.
type IAU2ExternalConfig struct {
	BaseURL     string
	InstanceKey string
	AuthToken   string
}

// SendTextMessage implementa o envio de mensagens usando a assinatura do gateway IAU2.
func (m *IAU2ExternalConfig) SendTextMessage(to string, text string) error {
	url := fmt.Sprintf("%s/rest/sendMessage/%s", m.BaseURL, m.InstanceKey)

	payload := MessagePayload{
		Phone:   to,
		Message: text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erro ao serializar payload IAU2: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("erro ao criar requisicao IAU2: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.AuthToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("falha no envio da requisicao HTTP IAU2: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("gateway IAU2 respondeu com status invalido: %d", resp.StatusCode)
	}

	return nil
}

// IAU2InternalConfig armazena credenciais do provedor interno IAU2.
type IAU2InternalConfig struct {
	InstanceID  string
	Token       string
	ClientToken string
}

// SendTextMessage implementa o envio usando o protocolo interno da IAU2.
func (z *IAU2InternalConfig) SendTextMessage(to string, text string) error {
	url := fmt.Sprintf("https://api.z-api.io/instances/%s/token/%s/send-text", z.InstanceID, z.Token)

	payload := map[string]string{
		"phone":   to,
		"message": text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erro ao serializar payload interno IAU2: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("erro ao criar requisicao interna IAU2: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if z.ClientToken != "" {
		req.Header.Set("Client-Token", z.ClientToken)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("falha no envio interno IAU2: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("provedor interno IAU2 respondeu com status invalido: %d", resp.StatusCode)
	}

	return nil
}

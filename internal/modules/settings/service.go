package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type GolangConfig struct {
	URL      string `json:"url"`
	HasToken bool   `json:"hasToken"`
	Token    string `json:"token,omitempty"`
}

type EvolutionConfig struct {
	URL       string `json:"url"`
	HasApiKey bool   `json:"hasApiKey"`
	ApiKey    string `json:"apiKey,omitempty"`
}

type MercadoPagoConfig struct {
	HasToken    bool   `json:"hasToken"`
	AccessToken string `json:"accessToken,omitempty"`
	PublicKey   string `json:"publicKey,omitempty"`
}

type OpenAIConfig struct {
	Provider       string `json:"provider"`
	BaseURL        string `json:"baseUrl"`
	Model          string `json:"model"`
	OllamaMode     string `json:"ollamaMode"`
	OllamaLocalURL string `json:"ollamaLocalUrl"`
	OllamaVPSURL   string `json:"ollamaVpsUrl"`
	IsConfigured   bool   `json:"isConfigured"`
	HasApiKey      bool   `json:"hasApiKey"`
	ApiKey         string `json:"apiKey,omitempty"`
}

type N8NConfig struct {
	URL       string `json:"url"`
	WebhookID string `json:"webhookId"`
}

type CompanyConfig struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Hours   string `json:"hours"`
	Address string `json:"address"`
}

type CallAgentConfig struct {
	Enabled      bool   `json:"enabled"`
	Name         string `json:"name"`
	FirstMessage string `json:"firstMessage"`
	SystemPrompt string `json:"systemPrompt"`
}

type AgentConfig struct {
	Enabled bool   `json:"enabled"`
	Prompt  string `json:"prompt"`
}

type Settings struct {
	GolangAPI    GolangConfig      `json:"golangApi"`
	EvolutionAPI EvolutionConfig   `json:"evolutionApi"`
	MercadoPago  MercadoPagoConfig `json:"mercadoPago"`
	OpenAI       OpenAIConfig      `json:"openai"`
	N8N          N8NConfig         `json:"n8n"`
	Company      CompanyConfig     `json:"company"`
	CallAgent    CallAgentConfig   `json:"callAgent"`
	Agent        AgentConfig       `json:"agent"`
}

type Service struct {
	filePath string
	mu       sync.RWMutex
}

func NewService(dbPath string) *Service {
	dir := filepath.Dir(dbPath)
	return &Service{
		filePath: filepath.Join(dir, "settings.json"),
	}
}

func (s *Service) LoadSettings() (Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var settings Settings

	file, err := os.Open(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Return default settings
			return s.defaultSettings(), nil
		}
		return settings, fmt.Errorf("open settings file: %w", err)
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&settings); err != nil {
		return settings, fmt.Errorf("decode settings json: %w", err)
	}

	return settings, nil
}

func (s *Service) defaultSettings() Settings {
	return Settings{
		GolangAPI: GolangConfig{
			URL: "http://localhost:8085",
		},
		OpenAI: OpenAIConfig{
			Provider: "ollama",
			Model:    "qwen3-4b",
		},
		CallAgent: CallAgentConfig{
			Enabled:      false,
			Name:         "Dannet",
			FirstMessage: "Olá! Como posso te ajudar hoje?",
		},
		Agent: AgentConfig{
			Enabled: false,
			Prompt:  "Você é um assistente de vendas da API iau2.",
		},
	}
}

func (s *Service) saveSettings(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create settings dir: %w", err)
	}

	file, err := os.OpenFile(s.filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("open write settings file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(settings); err != nil {
		return fmt.Errorf("encode settings json: %w", err)
	}

	return nil
}

func (s *Service) SaveGolang(url, token string) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.GolangAPI.URL = url
	if token != "" {
		settings.GolangAPI.Token = token
		settings.GolangAPI.HasToken = true
	} else if settings.GolangAPI.Token == "" {
		settings.GolangAPI.HasToken = false
	}

	return s.saveSettings(settings)
}

func (s *Service) SaveEvolution(url, apiKey string) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.EvolutionAPI.URL = url
	if apiKey != "" {
		settings.EvolutionAPI.ApiKey = apiKey
		settings.EvolutionAPI.HasApiKey = true
	} else if settings.EvolutionAPI.ApiKey == "" {
		settings.EvolutionAPI.HasApiKey = false
	}

	return s.saveSettings(settings)
}

func (s *Service) SaveMercadoPago(accessToken, publicKey string) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	if accessToken != "" {
		settings.MercadoPago.AccessToken = accessToken
		settings.MercadoPago.HasToken = true
	} else if settings.MercadoPago.AccessToken == "" {
		settings.MercadoPago.HasToken = false
	}

	if publicKey != "" {
		settings.MercadoPago.PublicKey = publicKey
	}

	return s.saveSettings(settings)
}

func (s *Service) SaveOpenAI(cfg OpenAIConfig) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	// Keep existing API key if not provided
	apiKey := cfg.ApiKey
	if apiKey == "" {
		apiKey = settings.OpenAI.ApiKey
	}

	settings.OpenAI = cfg
	settings.OpenAI.ApiKey = apiKey
	if apiKey != "" {
		settings.OpenAI.HasApiKey = true
		settings.OpenAI.IsConfigured = true
	} else {
		settings.OpenAI.HasApiKey = false
		settings.OpenAI.IsConfigured = cfg.Provider == "ollama" // Ollama doesn't strictly need an API key
	}

	return s.saveSettings(settings)
}

func (s *Service) SaveN8N(url, webhookID string) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.N8N.URL = url
	settings.N8N.WebhookID = webhookID

	return s.saveSettings(settings)
}

func (s *Service) SaveCompany(cfg CompanyConfig) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.Company = cfg

	return s.saveSettings(settings)
}

func (s *Service) SaveCallAgent(cfg CallAgentConfig) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.CallAgent = cfg

	return s.saveSettings(settings)
}

func (s *Service) SaveAgent(enabled bool, prompt string) error {
	settings, err := s.LoadSettings()
	if err != nil {
		return err
	}

	settings.Agent.Enabled = enabled
	settings.Agent.Prompt = prompt

	return s.saveSettings(settings)
}

func (s *Service) GetOllamaModels(ctx context.Context, customOllamaURL string) ([]string, error) {
	settings, err := s.LoadSettings()
	if err != nil {
		return nil, err
	}

	ollamaHost := os.Getenv("OLLAMA_HOST")
	if ollamaHost == "" {
		ollamaHost = "http://localhost:11434"
	}

	if customOllamaURL != "" {
		ollamaHost = customOllamaURL
	} else if settings.OpenAI.OllamaMode == "local" && settings.OpenAI.OllamaLocalURL != "" {
		ollamaHost = settings.OpenAI.OllamaLocalURL
	} else if settings.OpenAI.OllamaMode == "vps" && settings.OpenAI.OllamaVPSURL != "" {
		ollamaHost = settings.OpenAI.OllamaVPSURL
	} else if settings.OpenAI.BaseURL != "" && settings.OpenAI.Provider == "ollama" {
		ollamaHost = settings.OpenAI.BaseURL
	}

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", ollamaHost+"/api/tags", nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	var tagsResp struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tagsResp); err != nil {
		return nil, err
	}

	var models []string
	for _, m := range tagsResp.Models {
		models = append(models, m.Name)
	}

	return models, nil
}

func (s *Service) TestOpenAI(ctx context.Context, message string) (string, error) {
	settings, err := s.LoadSettings()
	if err != nil {
		return "", err
	}

	// Just return a simulated response for now
	time.Sleep(500 * time.Millisecond)
	return fmt.Sprintf("Simulação de resposta de IA para a mensagem '%s'. Configuração ativa: Provedor %s, Modelo %s.", message, settings.OpenAI.Provider, settings.OpenAI.Model), nil
}

func (s *Service) TestWebhook(ctx context.Context, url string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook test failed with status %d", resp.StatusCode)
	}

	return nil
}

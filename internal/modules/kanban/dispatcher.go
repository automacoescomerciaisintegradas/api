package kanban

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

// ChatwootConfig guarda as credenciais para enviar mensagens pela API do
// Chatwoot (account-level API token gerado em Settings → Integrations → API).
type ChatwootConfig struct {
	APIURL    string
	APIToken  string
	AccountID string
}

type Dispatcher struct {
	store  *Store
	cfg    ChatwootConfig
	client *http.Client
}

func NewDispatcher(store *Store, cfg ChatwootConfig) *Dispatcher {
	return &Dispatcher{
		store:  store,
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (d *Dispatcher) Enabled() bool {
	return d.cfg.APIToken != "" && d.cfg.APIURL != "" && d.cfg.AccountID != ""
}

// Start inicia o loop de envio. Se as credenciais não estiverem configuradas,
// apenas loga e não faz nada (as mensagens permanecem "pending").
func (d *Dispatcher) Start(ctx context.Context, interval time.Duration) {
	if !d.Enabled() {
		log.Printf("[kanban] dispatcher desabilitado (CHATWOOT_API_TOKEN vazio); mensagens agendadas permanecerão 'pending'")
		return
	}
	log.Printf("[kanban] dispatcher iniciado (intervalo %s, conta %s)", interval, d.cfg.AccountID)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := d.ProcessDue(ctx); err != nil {
					log.Printf("[kanban] dispatcher erro: %v", err)
				}
			}
		}
	}()
}

// ProcessDue envia todas as mensagens "pending" cujo horário já chegou.
func (d *Dispatcher) ProcessDue(ctx context.Context) error {
	messages, err := d.store.ListDuePendingMessages(ctx, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("list due messages: %w", err)
	}

	for _, m := range messages {
		if err := d.send(ctx, m); err != nil {
			log.Printf("[kanban] falha ao enviar msg %d (conversa %d): %v", m.ID, m.ConversationID, err)
			_ = d.store.MarkFailed(ctx, m.ID)
			continue
		}
		if err := d.store.MarkSent(ctx, m.ID); err != nil {
			log.Printf("[kanban] falha ao marcar msg %d como sent: %v", m.ID, err)
			continue
		}
		log.Printf("[kanban] msg %d enviada (conversa %d)", m.ID, m.ConversationID)
	}
	return nil
}

func (d *Dispatcher) send(ctx context.Context, m ScheduledMessage) error {
	url := fmt.Sprintf("%s/api/v1/accounts/%s/conversations/%d/messages",
		strings.TrimRight(d.cfg.APIURL, "/"), d.cfg.AccountID, m.ConversationID)

	attachments, err := parseAttachments(m.Attachments)
	if err != nil {
		return fmt.Errorf("parse attachments: %w", err)
	}

	if len(attachments) == 0 {
		return d.sendText(ctx, url, m.Message)
	}
	return d.sendWithAttachments(ctx, url, m.Message, attachments)
}

func (d *Dispatcher) newRequest(ctx context.Context, url, contentType string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("api_access_token", d.cfg.APIToken)
	return req, nil
}

func (d *Dispatcher) sendText(ctx context.Context, url, content string) error {
	payload := map[string]any{"content": content, "message_type": "outgoing"}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := d.newRequest(ctx, url, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	return d.do(req)
}

func (d *Dispatcher) sendWithAttachments(ctx context.Context, url, content string, attachments []Attachment) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	if content != "" {
		_ = mw.WriteField("content", content)
	}
	_ = mw.WriteField("message_type", "outgoing")

	for _, att := range attachments {
		if att.Path == "" {
			continue
		}
		f, err := os.Open(att.Path)
		if err != nil {
			return fmt.Errorf("open attachment %s: %w", att.OriginalName, err)
		}
		fw, err := mw.CreateFormFile("attachments[]", att.OriginalName)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := io.Copy(fw, f); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}

	if err := mw.Close(); err != nil {
		return err
	}

	req, err := d.newRequest(ctx, url, mw.FormDataContentType(), &buf)
	if err != nil {
		return err
	}
	return d.do(req)
}

func (d *Dispatcher) do(req *http.Request) error {
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("chatwoot status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}
	return nil
}

func parseAttachments(raw string) ([]Attachment, error) {
	if strings.TrimSpace(raw) == "" || strings.TrimSpace(raw) == "[]" {
		return nil, nil
	}
	var attachments []Attachment
	if err := json.Unmarshal([]byte(raw), &attachments); err != nil {
		return nil, err
	}
	return attachments, nil
}

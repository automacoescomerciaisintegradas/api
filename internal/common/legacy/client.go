package legacy

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type HTTPClient struct {
	baseURL string
	host    string
	apiKey  string
	client  *http.Client
}

func NewHTTPClient(baseURL, host, apiKey string) *HTTPClient {
	if strings.TrimSpace(apiKey) == "" {
		return nil
	}

	return &HTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		host:    host,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 60 * time.Second, // Increased timeout for media
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}
}

func (c *HTTPClient) DoJSON(ctx context.Context, method, path string, payload any) ([]byte, int, error) {
	return c.DoJSONWithHeaders(ctx, method, path, payload, nil)
}

func (c *HTTPClient) DoJSONWithHeaders(ctx context.Context, method, path string, payload any, headers http.Header) ([]byte, int, error) {
	var bodyReader io.Reader
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal payload: %w", err)
		}
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("build legacy request: %w", err)
	}
	req.Host = c.host
	req.Header.Set("apikey", c.apiKey)

	// Copy additional headers
	for key, values := range headers {
		for _, value := range values {
			req.Header.Set(key, value)
		}
	}

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("legacy request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read legacy response: %w", err)
	}

	return body, resp.StatusCode, nil
}

func URLPathEscape(value string) string {
	replacer := strings.NewReplacer("/", "%2F", " ", "%20")
	return replacer.Replace(strings.TrimSpace(value))
}

func CompactMessage(body []byte) string {
	text := strings.TrimSpace(string(body))
	if text == "" {
		return "empty response"
	}
	return text
}

func DecodeMap(body []byte) map[string]any {
	var response map[string]any
	if len(body) > 0 {
		if err := json.Unmarshal(body, &response); err != nil {
			response = map[string]any{"raw": string(body)}
		}
	}
	if response == nil {
		response = map[string]any{}
	}

	return response
}

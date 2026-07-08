package whatsapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	token      string
	phoneID    string
	version    string
	httpClient *http.Client
}

type TextMessage struct {
	MessagingProduct string `json:"messaging_product"`
	To               string `json:"to"`
	Type             string `json:"type"`
	Text             struct {
		Body string `json:"body"`
	} `json:"text"`
}

func NewClient(token, phoneID, version string) *Client {
	return &Client{
		token:      token,
		phoneID:    phoneID,
		version:    version,
		httpClient: &http.Client{},
	}
}

func (c *Client) SendText(to, body string) error {
	if c.token == "" || c.phoneID == "" {
		return fmt.Errorf("whatsapp client not configured")
	}

	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", c.version, c.phoneID)

	msg := TextMessage{
		MessagingProduct: "whatsapp",
		To:               to,
		Type:             "text",
	}
	msg.Text.Body = body

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("whatsapp API returned status: %s", resp.Status)
	}

	return nil
}

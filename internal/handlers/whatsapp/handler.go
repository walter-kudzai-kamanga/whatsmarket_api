package whatsapp

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"whatsmarket/internal/service"
	waclient "whatsmarket/pkg/whatsapp"
)

type Handler struct {
	verifyToken string
	svc         *service.Service
	wa          *waclient.Client
}

func New(token string, svc *service.Service, wa *waclient.Client) *Handler {
	return &Handler{verifyToken: token, svc: svc, wa: wa}
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Query().Get("hub.verify_token") != h.verifyToken {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Write([]byte(r.URL.Query().Get("hub.challenge")))
}

func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse WhatsApp webhook payload
	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						From string `json:"from"`
						Text struct {
							Body string `json:"body"`
						} `json:"text"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid webhook payload", http.StatusBadRequest)
		return
	}

	// Process each message
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			for _, message := range change.Value.Messages {
				response := h.ProcessText(message.From, message.Text.Body)
				// Send response back via WhatsApp
				if err := h.wa.SendText(message.From, response); err != nil {
					// Log error but don't fail the webhook
					http.Error(w, "failed to send response", http.StatusInternalServerError)
					return
				}
			}
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *Handler) ProcessText(phone, text string) string {
	text = strings.ToLower(text)

	if strings.Contains(text, "book") {
		return "Send vendor ID and service name to book."
	}
	if strings.Contains(text, "compare") {
		return "Send a product name or category to compare prices."
	}

	vendors, products := h.svc.Search(text)
	b, err := json.Marshal(map[string]any{
		"vendors":  vendors,
		"products": products,
	})
	if err != nil {
		return "Error processing your request"
	}
	return string(b)
}

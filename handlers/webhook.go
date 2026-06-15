package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"whatsapp-ai-bot/ai"
	"whatsapp-ai-bot/session"
	"whatsapp-ai-bot/whatsapp"
)

type WebhookHandler struct {
	appSecret string
	llm       ai.ChatClient
	sessions  *session.Store
	wa        *whatsapp.Client
}

func NewWebhookHandler(appSecret string, llm ai.ChatClient, sessions *session.Store, wa *whatsapp.Client) *WebhookHandler {
	return &WebhookHandler{
		appSecret: appSecret,
		llm:       llm,
		sessions:  sessions,
		wa:        wa,
	}
}

// ── WhatsApp Cloud API payload structures ────────────────────────────────────

type webhookPayload struct {
	Object string  `json:"object"`
	Entry  []entry `json:"entry"`
}

type entry struct {
	Changes []change `json:"changes"`
}

type change struct {
	Field string      `json:"field"`
	Value changeValue `json:"value"`
}

type changeValue struct {
	Messages []inboundMessage `json:"messages"`
}

type inboundMessage struct {
	From string      `json:"from"`
	ID   string      `json:"id"`
	Type string      `json:"type"`
	Text textContent `json:"text"`
}

type textContent struct {
	Body string `json:"body"`
}

// ── Handler ──────────────────────────────────────────────────────────────────

// Handle receives incoming WhatsApp webhook events from Meta.
func (h *WebhookHandler) Handle(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if !h.validSignature(c.GetHeader("X-Hub-Signature-256"), body) {
		log.Println("webhook: invalid signature, rejecting request")
		c.Status(http.StatusUnauthorized)
		return
	}

	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	// Respond 200 immediately — Meta will retry if we take longer than 5s.
	c.Status(http.StatusOK)

	for _, e := range payload.Entry {
		for _, ch := range e.Changes {
			if ch.Field != "messages" {
				continue
			}
			for _, msg := range ch.Value.Messages {
				if msg.Type != "text" {
					continue
				}
				go h.processMessage(msg.From, msg.Text.Body)
			}
		}
	}
}

func (h *WebhookHandler) processMessage(from, text string) {
	history := h.sessions.Get(from)

	reply, updatedHistory, err := h.llm.Chat(context.Background(), history, text)
	if err != nil {
		log.Printf("llm error [%s]: %v", from, err)
		return
	}

	h.sessions.Set(from, updatedHistory)

	if err := h.wa.SendText(from, reply); err != nil {
		log.Printf("whatsapp send error [%s]: %v", from, err)
	}
}

func (h *WebhookHandler) validSignature(header string, body []byte) bool {
	if h.appSecret == "" {
		log.Println("webhook: WHATSAPP_APP_SECRET not set, skipping signature check")
		return true
	}
	if !strings.HasPrefix(header, "sha256=") {
		return false
	}
	sig := strings.TrimPrefix(header, "sha256=")
	mac := hmac.New(sha256.New, []byte(h.appSecret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(sig), []byte(expected))
}

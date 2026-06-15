package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"whatsapp-ai-bot/ai"
	"whatsapp-ai-bot/config"
	"whatsapp-ai-bot/handlers"
	"whatsapp-ai-bot/session"
	"whatsapp-ai-bot/whatsapp"
)

func main() {
	cfg := config.Load()

	var llm ai.ChatClient

	switch cfg.AIProvider {
	case "gemini":
		adapter, err := ai.NewGeminiAdapter(cfg.GeminiAPIKey)
		if err != nil {
			log.Fatalf("failed to init Gemini: %v", err)
		}
		defer adapter.Close()
		llm = adapter
	case "openai":
		llm = ai.NewOpenAIClient(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.OpenAIModel)
	default: // "bedrock"
		client, err := ai.NewBedrockClient(context.Background(), cfg.AWSRegion)
		if err != nil {
			log.Fatalf("failed to init Bedrock: %v", err)
		}
		llm = client
	}

	sessionStore := session.NewStore()
	waClient := whatsapp.NewClient(cfg.WhatsAppToken, cfg.PhoneNumberID)

	r := gin.Default()
	r.GET("/webhook", handlers.NewVerifyHandler(cfg.VerifyToken).Handle)
	r.POST("/webhook", handlers.NewWebhookHandler(cfg.AppSecret, llm, sessionStore, waClient).Handle)

	log.Printf("server listening on :%s (AI provider: %s)", cfg.Port, cfg.AIProvider)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

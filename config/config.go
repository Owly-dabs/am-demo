package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	WhatsAppToken       string
	PhoneNumberID       string
	VerifyToken         string
	AppSecret           string
	AIProvider          string // "bedrock" | "gemini" | "openai-compat"
	GeminiAPIKey        string
	AWSRegion           string
	OpenAIBaseURL       string
	OpenAIAPIKey        string
	OpenAIModel         string
	MCPConfigPath       string
	Port                string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	return &Config{
		WhatsAppToken:       os.Getenv("WHATSAPP_TOKEN"),
		PhoneNumberID:       os.Getenv("PHONE_NUMBER_ID"),
		VerifyToken:         os.Getenv("VERIFY_TOKEN"),
		AppSecret:           os.Getenv("WHATSAPP_APP_SECRET"),
		AIProvider:          envOr("AI_PROVIDER", "bedrock"),
		GeminiAPIKey:        os.Getenv("GEMINI_API_KEY"),
		AWSRegion:           envOr("AWS_REGION", "us-east-1"),
		OpenAIBaseURL: os.Getenv("OPENAI_BASE_URL"),
		OpenAIAPIKey:  os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:   envOr("OPENAI_MODEL", "amazon.nova-lite-v1:0"),
		MCPConfigPath: envOr("MCP_CONFIG", "mcp.json"),
		Port:          envOr("PORT", "8080"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

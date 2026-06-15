# WhatsApp AI Bot

A Go webhook server that connects WhatsApp (via the Meta Cloud API) to an AI backend. Incoming messages are routed through a pluggable AI provider, and replies are sent back to the user over WhatsApp — with per-user conversation history maintained in memory.

## Supported AI Providers

| Provider | `AI_PROVIDER` value | Notes |
|---|---|---|
| AWS Bedrock | `bedrock` (default) | Uses `AWS_REGION`; relies on standard AWS credential chain |
| Google Gemini | `gemini` | Requires `GEMINI_API_KEY` |
| OpenAI-compatible | `openai` | Works with OpenAI or any compatible endpoint (e.g. Amazon Nova via OpenAI SDK) |

## Prerequisites

- Go 1.24+
- A Meta Developer App with WhatsApp Cloud API enabled
- Credentials for at least one AI provider
- [ngrok](https://ngrok.com) for local development (see [NGROK_SETUP.md](NGROK_SETUP.md))

## Configuration

Copy the example below to a `.env` file in the project root and fill in the values.

```env
# WhatsApp / Meta
WHATSAPP_TOKEN=        # WhatsApp Cloud API access token
PHONE_NUMBER_ID=       # Phone number ID from Meta dashboard
VERIFY_TOKEN=          # Arbitrary string used during webhook verification
WHATSAPP_APP_SECRET=   # App secret for HMAC signature validation (optional but recommended)

# AI provider ("bedrock" | "gemini" | "openai")
AI_PROVIDER=bedrock

# Bedrock (default provider)
AWS_REGION=us-east-1

# Gemini
GEMINI_API_KEY=

# OpenAI-compatible
OPENAI_BASE_URL=
OPENAI_API_KEY=
OPENAI_MODEL=amazon.nova-lite-v1:0

# Server
PORT=8080
```

Environment variables always take precedence over `.env` values.

## Running Locally

```bash
go mod download
go run main.go
```

The server listens on `PORT` (default `8080`). Follow [NGROK_SETUP.md](NGROK_SETUP.md) to expose it to Meta's servers.

## Webhook Endpoints

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/webhook` | Meta webhook verification challenge |
| `POST` | `/webhook` | Incoming WhatsApp message events |

Incoming payloads are validated against the `X-Hub-Signature-256` header using `WHATSAPP_APP_SECRET`. If the secret is unset, signature checking is skipped (not recommended in production).

## Project Structure

```
├── main.go           # Entry point: wires config, AI client, and HTTP routes
├── config/           # Loads config from environment / .env
├── ai/               # AI provider adapters (Bedrock, Gemini, OpenAI-compat)
├── handlers/         # HTTP handlers (webhook verification + message processing)
├── session/          # In-memory per-user conversation history store
└── whatsapp/         # WhatsApp Cloud API client (send text messages)
```

## Adding an AI Provider

Implement the `ai.ChatClient` interface:

```go
type ChatClient interface {
    Chat(ctx context.Context, history []Message, userMessage string) (string, []Message, error)
}
```

Then add a case for it in `main.go`'s provider switch.

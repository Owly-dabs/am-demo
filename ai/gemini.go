package ai

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GeminiAdapter wraps GeminiClient to satisfy ChatClient using the shared Message history type.
type GeminiAdapter struct {
	client *GeminiClient
}

func NewGeminiAdapter(apiKey string) (*GeminiAdapter, error) {
	c, err := NewGeminiClient(apiKey)
	if err != nil {
		return nil, err
	}
	return &GeminiAdapter{client: c}, nil
}

func (a *GeminiAdapter) Chat(ctx context.Context, history []Message, userMessage string) (string, []Message, error) {
	reply, updatedGenai, err := a.client.Chat(ctx, toGenaiHistory(history), userMessage)
	if err != nil {
		return "", history, err
	}
	return reply, fromGenaiHistory(updatedGenai), nil
}

func (a *GeminiAdapter) Close() { a.client.Close() }

func toGenaiHistory(msgs []Message) []*genai.Content {
	out := make([]*genai.Content, len(msgs))
	for i, m := range msgs {
		role := m.Role
		if role == "assistant" {
			role = "model" // Gemini uses "model" for assistant turns
		}
		out[i] = &genai.Content{Role: role, Parts: []genai.Part{genai.Text(m.Content)}}
	}
	return out
}

func fromGenaiHistory(contents []*genai.Content) []Message {
	out := make([]Message, len(contents))
	for i, c := range contents {
		role := c.Role
		if role == "model" {
			role = "assistant"
		}
		text := ""
		if len(c.Parts) > 0 {
			if t, ok := c.Parts[0].(genai.Text); ok {
				text = string(t)
			}
		}
		out[i] = Message{Role: role, Content: text}
	}
	return out
}

const model = "gemini-2.0-flash"

const systemPrompt = "You are a helpful WhatsApp assistant. Keep responses concise and conversational."

type GeminiClient struct {
	client *genai.Client
}

func NewGeminiClient(apiKey string) (*GeminiClient, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("gemini client: %w", err)
	}
	return &GeminiClient{client: client}, nil
}

// Chat sends a message with existing history and returns the reply plus updated history.
func (g *GeminiClient) Chat(ctx context.Context, history []*genai.Content, userMessage string) (string, []*genai.Content, error) {
	m := g.client.GenerativeModel(model)
	m.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemPrompt)},
	}

	chat := m.StartChat()
	chat.History = history

	resp, err := chat.SendMessage(ctx, genai.Text(userMessage))
	if err != nil {
		return "", history, fmt.Errorf("gemini send: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", history, fmt.Errorf("empty response from Gemini")
	}

	textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text)
	if !ok {
		return "", history, fmt.Errorf("unexpected response type from Gemini")
	}

	// chat.History is updated in-place by SendMessage to include the new exchange
	return string(textPart), chat.History, nil
}

func (g *GeminiClient) Close() {
	g.client.Close()
}

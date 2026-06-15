package ai

import "context"

// ChatClient is the interface implemented by all AI provider clients.
type ChatClient interface {
	Chat(ctx context.Context, history []Message, userMessage string) (string, []Message, error)
}

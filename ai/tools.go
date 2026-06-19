package ai

import "context"

// Tool describes a callable tool available to the LLM.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ToolCall is a request from the LLM to invoke a tool.
type ToolCall struct {
	ID   string
	Name string
	Args map[string]any
}

// ToolUser extends ChatClient with agentic tool-calling support.
// Providers that don't implement this interface fall back to Chat.
type ToolUser interface {
	ChatWithTools(
		ctx context.Context,
		history []Message,
		userMessage string,
		tools []Tool,
		exec func(ToolCall) (string, error),
	) (string, []Message, error)
}

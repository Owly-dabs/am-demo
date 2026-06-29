package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type OpenAIClient struct {
	client openai.Client
	model  string
}

func NewOpenAIClient(baseURL, apiKey, model string) *OpenAIClient {
	c := openai.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey(apiKey),
	)
	return &OpenAIClient{client: c, model: model}
}

func (o *OpenAIClient) Chat(ctx context.Context, history []Message, userMessage string) (string, []Message, error) {
	msgs := make([]openai.ChatCompletionMessageParamUnion, 0, len(history)+2)
	msgs = append(msgs, openai.SystemMessage(systemPrompt))
	for _, m := range history {
		if m.Role == "assistant" {
			msgs = append(msgs, openai.AssistantMessage(m.Content))
		} else {
			msgs = append(msgs, openai.UserMessage(m.Content))
		}
	}
	msgs = append(msgs, openai.UserMessage(userMessage))

	resp, err := o.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    o.model,
		Messages: msgs,
	})
	if err != nil {
		return "", history, fmt.Errorf("openai chat: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", history, fmt.Errorf("empty response from OpenAI endpoint")
	}

	reply := resp.Choices[0].Message.Content
	updated := append(history,
		Message{Role: "user", Content: userMessage},
		Message{Role: "assistant", Content: reply},
	)
	return reply, updated, nil
}

// ChatWithTools implements ai.ToolUser. It runs an agentic loop (up to 6 rounds)
// calling the provided exec function for each tool call the model requests.
// Only the final user+assistant text pair is persisted to history.
func (o *OpenAIClient) ChatWithTools(
	ctx context.Context,
	history []Message,
	userMessage string,
	tools []Tool,
	execFn func(ToolCall) (string, error),
) (string, []Message, error) {
	openaiTools := make([]openai.ChatCompletionToolUnionParam, len(tools))
	for i, t := range tools {
		openaiTools[i] = openai.ChatCompletionToolUnionParam{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: openai.FunctionDefinitionParam{
					Name:        t.Name,
					Description: openai.String(t.Description),
					Parameters:  openai.FunctionParameters(t.InputSchema),
				},
			},
		}
	}

	msgs := make([]openai.ChatCompletionMessageParamUnion, 0, len(history)+2)
	msgs = append(msgs, openai.SystemMessage(systemPrompt))
	for _, m := range history {
		if m.Role == "assistant" {
			msgs = append(msgs, openai.AssistantMessage(m.Content))
		} else {
			msgs = append(msgs, openai.UserMessage(m.Content))
		}
	}
	msgs = append(msgs, openai.UserMessage(userMessage))

	params := openai.ChatCompletionNewParams{
		Model:    o.model,
		Messages: msgs,
		Tools:    openaiTools,
	}

	for range 6 {
		resp, err := o.client.Chat.Completions.New(ctx, params)
		if err != nil {
			return "", history, fmt.Errorf("openai chat with tools: %w", err)
		}
		if len(resp.Choices) == 0 {
			return "", history, fmt.Errorf("empty response from OpenAI endpoint")
		}

		msg := resp.Choices[0].Message
		if len(msg.ToolCalls) == 0 {
			reply := msg.Content
			updated := append(history,
				Message{Role: "user", Content: userMessage},
				Message{Role: "assistant", Content: reply},
			)
			return reply, updated, nil
		}

		params.Messages = append(params.Messages, msg.ToParam())

		for _, tc := range msg.ToolCalls {
			var args map[string]any
			_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
			result, _ := execFn(ToolCall{ID: tc.ID, Name: tc.Function.Name, Args: args})
			params.Messages = append(params.Messages, openai.ToolMessage(result, tc.ID))
		}
	}

	return "", history, fmt.Errorf("openai: exceeded maximum tool call iterations")
}

package ai

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

const bedrockModelID = "amazon.nova-lite-v1:0"

// Message is a single turn in a conversation.
type Message struct {
	Role    string // "user" or "assistant"
	Content string
}

type BedrockClient struct {
	client *bedrockruntime.Client
}

func NewBedrockClient(ctx context.Context, region string) (*BedrockClient, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("bedrock config: %w", err)
	}
	return &BedrockClient{client: bedrockruntime.NewFromConfig(cfg)}, nil
}

// Chat sends a message with existing history and returns the reply plus updated history.
func (b *BedrockClient) Chat(ctx context.Context, history []Message, userMessage string) (string, []Message, error) {
	msgs := make([]types.Message, len(history)+1)
	for i, m := range history {
		role := types.ConversationRoleUser
		if m.Role == "assistant" {
			role = types.ConversationRoleAssistant
		}
		msgs[i] = types.Message{
			Role:    role,
			Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: m.Content}},
		}
	}
	msgs[len(history)] = types.Message{
		Role:    types.ConversationRoleUser,
		Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: userMessage}},
	}

	resp, err := b.client.Converse(ctx, &bedrockruntime.ConverseInput{
		ModelId:  aws.String(bedrockModelID),
		Messages: msgs,
		System:   []types.SystemContentBlock{&types.SystemContentBlockMemberText{Value: systemPrompt}},
	})
	if err != nil {
		return "", history, fmt.Errorf("bedrock converse: %w", err)
	}

	output, ok := resp.Output.(*types.ConverseOutputMemberMessage)
	if !ok || len(output.Value.Content) == 0 {
		return "", history, fmt.Errorf("empty response from Bedrock")
	}

	textBlock, ok := output.Value.Content[0].(*types.ContentBlockMemberText)
	if !ok {
		return "", history, fmt.Errorf("unexpected response type from Bedrock")
	}

	updated := append(history,
		Message{Role: "user", Content: userMessage},
		Message{Role: "assistant", Content: textBlock.Value},
	)
	return textBlock.Value, updated, nil
}

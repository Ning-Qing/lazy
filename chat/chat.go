package chat

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	mcpclient "github.com/Ning-Qing/lazy/pkg/mcp_client"
	"github.com/Ning-Qing/lazy/tools/base"
	"github.com/Ning-Qing/lazy/tools/goods"
	"github.com/google/uuid"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

type ChatContext struct {
	id        string
	mcpClient *mcpclient.Client
	client    openai.Client
	tools     []openai.ChatCompletionToolUnionParam
	params    openai.ChatCompletionNewParams
}

func NewChatContext() *ChatContext {
	ctx := &ChatContext{
		id: uuid.New().String(),
	}
	ctx.client = openai.NewClient(
		option.WithAPIKey("ollama"),
		option.WithBaseURL("http://localhost:11434/v1/"),
	)
	ctx.mcpClient = mcpclient.NewClient()
	ctx.tools = base.Tools()
	ctx.tools = append(ctx.tools, goods.Tools()...)
	ctx.params = openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(SystemMessage),
		},
		Model: "qwen3:4b",
		Tools: ctx.tools,
	}
	return ctx
}

func (c *ChatContext) ID() string {
	return c.id
}

func (c *ChatContext) ChatWithStreaming(ctx context.Context, msg string) (<-chan string, error) {
	c.params.Messages = append(c.params.Messages, openai.UserMessage(msg))
	completion, err := c.client.Chat.Completions.New(ctx, c.params)
	if err != nil {
		slog.ErrorContext(ctx, "Chat completion failed", "err", err)
		return
	}

	msg := completion.Choices[0].Message
	params.Messages = append(params.Messages, msg.ToParam())
	toolCalls := msg.ToolCalls
	for _, toolCall := range toolCalls {
		var args map[string]any
		if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
			slog.ErrorContext(ctx, "Unmarshal tool call arguments failed", "err", err)
		}
		slog.InfoContext(ctx, "Tool call arguments", "args", args)
		result, err := mcpClient.Invoke(ctx, toolCall.Function.Name, args)
		if err != nil {
			slog.ErrorContext(ctx, "MCP invoke failed", "err", err)
		}
		slog.InfoContext(ctx, "MCP invoke result", "result", result)
		params.Messages = append(params.Messages, openai.ToolMessage(result, toolCall.ID))
	}
	stream := c.client.Chat.Completions.NewStreaming(ctx, c.params)
	if stream.Err() != nil {
		return nil, stream.Err()
	}
	ch := make(chan string)
	builer := strings.Builder{}
	go func() {
		for stream.Next() {
			evt := stream.Current()
			if len(evt.Choices) > 0 {
				content := evt.Choices[0].Delta.Content
				builer.WriteString(content)
				ch <- content
			}
		}
		close(ch)

	}()
	return ch, nil
}

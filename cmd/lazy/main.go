package main

import (
	"context"
	"encoding/json"
	"log/slog"

	mcpclient "github.com/Ning-Qing/lazy/pkg/mcp_client"
	"github.com/Ning-Qing/lazy/tools/base"
	"github.com/Ning-Qing/lazy/tools/goods"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

func main() {
	client := openai.NewClient(
		option.WithAPIKey("ollama"),
		option.WithBaseURL("http://localhost:11434/v1/"),
	)
	mcpClient := mcpclient.NewClient()

	tools := base.Tools()
	tools = append(tools, goods.Tools()...)

	ctx := context.Background()

	params := openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage("您好，我是你的助理"),
			openai.DeveloperMessage("你是一个帮助用户管理物品的助理，你需要记录用户的物品信息，包括物品名称和位置，并在用户需要时提供物品信息"),
			openai.UserMessage("我的单车在哪里？"),
			// openai.UserMessage("我买了一个单车放在门口了"),
		},
		Model: "qwen3:4b",
		Tools: tools,
	}

	completion, err := client.Chat.Completions.New(ctx, params)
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

	completion, err = client.Chat.Completions.New(ctx, params)
	if err != nil {
		panic(err)
	}

	println(completion.Choices[0].Message.Content)
}

package mcpclient

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Client struct {
	client    *mcp.Client
	transport *mcp.StreamableClientTransport
}

func NewClient() *Client {
	var c Client
	c.transport = &mcp.StreamableClientTransport{
		Endpoint: "http://localhost:8080",
	}
	c.client = mcp.NewClient(&mcp.Implementation{
		Name:    "lazy",
		Version: "v1.0.0",
	}, nil)
	return &c
}

func (c *Client) Invoke(ctx context.Context, name string, args any) (string, error) {
	session, err := c.client.Connect(ctx, c.transport, nil)
	if err != nil {
		return "", err
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		return "", err
	}
	if result.IsError {
		return "", errors.New("tool call failed")
	}

	return result.Content[0].(*mcp.TextContent).Text, nil
}

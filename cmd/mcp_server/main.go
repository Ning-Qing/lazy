package main

import (
	"context"
	"log"

	"github.com/Ning-Qing/lazy/tools/goods"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()
	server := mcp.NewServer(
		&mcp.Implementation{Name: "lazy", Version: "v1.0.0"}, nil)

	// Register tools.
	goods.Register(server)

	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

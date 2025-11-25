package main

import (
	"log/slog"
	"net/http"

	"github.com/Ning-Qing/lazy/model"
	"github.com/Ning-Qing/lazy/tools/goods"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if err := model.InitDB(); err != nil {
		slog.Error("InitDB failed", "err", err)
		return
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "lazy", Version: "v1.0.0"}, nil)

	// Register tools.
	goods.Register(server)

	// Run the server over stdin/stdout, until the client disconnects.
	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)

	// Start the HTTP server.
	if err := http.ListenAndServe(":8080", handler); err != nil {
		slog.Error("ListenAndServe failed", "err", err)
	}
}

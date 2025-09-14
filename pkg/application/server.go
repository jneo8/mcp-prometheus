package application

import (
	"fmt"

	"github.com/jneo8/mcp-prometheus/pkg/config"
	"github.com/mark3labs/mcp-go/server"
)

func newStreamableHTTPServer(mcpServer *server.MCPServer, cfg config.Config) *server.StreamableHTTPServer {
	return server.NewStreamableHTTPServer(
		mcpServer, cfg.StreamableHTTPOptions()...,
	)
}

func runStreamableHTTPServer(httpServer *server.StreamableHTTPServer, cfg config.Config) error {
	return httpServer.Start(fmt.Sprintf(":%d", cfg.Port))
}

func runStdioServer(mcpServer *server.MCPServer) error {
	return server.ServeStdio(mcpServer)
}
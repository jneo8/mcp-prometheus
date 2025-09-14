package application

import (
	"context"
	"fmt"
	"log"

	"github.com/jneo8/mcp-prometheus/pkg/config"
	"github.com/jneo8/mcp-prometheus/pkg/prometheus"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Application interface {
	RunServer() error
}

type application struct {
	mcpServer *server.MCPServer
	config    config.Config
	adapter   *prometheus.Adapter
}

func NewApplication(cfg config.Config, adapter *prometheus.Adapter) (Application, error) {
	app := &application{
		mcpServer: server.NewMCPServer(
			config.MCPServerName,
			config.Version,
			server.WithLogging(),
		),
		config:  cfg,
		adapter: adapter,
	}
	if err := app.init(); err != nil {
		return nil, err
	}
	return app, nil
}

func (a *application) RunServer() error {
	if a.config.Debug {
		log.Printf("Starting %s v%s", config.AppName, config.Version)
		log.Printf("Server type: %s", a.config.ServerType)
		log.Printf("Prometheus URL: %s", a.config.PrometheusURL)
		if a.config.IsHTTPServer() {
			log.Printf("HTTP server listening on %s", a.config.URL())
		}
	}

	if a.config.IsStdioServer() {
		return runStdioServer(a.mcpServer)
	}
	streamableHTTPServer := newStreamableHTTPServer(a.mcpServer, a.config)
	return runStreamableHTTPServer(streamableHTTPServer, a.config)
}

func (a *application) init() error {
	tool := mcp.Tool{
		Name:        "get_alert_rules",
		Description: "Retrieve Prometheus alert rules with optional filtering",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]any{
				"rule_group": map[string]any{
					"type":        "string",
					"description": "Filter by rule group name",
				},
				"rule_name": map[string]any{
					"type":        "string",
					"description": "Filter by specific rule name",
				},
				"state": map[string]any{
					"type":        "string",
					"description": "Filter by alert state (firing, pending, inactive)",
				},
				"format": map[string]any{
					"type":        "string",
					"description": "Response format (json, table, summary)",
					"enum":        []string{"json", "table", "summary"},
				},
			},
		},
	}

	a.mcpServer.AddTool(tool, a.handleGetAlertRules)
	return nil
}

func (a *application) handleGetAlertRules(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var alertParams prometheus.GetAlertRulesParams

	alertParams.RuleGroup = req.GetString("rule_group", "")
	alertParams.RuleName = req.GetString("rule_name", "")
	alertParams.State = req.GetString("state", "")
	alertParams.Format = req.GetString("format", "")

	result, err := a.adapter.GetAlertRules(alertParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get alert rules: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: fmt.Sprintf("%v", result),
			},
		},
	}, nil
}
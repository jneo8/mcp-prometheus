# MCP Prometheus

MCP server for accessing Prometheus alert rules.

## Usage

```bash
# Stdio mode (default)
./mcp-prometheus --prometheus-url http://localhost:9090

# HTTP mode
./mcp-prometheus --server-type http --port 8080
```

## Tools

- `get_alert_rules`: Retrieve Prometheus alert rules with optional filtering

## Parameters

- `rule_group`: Filter by rule group name
- `rule_name`: Filter by rule name
- `state`: Filter by alert state (firing, pending, inactive)
- `format`: Response format (json, table, summary)
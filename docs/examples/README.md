# MCP Configuration Examples

This directory contains example configurations for integrating `summary-mysql` MCP server with various AI assistants and applications.

## Files Overview

| File | Description |
|------|-------------|
| `mcp.json` | Basic MCP server configuration file |
| `claude_desktop_config.json` | Claude Desktop integration |
| `cursor_mcp.json` | Cursor IDE integration |
| `webapp_mcp_config.json` | Web application SSE/HTTP integration |

## Quick Start

### 1. Claude Desktop

```bash
# 1. Build the binary
go build -o bin/summary-mysql ./main.go

# 2. Copy the binary to a permanent location
cp bin/summary-mysql /usr/local/bin/summary-mysql

# 3. Add config to Claude Desktop
# macOS: ~/Library/Application Support/Claude/claude_desktop_config.json
# Linux: ~/.config/Claude/claude_desktop_config.json

# 4. Restart Claude Desktop
```

Edit `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "summary-mysql": {
      "command": "/usr/local/bin/summary-mysql",
      "args": ["mcp"]
    }
  }
}
```

### 2. Cursor IDE

Edit `cursor_mcp.json` and add to Cursor settings:

```json
{
  "mcpServers": {
    "summary-mysql": {
      "command": "/usr/local/bin/summary-mysql",
      "args": ["mcp"]
    }
  }
}
```

### 3. Web Application (SSE)

```bash
# Start MCP server with SSE transport
./bin/summary-mysql mcp --transport sse --port 8080
```

Then configure your web app:

```json
{
  "mcpServers": {
    "summary-mysql": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

## Available MCP Tools

Once connected, you can use these tools:

| Tool | Description |
|------|-------------|
| `mysql_summary` | Get comprehensive MySQL summary with QPS/TPS calculation |
| `mysql_status` | Get quick MySQL status (uptime, threads, queries, connections) |
| `mysql_variables` | Get MySQL system variables with optional pattern filter |
| `mysql_processlist` | Get MySQL process list with thread details |

## Using Config File

You can also configure MCP server via config file:

```bash
# Start with config file
./bin/summary-mysql mcp --config mcp.json
```

Example `mcp.json`:

```json
{
  "name": "summary-mysql",
  "version": "0.1.0",
  "description": "MySQL summary collection MCP server",
  "transport": "stdio",
  "host": "0.0.0.0",
  "port": 8080,
  "enable_stdio": true,
  "enable_sse": false,
  "enable_http": false
}
```

## Transport Options

| Transport | Description | Use Case |
|-----------|-------------|----------|
| `stdio` | Standard input/output | Claude, Cursor, local AI assistants |
| `sse` | Server-Sent Events over HTTP | Web applications |
| `http` | Streamable HTTP | Web applications |
| `all` | All transports simultaneously | Development/testing |

## Debug with Inspector

Use `@modelcontextprotocol/inspector` to test and debug your MCP server.

### Installation

```bash
# Install globally
npm install -g @modelcontextprotocol/inspector

# Or run directly with npx
npx @modelcontextprotocol/inspector
```

### Usage with stdio Transport

```bash
# Build the binary first
go build -o bin/summary-mysql ./main.go

# Run inspector with stdio
npx @modelcontextprotocol/inspector ./bin/summary-mysql mcp
```

This will open a web UI at `http://localhost:5173` where you can:
- View available tools
- Test tool calls with custom parameters
- See request/response logs
- Debug connection issues

### Usage with SSE/HTTP Transport

```bash
# Start MCP server in one terminal
./bin/summary-mysql mcp --transport sse --port 8080

# Run inspector with HTTP URL
npx @modelcontextprotocol/inspector http://localhost:8080/mcp
```

### Inspector Options

```bash
# Specify port (default: 5173)
npx @modelcontextprotocol/inspector ./bin/summary-mysql mcp --port 3000

# Specify host (default: localhost)
npx @modelcontextprotocol/inspector ./bin/summary-mysql mcp --port 3000 --host 0.0.0.0

# With custom transport args
npx @modelcontextprotocol/inspector ./bin/summary-mysql mcp -- --transport sse --port 8080
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Connection refused | Ensure MCP server is running before starting inspector |
| Tools not showing | Check if transport matches (stdio vs http) |
| Timeout errors | Increase timeout with `--timeout` flag |
| MySQL connection errors | Verify MySQL credentials and network access |

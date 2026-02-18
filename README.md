# summary-mysql

English | [简体中文](./README_CN.md)

summary-mysql is a Go CLI project for MySQL management, providing both CLI commands and MCP (Model Context Protocol) server capabilities.

## Quick Start

```bash
go mod tidy
go build -o bin/summary-mysql ./main.go
./bin/summary-mysql version
```

## Commands

- `version`: Print build and version info
- `summary`: Get MySQL summary report (variables, status, databases, plugins, engines, process list, users, replication, binlog, InnoDB status, QPS/TPS)
- `mcp`: Start MCP server (supports stdio, SSE, HTTP transports)

## MCP Server

The `mcp` command starts an MCP server that provides MySQL management tools for AI assistants like Claude and Cursor.

### Supported Transports

- `stdio`: Standard input/output (default, for Claude/Cursor)
- `sse`: Server-Sent Events over HTTP
- `http`: Streamable HTTP
- `all`: Start all transports simultaneously

### Usage Examples

```bash
# Start with stdio (default, for Claude/Cursor)
summary-mysql mcp

# Start with SSE
summary-mysql mcp --transport sse --host localhost --port 8080

# Start with HTTP
summary-mysql mcp --transport http --host 0.0.0.0 --port 8080

# Start all transports
summary-mysql mcp --transport all

# Start with config file
summary-mysql mcp --config mcp.json
```

### Available MCP Tools

| Tool | Description |
|------|-------------|
| `mysql_summary` | Get comprehensive MySQL summary with QPS/TPS calculation |
| `mysql_status` | Get quick MySQL status (uptime, threads, queries, connections) |
| `mysql_variables` | Get MySQL system variables with optional pattern filter |
| `mysql_processlist` | Get MySQL process list with thread details |

## MCP Layering

- `cmd/mcp.go`: Thin CLI entry, delegates to internal package
- `internal/mcp/server.go`: Builds and starts MCP server (supports stdio/SSE/HTTP)
- `internal/mcp/handler/*`: Tool registration and request parsing
- `internal/mcp/service/*`: Business logic called by handlers

## MySQL Summary

```bash
# Get summary with default settings
summary-mysql summary

# Connect to remote MySQL
summary-mysql summary -h 192.168.1.100 -P 3306 -u root -p

# Get text output instead of JSON
summary-mysql summary --format text

# Skip snapshot (faster, no QPS/TPS)
summary-mysql summary --no-snapshot
```

## Included Utilities

- `pkg/log`: Zap logger wrapper with stdio/stderr/file output and log rotation
- `utils/time_util`: Shared timestamp layout constants
- `utils/retry`: Retry helpers with exponential backoff + jitter
- `utils/http_util`: HTTP client wrapper with retry and JSON helpers
- `utils/file_util`: Common file helpers (exists/copy/json read-write)
- `internal/collector`: MySQL data collection module
- `internal/formatter`: Output formatter (JSON/Text)

## Development

```bash
make help
make fmt
make test
make build
```

## License

MIT. See `LICENSE`.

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
- `summary`: Get MySQL summary report (variables, status, databases, plugins, engines, process list, users, replication, binlog, InnoDB status, QPS/TPS, schema stats, table cache, security, noteworthy technologies)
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
summary-mysql summary -t 192.168.1.100 -P 3306 -u root -p

# Get text output instead of JSON
summary-mysql summary --format text

# Skip snapshot (faster, no QPS/TPS)
summary-mysql summary --no-snapshot
```

### How It Works

The `summary` command collects MySQL information by executing read-only SQL queries:

1. **Basic Info**: `SELECT VERSION()`, `SHOW VARIABLES`, `SHOW STATUS`
2. **Object Lists**: `SHOW DATABASES`, `SHOW PLUGINS`, `SHOW ENGINES`
3. **Process List**: `SHOW FULL PROCESSLIST`
4. **Replication**: `SHOW MASTER STATUS`, `SHOW SLAVE STATUS`, `SHOW REPLICA STATUS`
5. **Binlog**: `SHOW MASTER LOGS`, `SHOW BINARY LOGS`
6. **InnoDB**: `SHOW ENGINE INNODB STATUS`
7. **Schema Stats**: Query `information_schema` for tables, views, engines, indexes, columns
8. **Table Cache**: `table_open_cache` and `Open_tables` status
9. **Security**: Query `mysql.user` for user counts and password status
10. **Noteworthy Tech**: Detect FullText, spatial types, foreign keys, partitioning, compression, SSL, etc.
11. **Processlist Summary**: Aggregate processlist by Command/User/Host/DB/State
12. **Snapshot** (optional): Two consecutive `SHOW GLOBAL STATUS` queries 10 seconds apart to calculate QPS/TPS

All queries are read-only and use `information_schema` or `performance_schema` as needed.

### Database Risks

| Risk | Level | Mitigation |
|------|-------|------------|
| Connection overload | Low | Uses single connection with 30s timeout |
| Query load | Low | Only executes lightweight `SHOW` and `SELECT` queries |
| Sensitive data exposure | Medium | Avoids exposing password hashes, but results may contain sensitive config; handle output carefully |
| Long-running queries | Low | Processlist query may hang on huge connection count; limited to first 20 threads in output |
| Snapshot latency | Low | Adds 10s delay when `--no-snapshot` is not set |

**Recommendations**:
- Use `--no-snapshot` for production systems under heavy load
- Run during maintenance windows or low-traffic periods
- Review output before sharing (contains server configuration)
- Use dedicated read-only MySQL user if possible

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

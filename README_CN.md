# summary-mysql

[English](./README.md) | 简体中文

summary-mysql 是一个 Go CLI 项目，提供 MySQL 管理能力，支持 CLI 命令和 MCP（Model Context Protocol）服务器。

## 快速开始

```bash
go mod tidy
go build -o bin/summary-mysql ./main.go
./bin/summary-mysql version
```

## 命令

- `version`: 输出构建与版本信息
- `summary`: 获取 MySQL 汇总报告（版本、变量、状态、数据库、插件、引擎、进程列表、用户、复制、binlog、InnoDB 状态、QPS/TPS）
- `mcp`: 启动 MCP 服务器（支持 stdio、SSE、HTTP 传输）

## MCP 服务器

`mcp` 命令启动 MCP 服务器，为 Claude、Cursor 等 AI 助手提供 MySQL 管理工具。

### 支持的传输方式

- `stdio`: 标准输入输出（默认，用于 Claude/Cursor）
- `sse`: Server-Sent Events over HTTP
- `http`: Streamable HTTP
- `all`: 同时启动所有传输方式

### 使用示例

```bash
# 使用 stdio 启动（默认，用于 Claude/Cursor）
summary-mysql mcp

# 使用 SSE 启动
summary-mysql mcp --transport sse --host localhost --port 8080

# 使用 HTTP 启动
summary-mysql mcp --transport http --host 0.0.0.0 --port 8080

# 启动所有传输方式
summary-mysql mcp --transport all

# 使用配置文件启动
summary-mysql mcp --config mcp.json
```

### 可用的 MCP 工具

| 工具 | 描述 |
|------|------|
| `mysql_summary` | 获取完整的 MySQL 汇总报告（含 QPS/TPS 计算） |
| `mysql_status` | 获取快速 MySQL 状态（运行时间、线程、查询、连接） |
| `mysql_variables` | 获取 MySQL 系统变量，支持模式过滤 |
| `mysql_processlist` | 获取 MySQL 进程列表及线程详情 |

## MCP 分层

- `cmd/mcp.go`: 轻量 CLI 入口，负责调用内部模块
- `internal/mcp/server.go`: 构建并启动 MCP 服务器（支持 stdio/SSE/HTTP）
- `internal/mcp/handler/*`: 工具注册与请求解析
- `internal/mcp/service/*`: handler 调用的业务逻辑

## MySQL 汇总

```bash
# 使用默认设置获取汇总
summary-mysql summary

# 连接远程 MySQL
summary-mysql summary -h 192.168.1.100 -P 3306 -u root -p

# 输出文本格式而非 JSON
summary-mysql summary --format text

# 跳过快照（更快，无 QPS/TPS）
summary-mysql summary --no-snapshot
```

## 内置工具模块

- `pkg/log`: zap 日志封装，支持 stdio/stderr/file 输出和日志轮转
- `utils/time_util`: 通用时间格式常量
- `utils/retry`: 指数退避 + 抖动重试工具
- `utils/http_util`: 内置重试与 JSON 辅助的 HTTP 客户端
- `utils/file_util`: 常用文件工具（存在性/复制/JSON 读写）
- `internal/collector`: MySQL 数据采集模块
- `internal/formatter`: 输出格式化器（JSON/Text）

## 开发

```bash
make help
make fmt
make test
make build
```

## License

MIT，详见 `LICENSE`。

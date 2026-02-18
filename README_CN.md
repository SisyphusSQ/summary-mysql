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
- `summary`: 获取 MySQL 汇总报告（版本、变量、状态、数据库、插件、引擎、进程列表、用户、复制、binlog、InnoDB 状态、QPS/TPS、Schema 统计、Table Cache、安全信息、关键技术检测）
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
summary-mysql summary -t 192.168.1.100 -P 3306 -u root -p

# 输出文本格式而非 JSON
summary-mysql summary --format text

# 跳过快照（更快，无 QPS/TPS）
summary-mysql summary --no-snapshot
```

### 工作原理

`summary` 命令通过执行只读 SQL 查询来收集 MySQL 信息：

1. **基础信息**: `SELECT VERSION()`, `SHOW VARIABLES`, `SHOW STATUS`
2. **对象列表**: `SHOW DATABASES`, `SHOW PLUGINS`, `SHOW ENGINES`
3. **进程列表**: `SHOW FULL PROCESSLIST`
4. **复制状态**: `SHOW MASTER STATUS`, `SHOW SLAVE STATUS`, `SHOW REPLICA STATUS`
5. **Binlog**: `SHOW MASTER LOGS`, `SHOW BINARY LOGS`
6. **InnoDB**: `SHOW ENGINE INNODB STATUS`
7. **Schema 统计**: 查询 `information_schema` 获取表、视图、引擎、索引、列统计
8. **Table Cache**: `table_open_cache` 和 `Open_tables` 状态
9. **安全信息**: 查询 `mysql.user` 获取用户数和密码状态
10. **关键技术检测**: 检测 FullText、空间类型、外键、分区、压缩、SSL 等
11. **进程列表汇总**: 按 Command/User/Host/DB/State 聚合进程列表
12. **快照**（可选）: 连续两次 `SHOW GLOBAL STATUS` 查询，间隔 10 秒，用于计算 QPS/TPS

所有查询均为只读，使用 `information_schema` 或 `performance_schema`。

### 数据库风险

| 风险 | 级别 | 缓解措施 |
|------|------|----------|
| 连接过载 | 低 | 单连接 + 30 秒超时 |
| 查询负载 | 低 | 仅执行轻量级 `SHOW` 和 `SELECT` 查询 |
| 敏感数据泄露 | 中 | 不暴露密码哈希，但结果可能包含敏感配置；请妥善处理输出 |
| 长查询 | 低 | 进程列表查询在大量连接时可能卡住；输出限制为前 20 个线程 |
| 快照延迟 | 低 | 未设置 `--no-snapshot` 时会增加 10 秒延迟 |

**建议**:
- 生产环境高负载时使用 `--no-snapshot`
- 在维护窗口或低峰期运行
- 分享前检查输出（包含服务器配置）
- 尽可能使用只读 MySQL 用户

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

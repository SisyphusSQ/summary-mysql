## v0.1.0(20260218)
#### feature:
1. 新增基于 Cobra 的 CLI 基础结构，包含 `version`、`mcp`、`summary` 三个子命令，便于快速开展命令行开发。
2. 新增 `pkg/log` 日志组件，支持 `stdio/stderr/file` 三种输出模式，默认输出到 stdio，并兼容 MCP 场景的 stderr 隔离。
3. 新增 `mcp` 命令示例，接入 `github.com/mark3labs/mcp-go` 并内置 `hello` tool，便于快速接入 MCP Server 能力。
4. 新增 `summary` 命令，支持获取 MySQL 汇总报告（版本、变量、状态、数据库、插件、引擎、进程列表、用户、复制、binlog、InnoDB 状态及 QPS/TPS 计算）。
5. 新增 `internal/collector` 模块，提供 MySQL 数据采集能力，支持配置化采集项。
6. 新增 `internal/formatter` 模块，支持 JSON/Text 两种输出格式。
7. MCP 服务端新增多传输支持：stdio（默认）、SSE（Server-Sent Events）、HTTP（Streamable HTTP），支持单端口或多端口同时启动。
8. MCP 新增 MySQL 工具集：`mysql_summary`（完整汇总）、`mysql_status`（快速状态）、`mysql_variables`（系统变量）、`mysql_processlist`（进程列表），支持 MCP 客户端（如 Claude/Cursor）直接调用。
9. 新增 `docs/examples/` 目录，提供 MCP 配置文件示例（mcp.json、Claude Desktop、Cursor、Web App 配置）。

#### optimization:
1. 新增增强版 `Makefile`，提供 `fmt`、`lint`、`test`、`coverage`、`tidy` 与多平台交叉编译目标，完善工程化体验。
2. 新增 `vars` 构建注入变量与 `version` 展示逻辑，便于发布追踪与问题定位。
3. MCP 命令支持配置文件加载，可通过 `--config` 指定 JSON 配置文件灵活配置传输方式和端口。
4. 优化日志组件，增加基于文件路径的日志轮转能力（使用 lumberjack）。
5. 修复 `-h` 与 `--help` 简写冲突，将 `--host` 简写改为 `-t`。
6. Uptime 输出改为人类可读格式（如 `1d 2h 30m 45s`）。
7. Bytes 相关输出改为人类可读格式（如 `1.50 MB`、`2.35 GB`）。
8. README 新增工作原理说明及数据库风险提示。

#### bugFix:
1. 修复 MCP 命令默认日志输出到 stdout 可能污染协议流的问题，统一在 MCP 场景下切换到 stderr。

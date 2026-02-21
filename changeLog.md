## v0.2.1(20260221)
#### security:
1. 修复安全问题：MCP handler 错误信息脱敏，防止内部错误信息（数据库路径、用户名等）泄露
2. 修复安全问题：UserStat.Password 字段添加 json:"-" 标签，避免密码哈希序列化到 JSON 输出
3. 新增输入验证：port 范围校验（1-65535）、format 值校验（json/text）

#### bugFix:
1. 修复 Context 取消不生效问题：snapshot 等待改用 select + ctx.Done() 支持用户取消请求
2. 修复解析错误被静默忽略问题：新增 parseUintSafe 函数统一处理字符串到 uint64 的安全转换

#### test:
1. 新增 collector_test.go：parseUintSafe、DSN、DefaultConfig 及各类结构体测试
2. 新增 formatter_test.go：NewFormatter、JSONFormatter、TextFormatter 测试
3. 新增 mysql_test.go：sanitizeError、getStringArg、getFloat64Arg、getBoolArg、matchesPattern 测试

## v0.2.0(20260218)
#### feature:
1. 新增 Schema 统计功能：数据库表/视图数量、按存储引擎统计表数量、按索引类型统计（BTREE/HASH/FULLTEXT）、按列类型统计
2. 新增 Table Cache 信息采集：表缓存大小及使用率
3. 新增 MyISAM Key Cache 信息采集：缓存大小、使用率、未刷新比例
4. 新增 Security 安全信息采集：用户总数、匿名用户数、无密码用户数、旧密码用户数、old_passwords 开关状态
5. 新增 Noteworthy Technologies 检测：FullText 索引、空间数据类型、外键、分区、InnoDB 压缩、SSL、XA 事务、NDB Cluster、Prepared Statements
6. 新增 Processlist Summary 聚合统计：按 Command/User/Host/DB/State 分组统计进程列表
7. 新增 Status Counters 状态计数器：支持按天/按秒/最近10秒的增量计算
8. 新增 Config File 配置文件信息结构（预留）
9. MCP 工具新增 MySQLInfo 完整数据结构支持

#### test:
1. 新增 TableCacheInfo、MyISAMInfo、SecurityInfo、SchemaStats、NoteworthyTech 等结构体测试
2. 新增 ProcesslistSummary、StatusCounters、EngineTableCount、IndexTypeCount、ColumnTypeCount 测试
3. 新增 Config 新字段测试和 MySQLInfo 完整结构测试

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

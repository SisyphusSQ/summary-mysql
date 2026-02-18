---
date: 2026-02-18
type: review
module: collector
tags: [code-review, security, testing, bug-fix]
---

# MySQL Collector 代码评审与优化

## 原始需求

对 summary-mysql 项目进行代码评审，识别风险点并进行修复，同时添加单元测试用例。

## 风险点识别

### 1. Context 取消不生效
- **位置**: collector/collector.go:488
- **问题**: `time.Sleep()` 阻塞式等待，不响应 context 取消
- **影响**: 用户取消请求后仍需等待 10 秒快照完成

### 2. 解析错误被静默忽略
- **位置**: collector/collector.go:466-484
- **问题**: 使用 `strconv.ParseUint(xxx, 10, 64)` 且忽略 error 返回值
- **影响**: 状态值解析失败时无法感知

### 3. 内部错误信息暴露
- **位置**: mcp/handler/mysql.go:72,82
- **问题**: 直接将内部错误信息返回给 MCP 客户端
- **影响**: 敏感信息泄露（数据库路径、用户名等）

### 4. 敏感数据序列化
- **位置**: types.go:190
- **问题**: UserStat.Password 字段未排除 JSON 序列化
- **影响**: 密码字段会被输出到 JSON 结果

### 5. 缺少输入验证
- **位置**: mcp/handler/mysql.go
- **问题**: 未验证 port 范围、format 值等
- **影响**: 非法输入可能导致异常行为

## 修复方案

### 1. Context 取消支持
```go
select {
case <-time.After(c.opts.snapshotInterval):
case <-ctx.Done():
    return ctx.Err()
}
```

### 2. 安全解析函数
```go
func parseUintSafe(s string) uint64 {
    if s == "" { return 0 }
    v, err := strconv.ParseUint(s, 10, 64)
    if err != nil { return 0 }
    return v
}
```

### 3. 错误信息脱敏
```go
func sanitizeError(err error) string {
    msg := err.Error()
    if strings.Contains(msg, "connection refused") {
        return "MySQL connection refused"
    }
    // ... 更多模式匹配
    return "MySQL error"
}
```

### 4. 密码字段排除
```go
Password string `json:"-"`  // 排除 JSON 序列化
```

### 5. 输入验证
```go
if port < 1 || port > 65535 {
    return mcp.NewToolResultError("Invalid port number")
}
if format != "json" && format != "text" {
    return mcp.NewToolResultError("Invalid format, use 'json' or 'text'")
}
```

## 执行摘要

- **改动文件**:
  - internal/collector/collector.go
  - internal/collector/types.go
  - internal/mcp/handler/mysql.go
  - internal/formatter/formatter.go

- **新增测试文件**:
  - internal/collector/collector_test.go
  - internal/formatter/formatter_test.go
  - internal/mcp/handler/mysql_test.go

## 测试覆盖

| 模块 | 测试用例 |
|------|----------|
| collector | parseUintSafe, DSN, DefaultConfig |
| formatter | NewFormatter, JSONFormatter, TextFormatter |
| handler | sanitizeError, getStringArg, getFloat64Arg, getBoolArg, matchesPattern |

## 经验教训

### 有效做法
- 使用 `select` + `ctx.Done()` 实现可取消的等待
- 添加 helper 函数统一处理解析错误
- 错误信息脱敏是 MCP 服务的安全最佳实践

### 踩坑记录
- 首次修改后测试失败：getStringArg 对空字符串返回默认值而非原值，修正测试用例
- NewFormatter 对非法 format 返回 nil 而非 error，修复实现

## 相关
- 参考项目: summary-sys (系统信息采集)
- 调研文档: pt-mysql-summary Go 重构与 MCP 封装调研.md

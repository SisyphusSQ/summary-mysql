---
date: 2026-02-18
type: optimization
module: summary
tags: [cli, optimization, user-experience]
---

# CLI 优化：flag 冲突修复与人类可读输出

## 原始需求
1. 修复 `-h` 与 `--help` 简写冲突，改用 `-t` 简写 `--host`
2. Uptime 仅用 seconds 不够可读，改为人类可读格式
3. Bytes 相关参数转成人类可读数字
4. 补充 README 说明工作原理及数据库风险

## 决策记录
- `-h` vs `-t` → 选择 `-t`，因为 `-h` 与 `--help` 冲突（Cobra 默认 `-h` 绑定到 help）
- 直接修改输出格式 vs 添加配置选项 → 直接修改输出格式，因为这是体验优化，不需要用户配置

## 执行摘要
- 改动文件: cmd/summary.go, internal/formatter/text.go, README.md, README_CN.md, changeLog.md
- 核心变更:
  - `--host` 简写从 `-h` 改为 `-t`
  - 新增 `formatDuration()` 将秒数转为 `1d 2h 30m 45s` 格式
  - 新增 `formatBytes()` 将字节数转为 `1.50 MB`、`2.35 GB` 格式
  - README 新增"How It Works"和"Database Risks"章节

## 经验教训
### 有效做法
- 使用 Cobra 的 `StringVarP` 轻松修改 flag 简写
- 人类可读格式使用整数除法 + 单位数组，代码简洁

### 踩坑记录
- LSP 报错：`int64` 类型不匹配 → 改为 `uint64` 匹配原始类型

## 相关
- 关联记忆: by-module/collector/2026-02-18-code-review.md

# work-cli

统一的本地工作数据采集 CLI，供人类或 AI Agent 通过命令行采集和查询个人工作数据。

## 项目定位

- 采集本地 Chrome、Git、Claude Code、OpenCode、Codex、Cursor 等工具的使用记录
- 封装 lark-cli 的数据采集接口（日历、消息、文档）
- 输出统一 JSON 格式，支持 Agent 消费

## 技术栈

- Go 1.22+
- Cobra (CLI 框架)
- 无外部数据库依赖，数据以 JSON 文件按日期分区存储

## 命令结构

```
mp-work collect [--date YYYYMMDD] [--all | <source>...]
mp-work query [--date YYYYMMDD] [--source X] [timeline|summary]
mp-work sources
mp-work config [init|set|show]
```

## 安装方式

从源码安装：`git clone && make install`，更新：`git pull && make install`

## 数据源

| Source | 本地路径 | 格式 |
|--------|----------|------|
| chrome | ~/Library/Application Support/Google/Chrome/Default/History | SQLite |
| git | 配置的 repo roots 下的 .git | git log |
| claude | ~/.claude/projects/, ~/.claude/sessions/ | JSONL |
| opencode | ~/.local/share/opencode/opencode.db | SQLite |
| codex | ~/.codex/history.jsonl, ~/.codex/logs_2.sqlite | JSONL+SQLite |
| cursor | ~/Library/Application Support/Cursor/User/globalStorage/ | LevelDB/JSON |
| lark | via lark-cli subprocess | JSON |

## 数据存储

```
~/.work-cli/data/{YYYYMMDD}/{source}.json
~/.work-cli/config.yaml
```

## 输出格式

所有 collector 输出统一 Report 结构：
```json
{"source":"...", "date":"20250505", "collected_at":"...", "items":[...]}
```

## 开发约束

- stdout 只输出数据（JSON），stderr 输出诊断/错误信息
- 所有 collector 实现 Collector 接口，可独立测试
- --date 默认昨天，格式 YYYYMMDD
- lark 子命令通过 exec lark-cli 实现，不直接依赖飞书 SDK
- 代码简洁，不过度抽象
- macOS 优先，Linux 兼容

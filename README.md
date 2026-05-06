# mp-work

A unified local work data collector CLI. Collects activity from Chrome, Git, Claude Code, OpenCode, Codex, Cursor, and Lark into structured daily reports for humans and AI agents.

## Install (from source)

```bash
git clone <repo-url>
cd work-cli
make install
```

Requires Go 1.22+ and CGO (for SQLite). First install will automatically run interactive setup.

## Update

```bash
cd work-cli
git pull
make install
```

## Quick Start

```bash
# Collect yesterday's data (default)
mp-work collect

# Collect a specific date
mp-work collect --date 20260505

# Collect only specific sources
mp-work collect chrome git

# Query collected data as markdown
mp-work query --date 20260505
mp-work query --source cursor
```

## Commands

| Command | Description |
|---------|-------------|
| `mp-work collect [source...]` | Collect data from configured sources |
| `mp-work query [--source X]` | Output collected data as readable markdown |
| `mp-work sources` | List available data sources |
| `mp-work config init` | Interactive configuration setup |
| `mp-work config show` | Show current configuration |
| `mp-work config set <key> <value>` | Set a config value |
| `mp-work config add <key> <value>` | Add to a list config (sources, git_roots) |
| `mp-work config remove <key> <value>` | Remove from a list config |

## Data Sources

| Source | What it collects |
|--------|-----------------|
| chrome | Browsing history grouped by domain |
| git | Commits from configured repo directories |
| opencode | OpenCode AI coding sessions |
| claude | Claude Code conversation sessions |
| codex | Codex CLI sessions |
| cursor | Cursor AI sessions + usage stats |
| lark | Calendar, messages, docs (via lark-cli) |

## Output Format

Data is stored at `~/.work-cli/data/{YYYYMMDD}/` with both `.json` (structured) and `.md` (human/agent-readable) files per source.

`mp-work query` outputs the markdown files to stdout, suitable for piping to other tools or AI agents.

## Configuration

Config file: `~/.work-cli/config.yaml`

```yaml
data_dir: ~/.work-cli/data
sources:
  - chrome
  - git
  - opencode
  - claude
  - codex
  - cursor
git_roots:
  - ~/work
chrome_profile: Default
lark_cli_path: lark-cli
```

## Uninstall

```bash
make uninstall
```

This removes the binary, config, and all collected data (`~/.work-cli`). Then optionally remove the repo:

```bash
cd ..
rm -rf work-cli
```

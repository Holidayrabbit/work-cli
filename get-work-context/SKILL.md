---
name: mp-work
description: Use this skill to collect and query local work activity data via `mp-work` CLI.
---

# mp-work Skill

Use this skill to collect and query local work activity data via `mp-work` CLI.

## When to use

- When you need to understand what the user worked on during a specific day
- When summarizing daily/weekly work activity
- When the user asks "what did I do yesterday/today/this week"

## Commands

### Collect data

```bash
mp-work collect --date YYYYMMDD          # collect all configured sources for a date
mp-work collect --date YYYYMMDD chrome git  # collect specific sources only
```

Default date is yesterday. Sources: chrome, git, opencode, claude, codex, cursor, lark.

### Query data (returns markdown to stdout)

```bash
mp-work query --date YYYYMMDD              # all sources for that date
mp-work query --date YYYYMMDD --source git # single source
```

Output is markdown text suitable for reading directly. Each source produces a section with:
- **git**: commits with repo name, hash, message, timestamp
- **chrome**: browsing sessions grouped by domain with page titles and URLs
- **opencode/claude/codex/cursor**: AI coding sessions with full user/assistant conversation text
- **lark**: calendar events, messages, docs activity

### Manage configuration

```bash
mp-work config show                        # show current config
mp-work config add git_roots ~/new-project # add a git root
mp-work config remove sources lark         # disable a source
```

## Usage patterns

```bash
# Get yesterday's full work summary
mp-work query

# Get what was done on a specific date
mp-work collect --date 20260505 && mp-work query --date 20260505

# Just check git activity
mp-work query --source git

# Check AI tool usage
mp-work query --source opencode
mp-work query --source cursor
```

## Notes

- Data must be collected before it can be queried. Run `mp-work collect --date YYYYMMDD` first.
- Chrome history is read-only from SQLite; the browser should not be running or use `--date` for past dates.
- The `--date` flag defaults to yesterday (format: YYYYMMDD).
- All diagnostic output goes to stderr; only data (markdown) goes to stdout.

# add-agent-assist

## Why
The owner wants a person to set up and run muken by chatting with an AI agent such as Claude Code or Codex.

## What changes
- Phase 1: `muken render skill` prints a `SKILL.md`. The menu can write it into the project. No new command, no dependency.
- Phase 1: the menu starts an installed `claude` or `codex`.
- Phase 2, only if needed: `confirm: human` in `muken.yaml`, then `--json` or `muken mcp`.

## Impact
- Specs: `cli`. Code: a new small package for the skill text, `cmd_misc.go`, `cmd/muken/menu.go`.
- Roadmap: a new feature before 1.0. The owner accepts or moves it to 1.1.

# Design

## Options

| | What | Cost | Verdict |
|---|---|---|---|
| A | The user's agent runs muken, guided by a skill file | ~100 lines, no dependency | **Phase 1** |
| B | `muken mcp` with the official Go SDK | +1.88 MB linux, +1.92 MB windows, 4 to 13 modules (measured, probe). By hand: no module, size not measured | Later |
| C | The menu starts `claude` or `codex` with a first prompt | ~40 lines. Prompt arguments **unverified** | Phase 1, after A |
| D | muken calls an LLM API | API keys, cost, project data sent by muken, more code | Rejected |

## Where the agents read
- Claude Code: project skills in `.claude/skills/<name>/SKILL.md` (https://code.claude.com/docs/en/skills). It reads `AGENTS.md` when no `CLAUDE.md` exists (https://code.claude.com/docs/en/memory). Project MCP servers in `.mcp.json` need approval in interactive sessions, not with `-p` (https://code.claude.com/docs/en/mcp).
- Codex: repository skills in `.agents/skills`, `SKILL.md` with `name` and `description` (https://learn.chatgpt.com/docs/build-skills). MCP in `[mcp_servers.<id>]` of `config.toml` (https://learn.chatgpt.com/docs/config-file/config-reference).

muken writes the same skill to both folders. It never edits the user's `AGENTS.md` or `CLAUDE.md`, and never overwrites a skill file without asking.

## The skill says
- Allowed: `init` with flags, `doctor`, `status`, `deploy --plan`, `logs`, `render ci`.
- The human runs: `up`, `deploy`, `rollback`, `scale`, `maintenance`, `server create|delete`, `dns`, `secrets`. The agent prints the command and stops.
- Never: read `.muken/`, pass `--yes` or `--reveal`, run `ssh` or `exec`.

## What this can and cannot enforce
The skill is advice. **An agent with a shell and the SSH key can do anything the user can**, with muken or with `ssh` directly. It can also read `.muken/age.key`, and `logs` can print secrets of the app. muken cannot prevent this.

| Measure | Strength |
|---|---|
| Agent ask or deny rules for `muken deploy` and the others | Helps. Argument patterns are fragile and bypass modes exist (https://code.claude.com/docs/en/permissions) |
| `confirm: human`: the four dangerous actions read the app name from the terminal and ignore `--yes` | Speed bump. Stops an agent with no TTY; one that makes a pseudo terminal or edits the file gets past it. CI cannot use it |
| The agent's session has no usable SSH key: passphrase key in `ssh-agent` with `ssh-add -c` | Real, if no unprotected key is readable. **Unverified** on macOS and Windows |
| Deploy only from CI with a required reviewer (`render ci`) | Real |

Today `--yes` also confirms `server create` and `server delete`. Phase 1 does not change that.

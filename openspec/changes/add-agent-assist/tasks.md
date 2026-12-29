## Context
Read: `design.md` here, `internal/ci/` (how a file is rendered), `cmd_misc.go`
Skip: `internal/deploy/`

No code before the owner says GO.

- [ ] 1 `render skill`, with a test that the text names no removed command. Check: `make t PKG=./cmd/muken RUN=Render`
- [ ] 2 Menu item that writes both skill files after a yes. Uses the menu of `cmd/muken/menu.go`. Check: `make t PKG=./cmd/muken`
- [ ] 3 Menu item that starts `claude` or `codex` when found. Check their arguments first. Check: by hand
- [ ] 4 Guide section with the limits and the permission rules. Check: `make check`
- [ ] 5 By hand: one setup through each agent; write the result in the guide

## Log
- Next: the owner decides.

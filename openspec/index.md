# Index

Pick the capability and open its spec. Do not search the tree. Paths are under `src/`.

| Capability | Spec | Code |
|---|---|---|
| Commands, arguments, config, servers, binaries | `specs/cli/spec.md` | `cmd/muken/`, `internal/config/`, `internal/provider/`, `internal/ui/`, `internal/ci/` |
| Deploy, rollback, plan | `specs/deploy/spec.md` | `internal/deploy/`, `cmd/muken/cmd_ops.go` |
| Maintenance | `specs/maintenance/spec.md` | `internal/deploy/`, `cmd/muken/cmd_ops.go` |
| Setup: `up`, `doctor` | `specs/setup/spec.md` | `internal/deploy/provision.go`, `cmd/muken/cmd_ops.go`, `cmd_misc.go` |
| Keys: age key, SSH key | `specs/keys/spec.md` | `internal/secrets/`, `internal/project/`, `cmd/muken/cmd_key.go` |
| AI agent: skill, start Claude Code or Codex | `specs/agent/spec.md` | `internal/skill/`, `cmd/muken/agent.go` |
| Image | `specs/image/spec.md` | `Dockerfile`, `.github/workflows/image.yml` |

No spec: Cloudflare (`internal/cloudflare/`), SSH runner (`internal/remote/`), presets (`internal/catalog/`). Read the code and one section of `docs/guide.md`.

Do not read `dist/`, `THIRD_PARTY_NOTICES.txt`, `LICENSE` or `NOTICE`. Never read all of `docs/guide.md`.

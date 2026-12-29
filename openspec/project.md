# Project

Update this file when a decision or the layout changes.

## Purpose

muken puts a Docker app on one server you own, with no gap between releases. It connects over SSH, prepares a Debian or Ubuntu server (Docker, firewall, Traefik), starts the new release next to the old one, switches traffic after a health check, and goes back when a check fails.

It was made for the images of [shinsenter/php](https://github.com/shinsenter/php) and works with any app that answers an HTTP health check. muken never builds images.

Users read `docs/guide.md`. The maintainer, who is learning Go from this code, reads `docs/development.md`.

## Tech

- Go, version in `src/go.mod`. Four dependencies: SSH (`x/crypto`), terminal (`x/term`), YAML and age. A new one needs a reason in a change.
- CI: GitHub Actions. `ci` tests and scans, `release` builds binaries on a `v*` tag, `image` builds the image on a `v*` tag, `cleanup` deletes old workflow runs.
- External services: DigitalOcean, Hetzner and Cloudflare APIs, ghcr.io, GitHub. Never call a real one without asking.

## Layout

| Path | Purpose |
|---|---|
| `src/cmd/muken/` | The commands. `main.go` has the table |
| `src/internal/` | One package per job: `config`, `deploy`, `remote` (SSH runner and fake), `secrets`, `project` (`.muken/`), `provider`, `cloudflare`, `catalog`, `ci`, `skill`, `ui` |
| `src/Dockerfile` | The `cli` image |
| `src/legal/` | Copies of the root legal texts, made by `make sync-legal` |
| `third_party/shinsenter-php/` | Read only. See `openspec/upstream.md` |

## Principles

- Keep it super simple. Small and readable: a person who knows PHP and is new to Go can follow the code from top to bottom.
- Everything that changes the server goes through `remote.Runner`, so a test can watch it with `remote.Fake`.
- A failure before the traffic switch leaves the old release serving.
- Errors tell the user what to do next: `ui.Errf(hint, ...)`, with the fix in the hint.
- Tests are offline and do not depend on the machine: no server, Docker, network, real `~/.ssh` or ssh-agent. Use `t.TempDir()` and `t.Setenv`.
- Few commands and flags. Do not add one that few people need.
- The guide promises no gap. A command that can interrupt an app warns first, in its output and in the guide section "When an interruption is possible".

## Code style

- Go files start with two lines: `Copyright 2026 Mai Nhut Tan` and `SPDX-License-Identifier: Apache-2.0`.
- Comments say why, not what. One short sentence per line.
- A function does one job in about 40 lines. Early returns. Plain code over clever code. `gofmt`.

## Docs style

- English, for an engineer who uses Docker. Short paragraphs, tables for options and steps.
- GitHub alerts for highlights. The Pages theme is `jekyll-theme-midnight`.
- Placeholders that cannot be mistaken for real values: `YOUR_SERVER_IP`, `example.com`.
- `README.md` and `docs/guide.md` SHALL show terminal screenshots from the current build, stored in `docs/img/`, with alt text. Render at 2x or more, show at half size, compress to keep files small.
- A screenshot shows no personal path, name or host. Take it again when the UI changes.
- After a change, read it again as the user: no contradictions, old versions or claims the code does not back.

## Task rules

- Dependency change: run `src/scripts/third-party-notices.sh` and commit `THIRD_PARTY_NOTICES.txt`. Run `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` after it and before a release.
- Code change: change `docs/guide.md` and `CHANGELOG.md` with the code.
- Commit types follow semver: `feat:` minor, `fix:` patch, `!` major.
- Tag `vX.Y.Z` on `main` starts `release`. Never tag without being asked.
- Accept only code that `CONTRIBUTING.md` lets you license. The name "muken" is covered by `TRADEMARK.md`.

## Constraints

- One server per app. Debian and Ubuntu servers only. No load balancer, database backups, migration rollback, web UI or monitoring agent.
- The muken binary is static (no CGO), stays small and runs on linux, darwin and windows, each on amd64 and arm64, and on 32-bit linux/arm.

## Decisions

| Decision | Why |
|---|---|
| Cut to the CLI for one server (2026-12-29): no web UI, agent, Kubernetes output, AWS, Google Cloud or Vultr | KISS, and little of it had run on a real setup |
| `muken migrate` waits on `feature/parked` until ten conversations give three who would pay | Do not ship before there is demand |
| Similar jobs share a command: `deploy --plan`, `init --list`, `up`, `server key`, `render ci` | Fewer commands to learn |
| `up` has no setup flag | Safe to repeat: a failed setup leaves the `muken` network missing, so the next `up` runs it all |
| Keys live in `.muken/` next to `muken.yaml`, with `~/.config/muken/age.key` as fallback | One context per project, and one mount carries it into Docker |
| `secrets init` and `server key` never overwrite a key | An overwritten key makes the secrets unreadable |
| A relative `server.ssh_key` is relative to the folder of `muken.yaml` | The same file works on the host and in Docker |
| `deploy` and `rollback` end maintenance unless `--keep-maintenance` | Hidden state surprises people |
| `doctor` only warns about a missing proxy before the first `up`. `up` warns before it restarts Docker or the proxy | No surprise, no gap without a warning |

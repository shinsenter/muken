# Changelog

All notable changes are in this file.

## [Unreleased]
- Fix: Laravel scheduled tasks no longer run once per web container. muken keeps the scheduler of the image on one web replica, or on none when a worker runs it. It applies from the next deploy; `muken.yaml` does not change.
- PHP 8.6 is no longer marked as a release candidate.
- Fix: `muken init` warns that a stock image has no application code also when the folder holds a project, and lists the steps to ship your own image.
- Fix: the release workflow names the repository, so it can create the GitHub release.
- `muken render skill` prints a `SKILL.md` for Claude Code and Codex. The menu of `muken` can write it into the project and start `claude` or `codex`. The skill is advice: muken cannot enforce it.
- `MUKEN_ACCENT` (0-255) changes the accent color of the console.
- **Breaking:** `muken rollback` without a terminal (CI, cron, a pipe) needs `--yes`. `deploy` did not change.
- **Breaking:** removed the AWS, Google Cloud and Vultr providers. Use `digitalocean` or `hetzner`. A server you already have still works: keep its `server.host` and `server.user`.
- **Breaking:** removed `muken render k8s`. `render ci` stays.
- **Breaking:** removed the web UI, `muken serve` and the `/setup` form. One Docker image remains, muken on `alpine`, tagged `latest`. The `:cli` tags are gone. The branch `feature/parked` keeps the old code.
- **Breaking:** removed the monitoring sidecar, the `muken agent` command and `init --agent`. An `agent:` block in `muken.yaml` still loads, with a warning. The guide (Troubleshooting) says how to remove a running sidecar.
- Questions: arrows move, Enter picks, Space marks. A wrong app name, domain, email or host is reported at the question. With `TERM=dumb` or a console without ANSI the questions are numbered lines. Without a terminal the default is taken, as before.
- `muken` alone on a terminal shows a menu and prints the command it runs. Without a terminal it prints the help.
- On a terminal the steps of a deploy are numbered.
- `muken secrets set KEY` on a terminal asks for the value and never shows it. Enter ends it; Ctrl+D cancels.
- **Breaking:** a command stops on words it does not read, so `muken deploy web --plan` no longer deploys without the flag. `secrets unset` needs a key.
- Fix: `secrets set KEY` with nothing on stdin fails instead of storing an empty value. `KEY=` still stores one.
- Fix: Ctrl+C and SIGTERM end a question at once.
- Binaries for Linux (amd64, arm64, arm), macOS and Windows (amd64, arm64). The Linux amd64 binary is smaller: 9.8 MB to 9.0 MB.
- `muken init --ssh-key <file>` sets `server.ssh_key`. A relative `server.ssh_key` is now relative to the folder of `muken.yaml`, not to the current folder.
- Go source, `Dockerfile` and `scripts/` moved into `src/`. Run `go` commands inside `src/`. `make` targets work from the root. `src/legal/` holds copies of the legal texts (`make sync-legal`).
- First version (0.1). Commands: `init`, `server`, `up`, `doctor`, `deploy`, `rollback`, `scale`, `maintenance`, `status`, `logs`, `exec`, `ssh`, `unlock`, `secrets`, `dns`, `render`, `version`. Similar jobs share one command: `deploy --plan`, `init --list`, `server key`, `render ci`, `version --license`.
- Deploy with no downtime through Traefik, with a health check before the switch and an automatic return when a check fails.
- Servers at DigitalOcean and Hetzner, DNS and certificates through Cloudflare, and secrets encrypted with age.
- Docker image for amd64 and arm64: `ghcr.io/shinsenter/muken` (on `alpine` with `openssh-client`, no Docker CLI). Scanned and signed.
- `muken server key [name]` makes an SSH key for one project in `.muken/.ssh` next to `muken.yaml`, with a `.gitignore` so it is not committed. Pass the `.pub` file to `server create --ssh-pubkey`.
- `muken secrets init` keeps the key in `.muken/age.key` next to `muken.yaml`, with a `.gitignore`. It never overwrites a key, and it stops if a new key would hide the one that an existing `muken.secrets.age` needs. muken still reads `~/.config/muken/age.key` when a project has no key.
- `maintenance.page` in `muken.yaml` sets the HTML file that `muken maintenance on` shows (HTTP 503, 1 byte to 64 KB).
- `muken deploy` turns maintenance off after it moves traffic to the new release. `--keep-maintenance` leaves the maintenance page in place until `muken maintenance off`.
- `muken rollback` turns maintenance off too, and `--keep-maintenance` keeps the page. `muken status` shows whether maintenance is on.
- Apache License 2.0. The license, the notices and the name policy are inside the binary (`muken version --license`).
- Fix: `muken up` no longer hangs on a server that does not answer SSH. The handshake times out after 15 seconds and Ctrl+C stops it at once.
- Console output in the style of Laravel: `ui` has sections and dotted rows. Output in CI and pipes has no colors and no prompts. Ctrl+C at a prompt ends the command with exit code 130.
- The accent color is lime, set in `src/internal/ui/theme.go`. `help`, `status`, `up`, `doctor` and the `-h` page of each command use sections and dotted rows.
- `muken init` offers PHP `8.6` and asks for one database or none, then asks about Redis. `muken init --list` uses sections.

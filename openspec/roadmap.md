# Roadmap to 1.0

Target: 1.0 in early 2027. This is a proposal. Edit it.

1.0 means: command names, flags and `muken.yaml` keys follow semver. Every feature in the guide has run on a real setup, or the guide says it is not supported. Release files and the image are signed and scanned, and `govulncheck` is clean.

## Exit criteria

A criterion is done when the run is written in the guide, with the date.

| # | Criterion | Now |
|---|---|---|
| 1 | Let's Encrypt and Cloudflare certificates on a real domain | Not tested |
| 2 | Hetzner: create and delete a server | Not tested |
| 3 | Cloudflare: `dns sync`, `ssl_mode`, cache purge | Not tested |
| 5 | Several replicas, and a migration the old version cannot use | Not tested |
| 6 | Workers and migrations, which run as `sh -c` under `www-data` | Not tested |
| 7 | HTTP 500 until migrations run, while muken says "live" | Fix or document |
| 8 | About 2 seconds of HTTP 502 after `maintenance off` | Fix or document |
| 9 | Second `up`, output, `exec` without a terminal, on a real server | Unit tests only |
| 10 | CLI freeze | Open |
| 11 | Someone else reads the docs and finishes a first deploy | Open |
| 12 | The darwin and windows binaries run a deploy | Not tested |
| 13 | Prompts and menu tried by hand on macOS, Linux and Windows Terminal | Terminal tests on macOS only, Windows only compiled |
| 14 | One project set up through Claude Code and one through Codex | Not tested, only fake programs |

## Milestones

| Milestone | Window | Content |
|---|---|---|
| 0.2 | Nov to Dec 2026 | Real runs for 1, 5, 6, 9 |
| 0.3 | Dec 2026 | Hetzner and Cloudflare (2, 3), gaps 7 and 8 |
| 0.4 | Jan 2027 | Docs read by someone else (11) |
| 1.0-rc1 | Jan to Feb 2027 | CLI freeze, `govulncheck`, docs fixes only |
| 1.0 | Feb to Mar 2027 | Tag on `main` |

**At risk:** on 2026-12-29 none of the 0.2 runs is recorded and the 0.3 runs are not done. The owner has to set new dates.

## Until 1.0

Work on the `0.x` branch. A breaking change uses `!` in the commit type and a line in `CHANGELOG.md`. No new commands.

## Later

`muken mcp` and `confirm: human`: only if the skill is not enough. MCP with the official Go SDK adds about 1.9 MB and 9 modules.

## Open questions

- Which accounts and domain for the real runs, and who pays for the servers?
- Who reads the docs for criterion 11?
- Which branch carries 1.x after the tag?

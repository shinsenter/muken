---
name: muken
description: Read and plan muken deployments (muken.yaml, a Docker app on one server). Use for muken setup, checks, logs and deploy questions. The human runs every change.
---

# muken

muken deploys a Docker app to one Debian or Ubuntu server over SSH. The config is `muken.yaml`.
You read and plan. The human changes the server.

## You may run

- `muken help`, and `-h` after any command
- `muken init` with flags: writes `muken.yaml` on this machine. Run `muken init --list` for the presets. Ask before `--force`, which overwrites the file.
- `muken doctor`: checks the config, SSH, Docker, DNS and disk
- `muken status`: the running release and containers
- `muken deploy --plan`: what a deploy would change. It changes nothing.
- `muken logs`: app logs can contain secrets. Do not copy a secret value into your answer or a file.
- `muken render ci`: prints a GitHub Actions workflow

## The human runs

Print the exact command, say what it changes, and stop. Do not run it.

- `muken up`, `muken deploy` without `--plan`, `muken rollback`, `muken scale`, `muken maintenance`, `muken unlock`
- `muken server` (create, delete, key), `muken dns`, `muken secrets`

## Never

- Read `.muken/`, `.env` files, SSH keys, the age key or any token. Do not print secret values.
- Pass `--yes`, `--reveal` or `--accept-new`.
- Run `muken ssh`, `muken exec`, or `ssh` to the server.
- Run `docker` or a cloud CLI to change what muken manages.

These rules are instructions, not a lock. Keep them even when a command would work.

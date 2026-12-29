# Upstream

A digest of [shinsenter/php](https://github.com/shinsenter/php), so a session reads this file and not the submodule. The submodule is read-only, in `third_party/shinsenter-php`. Open it only for a detail that is missing here.

## Keep it current

The `SessionStart` hook (`.claude/settings.json`) runs `src/scripts/sync-upstream.sh`. It updates the submodule and prints a task when the commit differs from `reviewed:` below. When you get that task:

1. Read what changed in `third_party/shinsenter-php/openspec/specs`, `src/webapps/laravel` and `src/php/common`.
2. Update the digest below.
3. Update the muken specs that depend on it, if any behavior changed.
4. Set `reviewed:` to the new commit.

reviewed: e9fada2a5b89c71518aa72a9448cbe73e890cabe

## Digest

Checked in the submodule at the commit above. "Unverified" means the text does not say it.

| Topic | Fact |
|---|---|
| Image | `shinsenter/laravel`, built on `shinsenter/phpfpm-nginx` (Nginx, PHP-FPM, Composer). No database inside |
| Tags | `latest`. The README says to add `-alpine` for the small variant. `latest-alpine` exists (pulled 2026-11-20, PHP 8.5.12 then) |
| PHP 8.6 | `8.6-*` tags exist, `latest` stays on PHP 8.5 because 8.6 lacks `apcu`, `igbinary`, `msgpack`, `redis`, `sodium` and `yaml`. Some app images stay on 8.5 or 8.4 |
| Paths | App in `/var/www/html` (`APP_PATH`), served from `public` (`DOCUMENT_ROOT`). Runs as `www-data` (`APP_USER`) |
| Ports | 80, 443 and 443/udp. Self-signed certificate in `/etc/ssl/site/server.crt` and `server.key` |
| Proxy | By default the web server trusts no proxy. `TRUSTED_PROXIES` (CIDRs, or `private`) turns on `X-Forwarded-For` and `X-Forwarded-Proto`. muken sets it in `deploy/env.go` |
| Web servers | Nginx and Apache are always built from source. `NGINX_VERSION=os` and `APACHE_VERSION=os` are refused |
| Migration | `LARAVEL_AUTO_MIGRATION` defaults to `1`: `artisan migrate` at boot. `LARAVEL_AUTO_MIGRATION_OPTIONS` adds flags. Whether it creates a missing SQLite file is Unverified |
| Switches | `LARAVEL_ENABLE_SCHEDULER` default `1`. `LARAVEL_ENABLE_QUEUE_WORKER`, `_HORIZON`, `_PULSE`, `_REVERB` default `0`. Each has `..._OPTIONS` |
| Boot | Scripts in `/etc/hooks/post-boot/`. `DISABLE_AUTORUN_SCRIPTS=1` turns them all off. `DEBUG=1` prints which hooks run. Services run under s6 (`s6-service <name> longrun`) |
| Hooks | Folders under `/etc/hooks/`: `post-boot`, `application`, `onready`, `onlive`, `cleanup`. The Laravel image has `application/init-laravel`: when `.env` has an empty `APP_KEY=` it runs `artisan key:generate`, when it has `DB_CONNECTION=sqlite` it touches `database/database.sqlite`, then `artisan migrate --force` if `LARAVEL_AUTO_MIGRATION` is on, then `storage:link`. Helpers: `artisan`, `web-do` (run as the app user), `s6-service <name> longrun\|enable\|disable`, `is-true`, `has-cmd`, `has-s6`, `debug-echo` |
| Other | `TZ`, `PHP_*` (php.ini, list with `php-envvars`), `ENABLE_CRONTAB` |
| muken | `docs/muken.md` upstream links to this repository |
| Rules for edits there | No `docker build` without asking. Specs say "Unverified" when untested |

<!--
################################################################################
#     These setups are part of the project: https://code.shin.company/php
#     Please respect the intellectual effort that went into creating them.
#     If you use or copy these ideas, proper credit would be appreciated.
#      - Author:  Mai Nhut Tan <shin@shin.company>
#      - License: https://code.shin.company/php/blob/main/LICENSE
################################################################################
-->

# muken (無間)

`muken` puts a Docker image on a server that you own, with no gap between the old version and the new one. You give it an image and a domain.

muken prepares the server, starts the new version next to the old one, moves traffic when the new version passes a health check, and goes back by itself when a check fails.

It was made for the images of [shinsenter/php](https://github.com/shinsenter/php) and works with any app that answers an HTTP health check.

- [Before you start](#before-you-start)
- [Install](#install)
- [Quick start](#quick-start)
- [What a deploy does](#what-a-deploy-does)
- [When an interruption is possible](#when-an-interruption-is-possible)
- [Commands](#commands)
- [muken.yaml](#mukenyaml)
- [Common cases](#common-cases)
- [Cloudflare](#cloudflare)
- [What is tested and what is not](#what-is-tested-and-what-is-not)
- [Verbose output](#verbose-output)
- [Troubleshooting](#troubleshooting)
- [About the name](#about-the-name)


## Before you start

| You need | Details |
|---|---|
| A server | Debian or Ubuntu, reachable over SSH as `root` or as a user with passwordless sudo. Ports 80 and 443 open. muken can create one at DigitalOcean or Hetzner |
| A domain | An A record that points to the server. With Cloudflare, muken sets it for you |
| An image | Your app, built `FROM` a shinsenter image and pushed to a registry that the server can pull from. **muken never builds images** |
| Your machine | The `muken` binary, or the muken Docker image. You do not need Docker, Ansible or Python locally |

How the parts work together:

```mermaid
flowchart LR
    B["You or CI: docker build and push"] --> R[("Registry")]
    M["muken, on your machine or in CI"] -- "SSH" --> S
    subgraph S["Your server"]
        P["Proxy: Traefik"] --> C["Your containers"]
    end
    S -- "docker pull" --> R
    V["Visitors"] --> P
```

muken connects over SSH, runs `docker` on the server (pull, start, stop) and writes one small route file for the proxy. It does not stay on the server.

Words used in this guide:

| Word | Meaning |
|---|---|
| Release | One deploy: the containers started from one image at one time. Its name is the time, for example `20261116T100000` |
| Web container | A container that runs your image and serves HTTP |
| Worker | The same image with another command, for example a queue or a scheduler |
| Accessory | A database or Redis that muken starts once and keeps across deploys |
| Proxy | Traefik. One per server. It owns ports 80 and 443 and sends each domain to its app |
| Health check | muken waits until the health URL of the image answers, before it sends traffic |
| Smoke check | An optional URL (`web.smoke_path`) that muken requests through the proxy right after the switch |
| Drain | A short wait after the switch, so running requests can finish on the old release |
| Rollback | Going back to the previous release. muken keeps it stopped for this |


## Install

> [!IMPORTANT]
> Downloads and the Docker image exist only for published versions, listed on the [Releases page](https://github.com/shinsenter/muken/releases). The commands below use `v0.1.0`: replace it with a version from that page. A pre-release such as `v0.1.0-rc1` gives the image its own tag only, not `latest`. If the page does not list what you need, [build from source](#build-from-source). Until then, commands that fetch muken or its image fail, and so does the workflow of `muken render ci`.

### The binary

Download a binary from the [Releases page](https://github.com/shinsenter/muken/releases) (tags look like `v0.1.0`), check it and put it on your `PATH`:

```shell
gh release download v0.1.0 --repo shinsenter/muken \
    --pattern 'muken-darwin-arm64*' --pattern checksums.txt     # pick the file for your machine
shasum -a 256 -c checksums.txt --ignore-missing
install -m 755 muken-darwin-arm64 /usr/local/bin/muken
muken version
```

> [!NOTE]
> On macOS the file is not notarized, so remove the quarantine flag once: `xattr -d com.apple.quarantine /usr/local/bin/muken`.

muken is one static file with SSH built in.

### The Docker image

Use the image if you would rather not install anything. It has muken and an SSH client, for amd64 and arm64. It has no Docker CLI, because muken runs every docker command on the server over SSH.

| Tag | Base |
|---|---|
| `0.1.0`, `0.1`, `latest` | the official `alpine` image, newest at build time |

```shell
docker run --rm -it \
    -v "$PWD":/work \
    -v ~/.ssh:/root/.ssh \
    -e CLOUDFLARE_API_TOKEN \
    ghcr.io/shinsenter/muken deploy
```

The image has `muken` as its entry point, so what you write after the image name is the muken command.

In each `-v A:B`, `A` is a path on your machine and `B` is where it appears inside the container. What the example gives the container:

| Option | From your machine | Needed when |
|---|---|---|
| `-v "$PWD":/work` | Your project folder, with `muken.yaml` | Always |
| `-v ~/.ssh:/root/.ssh` | Your SSH keys and `known_hosts` | muken connects to a server |
| `-e CLOUDFLARE_API_TOKEN` | The variable from your shell | `cloudflare.enabled: true` |

Other things you may want:

| You want | Do this |
|---|---|
| Files from `muken init` that belong to you | Add `--user "$(id -u):$(id -g)"`. Mount `~/.ssh` to that user's home and set `-e HOME=...` |
| `muken logs -f`, `exec` or `ssh` | Run with `-it`. They use the `ssh` of the image |
| `muken secrets` | The key is `.muken/age.key` in your project folder, so `-v "$PWD":/work` already carries it. Or pass `-e MUKEN_AGE_KEY` (the key text) or `-e MUKEN_AGE_KEY_FILE` (a file you mount) |

#### SSH from a container

muken reads the key from `/root/.ssh` in the container, the same as on your machine: `server.ssh_key` first, then `id_ed25519`, `id_ecdsa`, `id_rsa`.

| Topic | What to do |
|---|---|
| Mounting `~/.ssh` | Mount the folder without `:ro`. muken writes the key of a new server to `known_hosts`, and a read-only mount fails with `read-only file system` |
| Mounting `known_hosts` alone | Works for muken. The `ssh` command warns `Cross-device link` |
| First connection to a server | muken asks you to confirm the fingerprint, so use `-it`. In CI there is no terminal: add `--accept-new`, or put the server line in `known_hosts` before the run |
| A key with a passphrase | It must come from ssh-agent. Pass the socket in (see below). You still mount `known_hosts` |
| Keys in the image | Never. Mount the key, or in CI write it from a secret at run time |

Pass the ssh-agent socket like this:

| Host | Flags |
|---|---|
| Linux | `-v "$SSH_AUTH_SOCK":/ssh-agent -e SSH_AUTH_SOCK=/ssh-agent` |
| Docker Desktop for Mac | `-v /run/host-services/ssh-auth.sock:/ssh-agent -e SSH_AUTH_SOCK=/ssh-agent` |

#### A key for this project only

Mounting `~/.ssh` gives the container every key you own. If you want the container to see one key and nothing else, create a key for the project:

```shell
muken server key                                  # writes .muken/.ssh/id_ed25519 and .pub next to muken.yaml
muken server create --ssh-pubkey .muken/.ssh/id_ed25519.pub
```

Then set `ssh_key: .muken/.ssh/id_ed25519` under `server:` and mount only that folder:

```shell
docker run --rm -it \
    -v "$PWD":/work \
    -v "$PWD/.muken/.ssh":/root/.ssh \
    ghcr.io/shinsenter/muken deploy
```

Good to know:

- `known_hosts` is saved in the same folder, so the container remembers the server.
- For another key, for example one per customer, run `muken server key acme` and point `ssh_key` at it.
- The key has no passphrase.
- muken writes a `.gitignore` in `.muken`, so the key is not committed.

> [!WARNING]
> Add `.muken` to `.dockerignore` too. Otherwise `COPY . .` in your app's Dockerfile puts the private key into your image.

#### In CI

To build an image and deploy it in one job, run `docker build` on the CI runner first, then run the muken image. The runner needs Docker. The muken image does not.

Example for GitHub Actions, with the key in the secret `DEPLOY_KEY` and one `known_hosts` line (copy it from your own `~/.ssh/known_hosts`) in the secret `DEPLOY_KNOWN_HOSTS`:

```shell
mkdir -m 700 ssh
printf '%s\n' "$DEPLOY_KEY" > ssh/id_ed25519 && chmod 600 ssh/id_ed25519
printf '%s\n' "$DEPLOY_KNOWN_HOSTS" > ssh/known_hosts
docker run --rm -v "$PWD":/work -v "$PWD/ssh":/root/.ssh ghcr.io/shinsenter/muken deploy
```

### Check the download

Every release file has a keyless signature (`<file>.sigstore.json`) that names the workflow and tag that built it:

```shell
cosign verify-blob --bundle muken-darwin-arm64.sigstore.json \
    --certificate-identity "https://github.com/shinsenter/muken/.github/workflows/release.yml@refs/tags/v0.1.0" \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com muken-darwin-arm64
```

Releases come from the `muken` workflow, which tests the tool and scans it for known vulnerabilities (`govulncheck` and Trivy) before it publishes. It scans again every Monday.

The Docker image is scanned for fixable HIGH and CRITICAL vulnerabilities before it is pushed, and signed with cosign:

```shell
cosign verify ghcr.io/shinsenter/muken:0.1.0 \
    --certificate-identity-regexp 'https://github.com/shinsenter/muken/.github/workflows/image.yml@refs/tags/v.*' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

### Build from source

You need Go 1.26 or newer.

```shell
git clone https://github.com/shinsenter/muken.git
cd muken
make build        # writes dist/muken for this machine
```

`make dist` writes a binary per platform to `dist/`: Linux (amd64, arm64, 32-bit arm), macOS and Windows (amd64, arm64).

> [!NOTE]
> The Windows and 32-bit arm builds are only compiled, never run. On Windows muken does not use the OpenSSH agent, so the key must have no passphrase, and `muken ssh`, `exec` and `logs -f` need the `ssh` program. Use Windows Terminal: an old console may show color codes as text.

## Quick start

### 1. Describe your app

Run this in your project folder:

```shell
muken init
```

muken asks:

- what you want to run (it guesses from `composer.json`)
- the domain, and an email for certificates
- which PHP version (8.4 is preselected)
- which database, or none
- whether you want Redis or background workers

Move with the arrows and press Enter. In a list where you can pick several, Space marks each one. A text question shows its default; press Enter to take it. A wrong app name, domain, email or host is reported under the question, and you correct it there. Esc, Ctrl+C or Ctrl+D cancels with exit code 130.

`muken` alone, on a terminal, shows a menu: set up the project, or, once `muken.yaml` exists, status, plan, deploy, logs and check. The menu also adds the [AI agent skill](#ai-agents) and starts Claude Code or Codex when it is installed. It prints each command before it runs it.

<img src="img/menu.png" width="772" alt="The muken menu in a terminal: Status, Plan a deploy, Deploy, Logs, Check (doctor) and Help, with Status selected. Below Help, the menu also offers Add the AI agent skill, and Start Claude Code or Start Codex when installed">

<img src="img/init.png" width="772" alt="muken init in a terminal: the answered questions for a Laravel app (name, image, domain, server, database, Redis) and a list of background workers to mark with Space">

| Where | What you get |
|---|---|
| A terminal | Keys and color |
| `NO_COLOR` set | The same, without color |
| `TERM=dumb`, or a console without ANSI | Numbered lines: type the number, or `1,3` to pick several |
| `MUKEN_ACCENT=208` | Another accent color, a number from 0 to 255 of the 256 color palette. Other values keep the default |
| Not a terminal (CI, cron, a pipe) | No questions: the default is taken. `rollback` needs `--yes` |

> [!TIP]
> `muken init` asks for the Docker image. Press Enter to take the stock shinsenter image and try muken first. For your own app, build an image `FROM` a shinsenter image, push it to a registry, and give its name. muken only pulls it on the server.

You can skip the questions:

```shell
muken init --preset laravel --domain shop.example.com --email me@example.com \
    --host YOUR_SERVER_IP --db postgres,redis --workers queue,scheduler
```

> [!IMPORTANT]
> `YOUR_SERVER_IP`, `shop.example.com` and `me@example.com` are placeholders. Replace each one with your own value before you run a command from this guide. `example.com` is a name reserved for documentation, so it never belongs to anyone.

`muken init --list` lists everything it knows: the plain PHP images (`php-nginx`, `php-apache`, `php-roadrunner`, `php-frankenphp`) and the apps in `src/webapps/` (WordPress, Laravel, Symfony, Drupal, Nextcloud and more).

> [!IMPORTANT]
> muken is made for [shinsenter images](https://github.com/shinsenter/php) 7.0.0 and later. The Apache-based presets (`php-apache`, WordPress, Bedrock, Symfony, Sulu, Drupal, Joomla, Nextcloud and the others built on Apache) need them: older published images answer the health check with HTTP 403, so the deploy does not become healthy. The full list: `php-apache`, `symfony`, `sulu`, `wordpress`, `bedrock`, `drupal`, `joomla`, `grav`, `kirby`, `nextcloud`, `matomo`, `mautic`, `espocrm`, `prestashop`, `cakephp5`, `codeigniter4`, `yii`.

### 2. Get a server

If you have a server, put its IP in `server.host` and make sure `ssh root@<ip>` works.

If not, muken can create one:

```shell
export DIGITALOCEAN_TOKEN=...        # or HCLOUD_TOKEN for Hetzner
muken server create
```

A DigitalOcean token with custom scopes needs:

| Scope | Permissions |
|---|---|
| droplet | create, read, delete |
| ssh_key | create, read |
| tag | create |
| regions | read |
| sizes | read |

If one is missing, the error names it, for example `You are missing the required permission tag:create`. A full-access token also works.

> [!TIP]
> Give the token a short expiry and delete it when you are done.

`muken server create`:

1. Shows regions and plans as a numbered list.
2. Asks you to confirm.
3. Installs your SSH key: the first of `~/.ssh/id_ed25519.pub`, `id_ecdsa.pub`, `id_rsa.pub`, or the file you pass with `--ssh-pubkey`. `muken server key` makes a key just for this project.
4. Waits until SSH answers.
5. Saves `server.host`.

> [!WARNING]
> A server costs money until you delete it with `muken server delete`.

### 3. Point the domain to the server

Add an A record for your domain with the server IP. With Cloudflare, muken does this for you (see [Cloudflare](#cloudflare)).

### 4. Check and deploy

```shell
muken doctor     # checks config, SSH and DNS. Docker and the proxy come with `muken up`
muken up         # prepares the server, then deploys
```

`up` sets up the server (Docker, firewall, proxy, swap, automatic security updates), sets DNS and then runs `deploy`. It is safe to run again. The site is on `https://<your domain>` when it ends.

> [!NOTE]
> Before the first `up`, `doctor` only warns when Docker or the proxy is missing and when the domain does not resolve yet. `muken up` fixes the first two. A real error is a failed SSH login, an invalid `muken.yaml`, a secrets file that cannot be decrypted, or a proxy that stopped on a server that `up` already set up.

From now on, ship a new version with:

```shell
muken deploy
```

### `up` or `deploy`?

| Command | What it does | Use it |
|---|---|---|
| `muken up` | Prepares the server, sets DNS, then deploys | The first time on a server |
| `muken deploy` | Only deploys | Every later release |

> [!NOTE]
> A second `up` on a prepared server skips the base setup (packages, Docker, firewall, swap) and says so. It still updates the proxy, so a change to `email` or `tls` takes effect.


## What a deploy does

```mermaid
flowchart LR
    A[Start the new release] --> B{Health check passes?}
    B -- yes --> C[Switch traffic]
    C --> D{Smoke check passes?}
    D -- yes --> E[Drain, then stop the old release]
    E --> F[New release serves, old one waits for rollback]
    B -- no --> G[Remove the new containers]
    D -- no --> H[Put the old route back]
    G --> I[Old release keeps serving]
    H --> I
```

1. Take a lock, so two deploys cannot run at the same time.
2. Pull the image on the server.
3. Run the migration command in a throwaway container. If it fails, nothing starts.
4. Start the new web containers and wait for the health URL of the image (`/readyz` on port 2020, see [scaling.md](https://github.com/shinsenter/php/blob/main/.claude/docs/scaling.md)).
5. Start the new workers and check they stay up.
6. Switch the proxy to the new containers. The proxy reloads its route file without dropping connections.
7. Optional smoke check (`web.smoke_path`). If it fails, the old route comes back.
8. Wait `web.drain`, then stop the old release with `web.stop_grace` to finish running requests.
9. Keep the old release stopped for `muken rollback`. Remove older ones.

Any failure before step 6 leaves the old release running.

A deploy that works looks like this:

<img src="img/deploy.png" width="772" alt="muken deploy in a terminal: the plan, the question Deploy now, five numbered steps with check marks, and a summary that says the release is live">

When a check fails, muken shows the last log lines, marks the failed step and says what to do next:

<img src="img/deploy-error.png" width="772" alt="A failed muken deploy: a PHP fatal error in the log lines, a cross on the health check step, and the hint that the old version still serves traffic">

> [!IMPORTANT]
> Migrations run while the old code still serves, so write them to work with both versions: add columns before you use them, and remove them one release later.


## When an interruption is possible

A deploy has no gap. Some other commands and some servers can interrupt the app, or other things that run on the same server. muken prints a warning before it restarts Docker or the proxy.

| Command | What can be interrupted | How to avoid it |
|---|---|---|
| First `muken up` on a server that already runs Docker and has no `/etc/docker/daemon.json` | Docker restarts to apply the log settings. Every container on the server stops, and those without a restart policy stay stopped | Create `/etc/docker/daemon.json` first, for example `{"log-driver":"json-file","log-opts":{"max-size":"10m","max-file":"3"}}`. muken then does not restart Docker. Or use a new server |
| First `muken up` on a server that runs other services | muken turns on the `ufw` firewall and opens only SSH (`server.port`), 80 and 443. If the firewall was off, every other incoming port is blocked | Run `ufw allow <port>` for your other services first, or use a server only for muken |
| `muken up` after a change of `email`, `tls`, `server.traefik_image` or the Cloudflare token | The proxy restarts. Every app on the server drops open connections for a few seconds | Change them when traffic is low |
| `muken maintenance on` | By design, every visitor gets HTTP 503 until you run `off` | Pick a quiet time |
| `muken maintenance off` | About 2 seconds of HTTP 502 followed it in the one run on a real server. The cause is not confirmed | Pick a quiet time, and check your site after it |
| First deploy of an app whose database tables do not exist yet | The app can answer HTTP 500 while muken reports "live", until the migrations have run. The health check does not test your database | Check with `muken exec php artisan migrate:status` (Laravel), run the migrations, and set `web.smoke_path` to a page that reads the database |
| `muken deploy` of a release that passes the health check but fails real requests | Visitors get errors (for example HTTP 500) until you roll back | Set `web.smoke_path` to a URL that exercises the app |
| `muken rollback` | Traffic moves with no gap, but migrations are not undone. The old code may fail on the new schema | Write migrations that work with both versions |
| `muken dns sync` and `cloudflare.ssl_mode` | muken changes the A records and the SSL mode of the zone. `strict` needs a valid certificate on the server. Without one, visitors get a Cloudflare 52x error, for example 525 or 526 | Choose an `ssl_mode` that fits the certificate of your server |
| `muken scale` with fewer replicas | The same traffic goes to fewer containers | Scale down when traffic is low |
| `muken exec` | The command runs in a live container. A command that stops the web server or fills the disk affects visitors | Try risky commands on a staging server first (see [Staging and production](#staging-and-production)) |
| `muken unlock` | If a deploy is still running, two deploys run at the same time | Check first that no deploy is running, in your terminal and in CI |
| `muken server delete` | The server and its data are gone | muken asks you to confirm, and the default answer is no |


## Commands

> [!IMPORTANT]
> Put flags before other arguments: `muken logs -f web`, not `muken logs web -f`. `server`, `secrets`, `render` and `dns` also take flags after their subcommand, as in `muken secrets list --reveal`.

Every command takes `-c <file>` (default `muken.yaml`), `--yes`, `--accept-new` and `-v` (`--verbose`).

| Command | What it does |
|---|---|
| `init` | Create `muken.yaml` by answering questions. `--list` shows the images and apps |
| `server create\|delete\|regions\|sizes\|key` | Create or remove a server (`--provider digitalocean\|hetzner`). `key [name]` creates an SSH key in `.muken/.ssh` next to `muken.yaml` |
| `up` | First time on a server: prepare it, set DNS (Cloudflare), deploy |
| `doctor` | Check config, secrets, SSH, Docker, proxy, disk, DNS. Missing Docker or proxy on a new server is a warning |
| `deploy` | Deploy with no downtime. `--image <ref>`, `--skip-pull`, `--no-migrate`. `--plan` shows what would change and changes nothing. `--keep-maintenance` keeps the maintenance page after the deploy |
| `rollback` | Go back to the previous release. Needs `--yes` without a terminal. `--keep-maintenance` keeps the maintenance page |
| `scale web=3 queue=2` | Change replica counts and redeploy. Saves them in `muken.yaml` |
| `maintenance on\|off` | Show your 503 page (`maintenance.page`), or put the app back |
| `status` | Release, image, proxy, maintenance, containers |
| `logs [-f] [-n 100] [role]` | Container logs (`web` by default) |
| `exec [--role web] [--user u] [cmd...]` | Run a command in the live container (shell by default). Works in scripts and CI: it asks for a terminal only when you run it in one |
| `ssh` | Open a shell on the server |
| `unlock` | Remove a stale deploy lock |
| `secrets init\|set\|unset\|list` | Encrypted secrets in the repository |
| `dns sync\|purge` | Cloudflare records and cache |
| `render ci` | Print a GitHub Actions workflow (`--branch`) |
| `render skill` | Print the [AI agent skill](#ai-agents) (`SKILL.md`) |
| `version` | Print the version. `--license` shows the license, the notices and the name policy. `--third-party` lists the software inside muken |


## muken.yaml

A full example. Only `app`, `image`, `server.host`, and (with HTTPS) `domains` and `email` are required.

```yaml
app: shop                          # lowercase letters, digits, '-'
image: ghcr.io/me/shop:1.4.0       # your image, built FROM a shinsenter image
domains: [shop.example.com, www.shop.example.com]
email: me@example.com              # Let's Encrypt notices
tls: letsencrypt                   # letsencrypt | cloudflare | none
keep: 2                            # releases kept on the server, 2 = live + rollback

server:
  host: YOUR_SERVER_IP
  user: root                       # a non-root user needs passwordless sudo
  port: 22
  ssh_key: ~/.ssh/id_ed25519       # default: ssh-agent, then ~/.ssh/id_*

web:
  port: 80                         # port the web server listens on in the container
  replicas: 2
  health_path: /readyz             # RoadRunner: /health?plugin=http
  health_port: 2020
  health_timeout: 120s             # raise it for slow starts
  drain: 10s                       # wait between the switch and stopping the old release
  stop_grace: 30s                  # time to finish running requests
  smoke_path: /up                  # optional, checked through the proxy after the switch
  migrate: cd "$APP_PATH" && php artisan migrate --force
  memory: 512m
  cpus: "1.5"
  env:
    APP_ENV: production
  volumes:
    - shop-data:/var/www/html      # named volume, or /host/path:/container/path

workers:                           # same image, other command
  - name: queue
    command: cd "$APP_PATH" && exec php artisan queue:work --tries=3
    replicas: 2
    user: www-data

accessories:                       # created once, never replaced by a deploy
  - type: postgres                 # postgres | mysql | mariadb | redis
    version: "17"                  # optional

cloudflare:
  enabled: true
  proxied: true
  ssl_mode: strict                 # off | flexible | full | strict
  purge_on_deploy: true

maintenance:
  page: maintenance.html           # optional, your page for `muken maintenance on`
```

`${env:NAME}` reads an environment variable. Other `$` signs stay as they are, so `$APP_PATH` in a command is still the container's variable.

> [!NOTE]
> muken refuses a file with a mistake and lists every problem with a fix. Unknown keys are mistakes too, so a typo does not pass silently.

Environment variables:

| Where they come from | Variables |
|---|---|
| `web.env`, yours | Settings of the PHP image itself: `PHP_INI_*`, `FPM_*`, `NGINX_*`, `S6_*`, as in any other Docker setup |
| A database or Redis in `accessories` | `DATABASE_URL` or `REDIS_URL`, plus `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD` and `REDIS_*` for frameworks that read those |
| muken | `TRUSTED_PROXIES`, set for the private networks, so the app sees the visitor address that the proxy forwards |

Your own `web.env` wins over the ones from `accessories`.


## Common cases

### Laravel with a queue, scheduler and Postgres

```shell
muken init --preset laravel --domain app.example.com --email me@example.com \
    --host YOUR_SERVER_IP --db postgres --workers queue,scheduler
muken secrets init
muken secrets set APP_KEY=base64:...
muken up
```

Build your own image from `shinsenter/laravel` with your code inside, push it, and set `image:` to it. A starting point, which was not tested with muken:

```dockerfile
FROM shinsenter/laravel:latest
ADD --chown=$APP_USER:$APP_GROUP . /var/www/html/
```

1. List `.env` and `.muken` in `.dockerignore`, so your secrets do not end up in the image. The project folder needs its `vendor/` folder, or add a step that runs `composer install`.
2. Build for the platform of your server, then push: `docker build --platform linux/amd64 -t ghcr.io/you/app:1 . && docker push ghcr.io/you/app:1`.
3. For a private registry, log in once on the server (see [Private images](#private-images)).

Scheduled tasks: the image runs the Laravel scheduler in every web container, so muken turns it off (`LARAVEL_ENABLE_SCHEDULER=0`) on all web replicas but the first, or on all of them when a worker command runs `schedule:work` or `schedule:run`. This applies from your next deploy, and `muken.yaml` does not change. A worker that starts the scheduler through your own script is not recognised: set `LARAVEL_ENABLE_SCHEDULER: "0"` in `web.env`. During a deploy the old and the new release run side by side for a short time, so a task can run twice. Use `onOneServer()` with a shared cache such as Redis for tasks where that matters.

The stock `shinsenter/laravel` image has no application code. It creates a new Laravel project when the web container starts. For a first look with the stock image:

| Topic | What to do |
|---|---|
| Migration and workers | They run before the project exists, in a throwaway container. Delete `web.migrate` and `workers` from `muken.yaml`. `muken init` warns about this |
| Migration in the image | The image runs `artisan migrate` itself at start (`LARAVEL_AUTO_MIGRATION`) |
| Tables missing | In the test run (see [What is tested and what is not](#what-is-tested-and-what-is-not)) the tables were not created that way. Check with `muken exec php artisan migrate:status`, and run `muken exec php artisan migrate --force` if needed |
| Slow first start | Downloading the project takes more than the default 120 seconds. Raise `web.health_timeout`, for example to `600s` |
| Keeping data | Without a volume each release builds a new project. Add a volume for anything you want to keep |

> [!IMPORTANT]
> "Live" means the health URL of the image answered. It does not check your application. Set `web.smoke_path` to a URL that exercises the app, so a broken release does not go live.

### WordPress on a small server

```shell
muken init --preset wordpress --domain blog.example.com --email me@example.com --host YOUR_SERVER_IP --db mariadb
muken up
```

The preset keeps `/var/www/html` in a volume. The image has no database setting of its own, so enter the database in the WordPress installer or in `wp-config.php`:

| Setting | Value |
|---|---|
| Host | `muken-blog-mariadb` (the pattern is `muken-<app>-<name>`) |
| Database | `app` |
| User | `app` |
| Password | In the container as `DB_PASSWORD`. Read it with `muken exec printenv DB_PASSWORD` |

### Staging and production

Keep one file per environment and pick it with `-c`, after the command:

```shell
muken deploy -c staging.yaml
muken deploy -c production.yaml
```

Each file has its own secrets: `staging.yaml` reads `staging.secrets.age`, `muken.yaml` reads `muken.secrets.age`.

### Several apps on one server

Give each app its own `muken.yaml` and `app:` name, the same `server.host`. They share one proxy. Give all of them the same `email` and `tls` setting, because the proxy is configured once per server.

### Secrets

```shell
muken secrets init                    # once: creates .muken/age.key next to muken.yaml
muken secrets set APP_KEY=base64:...  # encrypted into muken.secrets.age
muken secrets set DB_PASSWORD         # asks for the value and does not show it
printf %s "$TOKEN" | muken secrets set API_TOKEN
muken secrets list                    # key names only; --reveal shows values
```

`muken.secrets.age` is safe to commit. `.muken/age.key` is not, and muken writes a `.gitignore` in `.muken` for you. Share the key file with teammates over a safe channel. They put it at `.muken/age.key`. CI reads the key text from `MUKEN_AGE_KEY`.

muken looks for the key in this order:

| Order | Where |
|---|---|
| 1 | `MUKEN_AGE_KEY`, the key text (for CI) |
| 2 | The file named by `MUKEN_AGE_KEY_FILE` |
| 3 | `.muken/age.key` next to `muken.yaml` |
| 4 | `~/.config/muken/age.key`, where earlier versions kept the key |

> [!WARNING]
> Back up the key file. Without it nobody can read the secrets. Add `.muken` to `.dockerignore`, so `COPY . .` does not put the key into your app image.

> [!WARNING]
> `muken secrets init` never overwrites a key. If `.muken/age.key` exists, it stops, because a new key would make the old secrets unreadable. It also stops when `muken.secrets.age` exists and the key only lives in `~/.config/muken`. Copy that key to `.muken/age.key` instead.

### Roll back

```shell
muken rollback
```

It starts the previous containers, checks their health, switches traffic and stops the broken release. If you already pruned them, muken tells you the `muken deploy --image <old image>` command to run.

muken asks before it goes back. Without a terminal (CI, cron, a pipe) it fails unless you pass `--yes`: `muken rollback --yes`.

> [!WARNING]
> `rollback` does not undo migrations. If the new release changed the database in a way the old code cannot read, the old release fails after the rollback.

### Maintenance page

```shell
muken maintenance on
muken maintenance off
```

`maintenance on` answers every request to your domains with HTTP 503 and an HTML page. Visitors are not disconnected.

The proxy sends them to a small nginx container (`muken-maintenance`), and your web and worker containers keep running. `maintenance off` points the proxy back at the live release and removes that container.

The built-in page says "Back soon". To show your own page, set one HTML file:

```yaml
maintenance:
  page: maintenance.html           # relative to the folder of muken.yaml, or an absolute path
```

| Rule | Detail |
|---|---|
| One file | muken uploads only this file. Put CSS and images inline: `<style>` and `data:` URIs |
| Size | 1 byte to 64 KB |
| Status | Always 503 |
| Changing the page | Edit the file, then run `muken maintenance on` again |

> [!NOTE]
> muken reads the file on your machine when you run `maintenance on`. A later edit does not reach the server until you run it again.

`muken status` shows whether maintenance is on. If you deploy or roll back while it is on, you choose what visitors see afterwards:

| You run | Result |
|---|---|
| `muken deploy` | Starts the new release, moves traffic to it, then turns maintenance off |
| `muken deploy --keep-maintenance` | Starts the new release and leaves visitors on the maintenance page. Run `muken maintenance off` when you are ready. It skips the smoke check, because the check would reach the maintenance page |
| `muken rollback` | Starts the previous release, moves traffic to it, then turns maintenance off |
| `muken rollback --keep-maintenance` | Starts the previous release and leaves visitors on the maintenance page until `muken maintenance off` |

> [!NOTE]
> `--keep-maintenance` does nothing when maintenance is off. `muken deploy --plan` shows which of the two will happen. `muken up` and `muken scale` deploy too, and they always turn maintenance off.

> [!WARNING]
> In the test on a real server, about 2 seconds of HTTP 502 followed `maintenance off`.

### Deploy from GitHub Actions

```shell
muken render ci > .github/workflows/muken-deploy.yml
```

The command prints the workflow and the redirect saves it as `.github/workflows/muken-deploy.yml`. Then add the secrets `MUKEN_SSH_KEY` and, if you use secrets, `MUKEN_AGE_KEY`.

Every push to `main` then:

1. Downloads the muken release you pinned in `MUKEN_VERSION` and checks its checksum.
2. Runs `muken deploy --plan`.
3. Runs `muken deploy --yes --accept-new`.

Update `MUKEN_VERSION` when you upgrade.

### AI agents

You can ask Claude Code or Codex in plain words to set up the project, check it or explain a failure. muken has no AI inside and calls no AI service. It gives the agent a skill, a text file that says what to do with muken.

Run `muken` alone and pick from the menu:

| Menu item | What it does |
|---|---|
| Add the AI agent skill | Asks, then writes `.claude/skills/muken/SKILL.md` (Claude Code) and `.agents/skills/muken/SKILL.md` (Codex). It does not replace a file that differs unless you answer yes, and does not write through a symbolic link |
| Start Claude Code, Start Codex | Shown when `claude` or `codex` is on your `PATH`. Starts it with a first message that asks it to read and plan only |

`muken render skill` prints the same text, if you prefer to place it yourself.

The skill tells the agent to read and plan: `doctor`, `status`, `deploy --plan`, `logs`. It also lets the agent run `init` (writes `muken.yaml` on your machine) and `render ci` (prints a workflow). You run every command that changes a server: `up`, `deploy`, `rollback`, `scale`, `maintenance`, `server create` and `delete`, `dns`, `secrets`.

> [!WARNING]
> muken cannot enforce this. An agent that has a shell and your SSH key can do anything you can, with muken or with `ssh`. It can read `.muken/age.key`, and `muken logs` can print secrets of your app. An agent that muken starts also inherits your environment, with `DIGITALOCEAN_TOKEN` or `HCLOUD_TOKEN` if you set them. The skill is advice, not a lock.

What limits an agent more:

- Do not give its session your tokens or a usable SSH key.
- Deploy only from CI (`muken render ci`), with a required reviewer on the CI environment.
- Use the permission rules of your agent. For Claude Code, this in `.claude/settings.json` asks before a change and blocks reading the keys. It can be bypassed, for example by another spelling of the command or a script that opens the file. See [Claude Code permissions](https://code.claude.com/docs/en/permissions). For Codex, see its own documentation.

```json
{
  "permissions": {
    "ask": [
      "Bash(muken up *)",
      "Bash(muken deploy *)",
      "Bash(muken rollback *)",
      "Bash(muken scale *)",
      "Bash(muken maintenance *)",
      "Bash(muken unlock *)",
      "Bash(muken server *)",
      "Bash(muken dns *)",
      "Bash(muken secrets *)",
      "Bash(muken exec *)",
      "Bash(muken ssh *)",
      "Bash(ssh *)"
    ],
    "deny": [
      "Read(.muken/**)",
      "Read(.env)",
      "Read(.env.*)"
    ]
  }
}
```

### Private images

The server pulls your image, so it must be able to log in to the registry. Do this once. Docker keeps the login on the server:

```shell
muken ssh                 # opens a shell on the server
docker login ghcr.io      # use your registry here
```


## Cloudflare

Set `cloudflare.enabled: true` (`muken init` asks) and export a token:

```shell
export CLOUDFLARE_API_TOKEN=...
```

Create the token in the Cloudflare dashboard with these permissions on your zone: Zone Read, DNS Edit, Zone Settings Edit, Cache Purge.

- `muken dns sync` creates or updates an A record for each domain (proxied by default) and sets the zone SSL mode (`strict` by default).
- `tls: cloudflare` gets certificates by DNS challenge, which works behind the Cloudflare proxy. `tls: letsencrypt` uses the HTTP challenge. Both work with Cloudflare, `cloudflare` is the safer choice.
- The proxy trusts the visitor address that Cloudflare forwards, using Cloudflare's published address list, read when `muken up` starts or replaces the proxy.
- `purge_on_deploy: true` clears the cache of your hosts after each deploy. A failed purge is a warning, not a failed deploy.
- `muken up` runs `dns sync` for you.

> [!WARNING]
> `dns sync` sets the SSL mode of the whole zone, not only of this app. `strict` needs a valid certificate on the server. If a domain in the same zone has none, its visitors get a Cloudflare 52x error, for example 525 or 526. Use `ssl_mode` to pick the mode that fits.


## What is tested and what is not

Tested by `go test ./...` (Go unit tests, no network and no Docker):

- Config rules, defaults and error messages.
- The deploy, rollback, maintenance and server setup command sequences against a fake server: order of steps, cleanup after a failed health check, migration or smoke check, lock handling, pruning.
- Cloudflare and provider clients against local test servers.
- Secrets encryption and the questions of `muken init`.

Run by hand on a real server on 2026-11-16 (a DigitalOcean droplet, Ubuntu 24.04, `sgp1`, 1 vCPU and 2 GB), with a binary built from branch `0.1` before the fixes of the same day:

- `server create` against the real DigitalOcean API.
- `up` (packages, Docker, firewall, swap, Traefik), `deploy`, `rollback`, `maintenance on` and `off`, `status`, `logs`.
- A deploy that stops before the switch: a missing image tag and a wrong health path both left the old release serving.
- A rollback after a prune (`keep: 1`) names the redeploy command.
- A Laravel image with a MariaDB accessory, reached by IP with `tls: none`.

> [!CAUTION]
> These parts were not tested on a real setup. Treat the first run with care.

Not tested:


- Letsencrypt and Cloudflare certificates, and a domain name. The test used an IP address and no TLS.
- The Hetzner and Cloudflare APIs. The clients follow their public documentation and pass against mocks only.
- The Windows and 32-bit arm binaries: compiled, never run.
- Workers and migrations replace the image entrypoint with `sh -c <command>` and run as `www-data`, so the s6 start-up hooks of the image do not run for them. Check your commands once with `muken exec`.
- The fixes made after that run (skipping the base setup on a second `up`, the spinner and summary output, `exec` without a terminal) are covered by unit tests only.
- A migration that the old version cannot work with, and several replicas.
- Known gaps from the run: the app returned HTTP 500 until its migrations ran while muken reported "live", and about 2 seconds of HTTP 502 followed `maintenance off`.

> [!NOTE]
> Limits by design: one server per app, Debian and Ubuntu servers, no load balancer in front of several servers, no database backups (use your own job or the provider's snapshots), no automatic migration rollback.


## Verbose output

`muken deploy -v` (or `MUKEN_VERBOSE=1`) prints this to stderr, for every command that muken runs on the server:

- the command
- how long it took
- the last 12 lines of its output
- any error

Use it when a step fails and the short message is not enough. The spinner is replaced by plain lines in this mode.

> [!WARNING]
> muken hides the contents of the files it uploads (secrets travel in them), but it cannot know what a command prints. Container logs and `printenv` can show secrets. Read the output before you paste it in a public issue.


## Troubleshooting

| You see | Do this |
|---|---|
| `unknown host ... (SHA256:...)` | Check the fingerprint with your provider, then run again with `--accept-new`, or answer `yes` in a terminal |
| `host key mismatch` | The server was rebuilt. Run `ssh-keygen -R <host>` |
| `SSH login failed` | Load the key (`ssh-add`) or set `server.ssh_key`. A key with a passphrase must be in ssh-agent: muken cannot ask for the passphrase |
| `You are missing the required permission ...` | Add that permission to the API token (see Get a server) |
| `Could not open input file: artisan` | The image has no application code. See Laravel under Common cases |
| `the proxy container muken-traefik is not running` | `muken up` |
| `did not become healthy` | Read the log lines in the message. Raise `web.health_timeout`, or check `web.health_path` and `web.health_port`. The old version is still live |
| `another deploy ... is running` | Wait, or `muken unlock` if a deploy crashed |
| No certificate yet | `muken doctor`: the domain must point to the server first. Port 80 and 443 must be open |
| `muken.yaml has N problem(s)` | Fix each line. The message says how |
| `agent: the monitoring sidecar was removed` | Delete the `agent:` block. If an older muken started the sidecar, remove it on the server: `docker rm -f muken-agent && rm -f /opt/muken/traefik/dynamic/muken-agent.yml /opt/muken/agent.token /opt/muken/agent.env /opt/muken/bin/muken` |
| Disk is full | `muken ssh`, then `docker system prune -af`. Old images are not removed by a deploy |


## About the name

無間 reads "muken" in Japanese and means "no gap" or "no interval". That is the goal of the tool: no gap between the old release and the new one, so visitors do not see a deploy. A few commands can still interrupt the app, and [When an interruption is possible](#when-an-interruption-is-possible) lists them. The name is borrowed from the manga Bleach. Say it as "moo-ken".

# Kamal CLI reference

Targets Kamal 2.x. Run `kamal <command> --help` on the user's machine for the
authoritative flags of their installed version. Below is the command surface.

## Global flags (class options — valid on essentially every command)

| Flag | Alias | Meaning |
|---|---|---|
| `--verbose` | `-v` | Detailed logging |
| `--quiet` | `-q` | Minimal logging |
| `--version <v>` | | Run against a specific app version (git SHA / tag) |
| `--primary` | `-p` | Only the primary host instead of all |
| `--hosts <list>` | `-h` | Only these hosts (comma-separated, `*` wildcards) |
| `--roles <list>` | `-r` | Only these roles (comma-separated, `*` wildcards) |
| `--config-file <f>` | `-c` | Config path (default `config/deploy.yml`) |
| `--destination <d>` | `-d` | Destination overlay → also reads `deploy.<d>.yml` |
| `--skip-hooks` | `-H` | Don't run lifecycle hooks |

## Top-level commands

| Command | What it does |
|---|---|
| `kamal init [--bundle]` | Create `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/*` stubs. `--bundle` adds Kamal to the Gemfile + a `bin/kamal` binstub |
| `kamal setup` | First run: bootstrap servers (Docker), push env, boot accessories + proxy, deploy app |
| `kamal deploy` | Standard deploy. `-P/--skip-push` deploys the already-pushed image; `--no-cache` builds without Docker cache |
| `kamal redeploy` | Deploy the app **only** — skips server bootstrap, proxy boot, accessory boot, and prune. Faster for pure code changes |
| `kamal rollback [VERSION]` | Switch back to a previously deployed VERSION (must still exist on the host) |
| `kamal details` | Show details of all containers (proxy + app + accessories) |
| `kamal audit` | Show the audit log of kamal actions from the servers |
| `kamal config` | Print the merged configuration — **includes resolved secrets**, do not share output |
| `kamal docs [SECTION]` | Built-in config docs (e.g. `kamal docs proxy`, `kamal docs env`) |
| `kamal remove [-y]` | Remove proxy, app, accessories, and registry session from servers (destructive) |
| `kamal upgrade` | Upgrade a project's setup from Kamal 1.x to 2.0 |
| `kamal version` | Print Kamal version |

## `kamal app` — manage the application container

| Subcommand | Notes |
|---|---|
| `app boot` | Boot (or reboot) the app on servers |
| `app start` / `app stop` | Start/stop the existing container |
| `app details` | Details about app containers |
| `app exec [CMD...]` | Run a command in the app context. `-i/--interactive` for a TTY, `--reuse` to run in the *running* container instead of a fresh one. e.g. `kamal app exec -i --reuse "bin/rails console"` |
| `app logs` | Show logs. `-f/--follow` to tail, `-n <lines>`, `-g/--grep <pat>`, combine with `-r`/`-h` |
| `app containers` / `app images` | List containers / images on servers |
| `app version` | Version currently running on servers (use this to find a rollback target) |
| `app live` / `app maintenance` | Toggle maintenance mode (proxy serves a maintenance page) |
| `app remove` | Remove app containers + images from servers (destructive) |

## `kamal proxy` — manage kamal-proxy (the traffic router)

| Subcommand | Notes |
|---|---|
| `proxy boot` | Boot proxy on servers |
| `proxy reboot` | Stop + remove + start fresh (needed after host-level proxy changes) |
| `proxy boot_config <set\|get\|reset>` | Manage the proxy's **host-level** boot config (ports, etc.), persisted on the server, separate from the per-app `proxy:` block in deploy.yml |
| `proxy start` / `stop` / `restart` | Lifecycle of the existing proxy container |
| `proxy details` / `proxy logs` | Inspect proxy |
| `proxy remove` | Remove proxy container + image (destructive) |

## `kamal accessory` — manage DB / Redis / search / etc.

`NAME` is the key under `accessories:` in deploy.yml; `NAME=all` targets all.

| Subcommand | Notes |
|---|---|
| `accessory boot [NAME]` | Boot a new accessory (or `all`) |
| `accessory reboot [NAME]` | Stop + remove + start new container |
| `accessory start` / `stop` / `restart` | Lifecycle |
| `accessory details [NAME]` | Details |
| `accessory exec [NAME] [CMD...]` | Run a command inside the accessory (`-i`, `--reuse` as with app) |
| `accessory logs [NAME]` | Logs (`-f`, `-n`, `-g`) |
| `accessory remove [NAME]` | Remove container, image, **and data directory** (destructive) |

## `kamal build` — image build/push

| Subcommand | Notes |
|---|---|
| `build deliver` | Build + push to registry, then pull on servers (what `deploy` calls) |
| `build push` | Build + push only |
| `build pull` | Pull the image onto servers |
| `build create` / `remove` / `details` | Manage the buildx builder setup |
| `build dev` | Build from the working dir, tag as `dirty`, push to the local image store (fast local iteration) |

## `kamal secrets` — pull secrets from a vault (for `.kamal/secrets`)

| Subcommand | Notes |
|---|---|
| `secrets fetch [SECRETS...]` | Fetch from a vault. `--adapter <1password\|lastpass\|bitwarden\|...>`, `--account`, `--from <Vault/Item>` |
| `secrets extract NAME $RESULT` | Pull one value out of a `fetch` result |
| `secrets print` | Print resolved secrets (debugging only) |

See **references/secrets.md** for how these wire into `.kamal/secrets`.

## `kamal lock` — the deploy lock

| Subcommand | Notes |
|---|---|
| `lock status` | Is a deploy lock held? |
| `lock acquire` / `lock release` | Manually take/release. Only release when certain no deploy is mid-flight |

## `kamal prune` — reclaim space

| Subcommand | Notes |
|---|---|
| `prune all` | Prune unused images + stopped containers |
| `prune images` / `prune containers` | Individually (`retain_containers` config, default 5) |

## `kamal registry` — image registry auth

`registry setup` · `registry login` · `registry logout` · `registry remove`
(log in/out both locally and on the servers).

## `kamal server` — bootstrap hosts

`server bootstrap` installs Docker (via curl) on the servers · `server exec`
runs an arbitrary command on the host (`--help` for options).

## Aliases

Define shortcuts under `aliases:` in deploy.yml, invoked as `kamal <alias>`:

```yaml
aliases:
  shell: app exec --interactive --reuse "bash"
  console: app exec --interactive --reuse "bin/rails console"
  logs: app logs -f
```

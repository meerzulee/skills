---
name: kamal-deploy
description: >-
  Deploy and operate containerized apps with Kamal (Basecamp's zero-downtime
  Docker deploy tool). Use when setting up a project to deploy (writing a
  Dockerfile, choosing a reverse proxy), deploying with Kamal, writing or editing
  config/deploy.yml, managing .kamal/secrets, configuring kamal-proxy / SSL /
  accessories / builder, debugging a failed `kamal deploy`, or running any
  `kamal` CLI command (init, setup, deploy, redeploy, rollback, app, proxy,
  accessory, build, secrets, lock, prune, server). Triggers on "kamal", "deploy
  to my server", "deploy.yml", "kamal-proxy", "zero-downtime deploy", "deploy my
  Rails app".
---

# Kamal Deploy

Kamal deploys web apps in Docker containers to your own servers (or any host
with SSH + Docker) with zero-downtime, gapless cutover via **kamal-proxy**. It
is the deploy tool behind Rails 8's default stack, but works for any
Dockerized app. Targets **Kamal 2.x**.

## Mental model (read this first)

- **You run `kamal` locally**; it SSHes into your servers and drives Docker. No
  agent runs on the servers — only Docker + the `kamal-proxy` container.
- **One config file**: `config/deploy.yml`. Plus per-destination overlays
  (`config/deploy.staging.yml`) merged when you pass `-d staging`.
- **Secrets** live in `.kamal/secrets` — a dotenv file that *references* a real
  source (ENV, a command, or a password manager), never raw credentials.
- **A deploy = build image → push to registry → pull on servers → boot new
  container → kamal-proxy cuts traffic over → drain & remove old.**
- Kamal **rejects unknown keys** in `deploy.yml`. Prefix experimental blocks
  with `x-` to have them ignored.

## Decision tree — pick the path, then read the matching reference

First match wins: scan top to bottom and take the first row that fits.

| Situation | Do this |
|---|---|
| Deploying a Rails app | **references/rails.md** — `rails new` already generated the Dockerfile + config; covers Thruster, master key, the storage volume |
| Project isn't containerized yet (no Dockerfile) | **references/setup.md** — write a Dockerfile, pick a proxy pattern, then `kamal init` |
| Dockerfile exists, need Kamal config | `kamal init`, then edit `deploy.yml` + `.kamal/secrets` → see **references/config.md** + **references/secrets.md** |
| First time deploying to fresh servers | `kamal setup` (bootstraps Docker, boots proxy + accessories, deploys) |
| Routine code change, already set up | `kamal deploy` |
| Redeploy without re-bootstrapping proxy/accessories/prune | `kamal redeploy` |
| Last deploy is broken, need previous version live now | `kamal rollback [VERSION]` (list versions: `kamal app version`) |
| Editing what/where/how it deploys | edit `deploy.yml` → **references/config.md** |
| Adding a DB / Redis / search service | `accessories:` block → **references/config.md** (accessories) |
| HTTPS / custom domain / multiple apps per host | `proxy:` block → **references/config.md** (proxy) |
| Build is slow / wrong arch / multi-arch | `builder:` block → **references/config.md** (builder) |
| Need to run something around deploy (migrations, slack ping) | `.kamal/hooks/*` → **references/hooks.md** |
| A command failed / deploy hangs / lock stuck | **references/troubleshooting.md** |
| Need exact CLI flags or a subcommand | **references/commands.md** |
| Need the authoritative/exhaustive docs for a field, command, or hook | **references/docs-index.md** (`kamal docs <section>`, `--help`, kamal-deploy.org links) |

## The 10 commands you will actually use

```bash
kamal init                 # scaffold config/deploy.yml, .kamal/secrets, .kamal/hooks
kamal setup                # first-ever deploy: bootstrap servers + deploy everything
kamal deploy               # standard deploy (build, push, boot, cut over, prune)
kamal redeploy             # deploy app only, skip proxy/accessory boot + prune
kamal rollback [VERSION]   # instantly switch back to a prior version
kamal app logs -f          # tail app logs (follow); add -r <role> / -h <host>
kamal app exec -i "bash"   # interactive shell in a fresh app container
kamal config               # print merged config (⚠ includes resolved secrets)
kamal proxy reboot         # restart kamal-proxy (after boot_config changes)
kamal details              # what's running across proxy / app / accessories
```

## Universal flags (work on most commands)

`-d <dest>` destination overlay · `-r <role>` limit to role(s) · `-h <host>`
limit to host(s), supports `*` · `-p` primary host only · `--version <v>` act
on a specific version · `-c <file>` config path · `-P` skip build/push (deploy
the already-pushed image) · `-H` skip hooks · `-v`/`-q` verbose/quiet.

## Operating rules

1. **Always `kamal config` (or `kamal deploy -P` dry-ish) after editing
   `deploy.yml`** to confirm it parses and merges as expected before a real
   deploy. Note `kamal config` prints secrets — don't paste its output.
2. **Never put raw credentials in `deploy.yml` or `.kamal/secrets`.** Reference
   them. `.kamal/secrets*` must be gitignored if it contains resolved values;
   the committed version should only contain `$VAR` / `$(command)` references.
3. **A deploy holds a lock.** If a deploy crashes, the lock can stick — check
   `kamal lock status`, release with `kamal lock release` only when sure no
   deploy is running. See troubleshooting.
4. **Match `builder.arch` to your servers.** Building `arm64` locally for
   `amd64` servers needs a `remote:` builder or emulation — a top cause of
   "exec format error". See references/config.md (builder).
5. **Confirm before destructive commands** (`kamal remove`, `kamal app remove`,
   `kamal accessory remove`) — they delete containers, images, and data.

Read the relevant `references/*.md` before constructing a non-trivial config or
diagnosing a failure — they carry the exact field names, defaults, and the
deploy lifecycle that this summary omits.

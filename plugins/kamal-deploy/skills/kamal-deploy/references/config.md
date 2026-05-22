# `config/deploy.yml` reference

The single source of truth for a Kamal deploy. Kamal **rejects unrecognized
top-level keys** — a typo'd key is a hard error. To keep a custom block (e.g. a
YAML anchor for reuse) without erroring, prefix it with `x-`.

Validate after editing: `kamal config` prints the fully merged result
(⚠ includes resolved secrets — don't share the output).

## Minimal working config

```yaml
service: my-app              # required: container name prefix
image: my-user/my-app        # required: image name pushed to the registry

servers:
  web:
    - 192.168.0.1

proxy:
  ssl: true
  host: app.example.com      # required for Let's Encrypt SSL
  # app_port: 3000           # container port the proxy forwards to (default 80)

registry:
  server: ghcr.io            # omit for Docker Hub
  username: my-user
  password:
    - KAMAL_REGISTRY_PASSWORD  # name of a secret in .kamal/secrets

builder:
  arch: amd64                # MUST match your servers' architecture
```

## Destinations (staging / production overlays)

Pass `-d staging` and Kamal merges `config/deploy.staging.yml` over
`config/deploy.yml`. Secrets then come from `.kamal/secrets.staging` (see
secrets.md). Set `require_destination: true` to force every command to specify
one.

## Top-level keys

### `service` / `image` (required)
`service` is the container name prefix (e.g. `my-app-web`). `image` is the
image repository pushed to the registry.

### `servers` — where it runs, and roles
A simple list is the `web` role. Define extra roles (workers, jobs) with custom
commands. `cmd` overrides the container's start command for that role.

```yaml
servers:
  web:
    - 192.168.0.1
    - 192.168.0.2
  job:
    hosts:
      - 192.168.0.3
    cmd: bin/jobs           # role-specific start command
```

- **Tags** let you attach extra env to specific hosts (see secrets.md → tags):
  ```yaml
  servers:
    web:
      hosts:
        - 192.168.0.1: experiments   # this host carries the `experiments` tag
  ```
- `primary_role:` (default `web`) — the role used for one-off `-p` commands and
  default routing. Set it if you have no `web` role.
- `allow_empty_roles: false` — whether a role with no hosts is allowed.

### `proxy` — kamal-proxy (HTTPS + gapless cutover)
kamal-proxy runs on ports 80/443 and routes to your container. Per-app options:

```yaml
proxy:
  host: app.example.com       # or hosts: [a.example.com, b.example.com]
  app_port: 3000              # default 80
  ssl: true                   # automatic Let's Encrypt (single host + host set + :443 open)
  ssl_redirect: true          # force HTTP→HTTPS (default true when ssl on)
  forward_headers: true       # forward X-Forwarded-* (auto-off when ssl:true unless set)
  healthcheck:
    path: /up
    interval: 2
    timeout: 5
  response_timeout: 30        # how long to wait on the app before erroring
```

- **Let's Encrypt requires deploying to a single server** with `host` pointing
  at it and port 443 reachable. For multiple web servers, terminate SSL at a
  load balancer and remove `ssl: true`, or supply a custom cert:
  ```yaml
  proxy:
    ssl:
      certificate_pem: CERTIFICATE_PEM   # secret names
      private_key_pem: PRIVATE_KEY_PEM
  ```
- Cloudflare: set SSL/TLS mode to **Full** for CF→app encryption.
- Host-level proxy settings (which ports the proxy binds, etc.) are managed
  separately with `kamal proxy boot_config set ...`, not in this block.

### `registry` — image host auth
```yaml
registry:
  server: ghcr.io             # omit → Docker Hub; or registry.digitalocean.com, etc.
  username: my-user           # can also be a [SECRET_NAME] reference
  password:
    - KAMAL_REGISTRY_PASSWORD  # ALWAYS a secret reference, never a literal
```
Use an access token, not your account password.

### `builder` — how the image is built
```yaml
builder:
  arch: amd64                 # amd64 | arm64, or a list for multi-arch
  remote: ssh://docker@builder-host   # remote builder for cross-arch builds
  local: true                 # false → always use remote builder
  args:                       # build args passed to docker build
    RUBY_VERSION: "3.3"
  secrets:                    # build-time secrets (from .kamal/secrets)
    - GITHUB_TOKEN
  cache:
    type: registry            # 'gha' or 'registry'
    image: my-app-build-cache
    options: mode=max
  dockerfile: Dockerfile      # path if non-default
  context: .
  # pack:                     # alternatively, build with Cloud Native Buildpacks
  #   builder: heroku/builder:24
  #   buildpacks: [heroku/ruby, heroku/procfile]
```
**Arch mismatch is the #1 build/run failure.** If you build on an Apple Silicon
(arm64) Mac and deploy to amd64 servers, set `arch: amd64` and provide a
`remote:` builder (or accept slow emulation). See troubleshooting.md.

### `env` — environment variables
`clear` values are passed directly; `secret` values are read from
`.kamal/secrets` and written to an env file on the host (not visible in
`docker inspect`). Full detail (tags, aliasing) in **references/secrets.md**.
```yaml
env:
  clear:
    DB_HOST: 192.168.0.2
  secret:
    - RAILS_MASTER_KEY
    - DB_PASSWORD
```

### `accessories` — supporting services (DB, Redis, search)
Long-lived containers Kamal manages but doesn't redeploy on every `kamal
deploy` (boot them with `kamal accessory boot` or `kamal setup`).
```yaml
accessories:
  db:
    image: mysql:8.0
    host: 192.168.0.2          # or hosts: [...] or roles: [...]
    port: "127.0.0.1:3306:3306"
    env:
      clear:
        MYSQL_ROOT_HOST: '%'
      secret:
        - MYSQL_ROOT_PASSWORD
    files:
      - config/mysql/production.cnf:/etc/mysql/my.cnf
      - db/production.sql:/docker-entrypoint-initdb.d/setup.sql
    directories:
      - data:/var/lib/mysql    # persistent volume on the host
  redis:
    image: valkey/valkey:8
    host: 192.168.0.2
    port: 6379
    directories:
      - data:/data
```

### `volumes` — host volumes mounted into the app container
```yaml
volumes:
  - "app_storage:/app/storage"
  - "/host/path:/container/path:ro"
```

### `ssh` — connection options
```yaml
ssh:
  user: app                   # default root
  port: 2222
  proxy: bastion@jump-host     # SSH through a bastion
  keys: [~/.ssh/id_kamal]
```

### `boot` — rolling deploys
```yaml
boot:
  limit: 25%                  # restart at most 25% of hosts at a time (or an integer)
  wait: 2                     # seconds between batches
```

### `asset_path` — bridge fingerprinted assets across versions
Avoids 404s on in-flight requests during cutover by mounting old+new assets
together. Set to the in-container asset dir, e.g. `asset_path: /app/public/assets`.
Requires content-hashed filenames.

### Other useful top-level keys
| Key | Default | Purpose |
|---|---|---|
| `aliases` | — | Custom `kamal <alias>` shortcuts (see commands.md) |
| `labels` | — | Extra Docker labels on the container |
| `logging` | — | Docker logging driver/options (`kamal docs logging`) |
| `retain_containers` | 5 | Old containers/images kept for rollback |
| `minimum_version` | nil | Fail if installed Kamal is older |
| `readiness_delay` | 7 | Seconds to wait after a non-proxy/non-healthcheck container starts |
| `deploy_timeout` | 30 | Seconds to wait for a container to become ready |
| `drain_timeout` | 30 | Seconds to let the old container drain on cutover |
| `hooks_path` | `.kamal/hooks` | Where lifecycle hooks live (see hooks.md) |
| `secrets_path` | `.kamal/secrets` | Where secrets live (see secrets.md) |
| `error_pages_path` | — | Dir of `4xx.html` / `5xx.html` for the proxy to serve |
| `require_destination` | false | Force `-d` on every command |
| `run_directory` | `.kamal` | Where Kamal stores runtime files on the host |

Use `kamal docs <section>` (e.g. `kamal docs servers`, `kamal docs builder`)
for the installed version's exhaustive field list.

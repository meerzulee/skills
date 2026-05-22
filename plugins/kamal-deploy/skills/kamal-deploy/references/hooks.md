# Lifecycle hooks

Hooks are executable scripts in `.kamal/hooks/` (override with `hooks_path:`).
`kamal init` drops `.sample` versions — rename to the bare hook name and `chmod
+x` to activate. Any language works (the samples are `/bin/sh` and Ruby); a
**non-zero exit aborts the deploy**. Skip all hooks for one run with `-H` /
`--skip-hooks`.

## The deploy lifecycle and where hooks fire

This is the order during `kamal deploy` (verified against the source):

```
pre-connect            ← before any SSH connection is opened (also setup/bootstrap)
docker-setup           ← only during server bootstrap (kamal setup / server bootstrap)
pre-build              ← before the image is built
   build + push image  (or pull, with -P/--skip-push)
   ── deploy lock acquired ──
pre-deploy             ← after push, before anything is changed on servers
   proxy boot
   detect stale containers
pre-app-boot           ← before the new app container boots (per host)
   app boot  →  kamal-proxy cuts traffic to the new container, drains the old
post-app-boot          ← after the new app container is up (per host)
   prune old containers/images
   ── deploy lock released ──
post-deploy            ← always last; receives the total runtime
```

Notes:
- `kamal redeploy` runs `pre-deploy` → boot → `post-deploy` but **skips** proxy
  boot, accessory boot, and prune.
- `kamal rollback` runs `pre-deploy`, and `post-deploy` only if a rollback
  actually happened.
- `pre-proxy-reboot` / `post-proxy-reboot` fire around `kamal proxy reboot` /
  `proxy upgrade`, **not** during a normal deploy.

## All nine hook points

| Hook | Fires | Typical use |
|---|---|---|
| `pre-connect` | Before SSH connections open | Health-check a bastion, warm a tunnel |
| `docker-setup` | During `kamal setup` / `server bootstrap` | Extra host provisioning after Docker is installed |
| `pre-build` | Before `docker build` | Guard: clean checkout, branch pushed, version matches remote |
| `pre-deploy` | After push, before server changes (under lock) | Wait for CI green, run migrations gate, announce start |
| `pre-app-boot` | Before new app container boots (per host) | Pre-warm caches, scale down a competing process |
| `post-app-boot` | After new app container is healthy (per host) | Smoke test the new container |
| `pre-proxy-reboot` | Before `proxy reboot`/`upgrade` | Drain announcements |
| `post-proxy-reboot` | After `proxy reboot`/`upgrade` | Verify proxy is serving |
| `post-deploy` | End of deploy/redeploy/rollback | Notify Slack, tag the release, record runtime |

## Environment variables passed to hooks

Available to every hook (subset varies by hook):

| Variable | Meaning |
|---|---|
| `KAMAL_RECORDED_AT` | Timestamp of the run |
| `KAMAL_PERFORMER` | Who triggered it (local user) |
| `KAMAL_VERSION` | The version (git SHA) being deployed |
| `KAMAL_HOSTS` | Hosts in scope |
| `KAMAL_ROLES` | Roles in scope (if set) |
| `KAMAL_DESTINATION` | Destination (if `-d` used) |
| `KAMAL_COMMAND` | Top-level command (`deploy`, `rollback`, …) — `pre-deploy` |
| `KAMAL_SUBCOMMAND` | Subcommand if any — `pre-deploy` |
| `KAMAL_RUNTIME` | Total seconds — `post-deploy` only |

## Example: gate deploys on CI, announce on finish

`.kamal/hooks/pre-deploy` (abort if the commit isn't green) and
`.kamal/hooks/post-deploy` (ping Slack with `$KAMAL_VERSION` and
`$KAMAL_RUNTIME`). The shipped `pre-build.sample` and `pre-deploy.sample` are
strong starting points: `pre-build.sample` blocks deploying a dirty/un-pushed
checkout; `pre-deploy.sample` polls the GitHub combined commit status and only
proceeds on `success`.

Keep hooks **fast and idempotent** — they run inside the deploy lock, so a slow
or hanging hook stalls the whole deploy (see troubleshooting.md on stuck locks).

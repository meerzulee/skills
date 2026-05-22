# Troubleshooting Kamal deploys

General method: reproduce with `-v` (verbose) to see the exact SSH/Docker
commands, then inspect on the host. `kamal config` confirms the merged config
parses (⚠ prints secrets). `kamal details` shows what's actually running.

## Deploy lock is stuck

Symptom: `Deploy lock already in place` / a new deploy refuses to start after a
previous one crashed or was Ctrl-C'd.

```bash
kamal lock status      # who holds it, since when
kamal lock release     # ONLY once you've confirmed no deploy is running
```
A deploy holds the lock from `pre-deploy` through prune. A hook that hangs keeps
the lock — hooks run inside it. Don't release blindly mid-deploy; you can end up
with two deploys racing.

## "exec format error" / container won't start after a clean build

Almost always an **architecture mismatch**: image built for `arm64` (Apple
Silicon) but servers are `amd64` (or vice versa).
- Set `builder.arch` to match the servers.
- For cross-arch, add a `remote:` builder (`ssh://docker@host`) or rely on
  (slow) emulation. See config.md → builder.
- Verify: `kamal app exec "uname -m"` vs the image's target.

## Registry auth / "denied" / "unauthorized" on push or pull

- `registry.password` must reference a secret that resolves to a valid token:
  check `.kamal/secrets` and `kamal secrets print` (debug).
- Re-auth locally and on servers: `kamal registry login`.
- Private registry: confirm `registry.server` is correct (`ghcr.io`,
  `registry.digitalocean.com`, …) and the username has pull/push rights.

## SSH failures ("Connection refused", "Permission denied")

- Confirm `ssh.user` (default `root`) and `ssh.port`; test plain `ssh user@host`.
- Through a bastion: set `ssh.proxy:`.
- Key not picked up: set `ssh.keys:` or load it into the agent.
- `pre-connect` hook can also abort the connection — check `.kamal/hooks/`.

## Healthcheck fails / deploy times out waiting for the container

- The proxy waits up to `deploy_timeout` (default 30s) for readiness. A
  container with no proxy/healthcheck waits `readiness_delay` (default 7s).
- Confirm `proxy.healthcheck.path` (e.g. `/up`) returns 200 and
  `proxy.app_port` matches the port your app actually listens on.
- Inspect: `kamal app logs -n 100`, then `kamal app exec -i --reuse "..."` to
  poke the running container.

## SSL / Let's Encrypt not issuing a certificate

- Let's Encrypt needs: a **single** server, `proxy.host` set and pointing at
  that server's public IP, and **port 443 reachable** for the ACME challenge.
- Multiple web servers → terminate SSL at a load balancer (remove `ssl: true`)
  or supply `ssl: { certificate_pem:, private_key_pem: }` from secrets.
- Cloudflare in front: set SSL/TLS mode to **Full**.

## Old version still being served / cutover didn't happen

- `kamal app version` shows what's live; `kamal app containers` lists them.
- Force a fresh proxy: `kamal proxy reboot`.
- Check `boot.limit` isn't pausing a rolling deploy mid-batch.

## Need to get back to a known-good version fast

```bash
kamal app version           # find the currently running version
kamal app containers        # see which prior versions still exist on the host
kamal rollback <VERSION>    # instant switch (image must still be present)
```
`retain_containers` (default 5) controls how many old versions stay roll-back-able.

## "Unrecognized key" / config won't load

Kamal rejects unknown top-level keys. Fix the typo, or prefix an intentional
custom/anchor block with `x-` so Kamal ignores it. Run `kamal config` to see
exactly where parsing fails.

## Env var not reaching the container

- `secret:` values are written to a host env file; `clear:` values are inline.
  A name under `secret:` must exist in `.kamal/secrets` (or
  `secrets.<destination>` / `secrets-common`).
- With `-d`, secrets come from `.kamal/secrets.<destination>` — confirm the
  right file has the value.
- Verify inside: `kamal app exec --reuse "env | grep MYVAR"` (clear vars only
  show via the running process; secrets won't appear in `docker inspect`).

## Disk filling up on servers

```bash
kamal prune all             # remove unused images + stopped containers
```
Tune `retain_containers`. Accessories with `directories:` keep data on the host —
`kamal accessory remove` deletes that data, so back up first.

## When you're truly stuck

- Re-run with `-v` and read the literal docker/ssh command Kamal issued, then
  run it by hand on the host.
- `kamal audit` shows the recent history of kamal actions on the servers.
- Cross-check field names/defaults with `kamal docs <section>` for the user's
  installed version — behavior can shift between 2.x minors.

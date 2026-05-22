# Authoritative docs index

The other reference files are the agent-facing version of Kamal's docs. When you
need the exhaustive or version-exact source, go to the originals:

- Config fields: run `kamal docs <section>` on the user's machine. It prints the
  docs for their installed Kamal version, so prefer it over the website when the
  two disagree.
- Commands: run `kamal <command> --help` for the version-exact flags.
- kamal-deploy.org is the canonical site, including conceptual guides. The
  Kamal gem repo does not contain the site; it lives at `basecamp/kamal-site`.

URLs below were checked against kamal-deploy.org.

## Configuration

| Topic | `kamal docs` section | kamal-deploy.org | In this skill |
|---|---|---|---|
| Overview / all keys | `kamal docs configuration` | https://kamal-deploy.org/docs/configuration/overview | config.md |
| Servers | `kamal docs servers` | https://kamal-deploy.org/docs/configuration/servers | config.md |
| Roles | `kamal docs role` | https://kamal-deploy.org/docs/configuration/roles | config.md |
| Proxy / SSL | `kamal docs proxy` | https://kamal-deploy.org/docs/configuration/proxy | config.md, setup.md |
| Env vars & secrets | `kamal docs env` | https://kamal-deploy.org/docs/configuration/environment-variables | secrets.md |
| Registry | `kamal docs registry` | https://kamal-deploy.org/docs/configuration/docker-registry | config.md |
| Builder | `kamal docs builder` | https://kamal-deploy.org/docs/configuration/builders | config.md |
| Builder examples | — | https://kamal-deploy.org/docs/configuration/builder-examples | config.md |
| Accessories | `kamal docs accessory` | https://kamal-deploy.org/docs/configuration/accessories | config.md |
| Booting / rolling deploys | `kamal docs boot` | https://kamal-deploy.org/docs/configuration/booting | config.md |
| SSH | `kamal docs ssh` | https://kamal-deploy.org/docs/configuration/ssh | config.md |
| SSHKit | `kamal docs sshkit` | https://kamal-deploy.org/docs/configuration/sshkit | config.md |
| Logging | `kamal docs logging` | https://kamal-deploy.org/docs/configuration/logging | config.md |
| Aliases | `kamal docs alias` | https://kamal-deploy.org/docs/configuration/aliases | commands.md |
| Output (OTel / file logs) | `kamal docs output` | — | config.md |
| YAML anchors / `x-` extensions | — | https://kamal-deploy.org/docs/configuration/anchors | config.md |
| Cron | — | https://kamal-deploy.org/docs/configuration/cron | — |

## Commands

There is no `kamal docs` for commands. Use `kamal <command> --help` for
version-exact flags, or the site at
`https://kamal-deploy.org/docs/commands/<name>`, where `<name>` is one of:
deploy, redeploy, rollback, setup, init, app, proxy, accessory, build, secrets,
lock, prune, registry, server, audit, config, details, remove, upgrade, version.
Full list: https://kamal-deploy.org/docs/commands/view-all-commands. Covered
here in commands.md.

## Hooks

No `kamal docs` for hooks. Site pages are at
`https://kamal-deploy.org/docs/hooks/<name>`: overview, pre-connect, pre-build,
pre-deploy, pre-app-boot, post-app-boot, pre-proxy-reboot, post-proxy-reboot,
post-deploy, docker-setup. Covered here in hooks.md.

## Installation and upgrading

- Install: https://kamal-deploy.org/docs/installation and
  https://kamal-deploy.org/docs/installation/dockerized
- Upgrading Kamal 1.x to 2.x: https://kamal-deploy.org/docs/upgrading/overview
  (plus proxy-changes, network-changes, secrets-changes, configuration-changes,
  and continuing-to-use-traefik under the same `/docs/upgrading/` path). Only
  relevant if you maintain a Kamal 1.x app; this skill targets 2.x.

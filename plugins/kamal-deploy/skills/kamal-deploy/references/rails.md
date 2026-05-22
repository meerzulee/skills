# Deploying a Rails app with Kamal

Rails is Kamal's primary audience. Since Rails 8, `rails new` ships a complete
Kamal setup, so for a Rails app you do almost none of the setup.md work by hand.
This covers what's already there and the Rails-specific things to get right.

Values below are from Rails 8.1.x. Check the generated files in the user's app,
since defaults shift between Rails versions.

## What `rails new` already generated

Don't recreate these. A fresh Rails app already has:

- `Dockerfile` and `.dockerignore` (multi-stage, production, runs as non-root
  user `1000:1000`).
- `config/deploy.yml` and `.kamal/secrets`.
- `bin/kamal` binstub, so `kamal` runs the version pinned in the Gemfile.
- `bin/thrust` and `bin/docker-entrypoint`.

If an older app is missing these, add the `kamal` and `thruster` gems and run
`bin/rails app:update`, or generate the files, rather than hand-writing them.

So for Rails, skip the "write a Dockerfile" step in setup.md. The setup.md proxy
patterns still apply, and the contract (listen on 0.0.0.0, arch match, push to a
registry) is already satisfied by the generated Dockerfile.

## The Rails-specific pieces that matter

### Thruster fronts Puma
Thruster ships by default; Rails adds it unless the app was generated with
`--skip-thruster`. With it, the container command is `./bin/thrust ./bin/rails
server` listening on port 80, so leave `proxy.app_port` at its default, and
kamal-proxy fronts Thruster for host routing and SSL. Don't assume, though:
confirm against the actual repo. If `bin/thrust` exists and the Dockerfile's
`CMD` runs it (EXPOSE 80), it's on 80. If the app skipped Thruster, the
Dockerfile exposes 3000 and runs `./bin/rails server` directly, so set
`proxy.app_port: 3000`.

### RAILS_MASTER_KEY is the central secret
`.kamal/secrets` already has `RAILS_MASTER_KEY=$(cat config/master.key)`, and
`deploy.yml` lists it under `env.secret`. Never commit `config/master.key`. For
a team, move this to a password manager via `kamal secrets fetch` (see
secrets.md).

### Migrations run automatically on boot
`bin/docker-entrypoint` runs `./bin/rails db:prepare` whenever the container
starts with `rails server`. So a normal `kamal deploy` migrates for you; you
rarely run migrations by hand. If you need to, `kamal app exec "bin/rails
db:migrate"`.

### SQLite + the Solid stack needs a persistent volume (the big one)
Rails 8 defaults to SQLite with Solid Queue, Solid Cache, and Solid Cable. Those
databases and local Active Storage files live in `storage/`, so the generated
config mounts:

```yaml
volumes:
  - "<app>_storage:/rails/storage"
```

Keep this. Without it you wipe the database, jobs, cache, and uploads on every
redeploy. Back the volume up off-server. If you move to MySQL or Postgres as a
Kamal accessory, set `DB_HOST` and point Active Record at it, but you still need
the volume for any local Active Storage files.

### Jobs run inside Puma until you scale
`deploy.yml` sets `env.clear.SOLID_QUEUE_IN_PUMA: true`, so the Solid Queue
supervisor runs in the web server's Puma process. That's fine on one server. To
scale, split jobs into a dedicated role on its own machine and turn this off:

```yaml
servers:
  web:
    - 192.168.0.1
  job:
    hosts:
      - 192.168.0.2
    cmd: bin/jobs
```

### Asset bridging is pre-configured
`asset_path: /rails/public/assets` is set so fingerprinted JS/CSS don't 404
during cutover. Leave it unless the app is API-only.

### SSL needs a production.rb change
The generated `proxy` block is commented out. When you enable it
(`proxy: { ssl: true, host: ... }`), Rails requires `config.assume_ssl` and
`config.force_ssl` to be on in `config/environments/production.rb` (both are the
generated defaults).

### Built-in aliases
The generated config defines:

```yaml
aliases:
  console: app exec --interactive --reuse "bin/rails console"
  shell:   app exec --interactive --reuse "bash"
  logs:    app logs -f
  dbc:     app exec --interactive --reuse "bin/rails dbconsole --include-password"
```

So `kamal console`, `kamal shell`, `kamal logs`, `kamal dbc` work out of the box.

## First deploy checklist for Rails

1. Edit `deploy.yml`: set `registry` (server + `KAMAL_REGISTRY_PASSWORD` secret),
   fill in `servers`, and uncomment/set the `proxy` block (`ssl: true`, `host:`).
2. Confirm the `<app>_storage` volume line is present (SQLite/Solid default).
3. Match `builder.arch` to the servers. On an arm64 Mac deploying to amd64, add a
   `remote:` builder or expect slow emulation (see config.md).
4. Make sure `KAMAL_REGISTRY_PASSWORD` is set in `.kamal/secrets`;
   `RAILS_MASTER_KEY` is already wired.
5. `kamal setup` for the first deploy, then `kamal deploy` after that.

For field details see config.md, for secrets see secrets.md, and for failures
see troubleshooting.md.

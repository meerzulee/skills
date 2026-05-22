# Setting up a project to deploy with Kamal

Kamal deploys a Docker image, so a project needs two things before it can ship:
a Dockerfile that builds a runnable image, and a `config/deploy.yml`. This walks
from a repo that has neither to a first deploy.

Writing Dockerfiles is something you already know how to do. What actually
matters here is the small set of things Kamal requires of the image, and how the
proxy fits, because that is where people go wrong.

## Don't clobber the project

You run this inside the user's real repo, so treat their files as theirs.

- Before writing any file, check whether it already exists. If there is already
  a `Dockerfile`, `config/deploy.yml`, `.dockerignore`, or `.kamal/`, read it and
  ask before changing it. Never overwrite silently.
- Put files only in Kamal's conventional locations, so the additions look native
  rather than like clutter: `Dockerfile` and `.dockerignore` at the repo root,
  and `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/`. `kamal init`
  creates the config and `.kamal` files in exactly those spots.
- The only files you write by hand are the `Dockerfile` and `.dockerignore`.
  Everything else comes from `kamal init`.
- Add `.kamal/secrets*` to `.gitignore` if it will hold resolved values, and
  never commit real credentials.
- Keep the change small and reviewable: one Dockerfile, one .dockerignore, and
  the `kamal init` output. Don't restructure the project to fit the deploy.

## The contract your image must satisfy

1. The app listens on `0.0.0.0:<port>`, not `127.0.0.1` or `localhost`. Behind
   the proxy, binding to localhost means the proxy can't reach the app and every
   request returns 502. This is the most common silent failure.
2. That port is the value you set as `proxy.app_port` in `deploy.yml` (default
   80).
3. `builder.arch` matches the servers' CPU architecture (`amd64` or `arm64`). A
   mismatch gives "exec format error" at boot. See troubleshooting.md.
4. The image is pushed to a registry the servers can pull from. Set
   `registry.server` and a password secret (`KAMAL_REGISTRY_PASSWORD`). See
   secrets.md.
5. The container runs as a non-root user where the runtime allows it.

## Step 1: understand the project

Before writing anything, figure out:

- The language/runtime and how it builds.
- The command that starts it, and the port it listens on.
- Whether it is a dynamic app (ships its own HTTP server) or static output (an
  HTML/JS/CSS build with no server of its own).
- What config and secrets it needs at runtime.

## Step 2: write the Dockerfile

Starter files ship with this skill in `templates/`: `Dockerfile.node`,
`Dockerfile.python`, `Dockerfile.go`, `Dockerfile.static`, and a base
`dockerignore`. Copy the closest match into the repo root (a Dockerfile as
`Dockerfile`, `dockerignore` as `.dockerignore`) and edit the lines marked
`CHANGE`, instead of writing one from scratch. The two patterns below are what
those templates implement.

The base-image versions pinned in the templates (Node 22, Python 3.12, Go 1.23)
reflect what was current when this skill version shipped. Check Docker Hub for a
newer LTS before copying.

Two patterns cover almost everything. Use multi-stage builds so the final image
carries only what it needs to run.

### Dynamic app (has its own HTTP server)

The app process listens on a port; kamal-proxy forwards to it. Example in Node,
adapt the base image and commands to your runtime:

```dockerfile
# build
FROM node:22-slim AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

# runtime
FROM node:22-slim
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /app ./
RUN useradd -r app && chown -R app /app
USER app
EXPOSE 3000
CMD ["node", "dist/server.js"]   # server must bind 0.0.0.0:3000
```

Set `proxy.app_port: 3000` in deploy.yml to match.

### Static site or SPA (a build with no server of its own)

There is no app process to forward to, so put a small web server inside the
image to serve the build. kamal-proxy still sits in front of it. Caddy is the
least config:

```dockerfile
# build
FROM node:22-slim AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build                # produces dist/

# serve
FROM caddy:2-alpine
COPY --from=build /app/dist /srv
EXPOSE 80
CMD ["caddy", "file-server", "--root", "/srv", "--listen", ":80"]
```

`proxy.app_port` is 80 here (the default), so you can leave it unset. nginx works
the same way if you prefer it; copy the build into the web root and serve on 80.

Add a `.dockerignore` so build context stays small (at least `.git`,
`node_modules`, build output, `.kamal/secrets*`).

## Step 3: pick the proxy pattern

This is the part the rest of the file exists for. With Kamal you usually do not
run your own edge proxy, because kamal-proxy already is one. It runs on the
servers on ports 80 and 443, routes by host, and gets Let's Encrypt
certificates for you.

There are three setups:

1. kamal-proxy as the edge (default, recommended). Your container speaks plain
   HTTP on one port. kamal-proxy does host routing and SSL. You set
   `proxy.host`, `proxy.app_port`, and `proxy.ssl: true`, and you do not run
   nginx or Caddy at the edge. This is what almost every project should do.

2. nginx or Caddy inside the container. This is the legitimate place for them:
   serving a static build (the example above), running PHP-FPM, or a
   multi-process image. The web server runs in your image and kamal-proxy still
   fronts it for routing and SSL. From Kamal's point of view this is just a
   normal app listening on a port.

3. Bring your own edge proxy. If you already run nginx, Caddy, Traefik, or a
   cloud load balancer and want it to terminate TLS and route, set
   `proxy: false` on the primary role in deploy.yml. Kamal then just runs your
   container and you wire the edge and certificates yourself. The trade-off is
   real: you give up kamal-proxy's gapless zero-downtime cutover and its
   automatic Let's Encrypt, so only do this when you genuinely need your own
   edge.

## Step 4: generate and fill the config

```bash
kamal init        # creates config/deploy.yml, .kamal/secrets, .kamal/hooks
```

Edit `config/deploy.yml`: `service`, `image`, `servers`, `registry` (server plus
the password secret), `builder.arch`, and the `proxy` block from the pattern you
picked. Put the registry password and any runtime secrets in `.kamal/secrets`.
Field-by-field detail is in config.md; secrets in secrets.md.

Sanity-check the merge before deploying:

```bash
kamal config      # prints the resolved config (includes secrets, don't paste it)
```

## Step 5: first deploy

```bash
kamal setup       # bootstraps Docker on the servers, boots proxy + accessories, deploys
```

`setup` is the first-run command; later deploys are just `kamal deploy`. After
it finishes, check `kamal details` and hit the host. If the container won't boot
or the proxy returns errors, work through troubleshooting.md (arch mismatch and
binding to localhost are the usual first-deploy culprits).

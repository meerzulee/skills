# skills

<p align="center">
  <img src="assets/kamal-claude-crab.png" alt="A navigator sighting the Claude crab as their guiding star through a kamal" width="560">
</p>

My Claude Code skills, installable as plugins with `/plugin`. Each skill is a
plugin under `plugins/`, and `.claude-plugin/marketplace.json` is the catalog
that lists them. Right now there's one: `kamal-deploy`, which helps Claude
deploy apps with [Kamal](https://kamal-deploy.org), Basecamp's zero-downtime
Docker deploy tool.

## Install

Once the repo is on GitHub:

```
/plugin marketplace add meerzulee/skills
/plugin install kamal-deploy@skills
```

You usually won't invoke it by hand. Ask Claude to "deploy this with Kamal" or
"set up config/deploy.yml" and it loads on its own. If you want to run it
explicitly, the plugin form is `/kamal-deploy:kamal-deploy`.

## Try it locally first

No GitHub needed. From this directory:

```
/plugin marketplace add ./
/plugin install kamal-deploy@skills
```

Ask Claude "help me set up a kamal deploy" and check that the skill loads. If it
doesn't, the description in SKILL.md needs sharper trigger wording.

Validate the manifests from a terminal:

```
claude plugin validate ./plugins/kamal-deploy --strict
```

## Layout

```
skills/
├── .claude-plugin/
│   └── marketplace.json              # marketplace catalog
├── plugins/
│   └── kamal-deploy/                 # the plugin
│       ├── .claude-plugin/plugin.json
│       └── skills/kamal-deploy/
│           ├── SKILL.md              # entry point: decision tree + command index
│           ├── references/
│           │   ├── setup.md          # dockerize a project + proxy patterns + first deploy
│           │   ├── rails.md          # Rails 8 + Kamal: Thruster, master key, storage volume
│           │   ├── commands.md       # kamal CLI
│           │   ├── config.md         # config/deploy.yml fields
│           │   ├── secrets.md        # .kamal/secrets and env vars
│           │   ├── hooks.md          # hook points + deploy lifecycle
│           │   ├── troubleshooting.md
│           │   └── docs-index.md     # pointers to kamal docs + kamal-deploy.org
│           └── templates/            # starter Dockerfiles to copy + adapt
│               ├── Dockerfile.node
│               ├── Dockerfile.python
│               ├── Dockerfile.go
│               ├── Dockerfile.static # static site / SPA via Caddy
│               └── dockerignore
├── DISTRIBUTION.md                   # how to ship it: marketplace, npm, skills-npm
└── kamal/                            # downloaded Kamal source, gitignored, reference only
```

SKILL.md is short and loads whenever the skill triggers. The files under
references/ load only when Claude needs them, so they cost nothing until used.

## Use it without the marketplace

The skill is a plain Agent Skills directory, so you can drop it in directly:

```
cp -r plugins/kamal-deploy/skills/kamal-deploy ~/.claude/skills/    # all your projects
cp -r plugins/kamal-deploy/skills/kamal-deploy .claude/skills/      # this project only
```

## Adding a skill

Make `plugins/<name>/` with a `skills/<name>/SKILL.md` inside it, then add one
entry to the `plugins` array in `.claude-plugin/marketplace.json` pointing at
it. Plugins version independently, so a new skill won't disturb `kamal-deploy`.

## Distribution

Three ways to ship this: the GitHub marketplace above, Claude Code's built-in
npm plugin source, and antfu's skills-npm for other agents. DISTRIBUTION.md
covers each one and when to use it.

## Keeping it current

Written against Kamal 2.11.0. When Kamal changes, check field names and defaults
with `kamal docs <section>`, update the reference files, and bump `version` in
plugins/kamal-deploy/.claude-plugin/plugin.json. Users won't get the update
until that version number changes.

# Distributing the Kamal skill

Three distribution paths. They are not competing "either/or" choices — you can
do (1) alone, or list the same plugin via (2) inside (1). (3) is for reaching
agents other than Claude Code.

| Path | Best when | How users get it |
|---|---|---|
| **1. GitHub marketplace** (this repo) | You want the simplest, native Claude Code install | `/plugin marketplace add owner/repo` → `/plugin install` |
| **2. Native `npm` plugin source** | You also publish to npm and want versioned `npm` installs | Same marketplace, plugin `source: npm` |
| **3. antfu `skills-npm`** | You need the skill in **Cursor / Windsurf / other** agents too | `npm i -D skills-npm` + a `prepare` script |

**Recommendation:** ship path **1** now (it's already scaffolded here). Add path
**2** as a second listing only if you publish an npm package. Reach for **3**
only if you genuinely care about non–Claude-Code agents — for Claude alone it
adds a layer that buys nothing over 1/2.

---

## 1. Claude Code plugin marketplace (recommended)

A marketplace is just a git repo with a `.claude-plugin/marketplace.json`
catalog. This repo **is** one.

### How it's structured here

- `.claude-plugin/marketplace.json` — the catalog: a `name`, an `owner`, and a
  `plugins[]` array. Each entry's `source` is a **relative path**
  (`"./plugins/kamal-deploy"`); relative sources must start with `./` and are
  resolved from the marketplace repo root. (A `metadata.pluginRoot` shortcut
  exists in the docs, but the relative-path form is the one `claude plugin
  validate` reliably accepts.)
- `plugins/kamal-deploy/.claude-plugin/plugin.json` — the plugin manifest
  (`name`, `version`, metadata). Keeping this file lets the plugin carry its own
  `version`, so users only get updates when you bump it. (Without a version,
  Claude Code treats every git commit as a new version.)
- `plugins/kamal-deploy/skills/kamal-deploy/SKILL.md` — auto-discovered because
  it lives in the plugin's default `skills/` directory.

### Publish & install

```bash
# 1. Put this repo on GitHub
git init && git add . && git commit -m "Kamal deploy skill + marketplace"
gh repo create meerzulee/skills --public --source=. --push

# 2. Users add the marketplace and install the plugin
#    (run these inside Claude Code)
/plugin marketplace add meerzulee/skills
/plugin install kamal-deploy@skills
```

`source` in each plugin entry can also point elsewhere (another GitHub repo, a
git URL, a git subdirectory, or npm — see below). Here we use a **relative
path** because the plugin lives in the same repo as the catalog.

### Notes & gotchas

- **Reserved names:** marketplace `name` can't impersonate official ones
  (`claude-code-plugins`, `agent-skills`, `anthropic-*`, …). `skills`
  is fine.
- **`strict` mode:** with `plugin.json` present (our setup), it's the authority
  for components. Set `"strict": false` on the marketplace entry if you'd rather
  define everything in `marketplace.json` and skip `plugin.json` — simpler, but
  you lose independent plugin versioning.
- **Validate in CI:** `claude plugin validate ./plugins/kamal-deploy --strict`
  catches typo'd manifest fields before users hit them.
- **Updating:** bump `version` in `plugin.json`, push. Users run
  `/plugin update kamal-deploy@skills`.

---

## 2. Native `npm` plugin source (Claude Code's built-in npm support)

Claude Code's marketplace can fetch a plugin **directly from an npm package** —
no third-party tooling. You publish the plugin (the `plugins/kamal-deploy/`
directory, including its `.claude-plugin/plugin.json` and `skills/`) as an npm
package, then point a marketplace entry at it:

```json
{
  "name": "kamal-deploy",
  "source": {
    "source": "npm",
    "package": "@yourscope/kamal-deploy-plugin",
    "version": "^0.1.0"
  }
}
```

Optional `registry` field targets a private/internal npm registry. Users still
install via `/plugin install kamal-deploy@<marketplace>`; Claude Code runs
`npm install` under the hood and reads the plugin from the package.

**When to use:** you already publish to npm, want semver-pinned distribution, or
your org runs a private npm registry. **For most people, path 1 is simpler** —
npm only earns its keep if npm is already your distribution channel.

---

## 3. antfu/skills-npm (cross-agent, npm-bundled skills)

[`skills-npm`](https://github.com/antfu/skills-npm) is a **different mechanism
for a different audience.** It's a CLI that discovers
[Agent Skills](https://agentskills.io) bundled inside *any* npm package and
**symlinks** them into a project so coding agents pick them up:

```jsonc
// package.json in the consuming project
{
  "private": true,
  "scripts": { "prepare": "skills-npm" }   // symlinks skills on every install
}
```

It links discovered skills to `skills/npm-<package>-<skill>/` and (per the
project's agent registry, shared with `@vercel-labs/skills`) detects installed
agents. Its documented examples target **Cursor and Windsurf**.

### How it differs from paths 1 & 2

| | Marketplace / native npm (1, 2) | skills-npm (3) |
|---|---|---|
| Audience | Claude Code | Cross-agent (Cursor, Windsurf, …) |
| Discovery | `/plugin install`, marketplace catalog | `npm install` + `prepare` symlinks |
| Unit shipped | A **plugin** (skills + agents + hooks + MCP) | Just **skills** bundled in a package |
| Versioning | Plugin/marketplace `version` | The npm package's version |

### What to verify before relying on it for Claude Code

`skills-npm` symlinks into a generic `skills/` directory. **Claude Code reads
project skills from `.claude/skills/` and personal skills from
`~/.claude/skills/`.** Whether `skills-npm`'s agent detection writes to
Claude Code's `.claude/skills/` location is **not stated** in its README (the
examples are Cursor/Windsurf). Before depending on it for Claude Code:

1. In a test project, `npm i -D skills-npm` + a package that bundles `skills/`,
   run `npx skills-npm`, and check where the symlinks land.
2. If they don't land under `.claude/skills/`, either symlink manually or use
   path 1/2 instead.

### Bottom line

`skills-npm` is a clean way to ship skills with a tool across *many* agents via
`npm install`. **If your only target is Claude Code, it's redundant** — paths 1
and 2 are native, install with one command, and ship the full plugin (not just
the skill). Choose `skills-npm` when "deploy this same skill to Cursor and
Windsurf users too" is a real requirement.

---

## TL;DR

- **Just Claude Code, simplest:** path 1 (this repo → GitHub → `/plugin install`).
- **Claude Code + you live on npm:** path 1's marketplace with a path 2 `npm`
  source entry.
- **Multiple agents (Cursor/Windsurf/…):** add path 3 on top, after verifying
  where it symlinks for Claude Code.

# Secrets & environment variables

## How it fits together

- `.kamal/secrets` is a **dotenv file**. Kamal loads it automatically and makes
  the variables available for reference in `deploy.yml` under: `registry/password`,
  `env/secret`, `builder/secrets`, and `accessories/*/env/secret`.
- The golden rule: **`.kamal/secrets` references a real source — it never holds
  raw credentials.** Values come from ENV, a shell command, or a password
  manager. That keeps the file safe to commit.
- In `deploy.yml`, secrets are listed by **name** under a `secret:` key. Kamal
  resolves the name against `.kamal/secrets`, writes the value to an env file on
  the host, and passes it to the container that way — so it is **not** visible in
  `docker inspect` (unlike `clear:` values, which are passed inline).

## `.kamal/secrets` — three ways to source a value

```shell
# 1. From the local environment
KAMAL_REGISTRY_PASSWORD=$KAMAL_REGISTRY_PASSWORD

# 2. From a command
RAILS_MASTER_KEY=$(cat config/master.key)
KAMAL_REGISTRY_PASSWORD=$(rails credentials:fetch kamal.registry_password)

# 3. Via a kamal secrets helper (password managers) — fetch once, extract many
SECRETS=$(kamal secrets fetch --adapter 1password --account my-account \
            --from MyVault/MyItem KAMAL_REGISTRY_PASSWORD RAILS_MASTER_KEY)
KAMAL_REGISTRY_PASSWORD=$(kamal secrets extract KAMAL_REGISTRY_PASSWORD $SECRETS)
RAILS_MASTER_KEY=$(kamal secrets extract RAILS_MASTER_KEY $SECRETS)
```

Adapters for `fetch` include **1Password, LastPass, and Bitwarden**. One
`fetch` followed by `extract` calls minimizes round-trips to the vault.

## Secret file resolution (and destinations)

For a command run with `-d <destination>`, Kamal looks for, and merges:

1. `.kamal/secrets-common` — shared across all destinations
2. `.kamal/secrets` **or** `.kamal/secrets.<destination>` (the destination one
   wins when `-d` is passed)

So a typical multi-env layout:

```
.kamal/
  secrets-common        # shared (e.g. registry password)
  secrets.staging       # staging-only DB creds
  secrets.production    # prod-only DB creds
```

`secrets_path:` in deploy.yml changes the base path if needed.

## `env` in deploy.yml — clear vs secret

```yaml
env:
  clear:
    DB_USER: app          # passed inline to docker run, visible in inspect
  secret:
    - DB_PASSWORD         # read from .kamal/secrets, stored in a host env file
```

If you list anything under `secret:`, the plain values must move under `clear:`.

### Aliasing a secret to a different ENV name

Use `ENV_NAME:SECRET_NAME` when the variable the app expects differs from the
secret's name — handy when the same ENV name needs different values per context:

```yaml
env:
  secret:
    - DB_PASSWORD:MAIN_DB_PASSWORD       # container sees DB_PASSWORD = value of MAIN_DB_PASSWORD
  tags:
    secondary_db:
      secret:
        - DB_PASSWORD:SECONDARY_DB_PASSWORD
```

### Tags — extra env for specific hosts

Tags attach extra env to hosts that carry that tag (tags are assigned in the
`servers:` block — see config.md). **Only allowed in the top-level `env:`**, not
inside a role-specific env.

```yaml
env:
  clear:
    MYSQL_USER: app
  secret:
    - MYSQL_PASSWORD
  tags:
    monitoring:                 # hosts tagged `monitoring`
      MYSQL_USER: monitoring
    replica:                    # hosts tagged `replica`
      clear:
        MYSQL_USER: readonly
      secret:
        - READONLY_PASSWORD
```

## Standard secret names Kamal expects

- `KAMAL_REGISTRY_PASSWORD` — referenced by `registry/password`. Almost always
  needed unless your registry is unauthenticated/local.

## Safety checklist

- [ ] Committed `.kamal/secrets*` contains only `$VAR` / `$(command)` /
      `kamal secrets` references — **no literal values**.
- [ ] If a literal ever lands there, gitignore the file and rotate the secret.
- [ ] `registry/password` and DB passwords are `secret:`, never `clear:` or inline.
- [ ] Don't paste `kamal config` or `kamal secrets print` output anywhere — both
      resolve real secret values.

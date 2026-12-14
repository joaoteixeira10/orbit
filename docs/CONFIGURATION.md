# Configuration

This page lists every setting Orbit reads. Most of it is **environment
variables**, read once at start-up. The rest is **runtime settings** that the
owner or an admin changes on the page and that live in the database. Read this
when you deploy Orbit, move it to another host, or wonder why a value you
set has no effect. The code is the source of truth: `api/internal/config/config.go`
and `api/internal/secrets/`.

Copy [`.env.example`](../.env.example) to `.env` and fill it in. `docker compose`
passes the whole `.env` to the container. The first sign-in is in the
[README](../README.md#quick-start); what each page does is in the
[USER-GUIDE](USER-GUIDE.md).

## How to read the tables

- **Req**: **release** means Orbit refuses to start without it when
  `GIN_MODE=release`. A dash means it is optional and falls back to the default.
- **Default**: what Orbit uses when the variable is unset or empty. An empty
  cell means "unset, feature off".
- **Release mode** (`GIN_MODE=release`, the default): `JWT_SECRET` and
  `ORBIT_MASTER_KEY` must be set and at least **32 characters**, and sign-in
  cookies are `Secure` by default.
- **Dev mode** (`GIN_MODE=debug`, what `compose.dev.yml` sets): missing
  secrets fall back to fixed, insecure dev values (the start warns), and
  passkeys work on `localhost` out of the box. Never run production in dev
  mode.

> **The compose file wins over `.env`.** `compose.yml` sets `DB_DRIVER`,
> `DB_URL`, `JWT_SECRET`, `ORBIT_MASTER_KEY` and `TMPDIR` in its
> `environment:` block, which overrides the same keys in `.env`. So the
> production stack has its database at `/data/orbit.db`.

## Deployment image (compose only)

These are read by `docker compose`, not by Orbit.

| Variable | Req | Default | Notes |
|---|---|---|---|
| `ORBIT_IMAGE` | – | `ghcr.io/joaoteixeira10/orbit` | Image `compose.yml` runs. Point it at your own registry to run a different build. |
| `ORBIT_VERSION` | – | `latest` | Image tag. **Pin a release** (e.g. `v0.1.0`) for repeatable deploys. Update with `docker compose pull && docker compose up -d`. |
| `ORBIT_PORT` | – | `8080` | Host port mapped to the container's `:8080`. |
| `VERSION`, `COMMIT`, `BUILD_TIME` | – | from git | Build arguments for `compose-build.yml` (`make up-build` fills them). They stamp the version shown in About. |

The image is distroless and runs as the `nonroot` user. It keeps its data in
the `/data` volume and has a built-in health check (see
[Commands](#commands-in-the-binary)).

## Secrets

These four values go through the **secrets backend** (see
[Secrets backends](#secrets-backends-file-and-vault)): `JWT_SECRET`,
`ORBIT_MASTER_KEY`, `DB_URL` and `ADMIN_PASSWORD`. Everything else is always a
plain environment variable.

| Variable | Req | Default | Notes |
|---|---|---|---|
| `SECRETS_BACKEND` | – | `env` | Where the secrets come from ([the list](#secrets-backends-file-and-vault)): `env`, `file`, `vault` (also OpenBao) or `infisical`. Any other value stops start-up. |
| `JWT_SECRET` | **release** | dev fallback | HMAC key that signs the access tokens (HS256). At least 32 characters in release. Make one with `openssl rand -hex 32`. Changing it signs everyone out, nothing else. |
| `ORBIT_MASTER_KEY` | **release** | dev fallback | Key that **seals secrets at rest**: TOTP secrets, the SSO client secret, notification secrets and the addresses of subscribed calendars. At least 32 characters in release. Make one with `openssl rand -hex 32`. |

> **`ORBIT_MASTER_KEY` must never change.** Orbit derives its encryption key
> from it (Argon2id, with a salt stored in the database). With a different key
> the sealed secrets can't be read: authenticator codes stop working, SSO
> fails, notification channels lose their secrets, and subscribed calendars stop refreshing. There is no key
> rotation. **Back it up** somewhere safe, next to your database backups. A
> database without its master key is only half a backup.

## First admin (first start only)

Used once, when the database has no users. Later changes have no effect.

| Variable | Req | Default | Notes |
|---|---|---|---|
| `ADMIN_USER` | – | `admin` | User name of the first admin. This account is also the instance **owner**. |
| `ADMIN_PASSWORD` | – | random | Its first password. Leave it empty and Orbit prints a random temporary password once in the log (`docker compose logs orbit \| grep -A1 "First sign-in"`). Either way the admin must choose a new password at first sign-in. |

## HTTP, TLS and cookies

| Variable | Req | Default | Notes |
|---|---|---|---|
| `GIN_MODE` | – | `release` | `release`, `debug` or `test`. `release` enforces the secret rules and `Secure` cookies; `debug` falls back to dev secrets. It also sets the log defaults (`info` and JSON in `release`, `debug` and text otherwise); `LOG_LEVEL` and `LOG_FORMAT` override them. Any other value stops the start. The dev stack (`compose.dev.yml`) and `make e2e` set `debug`. |
| `HTTP_ADDR` | – | `:8080` | Listen address of the API and the page. |
| `TLS_CERT_FILE` | – | | Certificate file. Set it **together with** `TLS_KEY_FILE` and Orbit serves HTTPS itself (TLS 1.2 or newer). Setting only one stops start-up. Unset: plain HTTP, TLS ends at your reverse proxy. |
| `TLS_KEY_FILE` | – | | Private key for `TLS_CERT_FILE`. |
| `COOKIE_SECURE` | – | `true` in release or with TLS, else `auto` | Marks the sign-in cookies `Secure` (sent over HTTPS only). `true`, `false`, or `auto`: when the request came over HTTPS, directly or with `X-Forwarded-Proto: https` from a proxy. Set `false` (or `auto`) only on a plain-HTTP box: a browser drops `Secure` cookies over `http://` (except on `localhost`), and every reload signs out. |
| `COOKIE_DOMAIN` | – | host only | Parent domain for the sign-in cookies (e.g. `example.org`) to share them across subdomains. Leave empty for a single host. |
| `TRUSTED_PROXIES` | – | trust none | Comma list of IPs or CIDRs of your reverse proxies. Only these may set `X-Forwarded-For`. **Set it behind a proxy**, or every request seems to come from the proxy (one shared rate limit, one IP in the audit log). An invalid list is logged and ignored (trust none). See [reverse-proxies.md](reverse-proxies.md). |
| `MAX_BODY_BYTES` | – | `4194304` (4 MiB) | Largest request body. Branding logos are sent inline, so they count too. |
| `CORS_ORIGINS` | – | | Comma list of origins (`scheme://host[:port]`, no wildcard) allowed to call the API from a browser, with credentials. **Dev only** (the Vite server, `:5180` on the host). In production the page comes from the server's own origin and needs no CORS. Anything that isn't an origin stops the start; set in release mode, the start says it is meant for development. |
| `PUBLIC_URL` | – | from the request | The address people open: scheme and host (and a port, if not the usual one), no path, e.g. `https://orbit.example.org`. **Passkeys follow it** when it's `https` (plain `http` only on `localhost`; see [Passkeys](#passkeys-webauthn)). Calendar-feed addresses (Settings → Calendar feeds) are built from it; unset, they use the request's host and `X-Forwarded-Proto`. An `https://` address also identifies the instance to the Web Push services (Google, Apple, Mozilla), and is the address assistants are sent to sign in with (MCP's OAuth) — set it behind a proxy. With an `https://` address Google can reach, calendars synced with Google get changes from Google at once (Google calls `<PUBLIC_URL>/api/v1/google/push`); without one, every 5 minutes. |

## Database

| Variable | Req | Default | Notes |
|---|---|---|---|
| `DB_DRIVER` | – | `sqlite` | `sqlite` (one file, the default) or `postgres`. Any other value stops start-up. |
| `DB_URL` | – | `orbit.db` | SQLite: the file's path (the compose files set `/data/orbit.db`, the volume). PostgreSQL: a connection string, `postgres://orbit:secret@db:5432/orbit?sslmode=require` (`sslmode=disable` only on a private network). Goes through the secrets backend. |
| `BACKUP_BEFORE_MIGRATE` | – | `false` | SQLite: on the first start of a new version, before it changes the database, copy it beside itself as `<DB_URL>.before-<version>` (e.g. `/data/orbit.db.before-0.6.0`), to go back to with the old version if the new one goes wrong (stop Orbit, put the copy back as the database, start the old image). Off by default: start-up waits while a big database is copied, and it needs the room twice. Copies are kept until you delete them. A failed copy stops start-up (nothing is migrated). A database a newer Orbit has migrated refuses to start with an older one ("migrated by a newer version"): put the copy back, or run the newer one. Does nothing with PostgreSQL — back that up with `pg_dump` or your provider's snapshots (start-up says so). |

**PostgreSQL** suits an instance whose database lives on its own server (or
a managed one). Everything works the same — search uses PostgreSQL's full
text (accent-insensitive when the `unaccent` extension can be created; Orbit
tries) — except the in-app **backups**, which are of SQLite: back PostgreSQL
up with its own tools (`pg_dump`, or your provider's snapshots), and keep
`ORBIT_MASTER_KEY` safely apart (the secrets in the database are sealed with
it). Orbit creates its tables on start; give its user a database of its own.
**Moving between them**: `orbit copy-db` copies the whole database Orbit is
set up with into the other kind — SQLite into PostgreSQL, or back — with
Orbit stopped: every row as it was (people, workspaces, files kept in the
database, sealed secrets), then the search index built there. Keep
`ORBIT_MASTER_KEY` as it is (the sealed secrets open with it). With
compose, into PostgreSQL:

1. Create the empty `orbit` database on the PostgreSQL server.
2. `docker compose stop orbit`
3. `docker compose run --rm orbit copy-db postgres "postgres://orbit:secret@db:5432/orbit?sslmode=disable"`
4. In `.env`: `DB_DRIVER=postgres`, `DB_URL=` that address; `docker compose up -d`.

Back into SQLite the same way: `copy-db sqlite /data/orbit.db` (a new file),
then `DB_DRIVER=sqlite`, `DB_URL=/data/orbit.db`. A target that already holds
an Orbit is refused unless `--force`, which replaces what it holds. The
database copied from is left as it was (go back by pointing `DB_DRIVER` /
`DB_URL` at it again).

The database holds everything: users, roles, workspaces and their content,
the audit log and the runtime settings below. Back up the file and
`ORBIT_MASTER_KEY` together.

## Sign-in hardening

| Variable | Req | Default | Notes |
|---|---|---|---|
| `AUTH_RATE_BURST` | – | `8` | Per-IP bucket size for sign-in, SSO code exchange, passkey sign-in and the two-factor routes. |
| `AUTH_RATE_PER_MINUTE` | – | `12` | Tokens added back to that bucket per minute. When empty the client gets `429`. |
| `LOGIN_LOCKOUT_THRESHOLD` | – | `5` | Wrong passwords or codes in a row before an account is locked. `0` turns the lockout off (the per-IP limit still applies). |
| `LOGIN_LOCKOUT_MINUTES` | – | `15` | How long the lock lasts. It ends by itself, or an admin unlocks the user. |

## Passkeys (WebAuthn)

| Variable | Req | Default | Notes |
|---|---|---|---|
| `WEBAUTHN_RP_ID` | – | the host of `PUBLIC_URL`; dev: `localhost` | The domain passkeys belong to: the host itself or a parent domain of it (`example.org` for `orbit.example.org`). No scheme, port or IP address. Without it and without an `https` `PUBLIC_URL`, passkeys are off in release mode (the start says so). **Effectively permanent**: changing it (or moving the site to another domain) makes every passkey stop working. |
| `WEBAUTHN_RP_ORIGINS` | – | `PUBLIC_URL`; dev: `http://localhost:5173,http://localhost:8080` (the dev compose file sets `:5180` and `:8090`) | Comma list of every `scheme://host[:port]` the page is opened on (`https`; plain `http` only on `localhost`). Each must be on `WEBAUTHN_RP_ID` (equal to it or under it) and include `PUBLIC_URL` when that is on it. Settings that don't fit together stop the start. |
| `WEBAUTHN_RP_DISPLAY_NAME` | – | `Orbit` | Name shown in the browser's passkey prompt. |

## Uploads

| Variable | Req | Default | Notes |
|---|---|---|---|
| `UPLOAD_MAX_MB` | – | `25` | Largest file someone can add to a page, task or note. |
| `UPLOAD_QUOTA_MB` | – | `2048` | All uploads together, for the instance; `0` = no limit. The same file added twice counts once. Past it, uploads answer `507`. |
| `IMPORT_MAX_MB` | – | `512` | Largest workspace export someone can import (its files included). Files past `UPLOAD_MAX_MB`, or past the quota, are left out and listed. |
| `UPLOAD_STORE` | – | `db` | Where files' bytes are kept: `db` (the database), `dir` (a directory) or `s3` (an S3-compatible bucket). |
| `UPLOAD_DIR` | for `dir` | `files` next to the SQLite database (`/data/files`) | The directory (mount a volume). |
| `UPLOAD_S3_BUCKET`, `UPLOAD_S3_PREFIX` | for `s3` | – | The bucket, and a prefix inside it. |
| `UPLOAD_S3_ENDPOINT`, `UPLOAD_S3_REGION` | – | AWS | `host[:port]` of another S3 (MinIO, Wasabi…), and its region. |
| `UPLOAD_S3_ACCESS_KEY`, `UPLOAD_S3_SECRET_KEY` | for `s3` | – | Its keys, read through `SECRETS_BACKEND` (env, file, Vault or Infisical). |
| `UPLOAD_S3_INSECURE` | – | `false` | Plain HTTP to the endpoint (a MinIO in a lab only). |

**How files are kept.** Each file's bytes are kept once, by their SHA-256:
the same file attached in five places is stored once (and counts once
against the quota), and its bytes go when the last file using them does.

- **`db`** (the default): in a table of the database, so a backup or restore
  carries them with everything else. Simplest; plan the database's disk.
- **`dir`**: one file each, `UPLOAD_DIR/ab/abcd…` (named by the SHA-256,
  never changed once written). The database stays small. Back the directory
  up too — the owner's automatic backups copy the new files into `files/`
  beside their archives, and any copy tool (rsync, restic) works, since files
  never change. A backup downloaded by hand doesn't have them.
- **`s3`**: one object each, `UPLOAD_S3_PREFIX/ab/abcd…`. Back the bucket up
  in S3 itself (turn on versioning); the backups here don't have them.

Orbit records where the files are; started with another `UPLOAD_STORE`, it
refuses (instead of showing files as missing). To change, stop Orbit and
move them: `orbit move-files dir` (or `db`, `s3`) copies every file to the
new store — each checked against its SHA-256 — with both stores' settings
set; then set `UPLOAD_STORE` and start Orbit. `--clean` also removes the old
copies (moving out of `db` then shrinks the SQLite file). In Docker:
`docker compose stop orbit`, `docker compose run --rm orbit move-files dir --clean`, set `UPLOAD_STORE=dir`, `docker compose up -d`.

Files kept the old way (before 2026-10, one row per file) move into the
store by themselves on the first start.

## Diagrams (draw.io)

| Variable | Req | Default | Notes |
|---|---|---|---|
| `DRAWIO_URL` | – | `https://embed.diagrams.net` | Where the Diagrams module loads the draw.io editor from (in a frame). The owner can override it in **Owner → Integrations → Diagrams (draw.io)**; empty there goes back to this. It is also the one outside address the Content-Security-Policy lets be framed. |

draw.io's own editor needs the browser to reach the internet; the diagram is
handed to it inside the browser (`postMessage`) and saved only in Orbit. To
load nothing from outside, run draw.io's container next to Orbit and point
`DRAWIO_URL` at it — the commented `drawio` service in `compose.yml`
(`jgraph/drawio`, Apache 2.0). Serve it on HTTPS when Orbit is (a browser
won't frame `http://` in an `https://` page).

## Web tabs (other sites in a frame)

| Variable | Req | Default | Notes |
|---|---|---|---|
| `EMBED_SITES` | – | – | The sites the Web tabs module may show in a frame: a comma list of origins (`https://gitea.example.org,http://grafana:3000,https://*.example.org`). The owner sets them in **Owner → Integrations → Web tabs**; once saved there, that list wins (even empty). They are added to the Content-Security-Policy's `frame-src`, and a tab's address must be on one. |

Each site must also let Orbit show it: its `Content-Security-Policy:
frame-ancestors` must name Orbit's address, and its `X-Frame-Options` must
not be `DENY` or `SAMEORIGIN` (Gitea's default — its `X_FRAME_OPTIONS` in
`app.ini`; Grafana needs `allow_embedding = true`). Orbit asks each site
once when its tab opens, and says so when it refuses; that check fetches
the address from Orbit's server, only on the allowed sites, following
redirects only while they stay on them. Serve the sites on HTTPS when Orbit
is (a browser won't frame `http://` in an `https://` page), and on the same
domain as Orbit if people sign in to them inside Orbit: some browsers
(Safari) block a framed site's cookies when it's on another domain.

## Other servers Orbit may reach

| Variable | Req | Default | Notes |
|---|---|---|---|
| `GIT_SERVERS` | – | | Comma list of Gitea / Forgejo (or GitHub Enterprise) base URLs (e.g. `https://gitea.lan,http://git.home:3000`) that users may connect **even on a private network** — your own server. They are also suggested in Settings → Git, and may use plain `http://`. Any other server must be public and use `https`: for those Orbit's public-only guard refuses private, loopback and link-local addresses (Web Push uses the same guard). |
| `AI_SERVERS` | – | | Comma list of model servers (e.g. `http://ollama.lan:11434,https://vllm.home`) that people may use as **their own** assistant model (Settings → Assistant, when the owner lets people use their own) **even on a private network**; they may use plain `http://`, and are suggested in that field. Matched by scheme, host and port. Any other must be public and use `https`. The owner's own model (Owner → Assistant) may be on the local network without this. |
| `APP_SERVERS` | – | | Comma list of connected apps' servers (e.g. `http://planner.lan:8080,https://certs.home`) that people may connect (Settings → Connected apps) **even on a private network**; they may use plain `http://`. Matched by scheme, host and port. Any other app must be public and use `https`: Orbit's server fetches apps' cards, so it refuses addresses on its own network. See [Integrating with Orbit](INTEGRATIONS.md). |

Each person connects their own account (Settings → Git) with a personal
access token with the permissions *issue: read and write*, *repository:
read*, *user: read*. Tokens are sealed with `ORBIT_MASTER_KEY`. Linked lists
sync every 3 minutes; the `git_integration` feature flag turns all of it off.

## Observability and updates

| Variable | Req | Default | Notes |
|---|---|---|---|
| `METRICS_ENABLED` | – | `false` | Serves Prometheus metrics at `/metrics`: HTTP requests and latency, sign-ins, and counts of users, workspaces, pages, open tasks and failing calendar subscriptions (see [deploy/](../deploy/README.md)). **Without `METRICS_TOKEN` it has no sign-in** (the start logs a warning). Either way, block it at your reverse proxy and let only Prometheus reach it (an internal network); [reverse-proxies.md](reverse-proxies.md#3-what-the-proxy-must-do) has the snippets. |
| `METRICS_TOKEN` | – | | What Prometheus must send to read `/metrics` (`Authorization: Bearer <token>`; anyone else gets `401`). 24 characters or more, or the start stops: `openssl rand -hex 32`. It opens nothing else. A secret, through `SECRETS_BACKEND` like the others. Prometheus' side: [deploy/](../deploy/README.md#the-token). |
| `SYSLOG_ADDR` | – | | Also sends every audit entry as one JSON line (`orbit audit {…}`, with its chain hash) to syslog, facility AUTH. Across a network use **`tls://host[:port]`** (TLS, port 6514 when left out; RFC 5425). Also `tcp://host[:port]` (TCP, 514; in clear), `host[:port]` or `udp://…` (UDP, 514; in clear, and an entry can be lost on the way), or a path like `/dev/log` (the local socket). Over TCP and TLS the messages are RFC 5424, and a dropped connection is dialled again (a few tries), so a log server's restart loses nothing. If it can't be reached at start-up, or a TLS server refuses the connection (its certificate doesn't check out, or it wants a client certificate), Orbit stops. The start notes an address in clear. The database keeps every entry either way. |
| `SYSLOG_CA_FILE` | – | | With `tls://`: the CA certificate(s), PEM, the log server's certificate must chain to (a private CA). Empty: the system's CAs. |
| `SYSLOG_CERT_FILE`, `SYSLOG_KEY_FILE` | – | | With `tls://`: a client certificate and its key (PEM) for a log server that asks for one (rsyslog `x509/certvalid`, syslog-ng `peer-verify(required-trusted)`). Both or neither. Mount them read-only, readable by uid 65532. |
| `LOG_LEVEL` | – | `info`; `debug` with `GIN_MODE=debug` | `debug`, `info`, `warn` or `error`: the least a line must be to be written. `debug` also writes every SQL statement. Anything else stops the start. |
| `LOG_FORMAT` | – | `json` in release, else `text` | `json`: one JSON object per line (`ts`, `level`, `msg` and the fields; requests carry `method`, `path`, `status`, `latency`, `ip`, `request_id`), for Loki or ELK. `text`: readable lines. Shipping them: [LOGGING.md](LOGGING.md). |
| `UPDATE_CHECK` | – | `true` | Checks for a newer release and shows it in About — every 6 hours unless changed there (an hour, 6 or 12 hours, a day, a week), and on **Check now**. The owner chooses how often; the owner and whoever holds **Check for updates** (`system.updates`; the `admin` role does) see the status and use **Check now**. `false` turns it off. |
| `REPO_URL` | – | the repo the image was built from (GitHub's images: `https://github.com/joaoteixeira10/orbit`, also for a build from source; Gitea's: that Gitea repo) | Repository for the About link and the update check. A `github.com` URL reads its latest GitHub release; any other host is treated as Gitea or Forgejo (`/api/v1/repos/…`). |

## Event themes

| Variable | Req | Default | Notes |
|---|---|---|---|
| `THEME_SHELF_URL` | – | | The **theme shelf** Orbit takes **event themes** from: a day's or a few days' look (a premiere, a launch) made without a new version of Orbit (see Owner → Branding → Event themes in the [user guide](USER-GUIDE.md#branding)). E.g. `http://theme-shelf:8080` on the same Docker network. Orbit asks it every 2 minutes (backing off to 15 while it doesn't answer, with one warning in the log), checks every pack again and keeps them, so a shelf that's down changes nothing. Empty: off — nothing is asked and nothing shows. |
| `THEME_SHELF_TOKEN` | – | ✓ | The app's key, made on the shelf's page (Keys → New key): it decides which packs this app gets (a secret: through `SECRETS_BACKEND` like the others). Since shelf v0.2.0 every app needs one (the dev shelf's `SHELF_DEV_OPEN` aside). |
| `EVENT_THEMES_DIR` | – | `<data>/event-themes` | Where the packs are kept: next to the database with SQLite, else `/data/event-themes`. |

## Secrets backends (file and vault)

Both ways stay supported: an env file is the default and needs nothing else;
a file or Vault keeps the secrets out of it.
What goes through the backend: `JWT_SECRET`, `ORBIT_MASTER_KEY`, `DB_URL`,
`ADMIN_PASSWORD`, `UPLOAD_S3_ACCESS_KEY`, `UPLOAD_S3_SECRET_KEY`,
`BACKUP_S3_ACCESS_KEY`, `BACKUP_S3_SECRET_KEY`, `METRICS_TOKEN` and
`THEME_SHELF_TOKEN`.

**`SECRETS_BACKEND=env`** (default): the secrets are plain environment
variables.

**`SECRETS_BACKEND=file`**: for Docker or Kubernetes secrets. For each secret
Orbit reads the file named by `<KEY>_FILE`, trimming white space, and falls
back to the plain variable when `<KEY>_FILE` is unset. A `_FILE` that can't be
read stops start-up.

| Variable | Notes |
|---|---|
| `JWT_SECRET_FILE` | File holding `JWT_SECRET`. |
| `ORBIT_MASTER_KEY_FILE` | File holding `ORBIT_MASTER_KEY`, e.g. `/run/secrets/master_key`. |
| `DB_URL_FILE` | File holding `DB_URL`. |
| `ADMIN_PASSWORD_FILE` | File holding `ADMIN_PASSWORD`. |
| `BACKUP_S3_ACCESS_KEY_FILE`, `BACKUP_S3_SECRET_KEY_FILE` | Files holding the S3 keys for backups. |
| `UPLOAD_S3_ACCESS_KEY_FILE`, `UPLOAD_S3_SECRET_KEY_FILE` | Files holding the S3 keys for uploads. |
| `METRICS_TOKEN_FILE`, `THEME_SHELF_TOKEN_FILE` | Files holding those tokens. |

`<KEY>_FILE` is ignored unless `SECRETS_BACKEND=file`.

**`SECRETS_BACKEND=vault`**: HashiCorp Vault, KV version 2. Orbit logs in,
reads one secret once at start-up, and stops if Vault fails. Inside that
secret, use the same key names (the list above) with string values. Rotating
one in Vault takes effect at the next restart. A key missing from Vault falls back to
the environment variable of the same name.

| Variable | Req | Default | Notes |
|---|---|---|---|
| `VAULT_ADDR` | **if vault** | | Vault address, e.g. `https://vault.example.org:8200`. |
| `VAULT_KV_MOUNT` | – | `secret` | Mount of the KV v2 engine. |
| `VAULT_KV_PATH` | **if vault** | | Path of the secret inside the mount, e.g. `orbit`. |
| `VAULT_TOKEN` | one of these | | Vault token. Used first when set. |
| `VAULT_ROLE_ID` | one of these | | AppRole role id, used when `VAULT_TOKEN` is empty. |
| `VAULT_SECRET_ID` | with `VAULT_ROLE_ID` | | AppRole secret id. |

**OpenBao** (the open-source fork of Vault) works through the same source:
`SECRETS_BACKEND=vault`, `VAULT_ADDR` its address, a KV v2 engine, token or
AppRole as above (tested with OpenBao 2.7.2).

**`SECRETS_BACKEND=infisical`**: [Infisical](https://infisical.com), its
cloud or one of your own. Orbit signs in as a *machine identity* with
Universal Auth (its client ID and secret) — or with an access token of one
— reads one project's environment, at one folder, once at start-up, and
stops if Infisical fails (saying why). The keys are the same names as
above; secrets imported into that folder count too (the folder's own win).
A key missing there falls back to the environment variable of the same
name. Give the identity read access (*Viewer*) to the project only.

| Variable | Req | Default | Notes |
|---|---|---|---|
| `INFISICAL_URL` | – | `https://app.infisical.com` | Your Infisical's address if you run your own (`https://eu.infisical.com` for its EU cloud). |
| `INFISICAL_PROJECT_ID` | **if infisical** | | The project's id (Project settings → Project ID). |
| `INFISICAL_ENVIRONMENT` | – | `prod` | The environment's slug (`dev`, `staging`, `prod`…). |
| `INFISICAL_SECRET_PATH` | – | `/` | The folder, e.g. `/orbit`. |
| `INFISICAL_CLIENT_ID` | one of these | | The machine identity's Universal Auth client ID. |
| `INFISICAL_CLIENT_SECRET` | with the ID | | Its client secret. |
| `INFISICAL_TOKEN` | one of these | | An access token of a machine identity, used instead when set. |

Each of the last three may come from a file instead: `INFISICAL_CLIENT_ID_FILE`,
`INFISICAL_CLIENT_SECRET_FILE`, `INFISICAL_TOKEN_FILE` (a Docker or Kubernetes
secret) — whatever `SECRETS_BACKEND` is.

> **Using file, vault or infisical with compose.** `compose.yml` insists on
> `JWT_SECRET` and `ORBIT_MASTER_KEY` in `.env` (`${VAR:?}`). To keep them out of
> `.env`, remove those two lines from the `environment:` block of your copy.

## Dev only

| Variable | Used by | Notes |
|---|---|---|
| `CORS_ORIGINS` | API | `http://localhost:5180,http://localhost:5173` in `compose.dev.yml` (the second is Vite seen from inside its container, for screenshots and E2E). |
| `VITE_PROXY_TARGET` | Vite dev server | Where `/api` is proxied (`http://orbit-dev:8080` in the dev container; default `http://localhost:8080`). |
| `VITE_POLL` | Vite dev server | Any value makes Vite poll for file changes (Docker Desktop bind mounts). |

The dev compose file also sets throwaway secrets and `ADMIN_PASSWORD=admin` on
purpose. Never reuse them.

## Backups

| Variable | Req | Default | Notes |
|---|---|---|---|
| `BACKUP_S3_ACCESS_KEY`, `BACKUP_S3_SECRET_KEY` | for S3 | – | The keys for automatic backups to S3 (Owner → Backups). Read through `SECRETS_BACKEND` (env, file or vault), never stored on the page. |
| `BACKUP_PASSPHRASE` / `BACKUP_PASSPHRASE_FILE` | for restore | – | Only for `orbit restore-backup` of a passphrase archive (Owner → Backups asks for it instead). |
| `TMPDIR` | – | `/tmp`; the compose files: `/data/tmp` | Where temporary files go (a backup being made or restored). The compose files run Orbit with a read-only root filesystem, so they point it into the data volume; Orbit makes the folder. |

For backups to a directory, mount a volume where the page says (e.g.
`./backups:/backups`), writable by the image's user (65532).

## Commands in the binary

| Command | What it does |
|---|---|
| `orbit` | Starts the server. |
| `orbit healthcheck` | Calls `http://127.0.0.1:<port of HTTP_ADDR>/api/v1/healthz` (`https://` when `TLS_CERT_FILE` and `TLS_KEY_FILE` are set; the loopback certificate isn't checked) and exits `0` on `200`, else `1`. The image's `HEALTHCHECK` uses it (distroless has no shell or curl). |
| `orbit restore-backup <archive> [--force]` | Writes the database inside an encrypted backup to `DB_URL`, **with Orbit stopped**, then exits (a backup of this same install can also be restored from Owner → Backups, with Orbit running). A master-key archive opens with `ORBIT_MASTER_KEY`; a passphrase archive with `BACKUP_PASSPHRASE` (or `BACKUP_PASSPHRASE_FILE`). An existing database is refused unless `--force`, and is then kept as `<DB_URL>.before-restore-<time>`. With compose: `docker compose stop orbit`, `docker compose run --rm -v ./backup.json:/restore.json:ro orbit restore-backup /restore.json --force`, `docker compose start orbit`. |
| `orbit copy-db <sqlite\|postgres> <address> [--force]` | Copies the database Orbit is set up with (`DB_DRIVER`, `DB_URL`) into another — SQLite into PostgreSQL or back — **with Orbit stopped**, then exits; then point `DB_DRIVER` / `DB_URL` at the copy. A target holding an Orbit is refused unless `--force`. See [Database](#database). |
| `orbit move-files <db\|dir\|s3> [--clean]` | Copies every file's bytes from where they're kept now (as recorded) to another store, **with Orbit stopped**, checking each against its SHA-256, and records the new one; then set `UPLOAD_STORE` to it. `--clean` removes the old copies. See [Uploads](#uploads). |


## Settings on the page (not environment)

These live in the database (`settings` table, per-user preferences apart) and
take effect at once, without a restart. Every change is written to the audit
log. **Owner** means the one instance owner; a role can't grant it. Where
"step-up" is marked, the owner must re-enter a password or passkey first when
the `step_up_auth` feature flag is on.

| Setting | Where on the page | Who can change it | Default |
|---|---|---|---|
| **Security policy**: `otp_enforced` (every local user needs two-factor), `hide_local_login` (hide the password form when SSO is on; `/login?local=1` still shows it), `passwordless_enabled` (the "Sign in with a passkey" button), `auto_sso` (start SSO right away on the sign-in page; needs SSO on) | Owner → Security | Owner (step-up) | off, off, **on**, off |
| **Sign-in providers** (one login button each): Google, OpenID Connect or SAML 2.0 — each on/off, a name and id, issuer or SAML metadata (URL or pasted), client id and secret (stored sealed, never shown again), redirect URL, extra scopes, allowed email domains, groups claim (or attribute), role claim, default role for new users, whether the identity provider may grant admin. The single provider from before is the first (id `default`) | Owner → SSO | Owner (step-up) | none; default role `none` |
| **Provisioning (SCIM)**: on/off, the role of a new account, its token (made here, shown once, kept as a hash); the base URL is `<PUBLIC_URL>/scim/v2` | Owner → SSO → Provisioning | Owner (step-up) | off |
| **Groups**: name, description, roles; people (made here, or kept by the identity provider) | Admin → Groups | `users.manage` (a group with an admin role: the owner only) | none |
| **Feature flags**: `sessions` (users see and end their sessions), `impersonation`, `step_up_auth`, `calendar_subscriptions` (workspaces subscribe to ICS calendars), `calendar_feeds` (users publish private ICS feeds), `git_integration` (GitHub, Gitea and Forgejo accounts, linked lists and issues), `caldav_sync` (two-way sync of workspace calendars with CalDAV calendars), `workspace_invites` (owners make invite links; people join through them, making an account if needed), `personal_channels` (each person adds their own Discord / Slack / Teams / Telegram / ntfy / Gotify channel), `guest_links` (pages open to anyone with their link), `public_forms` (a database's form open to anyone with its link), `public_sites` (pages published as a website), `connected_apps` (each person's other apps: cards on Home, notifications in the bell) | Owner → Feature flags | Owner (step-up) | off, off, off, **on**, off, off, off, **on**, off, **on**, off, off, off. Before 0.16 all but the first three were on: an Orbit from then keeps the flags it had |
| **Security alerts**: which events alert (impersonation, owner transfer, admin role granted, security/SSO config changed, session token reuse), which channels, which email | Owner → Security alerts | Owner | all off |
| **Owner transfer** | Owner → Danger zone | Owner (step-up) | the first admin |
| **Branding**: app name, accent colour, logo, favicon, show name, show logo, sign-in message | Owner → Branding | Owner, or a role with `settings.branding` | "Orbit" |
| **Developer themes**: `developer_themes_enabled`, `developer_theme` (`blue`, `gold`, `red`, `ink`, `green`; anything else is stored as `blue`), per asset `asset_source_logo` / `_wordmark` / `_favicon` (`theme` or `keep`), and `developer_themes_personal` (each person may pick their own) | Owner → Branding | Owner, or a role with `settings.branding` | off; `blue`; `theme`; off |
| Per user: **developer theme** (as the instance, none, or one of the five) — when the owner allows it | Settings → Appearance | the user | as the instance |
| **Notification channels**: email, Discord, Telegram, ntfy, Gotify, Microsoft Teams, Slack, signed webhook (stored sealed) | Owner → Notifications | Owner, or a role with `settings.notifications` | none |
| **Automatic backups**: on / off, every N hours, keep N, a directory or an S3 bucket (prefix, endpoint, region) | Owner → Backups | Owner (step-up) | off |
| Per user: **require two-factor**, unlock, reset password or two-factor | Admin → Users | `users.manage` | off |
| Per user: theme, personal accent, time zone (for reminders), week start, time format, language (kept in the browser; the server keeps the last one for push and channel messages) | Settings | the user | automatic; device zone; by language |
| Per user: **notifications** — per kind (reminders, assigned, workspaces, activity, summary) to devices (Web Push) and/or channels; which channels; the daily summary and its time; push devices | Settings → Notifications | the user | about you → devices; activity → bell only; summary off |
| Per user and workspace: **mute activity** | the workspace's `⋯` | the user | off |
| Per user: **calendar feeds** | Settings → Calendar feeds | the user | none |
| Per user: **git accounts** (server and token) | Settings → Git | the user | none |
| Per workspace: name, icon, colour, modules and their order, members and their roles, archived | the workspace's settings (`⋯`) | the workspace's owners | from the template |

The owner and delegated roles are explained in [SECURITY.md](SECURITY.md#authorization).

## See also

- [SECURITY.md](SECURITY.md): what these settings protect, and the operator checklist.
- [reverse-proxies.md](reverse-proxies.md): TLS, `TRUSTED_PROXIES`, cookies and live updates behind nginx, HAProxy, Caddy or Traefik.
- [SSO-entra.md](SSO-entra.md), [SSO-authentik.md](SSO-authentik.md): filling in Owner → SSO.
- [TROUBLESHOOTING.md](TROUBLESHOOTING.md): start-up errors such as a short secret.
- [ARCHITECTURE.md](ARCHITECTURE.md), [API.md](API.md).

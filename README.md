# Orbit

A self-hosted planner for every part of your life. Make a **workspace** for
school, work, home, a shared household — each with only the **modules** it
needs — and keep everything in one place, in a calm, clean interface you
can make your own: light or dark, your accent colour, liquid glass, holiday
and season themes.

![Orbit's Today page: overdue and today's tasks across workspaces, the day's events, an exam countdown and quick notes](docs/images/today-light.png)

- **Today** — what's late, due and coming up across every workspace, with
  each shared workspace's activity ("Ana completed 3 tasks").
- **Pages** — documents in Markdown, edited visually or as source (with VS
  Code's keys: several cursors, moving lines, find and replace): headings,
  checklists, tables, callouts, code, images; pages inside pages,
  favourites, a trash, templates, @-mentions and backlinks, databases
  (tables and boards of pages with properties); export as
  Markdown or PDF, import Markdown, Notion and Apple Notes. Sums work in
  them (`120 + 35 =`).
- **Tasks** — Reminders-style lists with due dates and times, repeats,
  priorities, tags, sub-tasks, several people, notes in Markdown, files,
  comments with @mentions, smart lists (and your own, saved from a filter),
  short ids like `WEB-12` (and `/t/WEB-12` links), and a history of each
  change, from what it was to what it became. Quick add understands "Essay
  tomorrow 14:30 !! #maths" and "Bins every other Tuesday"; keyboard
  shortcuts move, finish, prioritise and assign tasks (**?** lists them).
- **Board, Timeline, Charts** — Tasks' other views, a switch away (each
  list opens as you last showed it): the same tasks as kanban columns (drag
  them into order, archive the ones you're done with; with sprints, a board
  shows the current one, the backlog or everything), as bars on a Gantt chart (with dependencies: move one and what waits on it moves
  too), and as charts (a workload view; each downloads as PNG or CSV).
- **Calendar** — month, week and day (drag to move and resize); events with
  repeats, reminders and their own time zone; public holidays; tasks on
  their dates; subscribed calendars; a private feed for Apple, Google or
  Outlook; and **two-way sync** with iCloud, Nextcloud or any CalDAV server.
- **Notes** — sticky notes and checklists, with colours, pins, sums,
  reminders, files and a drawing; your own **Quick Notes** and **Quick Draw**
  sketches from anywhere, and things shared from your phone land there.
- **Whiteboards** — hand-drawn sketches and diagrams (Excalidraw).
- **Sheets** — spreadsheets with Excel's formulas (English or Portuguese
  names), ranges, other tabs, lookups, fill handle, copy-paste with Excel,
  rows and columns that move the references; `.xlsx` and `.csv` in and out;
  shown in a page by its link.
- **School** — courses with their weekly timetable on the calendar, exams
  with a countdown, grades with weighted averages and what you need to pass.
- **Habits, Focus timer, Goals, Journal, Bookmarks** — streaks and a year
  grid; Pomodoro sessions logged on tasks; goals with progress from their
  tasks; a private page a day with a mood and "on this day"; links with a
  preview, tags and read later.
- **Git** — lists that are a GitHub, GitLab, Gitea or Forgejo repository's issues,
  kept in step both ways (comments, labels, milestones, project boards,
  webhooks for instant updates; new issues and assignments notify you);
  each person acts with their own account.
- **Connected apps** — your other apps on Orbit: their cards on a page of
  your own (and on Today), kept current, their notifications in your bell. Any app can integrate through two
  small formats ([Integrating with Orbit](docs/INTEGRATIONS.md)).
- **Search** — full text across everything you can see (⌘K).
- **Notifications** — a bell, push to your devices, and email, ntfy,
  Telegram, Discord, Slack, Teams or Gotify; a daily summary; snooze; quiet
  hours.
- **Shared workspaces** — invite people (or send an invite link) as owner,
  editor or viewer; changes appear live for everyone. A workspace is
  private to its members: instance admins manage accounts, not your
  planner. Move a whole workspace to another Orbit (export / import).
- **Accounts** — passwords with two-factor (authenticator app or passkey),
  passkeys, single sign-on with several providers at once (Google, any
  OpenID Connect provider, SAML 2.0 — kept to your email domains if you
  like), accounts and groups provisioned by Okta or Entra (SCIM), groups
  that carry roles and workspaces, sign in with Gitea, GitHub or GitLab for
  the git integration, API tokens (optionally read-only, or limited to some
  workspaces), a tamper-evident
  audit log (what an admin did as someone, said plainly), encrypted
  backups.
- **Locked notes and pages** — a note or a page kept to you, encrypted in
  your browser with your own PIN: not even an admin can read it.
- **An assistant** — built in (Claude, Gemini, an OpenAI-style service
  or your Ollama), answering from your own Orbit and making changes you approve;
  and an MCP server, so Claude, ChatGPT or Cursor work in Orbit as you.
- **Anywhere** — light and dark, developer themes, English and Portuguese,
  and installable on a phone (Add to Home Screen) with a bottom tab bar and
  the share sheet.

Each workspace turns on only the **modules** it needs (Workspace settings →
Modules).

## What's where

| Path | What |
|---|---|
| [api/](api/) | The backend (Go, Gin, GORM + SQLite or PostgreSQL); API reference at `/api/docs`, see [docs/API.md](docs/API.md) |
| [web/](web/) | The app (Vue 3, Vite, Tailwind, TipTap) |
| [docs/](docs/) | Guides and blueprints (see [Documentation](#documentation)) |
| [deploy/](deploy/) | Monitoring: Prometheus + Grafana, a dashboard and alert rules |

## Quick start

```sh
cp .env.example .env        # set JWT_SECRET and ORBIT_MASTER_KEY (openssl rand -hex 32 each)
docker compose up -d        # on http://localhost:8080
```

> **Back up `ORBIT_MASTER_KEY`.** It seals two-factor secrets, the SSO client
> secret and subscribed calendar addresses. Lose it and those can't be read.

**First sign-in.** On an empty database Orbit creates the admin account
`ADMIN_USER` (default `admin`), who is also the instance **owner**:

- with `ADMIN_PASSWORD` set, sign in with it;
- without it, a temporary password is printed once in the log:

  ```sh
  docker compose logs orbit | grep "First sign-in"
  ```

Either way you choose your own password at the first sign-in. Then **New
workspace** (the `+` next to Workspaces), pick a template, choose its modules.

**More people.** Admin → Users → New user. New accounts get the `member` role
(they can create workspaces); `none` accounts only see workspaces they're
invited to. Invite someone to a workspace from its settings (`⋯` → Members).

## Deployment

One container and one volume (`/data`). Put it behind your reverse proxy with
TLS (or set `TLS_CERT_FILE` / `TLS_KEY_FILE`), and set:

- `PUBLIC_URL` — the address people use, for calendar-feed links;
- `WEBAUTHN_RP_ID` / `WEBAUTHN_RP_ORIGINS` — the host name, for passkeys;
- `TRUSTED_PROXIES` — your reverse proxy, so rate limits and the audit log
  see real client addresses.

`compose-build.yml` builds from source instead of pulling. Backups:
Owner → Backups (download now, or automatic to a directory or S3). Every
variable: [docs/CONFIGURATION.md](docs/CONFIGURATION.md).

## Development

Nothing but Docker on the host.

```sh
make dev                    # API with live reload + the app with Vite → http://localhost:5180 (admin / admin)
make dev-logs               # follow it; make dev-down stops it
make test vet lint          # Go tests, vet, golangci-lint
make web-check              # the page: lint, types, tests, build
make e2e                    # Playwright on a fresh image, as CI
make swag                   # regenerate the OpenAPI description after changing handlers
```

| Target | Does |
|---|---|
| `make dev` / `dev-logs` / `dev-down` | the dev stack (`compose.dev.yml`, in the background): API on :8090, app on :5180 |
| `make test` / `vet` / `lint` / `vuln` | Go checks, in a pinned container |
| `make web-check` | the page's lint, types, tests and build in one go (or `web-test` / `web-typecheck` / `web-lint` / `web-build`) |
| `make check` | what CI's Test workflow runs (minus lint) |
| `make e2e` | the browser tests on a fresh image, as the E2E workflow (`E2E_SPEC=e2e/smoke.spec.ts` for one file) |
| `make image` / `up-build` | build the image locally / build and run it |
| `make up` / `down` / `logs` | the production stack (`compose.yml`) |
| `make set-version VERSION=x.y.z` | bump every version marker |

## Security

Workspace content is visible only to its members — the API answers 404 to
anyone else, admins included. Secrets at rest are sealed with AES-256-GCM
under `ORBIT_MASTER_KEY`; calendar addresses are fetched through an
SSRF-guarded client. Details: [docs/SECURITY.md](docs/SECURITY.md).

## Documentation

| Doc | For |
|---|---|
| [USER-GUIDE.md](docs/USER-GUIDE.md) | Using Orbit: every module, notifications, sharing, settings |
| [CONFIGURATION.md](docs/CONFIGURATION.md) | Every environment variable |
| [SECURITY.md](docs/SECURITY.md) | Threat model, what's protected and how |
| [API.md](docs/API.md) | Scripting Orbit with API tokens |
| [SSO-entra.md](docs/SSO-entra.md), [SSO-authentik.md](docs/SSO-authentik.md) | Single sign-on |
| [LOGGING.md](docs/LOGGING.md) | What the log holds, and sending it to Loki or Elasticsearch |
| [TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md) | Symptoms and fixes |
| [ARCHITECTURE.md](docs/ARCHITECTURE.md) | How it's built and why |
| [RELEASING.md](docs/RELEASING.md) | Cutting a release |
| [ROADMAP.md](docs/ROADMAP.md) | What could come next |
| [BLUEPRINT-FIT.md](docs/BLUEPRINT-FIT.md) | How the blueprints apply here |
| [AUTH-BLUEPRINT.md](docs/AUTH-BLUEPRINT.md) | The auth blueprint Orbit follows |

## License

Apache-2.0 — see [LICENSE](LICENSE).

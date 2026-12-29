# Changelog

All notable changes to Orbit. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [SemVer](https://semver.org/). Fill `[Unreleased]` as changes
merge, not at release time.

## [Unreleased]

## [0.18.2] - 2026-12-29

### Changed

- **Updated libraries:** the page editor (Tiptap 3.35.2), the router and
  translations (vue-router 5.7.1, vue-i18n 11.5.0), the icons, the code
  editor, the Markdown reader (marked 18.4.1), the zip library (fflate 0.8.4),
  the API reference page (Scalar 1.88), and the build and test tools (Vite
  8.4.2, Playwright 1.66, golangci-lint 2.16, govulncheck 1.11, air 1.67.6).

## [0.18.1] - 2026-12-25

### Changed

- **Updated libraries:** Vue, its router and translations, the icons, the
  Markdown reader and its sanitiser (marked 18.4, DOMPurify 3.5.1), the PDF
  export (pdfmake 0.3.16), the API reference page (Scalar 1.87) and the Go
  modules: the assistant's Anthropic SDK 2.18, OpenID Connect and the token
  libraries (golang-jwt 5.4, go-jose 4.1.8).

## [0.18.0] - 2026-12-16

### Added

- **Board: drag a column by its header** to move it (a long press on touch
  screens; **⇧←** / **⇧→** with the keyboard on the header), instead of Move
  left / Move right in its menu.
- **Board: archive a column**, like last year's done: it leaves the board and
  the list with its cards in it. **Archived**, above the board, shows it when
  you need it; **Restore column** brings it back where it was.

### Fixed

- **Edit list** forgot the columns' limits when saved.
- **Deleting a done column** said its cards would go to an open column; they go
  to the other done one, and now it says so.

## [0.17.3] - 2026-12-16

### Fixed

- **"Verify integrity" on PostgreSQL** (Admin → Audit log) said the first entry
  was altered when nothing was: PostgreSQL keeps times a little less finely
  than Orbit hashed them. Entries already in the log verify again too, and one
  that really was changed is still found.

## [0.17.2] - 2026-12-16

### Changed

- **Updated libraries:** the page editor (Tiptap 3.35.1), the Markdown source
  editor, the icons and the interface components.
- **Built with Node 26.15.0**, a security release (the image itself has no Node).

### Fixed

- **"Sign in with a passkey" pressed right after the page opened** could
  cancel itself: the username field's own passkey offer, still loading, came
  back and ended it.

## [0.17.1] - 2026-12-13

### Changed

- **A season or holiday theme brings its colour to the buttons and links**
  (and the keyboard's highlight): Autumn's amber, Halloween's orange,
  Winter's ice blue… instead of Orbit's blue under them. A developer theme's
  colour and your own accent still come first; an event theme's over all.
  The label on a button turns dark where the colour is light.

### Fixed

- **The keyboard's card highlight with the glass on a season's landscape**
  (Autumn and the others, with liquid glass): the glass painted over the
  card's ring and tint, so the card in hand didn't show. It's now an outline
  and a layer of its own, whatever the theme.

## [0.17.0] - 2026-12-13

### Added

- **The audit copy to syslog over TLS** (`SYSLOG_ADDR=tls://host`, port 6514,
  RFC 5425): encrypted, the log server's certificate checked
  (`SYSLOG_CA_FILE`, else the system's CAs), a client certificate when the
  server asks (`SYSLOG_CERT_FILE` / `SYSLOG_KEY_FILE`). Plain TCP too
  (`tcp://`). Over TCP and TLS a dropped connection is dialled again, so a log
  server's restart loses nothing; a server that refuses the certificate stops
  the start instead of swallowing every entry. UDP and the local socket work
  as before; the start notes an address in clear.

### Fixed

- **Settings, Admin and Owner's side list:** a group with one item keeps its
  heading when the item's name differs (Admin's System group lost it for
  someone who isn't the owner).
- **⌘K opens the task you pick**, in every view: a list last shown as a Board
  or a Timeline opened without the task's panel (the Board and the Timeline
  didn't read `?task=`, so `/t/KEY-N` links, Courses, a page's backlinks and
  a file's task did the same). On the task's own list it now opens right there.
- **The task you're on from the keyboard is plain to see:** an accent ring and
  tint on the card, or the whole row in Tasks (the row's focus was on its
  small checkbox); going up or down, it stops clear of the event banner or
  the top bar instead of under it.

## [0.16.1] - 2026-12-11

### Added

- **Going from task to task with the keyboard** (Board and Tasks): **J / K**
  (or **↓ / ↑** on a card) the next and previous task, **H / L** (or
  **← / →**) the column on either side — in Tasks, the next section. With a
  task open, they open the next one in its place; closing it puts the focus
  back on its card. In the **?** sheet with the rest.

## [0.16.0] - 2026-12-11

### Added

- **Short task ids, like `WEB-12`**: each workspace has a task key (its
  name's initials at first; the owner changes it in Workspace settings)
  and numbers its tasks in order — a task keeps its number when it moves
  list, and a number never comes back. On each card and at the top of the
  task's details (a click copies a `/t/WEB-12` link that opens it); ⌘K and
  search find it; the API, MCP and the assistant take it for a task. Tasks
  already there are numbered oldest first when you upgrade.
- **A task's history says what it was**: *Priority: low → high*, the old
  and new name, date, start, estimate, status and list; the tags added and
  taken off; sprint and parent changes; and on the parent, its sub-tasks
  added, done and reopened. A notes edit has **show the change**, the old
  and new text line by line.
- **Keyboard shortcuts on the Board and in Tasks**: **N** new task, **O**
  open or close it, **⇧← ⇧→** move it a column, **X** done, **0–3**
  priority, **I** assign to me, **R** rename. Each is a ⌘K command too, with
  its key; **?** lists every shortcut and turns the single keys off. Nothing
  while typing or on a phone; screen readers hear what a key did.

### Changed

- **A new Orbit starts lean**: calendar feeds, two-way calendar sync, Git,
  personal notification channels, public forms, websites and connected apps
  start off, for the owner to turn on (Owner → Feature flags). An Orbit
  that ran an earlier version keeps the flags it had, so upgrading turns
  nothing off.
- **Workspace templates start smaller**: none turns Files on (it's one switch
  away), and Blank starts with Overview, Tasks and Notes.
- **Quick Draw and My files sit under More** in the sidebar, below Quick
  Notes; Orbit remembers whether you keep it open.
- **Settings in groups, one on screen at a time**: Personal, Notifications,
  Connections, Security and For developers, so security no longer sits
  beside appearance. On a phone, a row of the groups at the top.
- **Admin and Owner look like Settings**: their pages in a list on the left
  (a row at the top on narrower screens) instead of tabs on top.
- **Owner's settings by topic**: the one long Owner page is now Feature
  flags, Security alerts, Assistant, Integrations (Google Calendar, draw.io,
  Web tabs), Backups and Danger zone, beside Branding, Security, SSO and
  Notifications.

### Fixed

- The user guide no longer calls habits, the journal, goals, courses,
  grades, bookmarks and the focus timer "Coming soon": they all shipped.

## [0.15.1] - 2026-12-10

### Security

- **Over HTTPS only the `__Secure-` cookie names are read**: the
  plain `orbit_refresh` / `orbit_csrf` were still accepted so sessions from
  before 0.15.0 carried on. A session that hasn't been used since then signs
  in again once.

### Changed

- **Node 26** builds the page (was 24), and the dependencies are up to date:
  among them the passkey library (SimpleWebAuthn 14), VueUse 15, Vue, Vite,
  Tiptap and the Go modules.
- **The assistant's AI libraries on matching versions**: a security pin had
  held one of them a major version behind the others.

## [0.15.0] - 2026-12-10

### Security

- **Cookies carry the `__Secure-` prefix over HTTPS** (`__Secure-orbit_refresh`,
  `__Secure-orbit_csrf` and the sign-in ones), so one planted over plain HTTP
  or by a sibling subdomain can't pass for them. Signed-in sessions carry on
  and move over on their next refresh.
- **`Cross-Origin-Resource-Policy`** on every answer: the API's for this
  origin only, the page's for this site, a published website's files for
  anyone.
- **Images carry an SBOM and provenance, and are signed**: keyless on
  GitHub; on Gitea with the key whose public half is `cosign.pub` in the
  repo (docs/RELEASING.md → Signed images).

### Added

- **Automatic backups are test-restored**: each is read back from its
  directory or bucket, opened with the key, checked and migrated on the
  side. The Backups card says "Restore tested"; one that fails the test
  counts as a failed backup.

### Changed

- **The API description is OpenAPI 3.1** (`/api/v1/openapi.json`, `/api/docs`),
  was Swagger 2.0. Eight endpoints gained the responses or path parameters
  they lacked.
- **Database changes are numbered migrations**, each done once and recorded
  in `schema_migrations`. A database a newer Orbit has migrated is refused
  by an older one instead of being changed back.
- **Vue Router 5.**

## [0.14.2] - 2026-12-09

### Security

- **SSO sign-ins are tied to the browser that started them** (login CSRF).
  Before, a sign-in begun in one browser could be finished in another, so
  someone could sign a person in to the attacker's own account. OpenID
  Connect checks a `SameSite=Lax` cookie on the callback; SAML, over HTTPS, a
  `SameSite=None` one on its reply URL. A refused one says "This sign-in was
  started in another browser".

## [0.14.1] - 2026-12-09

### Changed

- **Docs: `GIN_MODE` and the logs.** `GIN_MODE` only sets the log defaults;
  `LOG_LEVEL` and `LOG_FORMAT` win (the docs said `debug` logs every SQL
  statement). In docs/CONFIGURATION.md, `GIT_SERVERS`, `AI_SERVERS` and
  `APP_SERVERS` are under "Other servers Orbit may reach", and the shelf's
  settings under their own "Event themes", in `.env.example`'s order.

### Fixed

- **A new event theme shows without a refresh.** When the live connection
  was down as the packs changed (the server restarting with new packs, a
  laptop asleep, a phone in the background), the page missed the news and
  kept its old look until a refresh. Catching up after the break now
  fetches the packs again, in the app and on Owner → Branding → Event themes.

### Security

- **Go 1.27.5 and `golang.org/x/net` 0.64.0.** Security releases from the
  day before: CPU and memory exhaustion in `net/http`, `mime/multipart` and
  `encoding/json`, and an HTTP/2 connection through an HTTPS proxy pooled
  under the wrong host (CVE-2026-97044, -97047, -97048, -97049, -97050, -97053).
  govulncheck finds none of them called by Orbit; Harbor's scan flags them
  in the binary all the same. Taken at once, not after the usual 14 days.
  `golang.org/x/crypto` 0.60.0 comes with them.

## [0.14.0] - 2026-12-08

### Added

- **`METRICS_TOKEN`: a token for `/metrics`.** With it set, only who sends it
  (`Authorization: Bearer …`) reads the metrics; anyone else gets `401`.
  Without one nothing changes, and the start still warns. 24 characters or
  more; a secret, so `SECRETS_BACKEND` applies. `deploy/` has Prometheus' side
  ready to uncomment.
- **Theme changes move as light ↔ dark does.** A developer, holiday,
  season or event theme picked (Settings, Owner → Branding), a preview,
  "turn on for everyone", a secret word, event themes on or off, or a
  holiday or event theme starting at midnight: the new look sweeps up from
  the bottom, after its background picture has loaded (it never sweeps in
  empty). The accent colour and the background choice crossfade. With
  Animations off or reduced motion, it simply changes.
- **Event themes, without a new version.** A look for a day or a few (a
  premiere, a launch) comes as a pack from a **theme shelf**
  (`THEME_SHELF_URL`; its own small service, following a themes repo). On
  its days everyone has it, over holiday, season and developer themes:
  - one look, dark or light;
  - its colours, a picture behind the page, a crest in the sidebar and the tab, a wordmark in place of the name, a font, falling pictures, a picture behind the selected Today (darkened in a light pack, so its white name stays readable);
  - or, with `"none"` as its crest or wordmark, Orbit's mark or name hidden for its days;
  - a banner, closed for the day with ×;
  - or, with a secret word (`"secret"` in its pack; then it needs no days), for one person only: ↓↓↑↑→←→← and then the word, anywhere but a text field (no Enter: it's on a second after the last letter). It stays theirs until they turn it off in Settings → Appearance. The word never reaches a page, and a few tries a minute is the limit.

  Each person can turn event themes off (Settings → Appearance).

  Owner → Branding → **Event themes**:
  - the shelf's state, every pack with its days, and the refused ones with why;
  - a pack on today that another one wins over says so ("Not shown today");
  - **clashes**: packs on the same days where only the start date or the folder name decides, with how to fix them on the shelf;
  - **Preview for me** (the owner alone, whatever the days);
  - **Turn on for everyone**: a pack on for everyone now, whatever its days, until a last day or **Stop** (it wins over the calendar; each person's switch still applies);
  - **Secret words**: on (the default) or off for Orbit, and which packs have one (never the word);
  - **Check now**.

  Orbit asks the shelf every 2 minutes, checks every pack again, keeps them
  (a shelf that's down changes nothing) and serves their files itself.
  Without a shelf nothing is asked and nothing shows.

### Changed

- **A new Christmas theme: a cosy cabin.** Pine green and candlelight
  (light and dark), a pine garland with warm lights and red berries along
  the top of Home, real snowflakes drifting down, a wreath for the mark, a
  frosted pine tile, and a snowy pine forest with a cabin's glowing windows
  behind the page (a moonlit night in dark mode, a snowy afternoon in light;
  original drawings). Holiday themes can now carry a picture like this; with
  the glass on, it takes the landscape's place.
- **`GIN_MODE` unset now means `release`** (it meant `debug`): a binary
  started without it needs real secrets and gives `Secure` cookies. An
  unknown value stops the start. The dev stack sets `debug` itself; the
  compose files no longer set `GIN_MODE` (the default does). If you run
  Orbit by hand for development, set `GIN_MODE=debug`.
- **`COOKIE_SECURE` takes `auto`** (Secure when the request came over
  HTTPS, directly or through a proxy's `X-Forwarded-Proto`), the default
  outside release mode without TLS.
- **Passkeys follow `PUBLIC_URL`** when it is `https`: the RP ID and origin
  come from it unless `WEBAUTHN_RP_ID` / `WEBAUTHN_RP_ORIGINS` are set.
  Passkey settings that don't fit together (an origin not on the RP ID, an
  IP address as RP ID, plain http off localhost) now stop the start instead
  of leaving passkeys no browser accepts. `CORS_ORIGINS` entries must be
  origins (no `*`).
- **Logs**: `LOG_LEVEL` (`debug`, `info`, `warn`, `error`) and `LOG_FORMAT`
  (`json`, `text`); the database's lines (failed and slow statements) are
  JSON fields too; the start logs the version, and warnings for a dev
  secret in use, CORS in release mode, and `/metrics` being on without a
  `METRICS_TOKEN` (block it at your proxy). Times are ISO 8601. An error's log line
  hides a secret in the address, as the request line does. [LOGGING.md](docs/LOGGING.md)
  says how to ship them to Loki or Elasticsearch.
- **API answers are never stored** (`Cache-Control: no-store`) and carry a
  strict Content-Security-Policy; files keep their own.
- **Removing a passkey asks for your password** (or a code from your
  authenticator app), and a failed passkey second step counts toward the
  lockout, as in NTE.
- **The compose files harden the container**: a read-only root filesystem
  (`/data` and `/tmp` are written; temporary files go to `/data/tmp`), no
  new privileges, no Linux capabilities; and every container's log is kept
  to five files of 10 MB.
- The API description files are `api/docs/openapi.json` / `openapi.yaml`
  (were `swagger.*`); the served address is unchanged.
- `make`: `web-check`, `e2e` (as the E2E workflow, on a fresh image),
  `dev-down`, `dev-logs`, `logs`; `make dev` starts the dev stack in the
  background.
- `.env.example` lists every setting.
- **Go 1.27** (1.27.4, was 1.26.11) for the build, the dev stack and CI;
  golangci-lint 2.15.0, and `make lint` installs the pinned version over an
  older one in its cache.
- **TypeScript 6.0.3 and vue-tsc 3.3.11** (were 5.9.3 and 2.2.12).
  TypeScript 7 waits until typescript-eslint supports it.
- **Renovate** opens update pull requests (`renovate.json`, run on Mondays
  by `.gitea/workflows/renovate.yml`): Go modules, npm packages, images,
  actions and the pinned tools, each only once it is 14 days old, one pull
  request per group. It needs two repository secrets, `RENOVATE_TOKEN` and
  `RENOVATE_GITHUB_COM_TOKEN` (the workflow's top says which); until then it
  does nothing.

### Security

- **A saved secret stays with the server it was given for.** Changing the
  address of a notification channel (SMTP, ntfy, Gotify), an SSO provider's
  issuer, the assistant's server (the owner's or your own) or a connected
  app's card to another server kept the saved password, token or key, and the
  next message sent it there. It now has to be entered again (`400` from the
  API when it's left unchanged); the forms empty the field and say why, and
  fill it back if the change is undone. Another path on the same server keeps
  it. The assistant's key also no longer follows a change of provider.
- **The web dependencies' advisories cleared** (`npm audit --omit=dev` is
  clean again): cross-env's cross-spawn is 8.0.0 (GHSA-ghv9-86vm-4v8m, a
  command injection on Windows; through Excalidraw, never in the image),
  vue-i18n 11.4.23 (two advisories in its HTML sanitising) and DOMPurify
  3.5.0 (two `SAFE_FOR_TEMPLATES` bypasses).
- **OpenTelemetry's Go module 1.47.0** (was 1.33.0; CVE-2026-128086, in code
  Orbit doesn't call; it comes with the assistant's SDK).
- **A `Permissions-Policy` header** switches off the browser features the
  app never uses (camera, microphone, location, payment, USB, serial, HID,
  MIDI, screen capture, Topics), for the page and anything it frames.
  Passkeys, the clipboard and fullscreen keep the browser's defaults.

### Fixed

- **The assistant's key: "Remove the key", then typing a new one, kept
  neither.** The new one is now saved.

## [0.13.0] - 2026-12-02

### Added

- **Connected apps have a page of their own.** Once you connect an app,
  **Connected apps** joins Today, Calendar, Quick Notes and My files at the
  top of the sidebar (and in ⌘K): every connected app's card, side by side,
  seen only by you. **Also show its card on Today** (was *Show its card on
  Home*) now chooses whether a card is on Today as well.
- **Fold what you don't need on a connected app's card**: the whole card
  (the arrow by its name) or one section; a section all done folds by
  itself. Kept on this device, the same on Today and the Connected apps
  page. The page lists your apps on the side — **All apps**, or one app's
  card on its own (`/connected/<id>`).
- **Bigger cards**: up to 20 sections of 50 items (were 8 of 20), and an
  answer up to 512 KB (was 128 KB); a section can carry an `id` so its
  folding stays while its title changes.
- **An API token for your own data only**: **Limit this token's instance
  privileges** with none ticked now leaves no admin privilege (it meant all
  of yours, the same as not limiting it). Tokens made before keep what they
  had.
- **An API token for some workspaces only**: **Limit which workspaces it
  reaches** picks the workspaces, each **Read** or **Read and change**, and
  your own things (Today, Quick Notes, My files, connected apps…) as one
  more. Other workspaces aren't there for it (404, and left out of lists and
  search); it never reaches your password, two-factor, passkeys, devices,
  other tokens or new workspaces. Settings and Admin → API tokens show what
  each token reaches; Admin no longer calls an own-data token "full".
- **A connected app's card stays current.** An app can send
  `{"refresh": true}` to its incoming address when its card changes; Orbit
  tells your open pages and they fetch the card again (nothing goes in the
  bell; 360 an hour). Any card is also fetched again when you come back to
  Orbit's tab (at most every 30 s). See docs/INTEGRATIONS.md.

### Changed

- **The Apps module is now called Web tabs** (Owner → Owner → Web tabs for
  the allowed sites), so it isn't confused with connected apps. Only the
  names change: its address (`/w/<workspace>/apps`), its settings and
  `EMBED_SITES` stay.

### Fixed

- **Tasks: the lists column stays put** while a long list of tasks scrolls
  (it scrolled away with them).
- **A connected app's card header** keeps its icon, title and link on one
  line (they stacked: Home's title style didn't reach inside the card).

## [0.12.1] - 2026-12-01

### Fixed

- **Two settings rows fit a narrow phone (320 px).** Owner → Notifications:
  a channel's name keeps its width, its state and buttons go under it (they
  squeezed it to a sliver). Branding → Developer themes: the switch's words
  wrap beside it, the icon left out under 400 px.

## [0.12.0] - 2026-12-01

### Changed

- **Owner → SSO has the same layout as Notifications**: your sign-in
  providers on the right — what each points to, and how it did last: **Last
  sign-in**, **Failed** (and why), **No sign-in yet** or **Off** — with
  **Edit** and **×**, and Provisioning (SCIM) under them (last used, or a
  refused request); on the left, **Add a provider** with starting points
  that fill in what they can: **Authentik**, **Keycloak**, **Microsoft Entra
  ID**, **Any OpenID Connect**, **Google**, **SAML 2.0**. A provider is set
  up in its own window. Orbit keeps each provider's last sign-in and last
  failure (`last` in `GET /auth/oidc/providers`) and SCIM's (`last` in
  `GET /scim-config`).

- **Owner → Notifications has a new layout**: your channels on the right,
  each with what it sends to and how it did last — **Working**, **Failed**
  (and why) or **Not tested yet** — with **Edit** and **×**; on the left,
  **Add a channel**, with a search. A channel is set up and tested in its
  own window. The integration webhook can be tested too. Orbit keeps each
  channel's last test or delivery (`GET /notifications/status`); changing a
  channel's settings starts it over.

- **GitHub: Build & Push releases too**: with **Release it** (ticked by
  default), the run goes on to Release — the tag and the notes, same version,
  same commit — once the image is pushed; untick it to build only. Release
  still runs by itself as well.

## [0.11.0] - 2026-12-01

### Added

- **Check for updates now, and choose how often**: About (the status line
  under the sidebar) has **Check now**, when Orbit last looked, and **Check
  every** hour, 6 hours (the default), 12 hours, day or week — that one the
  owner's choice. The status and **Check now** are for the owner and a new
  privilege, **Check for updates** (`system.updates`; the `admin` role has
  it, a custom role can be given it). Everyone else now sees the
  version and *Online*, not the update status.
- **Frame your profile photo**: a photo you pick opens in a frame — drag it
  into place, zoom (slider, buttons, wheel, pinch), rotate, center — and is
  kept at once as a 256 × 256 picture (it was the whole file, as picked, of
  any size); **Remove photo** too.

### Changed

- **Tasks, Board, Timeline and Charts are one place**: a switch at the top
  shows a list as a **List**, a **Board** or a **Timeline**, with **Charts**
  beside it — like Plane. Each list opens in the view you last showed it in
  (kept on your account, `task_views` in `/me/prefs`). **Today**,
  **Scheduled** and **All** work as a board (a column per list) and a
  timeline too. Board, Timeline and Charts are no longer modules: a
  workspace that had any of them has Tasks (once, at start-up); an old
  client asking for them gets Tasks; their old addresses still open.

### Fixed

- **Settings → Appearance on a phone**: the four theme choices ran off the
  screen (now two by two under their words), and the editor rows no longer
  jump about (*Diagrams (draw.io)* had its choices on a line of their own).
- **More of Orbit fits a phone** (every screen checked at 375 and 320 px):
  the notifications panel no longer runs past the screen's edge (no popover
  is wider than the screen); a task list's buttons wrap instead of running
  off it (Sprints and Filter show just their icons under 400 px); a page's
  top bar keeps the workspace's icon instead of a squeezed name; page
  headers (My files and others) put their buttons under the title instead
  of squeezing it; the backup's *With a passphrase* switch stays inside its
  card.

## [0.10.1] - 2026-11-29

### Changed

- **A task ticked done goes sooner**: about a third of a second with
  animations (the tick shows, the row fades), 0.15 s without — it took close
  to 2 s; on Home the moment counts from the tick, not from the server's
  answer.

### Fixed

- **Un-ticking a task in Completed** takes it out of Completed at once (it
  stayed, still ticked, until the page was reloaded).

## [0.10.0] - 2026-11-29

### Added

- **Connected apps** (Settings → Connected apps): link another app to
  Orbit — its card on your Home (fetched by the server with the app's
  token; items you can tick), its notifications in your bell as "From your
  apps". Any app can integrate through two small formats, described in the
  new guide **Integrating with Orbit** (`docs/INTEGRATIONS.md`). Apps on a
  private network need `APP_SERVERS`; the owner can turn the feature off.
- **Notifications for git issues**: a new issue on a linked repository
  tells the workspace's members (a new kind, "Issues from git" — the bell
  by default), with a line in its Activity; an issue assigned to someone
  on GitHub, Gitea or GitLab tells them as "Assigned to you". Not for the
  issues a list finds when it's first linked.
- **How long a signed-in device lasts** (Owner → Security): signed out
  after 1, 7, 14, 30 or 90 days unused — **7 by default, was 30** — each
  use starting the count again; it applies to devices already signed in.

### Fixed

- **The bell after a laptop slept** kept the old unread count: the page
  now notices a live connection that died and catches up (also when you
  come back to the window); marking read no longer hides a failed save.
- **Notifications read elsewhere** no longer pop up on a device that
  slept through them (pushes wait 3 hours at most; an open Orbit closes
  the read ones).
- **Roles on a phone**: the edit and delete buttons stay top-right.

### Changed

- **Phone layouts**: Admin's Users and API tokens as cards, the Admin and
  Owner tab strips wrap instead of scrolling, the Owner page no longer runs
  past the screen's edge.

## [0.9.0] - 2026-11-29

### Added

- **GitHub project boards.** A list linked to a GitHub repository can
  mirror one of its project boards: the board's Status options are the
  columns, kept in step both ways (through GitHub's GraphQL API; the
  `project` scope — sign in with GitHub again to grant it).
- **Sprints** for a task list: a name, its first and last day, a goal; the
  Board and Tasks show a sprint, the backlog or everything (a list with a
  sprint running today opens on it); new tasks go in the sprint shown;
  closing one moves its unfinished tasks to another sprint or the backlog;
  a burndown; on a git-linked list a sprint can stand for a milestone.
- **Today's habits on Today and the workspace Home**, with a tick to mark
  one done.
- **Copy access token and Rotate token** in the user menu.

- **Restore a backup from the page** (Owner → Backups, as NTE's): a backup
  of this same Orbit replaces everything in the running server — accounts,
  settings, every workspace — after a confirmation (and step-up when it's
  on). The audit log stays as it is, with the restore in it; the search
  index is built again; everyone signs in again. A backup of another
  install still goes through `orbit restore-backup` with Orbit stopped.

### Security

- **An API token can't step up.** `POST /auth/step-up` (and its passkey
  form) now needs a signed-in session: called with an API token it handed
  back a session-less access token, outside the token's scopes and its
  revocation.
- **golang.org/x/crypto 0.59.0** (from a commit before it), clearing
  GO-2026-5932 (the unmaintained openpgp package, not used by Orbit) that
  Harbor's scanner flags.

### Fixed

- **The update check on a build after a release.** A build named by git
  describe (`0.8.0-3-gabc1234`, also with `-dirty`) counted as a
  pre-release of 0.8.0 and showed "update available"; it's ahead of it.

### Changed

- **Compose: `compose.yml`, and the container named as its service.**
  `docker-compose.yml` is now `compose.yml` (and `compose-build.yml`,
  `compose.dev.yml`, `deploy/compose.monitoring.yml`); the service is
  `orbit` with the container `orbit` (in dev `orbit-dev` and
  `orbit-web-dev`). An existing install: rename your copy to `compose.yml`,
  rename its service `api` to `orbit` (with `container_name: orbit`), then
  `docker compose up -d --remove-orphans` — the data volume keeps its name
  (`<folder>_orbit-data`), so nothing is lost. Commands that named the
  service now say `orbit` (`docker compose logs orbit`, `run --rm orbit
  restore-backup …`).
- **The audit log is a tab under Admin**, laid out as every project's
  (NTE's first): When in each person's clock, What in plain words, Who with
  how and from where, Details with what it was done to — and, for a
  settings change, which fields became what (never a secret) — and Result.
  A **Show** filter (sign-ins, failed sign-ins, accounts, impersonations,
  workspaces, apps, owner settings) sits beside the search, and the CSV
  downloads what is shown. `GET /audit` and `/audit/export` take `prefix=`.
  The old `/audit` link opens the tab.
- **The audit log on a phone**: one card per entry (When and What, then
  Who, Details and Result with their labels).
- **The Owner tab's two columns end level** (Google Calendar beside the
  Assistant and Security alerts; Diagrams and Apps side by side below).
- **The token items in the user menu** sit in a group of their own.
- **Modern web pass.** The page targets ES2024 and uses its built-ins
  (`toSorted`, `toReversed`, `findLast`, `Promise.withResolvers`,
  `structuredClone`); Admin's new-user and reset-password fields are marked
  as new passwords, so the browser doesn't fill in the admin's own; the
  sign-in fields are required; the page declares its colour scheme
  (`<meta name="color-scheme">`, kept in step with the theme).

## [0.8.0] - 2026-11-22

### Added

- **Pages in a Git repository.** Workspace settings → Publish copies the
  workspace's pages into a folder of a GitHub, GitLab or Gitea / Forgejo
  repository as Markdown files laid out like the page tree — links between
  them and their pictures made to work there — one commit per copy, only
  what changed, by hand or a few minutes after the pages change. One way;
  files it didn't write are left alone; restricted and locked pages stay
  out.
- **`orbit copy-db`**: the whole database into the other kind — SQLite into
  PostgreSQL, or back — every row as it was, the search index built there.
- **Infisical as a secrets source** (`SECRETS_BACKEND=infisical`): a
  machine identity's Universal Auth (or an access token), one project's
  environment and folder, read once at start-up. The docs now say OpenBao
  works through the Vault source.
- **Several calendars of one account in a workspace.** Beside the calendar
  that is the workspace's own Events, the sync panel adds the account's
  other calendars (Google's, or iCloud's / Nextcloud's), each a calendar of
  its own in the workspace — its name, its colour, its tick. A new event
  picks which one it goes in, and choosing another moves it there too. One
  the account may only read (Google's birthdays, a calendar shared
  read-only) only comes in, and its events can't be changed in Orbit.
- **Pictures and files in git-synced comments.** A comment's pictures on
  Gitea, GitLab or GitHub, and the files attached under a Gitea comment,
  come into the task as its files and show in the comment (they were broken
  images). A file added to a linked task goes to its issue as a comment
  with the file (on GitHub, which takes no files from apps, the comment
  names it), and that comment goes when the file does.
- **Choose what the calendar of all workspaces shows.** The arrow beside a
  workspace opens its parts — its events, each list, each subscribed
  calendar — each with its own tick: a list like *Shows* can stay in its
  workspace's calendar but out of the merged one. Which calendars you hid
  is now kept with your account, so every device shows the same (it was
  kept in each browser).
- **Instant updates from Google Calendar.** With a public `https` address
  (`PUBLIC_URL`), Orbit asks Google to tell it of every change to a synced
  calendar and syncs it at once, instead of within five minutes; the sync
  panel says so, or why not. The five-minute sync goes on as a safety net.
- **Publish a workspace as a website.** Its owners pick which pages go on it
  (each with the pages inside it) in workspace settings → Publish; anyone
  reads it without an account at `/site/<name>`, with the pages down the
  side and a search across them. Restricted and locked pages never go on
  it. Optionally a domain of its own (through the reverse proxy; there only
  the website is served), and search engines may list it (a sitemap) when
  its owners say so. The owner can turn websites off (Owner → Features).
- **A privacy policy and terms of service** at `/privacy` and `/terms`,
  linked from the sign-in page and written by the owner (Owner → Branding →
  Privacy and terms). Until then the privacy policy is Orbit's own text, in
  the reader's language. Google asks for one before people can sync their
  Google Calendar.

### Changed

- Dependencies brought up to versions at least two weeks old: Node 24 for
  building, Vite 8 and Vitest 5, Pinia 4, vue-router 5, VueUse 15, Mermaid
  12, marked 18, SimpleWebAuthn 14, ESLint 10, jsdom 31, TypeScript 5.9,
  TipTap 3.33, Vue 3.5.45 and the rest within their versions; Go: Gin 1.12,
  GORM 1.31 (+ its PostgreSQL driver 1.6), go-webauthn 0.18, the Anthropic
  SDK 2.7, go-oidc 3.21, MinIO 7.4, Prometheus 1.25, zap 1.28, OAuth2 0.38.
  One icon package (`@lucide/vue`) instead of two; the Konami card's GitHub
  logo (brand logos left Lucide) is a link icon. CI's actions, Radicale and
  govulncheck pinned to exact versions; the E2E image follows Playwright
  1.65. pdfmake stays on 0.3.11 (0.3.12 on starts a worker the page's
  security policy rightly refuses), vue-tsc on 2 (3 misreads valid
  templates).

### Fixed

- Signing in with Google or listing its calendars said only "couldn't reach
  Google" or a bare status: it now says Google's own reason (e.g. the
  Calendar API being off in the project, a permission not ticked) or the
  network's, which step failed, and logs it.
- The E2E tests on Gitea stopped at "Playwright does not support chromium
  on ubuntu26.04": they now run in Playwright's own image.

## [0.7.1] - 2026-11-19

### Fixed

- A long status name ran out of its field in a task's details, and long
  list and goal names were cut off mid-letter: they now end in "…". A test
  now checks the main screens with long names for anything that runs out.
- On a phone, the name in the top bar sits in the middle again with the
  assistant's button on.
- On an iPhone, the assistant with the keyboard up could sit too high — its
  top under the status bar, the page showing between it and the keyboard: it
  now follows the keyboard as it settles (iOS 26 reports it late), and fills
  the screen again once the keyboard is down.

## [0.7.0] - 2026-11-19

### Added

- **Apps** — a module: your other tools (a Gitea, a Grafana, a wiki) open
  inside the workspace, one tab each, full-size. Only on the sites Orbit's
  owner allows (Owner → Owner → Apps, or `EMBED_SITES`). A site that won't
  be shown inside another says so, with Open in a new tab; a tab you've
  opened stays loaded.
- **Season themes** — Owner → Branding: Spring, Summer, Autumn and Winter,
  off, automatic (the season today is in) or one always. The whole app in
  the season's colours, petals, summer light, leaves or snow drifting
  across, things hung on the overviews and a decoration on the cards. A
  holiday theme in its days shows instead.
- **Liquid glass** — Settings → Appearance, from Solid to Clear: the
  sidebar, bars, windows, popovers and menus as glass over a soft wash of
  colour. With a holiday or season theme on, a landscape of it sits behind
  the cards (cherry trees in spring, a lake and a sailboat in summer, maples
  in autumn, snowy pines in winter).
- **Animations** — Settings → Appearance (on by default): light ↔ dark
  sweeps up the window; pages rise in; ticked tasks pop; lists glide to
  their new order and dropped cards settle; the sidebar's and every view
  switch's highlight slides; Calendar's pages slide; counts tick up; bars
  fill and charts turn in; habit check-ins and streaks pop; the bell shakes
  for something new; confetti when the day's last task is done; loading
  placeholders shimmer; folders open and close smoothly. Off (or reduced
  motion on the device) keeps everything still; a theme's own effects
  follow **Theme effects**.
- **Your own holiday and season themes** — Owner → Branding: **Let each
  person choose**, one switch for holidays and one for seasons (off by
  default). Then Settings → Appearance has Holiday theme and Season theme:
  as for everyone, off, automatic or one always.
- Calendar's **Today** lights up today, also when you're already there.
- **Background** — Settings → Appearance, each person's: Plain, Glow, Dots,
  Grid or Aurora behind the page, in the accent's colours (a holiday or
  season theme lends its own), with or without liquid glass.
- **Day & night** — Settings → Appearance: light by day and dark by night,
  at times you choose (07:00 and 20:00 by default), switching by itself.
- **Impersonating has its own theme**: an amber frame round the window, a
  tinted sidebar and a bar saying whose account it is, over every other
  theme.
- **Two more developer themes**: **Royal Purple** and **Ember Orange**, each
  with its UBonito crest (seven in all).

### Changed

- **Forest Green** (developer theme) takes the updated UBonito pack's forest
  green: the wordmark in green with a light outline, as the other themes',
  and a deeper accent. All the crests come from the updated pack.

- **A new look across the app**: shadcn-vue's components (on Tailwind CSS
  4) on Orbit's own colours — switches, checkboxes, buttons, fields,
  selects, tabs, menus, grouped boxes, tables, toasts, tooltips, the command
  palette, the task sheet, the assistant and the sign-in pages. Every
  window, sheet and menu shares one look.
- Holiday themes' automatic days: Halloween 25–31 October, Santos Populares
  10–14 June, Lunar New Year three days before to four days after.
- Snow (Christmas, winter) sits on every card of the overviews.
- **Theme effects** (was Holiday effects) covers season themes too.
- The Konami card has the app's window look, the code lighting up and
  confetti.

### Security

- Go 1.26.11 (GO-2026-6859: a race in Go's HTTP server that could crash
  it) and `klauspost/compress` 1.20.2 (GO-2026-6865).
- The web app's tools and libraries updated past their advisories (Vite
  7.3.7, Vitest 4.1.12, typescript-eslint 8.72.1, Scalar 1.76.4; js-yaml,
  zod, undici, brace-expansion, minimatch, glob and others pinned to fixed
  versions). Excalidraw's unused `sass` no longer brings `picomatch`
  (no fix yet) into the app's dependencies. `npm audit --omit=dev`, govulncheck
  and Trivy on the image are clean; picomatch remains only inside Vite's
  build tooling until it's fixed.

### Fixed

- Moving a task to another list from its details (List) failed with "that
  list isn't in this workspace"; dragging it worked.
- A stroke drawn on a whiteboard or in Quick Draw while the one before it was
  still saving could be lost; it is now saved after it.
- A workspace's settings opened straight after signing in (before the
  workspaces had loaded) stayed on General and empty; they now fill in, on
  the tab asked for.
- The bell on a phone showed an old list after the app had been in the
  background (a reminder that came then wasn't there): it now catches up
  when opened, when you come back to the app and after the connection
  drops.
- An event's reminder whose minute was missed (the event made or moved
  inside its alert time, or the server restarting then) is now sent before
  the event starts, once.
- A failing background job is logged with where it failed, and no longer
  stops the server or the other reminders.
- iPhone and iPad no longer zoom in when a text field is tapped, or on a
  quick double tap (pinching still zooms).
- After **Impersonate** (and after transferring ownership) an empty error
  showed and the page didn't move: it now opens Today.
- The priority flag and task rows under a developer theme no longer show a
  box behind them.
- A page template picked on a page already open for editing together
  (another person there, or just connected) lost its text: it's now saved
  and the editing starts again from it. Templates' empty list items no
  longer upset a shared page.

## [0.6.1] - 2026-11-13

### Changed

- **One Orbit on Gitea and GitHub.** The same code and history are on both,
  released on Gitea first and then on GitHub
  (<https://github.com/joaoteixeira10/orbit>, image
  `ghcr.io/joaoteixeira10/orbit`, now the default `ORBIT_IMAGE`). Each image
  checks for updates where it was built: GitHub's images (and builds from
  source) read GitHub's releases; Gitea's read that Gitea's. `REPO_URL` still
  overrides it. If you run Orbit from your own registry, keep `ORBIT_IMAGE`
  set in your `.env`. On GitHub this is the first release since 0.5.0: it
  also brings everything in 0.6.0 below.
- The Go module is now `github.com/joaoteixeira10/orbit/api`.

## [0.6.0] - 2026-11-13

### Added

- **Gemini for the assistant** — Owner → Assistant (and Settings →
  Assistant for your own): **Gemini (Google AI Studio)** with an AI Studio
  key, no address to give.
- **SAML 2.0 sign-in** — Owner → SSO → SAML: ADFS, Okta, Entra, Shibboleth…
  from their metadata; groups and roles from attributes, as with OpenID
  Connect.
- **SCIM provisioning** — Owner → SSO → Provisioning: Okta or Microsoft
  Entra make, change and deactivate accounts and groups through `/scim/v2`
  with a token made here. It changes only what it made.
- **Several sign-in providers** — Owner → SSO lists them, each its own button
  on the login page: Google, and any OpenID Connect one (Authentik, Entra,
  Keycloak…). A provider can be kept to **email domains** (verified; for
  Google, your Workspace domain), and its **groups claim** keeps your
  directory's groups as Orbit groups, joined and left at each sign-in. The
  SSO set up before is the first provider; its people keep their accounts.
- **Groups** — Admin → Groups: sets of people that carry roles; a
  workspace's owners add a group with a role, and everyone in it is a member
  ("through Design"). Joining or leaving a group gives or takes all of it.
  Only the owner makes a group of admins.
- **Locked notes and pages** — ⋯ → Lock keeps a note's or a page's text to
  you, encrypted in your browser with your lock PIN (Settings → Locked notes
  and pages): Orbit keeps only that — not the text, its search words, a
  page's history — so nobody reads it without the PIN, not even an admin. The
  title stays; a forgotten PIN can't be reset. Needs HTTPS.
- **`BACKUP_BEFORE_MIGRATE`** (off by default) — with SQLite, on the first
  start of a new version Orbit copies the database beside itself
  (`orbit.db.before-<version>`) before changing it, to go back to if the new
  version goes wrong. Does nothing with PostgreSQL.
- **Tasks sorted by name or age** — the Group by menu also sorts each group:
  name (A–Z), newest or oldest first, or as before; remembered per browser.
- **Sub-tasks can be renamed and reordered** in a task's details: click the
  name to fix it, drag the grip to move it.
- **Assistants can do nearly everything (MCP and the built-in one)** —
  besides pages, tasks, events and notes: habits (tick a day), goals, the
  journal, bookmarks, the focus timer; workspaces' settings and members;
  pages' trash, copies, favourites, old versions and forms; task lists,
  board columns, comments, smart lists; subscribed calendars and one
  occurrence of a repeating event; notes' checklists and moves; files (read,
  renamed, deleted) and folders; sheets written (cells or rows); whiteboards
  read and given sticky notes; courses and grades; the inbox; a workspace's
  activity and tags. Not the instance's or an account's settings. The
  built-in assistant is offered a module's tools only when one of the
  person's workspaces has that module on.
- `GET /files/{id}/text`: what a file says (text, a PDF's, a document's lines).

### Changed

- **The audit log says plainly when an admin did something as someone** — a
  "via <admin>" pill beside the person's name (hover: who, and how); and
  every change made while impersonating is now in it (a task saved, a page
  edited…), not only the kinds audited anyway.
- **Developer themes wash the top of the page in their colour** — a soft
  glow from the top right of the main column.
- **Christmas theme starts on 20 December** (was 1 December) when the holiday
  theme is on Automatic; it still ends on 26 December.
- **Task notes keep one height** — the notes box in a task's details is the
  same size empty or long; longer notes fade at the bottom, scroll inside it,
  and **Show all** opens it to fit them. Less space above Schedule.

### Fixed

- **The assistant on a phone**: the message box stays above the keyboard (it
  was hidden under it on iPhone); errors show as a card.
- **The assistant with Gemini and other OpenAI-style services**: a refused key
  says so, as with Claude; a busy service (503, 429 — Gemini's free keys
  often are) is asked again twice before the assistant gives up, and what it
  said goes to the server's log; Gemini's thought signatures go back with
  its tool calls, so it no longer refuses the step after a tool.
- **The assistant in Agent mode** names what it lined up instead of linking
  it (it has no address until approved); a link a model leaves unclosed
  shows as its words, not an address full of ids.
- The lock PIN dialog opens on top of the note or page being locked, not
  behind it.
- On a phone, a board's title shows whole, its tools on a line of their own
  under it, all one height.
- Typing into a task's empty notes no longer drops out of editing after the
  first character.
- The comment box no longer draws a second focus ring inside its own.

## [0.5.0] - 2026-11-07

### Added

- **An assistant built in** — ✦ beside the inbox (or ⌘J): a chat window that
  answers questions about your own Orbit ("what's due this week?", "sum up
  this page") with Orbit's own tools, as you — it sees only what you can see
  — and shows what it looked at, its answer appearing as it's written, when
  each message was sent and how long each answer took. Ask
  mode reads only; in Agent mode it can make changes ("make a Launch list
  with tasks for…"), lined up in one card — untick what you don't want,
  approve once — and made as you, marked "via the assistant" in a page's
  history and in the audit log.
  A workspace's owners may keep the assistant out of it (it can't see it
  at all) or give it instructions for it (workspace settings → Assistant).
  📎 attaches files to a message (up to 10): the assistant reads what they
  say (text, Office and OpenDocument files, a PDF's text), and in Agent mode
  can put them in a workspace's Files or make a page of one, as it is.
  The owner may let people use their own model (Settings → Assistant: their
  Claude or OpenAI key, their Ollama; no daily limit); a server on the
  local network for that is listed in `AI_SERVERS`.
  Conversations are kept for you (open, carry on, delete). The owner sets up
  the model (Owner → Assistant): Claude with an API key, OpenAI or a server
  speaking its API, or Ollama on your own network (through its own API, with
  a context size — 16k by default — so the model reads all of Orbit's
  instructions); and a daily limit per person. A round ✦ button in the
  corner opens it; it can be expanded to the middle of the screen.

### Fixed

- A draw.io, Mermaid or Excalidraw file uploaded or dropped into Files
  becomes a diagram or whiteboard (as Import does), not a file only Orbit's
  editors could open; the assistant's "Put a file in Files" does the same.
- A quick note turned into a page keeps its drawing: a whiteboard of the
  workspace, shown on the page.
- The assistant (and MCP clients) tag pages for real: "Create a page" takes
  tags, and a YAML header a model writes at the top of a page's text becomes
  the page's tags and properties instead of a line and a heading; a first
  heading repeating the title is dropped. A Markdown file made into a page
  from the chat takes its header and its own title the same way.

## [0.4.0] - 2026-11-05

### Added

- **Holiday themes** — Christmas, Halloween, New Year's Eve, Easter, Santos
  Populares and Lunar New Year: every page and the sidebar in the holiday's
  colours (light and dark), its mark, the Today tile in its pattern, falling
  snow, bats, confetti or petals; on the overviews also lights, bunting or
  things on threads along the top and art on the cards, and a countdown by
  the greeting. The owner turns
  them on (Owner → Branding): each in its season, or one now. Everyone sees
  it; each person can turn off only the falling part (Settings → Appearance,
  or the switch in the sidebar). Never in the way: nothing takes a click,
  and with reduced motion nothing moves.

### Removed

- **Face ID / Touch ID / Windows Hello sign-in and the lock** (from 0.3.0) —
  on a phone it was a passkey under another name, so passkeys alone it
  is. A device that had it turned on keeps it as an ordinary passkey (Settings
  → Passkeys, where it can be renamed or removed).

## [0.3.0] - 2026-11-04

### Added

- **Face ID, Touch ID, Windows Hello, a fingerprint** — when the owner allows
  it (Owner → Security), each person turns on their device's own lock: Orbit
  offers it after a password or SSO sign-in, and Settings → Face ID and lock
  has the switch. Then that device signs in with it (asked at once, and a
  button of its own on the sign-in page), and can **lock Orbit** after a
  while idle until Face ID. The owner may cap the lock's wait or require it.
  Passkeys underneath, made on the device and verified.
- **Workspaces in your own order** — drag them in the sidebar, or **Move up**
  / **Move down** in a workspace's `⋯`; each person's order is their own.

### Fixed

- **A task's details in dark mode** — one dark grey for the whole sheet with
  the cards a step lighter (the fields sat on black).
- **Dark-mode touches that never applied** — board columns and lanes, cards'
  hover, git badges, notes' capture box and colours, the calendar's events on
  hover, list columns and sheets: their dark styles were lost (and leaked
  onto the page) through a selector the style compiler rewrote.

## [0.2.0] - 2026-11-04

### Added

- **Archive a list** — a finished project's list put away, its tasks kept:
  out of My Lists, Today, the board, the timeline, the calendar, feeds and
  reminders (search still finds it). **Archived lists** under My Lists holds
  them; **Restore** brings one back.
- **Quick notes coloured as an editor would** — Markdown (headings, bold,
  lists, links, ``` blocks with their code coloured), code (JSON, YAML,
  shell, SQL, Python, Go, Dockerfile, nginx… — monospaced and coloured), or
  plain text: guessed from the text as you type, shown in the note's corner,
  and changeable there. The cards show the same colours; a code note turns
  into a page as one code block.
- **A calendar for each list, in colours of your own** — in a workspace's
  calendar each list is a calendar of its own, in the list's colour (they
  were one "Tasks"), and the workspace's own events are **Events** (they
  carried its name). Every calendar's colour can be changed from the left
  pane — workspaces, Events, lists, subscribed calendars, Holidays — for you
  only; an event with a colour of its own keeps it.
- **Editors in their own look** — Settings → Appearance → Editors: Sheets,
  diagrams (draw.io) and whiteboards follow the theme, or stay light or dark
  (Sheets and draw.io light in a dark Orbit, say).
- **Tasks and bookmarks by their tags in ⌘K** — a tag finds its tasks and
  bookmarks, as it finds pages.
- **Link previews in Slack, Teams and chats** — a guest link shows its
  page's title and first words; any other Orbit link only the instance's name
  and icon, never what's behind it.
- **Documentation** — Orbit's guides in one place (user menu → Documentation,
  `/docs`, beside the API reference): user guide, configuration, reverse
  proxies, SSO with Authentik / Entra, troubleshooting, security, the API,
  what's new — built into the version you run, with a search across them.
  Assistants get them too: the MCP's `orbit_help` answers how something is
  done in Orbit from them.
- **Quick Draw full screen** — a button at the bottom right fills the
  screen with the sketch and its tools (for drawing on a tablet); Esc or the
  button again leaves.
- **Focus timer lengths of your own** — **+** beside 15, 25 and 50 adds a
  length (1–180 minutes), kept on your account for every device; the last
  one picked is picked again.
- **Bigger notes** — ⤢ in a note's toolbar and the Quick Note box opens notes
  wide, with room to write (remembered on the device).
- **Impersonation in the audit log** — its end is recorded too (returned, or
  timed out), and **Impersonations** shows only those: starts, ends and what
  was done in between.

### Changed

- **A task's details, redone** — the list it's on, the title and notes, and
  a bar saying how its date stands (*Overdue by 4 days*, *Due today*…) with
  Today / Tomorrow / Next week; then Schedule (start → due, time, repeat),
  Planning (status from the board's columns, an estimate of any length,
  priority, list, goal…), People &
  tags; **Delete** and **Start focus** at the bottom. Beside it, **Activity**:
  the comments, the changes and the files, with the box at the bottom —
  drop files on it, or its clip, to attach them.
- **Task comments beside the details** (Planner's way) on a wide window.
- **Quick Draw's eraser: Part or Whole line** — a clear choice in the toolbar
  (remembered), and Shift held swaps it while erasing; whole-line erasing
  shows a red ring. The toolbar no longer gets cut off when it's long.
- **A note turned into a page reads as written** — its lists ("- ", "* ",
  "•", "1. "), tasks ("[ ] "), headings, quotes, links and code (``` blocks,
  `inline`) become those on the page, and line breaks stay (they came out as
  escaped text before).
- **A forced password change needs a new password** — the temporary one (an
  admin's, or `ADMIN_PASSWORD`) again is refused. Only then: no password
  history.

- **Behind Cloudflare** — the reverse-proxy guide explains a proxied (orange
  cloud) record: trust Cloudflare's ranges in `TRUSTED_PROXIES` too, or the
  audit log and sign-in limits see Cloudflare's addresses, not people's;
  plus SSL mode, timeouts, the upload limit and Rocket Loader.

### Fixed

- **Task notes and comments keep their lines** — a line typed on its own
  reads on its own (they ran together in one paragraph). Long notes, while
  written in, scroll in their own box: the task's fields and buttons stay
  in reach.
- **Enter in a new page's title** sometimes left you in the title (its
  editor still loading); it now goes on into the page once it's there.
- **Impersonating showed the admin's workspaces**, not the person's (and,
  back, theirs): the sidebar and the live updates now follow whoever is
  signed in.
- **Search on SQLite kept indexing the old way after an upgrade** — its
  triggers were made once and never again, so page tags (and now task tags)
  weren't found on an instance that existed before. A new index version now
  makes them again.
- **Quick Draw's own colours were lost on reload** — they're sent with the
  sign-in again (and so are the new editor looks and calendar colours).

### Security

- The runtime image is now **distroless Debian 13** (Debian 12's had
  outdated ca-certificates and tzdata); the image scans clean (Trivy).
- **go-jose 4.1.6** (used by SSO sign-in): three denial-of-service
  advisories fixed (one high).
- **golang.org/x/net 0.62** (two HTML-parsing advisories) and
  **golang.org/x/crypto** without its unmaintained `openpgp` package.
- **KaTeX 0.18.11** (in Mermaid diagrams): a prototype-pollution advisory
  fixed. `govulncheck` and `npm audit` report nothing.

## [0.1.0] - 2026-10-31

### Security

- **Go 1.26.10** — the toolchain moves up for GO-2026-6809 (crypto/x509
  certificate checks, reached through passkey sign-in).
- **vue-i18n 11.4.14** — moves up a major version for GHSA-8rc2-428q-7ww3 and
  GHSA-83rm-6c8r-g728 (`escapeParameter`, `srcdoc`). Orbit used neither, so
  it was not reachable; `npm audit --audit-level=high` is clean again.

### Changed

- **Page history keeps every save** (it used to merge one person's saves
  over ten minutes, so the version before an edit could be lost); the owner
  sets how many each page keeps (Owner → Page history, 5–1000, default 50).
- **Download as PDF** makes the file itself (no print dialog), with the
  diagrams' and whiteboards' pictures drawn in and sheets as compact tables
  (column letters, row numbers, only the cells used, numbers right-aligned,
  in the middle of the page); a title stays on the page with what it names.
  Or, chosen when downloading (remembered), with them as links.
- **A side panel where something is open, as Folio's**: the graph of
  what's open (a page, sheet, diagram, whiteboard, task list or folder),
  depth 1–3, small dots; on pages also the outline and the notes; each part
  folds; opens by itself at 1440 px+, a tab reopens it. Screens with nothing
  open (Today, a workspace's home, the graph itself) have none.
- **Calendar**: framed like draw.io's editor (a bordered box, a gray band
  for the days), the side panes boxed too; events outlined in their colour
  with a gap between one and the next; hour and half-hour lines; the month
  title no longer gets cut.

### Added

- **Tags and properties on any page** — tags (chips under the title, the
  workspace's suggested; a tag opens Pages filtered by it; a tag bar in
  Pages) and the page's own properties (text, number, date, checkbox, link);
  found by ⌘K; a Markdown file's YAML header out and in (Obsidian's style),
  and through the assistants' tool. API: `tags`, `fields` on a page,
  `GET /workspaces/{ws}/tags`, `GET /workspaces/{ws}/pages?tag=`.
- **Presence** — the initials of everyone else on a page, sheet, diagram or
  whiteboard right now, ringed when editing (`POST /presence/{kind}/{id}`,
  a heartbeat per tab).
- **Editing together** — pages in the Visual editor edited by several
  people at once (Yjs: each one's typing and cursor shows on the others'
  screens as it happens), and whiteboards drawn together (sketches and
  Excalidraw: each stroke, shape or picture shows at once). The server keeps
  each document's changes in order and relays them
  (`/collab/{kind}/{id}`, `…/seed`, `…/awareness`, `…/compact`); the
  Markdown / scene saves once for everyone (`X-Orbit-Collab`); saved another
  way, the people there start again from it.
- **Download a page as Word (.docx)** — Word's own styles (Title, Headings,
  lists), tables, pictures, links, callouts; sheets and diagrams drawn in or
  as links, as for the PDF.
- **A page as clean Markdown for agents** — each guest link has a Markdown
  address (`GET /shared/{token}/markdown`, `?all=1` with its pages inside):
  sheets as Markdown tables, Mermaid diagrams as code, links between the
  shared pages leading to their Markdown.
- **Files shown in place** — a PDF's pages, a Word document as a page, an
  Excel file's tabs or a CSV as a table, a PowerPoint deck's slides,
  pictures, video, audio, Markdown and text open over what you're doing (from
  Files, attachments, links in pages, search), with their versions and
  Download; `/w/{ws}/f/{id}` is a file's own address. Read in the browser
  (pdf.js; Word and PowerPoint from their XML), no new dependencies.
- **Files in search** — ⌘K finds files by name and by what they say: Word,
  Excel, PowerPoint, OpenDocument and text files read by the server, PDFs by
  the app (`PUT /files/{id}/text`); files from before are read at start.
  `GET /files/{id}`.
- **My files** — your own drive (sidebar, under Quick Draw): your Quick Draw
  sketches, files you upload, your Quick Notes' attachments, in folders of
  your own, with versions and the trash; only you see it. API:
  `GET/POST /me/folders`, `POST /me/files/move`, `GET /me/files`
  (`?trash=1`), `GET /me/files/usage`, `POST /uploads?target=file&target_id=me`.
- **Files of every kind, in folders** — **Upload** (or drop) any file into
  a folder of Files; the attachments of tasks, pages and notes show there
  too, where what they're on is (a task's in its list's folder), *On the
  task "…"*. A file of the same name in the same place is its next
  **version** (links show the current one; an older one can be made current
  again). Deleting puts a file in a **Trash** for 30 days (restore, or delete
  now); a task, note or page deleted for good sends its files there as files
  of their own. **Unfiled** shows what's in no folder; Details shows the
  space used. API: `GET /workspaces/{ws}/files` (`?trash=1`), `…/files/usage`,
  `PUT /files/{id}`, `GET /files/{id}/versions`, `POST /files/{id}/current`,
  `POST /files/{id}/restore`, `POST /uploads?target=file`,
  `DELETE /uploads/{id}?forever=1`.
- **Every list has its own folder** — made with it (by hand, from a template,
  from git), renamed with it, kept with its contents when the list goes;
  the list's sheet can pick another folder or none (`folder_id` when making
  one). **Files** is on by default (every template, and existing workspaces
  with tasks, pages, sheets, diagrams or whiteboards); existing lists got
  their folders on upgrade.
- **Where files are kept** — each file's bytes once, by SHA-256 (the same
  file attached twice is stored once and counts once against the quota), in
  the database (default), a directory (`UPLOAD_STORE=dir`, `UPLOAD_DIR`) or an
  S3 bucket (`UPLOAD_STORE=s3`, `UPLOAD_S3_*`). `orbit move-files <store>
  [--clean]` moves them, each checked against its sum; starting with another
  store than the recorded one is refused. Automatic backups copy a
  directory store's new files beside their archives. Files kept the old way
  move by themselves on the first start.
- **A list picks its folder** — the list's edit sheet has a **Folder**
  choice (one there is, a new one named after the list, or none), the other
  way round from the folder's **Task list…**.
- **Bucket in Quick Draw** — fills what the lines close off with the
  current colour, under the lines (small gaps still count as closed; key G).
- **Sketch in "/"** — a page's **/** menu makes a Quick Draw sketch in
  place, as it does a sheet or a diagram.
- **More page blocks** — toggle sections, 2–5 columns, a live sub-pages list
  (`::pagetree`), coloured status badges; glossary pages whose terms are
  explained (on hover) where other pages use them; pastes from Google Docs,
  Word and Excel keep their formatting without the wrappers.
- **Undo for page structure** — "Recent changes" in Pages: your own pages
  made, moved, renamed, copied or trashed in the last two weeks, each undone
  (asking first when the page changed since; `GET /me/page-changes`,
  `POST /page-changes/{id}/undo`).
- **Outline beside a page** — its headings to jump to, its callouts and
  checklist items in one list (tick from there); remembered open.
- **Page restrictions** — a page (and what's under it) open to only some of
  the workspace's people (`PUT /pages/{id}/access`); to the others it isn't
  there anywhere (tree, search, Home, links, graph, history, files, exports).
- **Guest links** — a page (and, if chosen, the pages inside it) opens to
  anyone with its link, without an account, to read or to edit (versioned,
  in its history); with what it shows (sheets, diagrams, whiteboards,
  files); expiring or until taken back; an owner switch (`guest_links`).
- **Forms** — a database's questions, each answer a new row; answered in
  Orbit or, made public, by anyone with the link (required fields, checked
  values, a honeypot; owner switch `public_forms`).
- **MCP server for assistants** — Claude, ChatGPT, Cursor and others use
  Orbit as the person at `/mcp` (about 30 tools: pages, tasks, comments,
  calendar, notes, files, Mermaid diagrams, history, graph, search), signed
  in with an API token or Orbit's OAuth 2.1 (PKCE, dynamic registration, a
  consent page with "only read"); the token is the person's, revocable in
  Settings. Settings → Assistants (MCP) says how to connect each.
- **Page history** — every save kept with who made it (one person's saves
  close together are one version); read one with its changes marked,
  restore it, or compare up to five versions or pages side by side
  (`GET /pages/{id}/versions`, `GET /page-versions/{id}`,
  `POST /page-versions/{id}/restore`).
- **Graph** — a workspace's things and how they connect (pages, sheets,
  diagrams, whiteboards, lists, folders, mentioned people; links, embeds,
  mentions, sub-pages, folders), with kinds to hide, find, pan and zoom
  (`GET /workspaces/{ws}/graph`); a small graph 1–3 links deep under each
  page and in Files' details.
- **Projects: a folder and a task list** — a folder joins one task list
  (a list is in one folder at most); inside the folder the list shows with
  its progress, and the list shows its folder. Pages can be filed in
  folders too (`folder_id`), and a folder tile says what it holds of every
  kind — from any module (`counts` on folders; `done_count` and
  `folder_id` on lists).
- **Mermaid diagrams** — a second kind of diagram, written as text and drawn
  beside it (Mermaid): templates (flowchart, sequence, class, state, ER,
  Gantt, timeline, pie, mind map), errors said under the text; on a
  flowchart, Node and Connect on the drawing edit the text. Download as
  .mmd, SVG or PNG; .mmd files import. (`kind` on diagrams.)
- **Sheets, diagrams and whiteboards inside pages** — `/` makes a new one
  (or picks one there is) at that line; it shows in place in both the
  editor and the reading view, and a double click opens it in a big editor
  over the page (a whiteboard with View / Edit). Each stays its own
  document; in Markdown it is its link alone on a line.
- **Move drawings** — a Quick Draw sketch moves into a workspace (as a
  whiteboard), a whiteboard to another workspace or back to Quick Draw
  (`POST /drawings/{id}/move`), as quick notes do.
- **Google Calendar, both ways** — the owner registers a Google OAuth client
  (Owner → Google Calendar); workspace owners sign in with Google, pick a
  calendar, and it syncs through Google's CalDAV interface with the same
  engine as iCloud / Nextcloud (tokens refreshed, refresh token sealed).
- **PostgreSQL** — `DB_DRIVER=postgres` with `DB_URL` a connection string;
  search uses PostgreSQL full text (triggers, title weighted, prefix,
  accent-insensitive with `unaccent`). The API's tests and the end-to-end
  suite pass on both engines (`make test-pg`). In-app backups stay
  SQLite's (Postgres: pg_dump; the owner's Backups card says so).
- **Board swimlanes and column limits** — lanes by person or by priority
  (drag across lanes to reassign or reprioritise); a column's limit shows
  its count red when passed.
- **Time estimates and a week planner** — a task's estimate (details, or
  "~2h" in quick add); Plan in the calendar fits open tasks into free
  working hours around events, saved as personal time blocks
  (`GET/PUT /me/blocks`).
- **Block handles in pages** — beside the block under the pointer: + adds
  a block (with the / menu), ⋮⋮ drags it, or opens its menu: turn into,
  colour (as a GitHub alert callout), duplicate, move up / down, delete.
- **Repeating events: "only this" and "this and following"** — editing an
  occurrence asks which; the series splits (a COUNT keeps counting) or the
  one occurrence leaves it; delete "this and following" too
  (`PUT /events/{id}?scope=this|following&occurrence=`).
- **Folders and Files** — a workspace's sheets, diagrams and whiteboards in
  shared folders that nest; each module shows its own kind in them, and a
  new Files module shows them all (tiles or a list, a details panel, drag
  to move, copy, rename, download, import several at once). Deleting a
  folder moves what it held up; moving doesn't make a new version.
- **Quick Draw's own canvas** — new sketches get a drawing canvas made for
  the hand (old ones stay on Excalidraw): pen, pencil, marker, highlighter
  and brush with stylus pressure (perfect-freehand); a full colour picker
  (shades, hue, code, opacity, eyedropper, recent, "My colours" kept in
  your preferences); hold to snap a line, circle, ellipse, triangle or
  rectangle; an eraser that rubs out parts of strokes; a lasso to move,
  recolour, copy or delete; plain / lined / squared / dotted paper; layers,
  with a photo or a PDF page (pdf.js, loaded when needed) under the ink;
  palm rejection, two-finger undo and three-finger redo.
- **Diagrams** — a module of draw.io diagrams: the draw.io editor in a
  frame (from `DRAWIO_URL` or the owner's address; `embed.diagrams.net` by
  default, or your own `jgraph/drawio`), saved as you draw with a picture
  and the labels for search; `.drawio` / draw.io `.svg` in, `.drawio`,
  editable `.svg` and `.png` out; shown in a page from its link; carried by
  workspace export. CSP `frame-src` allows that one address.
- **Spreadsheets in and out** — a database's view downloads as Excel or
  CSV, and rows come in from an Excel file, a CSV or a Google Sheets link
  (columns matched to properties by name, new ones made); a sheet comes in
  from a Google Sheets link too (`POST /workspaces/{ws}/google-sheet`,
  Google's hosts only).
- **Folded sub-tasks** — a task with sub-tasks shows a bar of how many are
  done, which opens and shuts them; the task details are wider.
- **Workspaces with their own modules** — create one from a template
  (School, Work, Personal, Shared, Blank), choose its modules (Overview,
  Notes, Pages, Tasks, Board, Timeline, Charts, Calendar), colour and icon;
  start with localised example lists, a welcome page and a first note.
  Archive or delete it; reorder the sidebar.
- **Sharing** — owners invite accounts by username or email as owner, editor
  or viewer. Content is private to members (others, admins included, get
  404). The last owner can't leave; deleting an account hands shared
  workspaces to another member.
- **Pages** — stored as GitHub-flavoured Markdown, read like a README
  (tick checkboxes while reading), edited in a Notion-like visual editor
  (`/` commands, checklists, tables, quotes, code, callouts as GitHub alerts,
  a selection toolbar) or as Markdown source — each person's choice, on the
  same page. Code blocks are highlighted (in their fence's language, or one
  detected among about 30), with a language picker in the visual editor and a
  copy button in the reading view. Download or copy a page as `.md`, import `.md` files, export a
  workspace as a zip of `.md` files in its page tree. Nested pages,
  favourites, duplicate, move, trash (emptied after 30 days). Saves carry a version, so a stale
  editor gets a 409 with the newer page instead of overwriting it.
- **Tasks** — lists with due date and time (floating, like Reminders),
  repeats (completing one moves it to its next date), priority, tags,
  sub-tasks, assignee; smart lists Today, Scheduled, All, Completed; quick add
  parses dates, times, `!!` and `#tags` in English and Portuguese.
- **Boards** — each list's columns are its statuses; drag cards between
  columns (a done column completes the task), edit columns per list.
- **Calendar** — month, week and day views; events with repeats (zoned, DST-safe),
  reminders, all-day and multi-day; delete one occurrence of a series; due
  tasks shown and checkable; a merged calendar of every workspace.
- **Calendar subscriptions** — subscribe a workspace to an ICS address
  (webcal/https); fetched at once, refreshed on a timer, address stored sealed,
  SSRF-guarded. Handles Outlook time zones, edited and cancelled occurrences.
- **Calendar feeds** — a private ICS address of your events and due tasks for
  Apple Calendar, Google Calendar or Outlook; revocable.
- **Notifications** — a bell with everything that concerns you: reminders,
  tasks given to you, being added to a workspace (or your role changed,
  removed), other members' activity in shared workspaces (a burst folded into
  one, mutable per workspace) and an optional **daily summary** at your time.
  **Web Push** brings them to your devices even with Orbit closed (iPhone and
  iPad: from the Home Screen app); per kind you choose devices and/or the
  owner's channels (email, ntfy, Telegram, …). Push and channel messages are
  written in your language.
- **Today** and per-workspace **Overview**; **search** and a **⌘K command
  palette** across workspaces.
- **Quick notes** — a Notes module of sticky notes: jot a text or a
  checklist on a coloured card, pin what matters, reorder by dragging, tick
  items on the card, turn a note into a page or into tasks; undo a delete.
  Pinned notes show on Today and on the overview; notes are searchable.
- **Quick Notes** — your own notes, in no workspace and seen by no one else:
  jot one on Today, with ⌥N / Alt+N anywhere, or from ⌘K; later move it into
  a workspace or turn it into a page or tasks there.
- **Timeline** — a Gantt chart of a workspace's tasks, by list: tasks have
  a **start date** now, bars run from start to due; drag a bar to move it or
  its ends to change the dates, click an empty row to schedule a task;
  weeks, months or quarters.
- **Charts** — Microsoft Planner-style: status (not started, in progress,
  late, completed), tasks by list, priority and person, and completed vs
  created per week.
- **Task filters and grouping** — filter by keyword, due (overdue, today,
  this week, next week, later, no date), progress, priority, person, tags
  and list; one filter per workspace, shared by Tasks, Board, Timeline and
  Charts. Tasks group by status, due date, priority or person.
- **Git (Gitea / Forgejo)** — connect your account on a server with a
  personal access token (Settings → Git; sealed at rest, each person their
  own). Make a task list from a repository: its issues as open / closed, with
  labels as columns, or one of its project boards (servers whose API has
  them) — kept in step both ways. Titles, descriptions, due dates, labels
  (as tags), the assignee and the column reach the issue at once, as you;
  changes on git come back every few minutes or with **Sync now**. New tasks
  open issues; deleting a task leaves its issue alone. Any task can also be
  linked to one issue or pull request by its address: closing the issue (or
  merging the pull request) completes the task, and completing it closes the
  issue. A change git refuses is kept and sent again. The `git_integration`
  feature flag turns it off; `GIT_SERVERS` allows servers on your own
  network. GitHub is planned.
- **Developer themes and the Konami egg** (as in PKI Management and LB
  Admin) — Owner → Branding: four curated themes (Steel Blue, Gold Leaf,
  Blood Red, Ink) lock the accent and bring the UBonito Orbit crest, the
  "UBonito" wordmark and the favicon, each of which can be kept as your own;
  Ink follows light / dark. ↑↑↓↓←→←→BA shows who built it. Text on the accent
  now follows the theme (dark on Ink's bone, not white). The themes' code is
  the shared kit in `../blueprint/shared/dev-themes`, the same as in LB Admin
  and PKI Management; `make crests` bakes the crests from `../assets`.
  A fifth theme, **Forest Green**. **Each person can pick their own** theme
  (or none) in Settings → Appearance when the owner allows it. Links and
  titles use a readable shade of the theme's colour (4.5:1 on the page, in
  light and dark). The **sign-in page** takes the theme's dark background. The
  crests come as a full icon set: a square one for the iPhone / iPad home
  screen (no black corners) and 192 / 512 / maskable icons for installing.
- **Images and files** in pages (paste, drop, or **/ Image or file** in either
  editor), **attachments on tasks** and **images and files on notes** (the
  first image on the card). Kept in the database, so backups carry them; only
  the workspace's members can open them; images show inline, other files
  download. The page export zips them with the pages. `UPLOAD_MAX_MB` (25)
  and `UPLOAD_QUOTA_MB` (2048).
- **Sums in notes**, like iPhone's Math Notes: a line ending in "=" shows its
  answer (Tab writes it in); named values (`rent = 650`), percentages,
  decimal commas and currency signs. Cards show the answers too. Also in
  pages (reading view, visual editor and Markdown source) and task notes.
- **Calendar side panes, as in Outlook**: on the left a small month to move
  around and the calendars, each ticked to show or hide it (workspaces; in a
  workspace its events, tasks and each subscription); on the right the
  agenda of the next two weeks and the open tasks, which drag onto a day or
  an hour to plan them.
- **Bookmarks** (a new module): paste a link, Orbit reads its title,
  description and picture (fetched once by the server, public sites only —
  viewers never call the site); tags, notes, read later; found by search.
- **Journal** (a new module): a page a day, each person's own, with a mood;
  a month of moods at a glance; "On this day" from earlier years; found by
  search, by its writer only.
- **Goals** (a new module): a date to reach, progress from the tasks
  towards it (or a slider), on track / behind / overdue, achieved; a task
  picks its goal in its details.
- **Focus timer** (a new module): 15 / 25 / 50-minute sessions, on a task or
  not, kept on the server (across tabs and devices; the end is pushed); the
  time is logged on the task; the sidebar shows the session running.
- **Habits** (a new module): each person's own — every day, some weekdays
  or N times a week; tap a day to mark it done; streaks, the best one, the
  last 30 days, a year grid; a reminder at a time on the days it counts.
- **Function suggestions** in every formula (sheets, the formula bar,
  database formulas): the functions that fit what's typed, with what each
  does, in English or Portuguese (Tab puts one in), and the arguments of
  the function being written, the current one in bold.
- **Sheets** (a new module): spreadsheets as in Excel — cells, ranges,
  `$` references, other tabs (`'My tab'!A1`), Excel's formulas in English
  or Portuguese (lookups, SUMIFS…), Excel's errors; click cells into a
  formula; fill handle (series, references moved), ⌘D / ⌘R, copy-paste with
  Excel and Google Sheets; inserting / deleting rows and columns moves every
  reference; bold, italic, alignment, number formats, frozen rows, column
  widths, tabs; undo. Saved as it goes (version-guarded), found by search,
  carried by workspace export. `.xlsx` and `.csv` in and out (written and
  read in the app). A sheet's link alone on a page's line shows it there.
- **Text that edits like VS Code**: the Markdown editor, task notes, the
  journal and notes take Visual Studio Code's keys — several cursors
  (⌥-click, ⌘D, ⌘⇧L, ⌘⌥↑↓, ⇧⌥I), box selections (⇧⌥-drag), moving and
  copying lines (⌥↑↓, ⇧⌥↑↓), ⌘⇧K, ⌘L, ⌘↵ / ⌘⇧↵, find and replace, go to
  line; Markdown is coloured as you type. CodeMirror 6 underneath; sums,
  lists, files and @-mentions as before. Escape that an editor used (back to
  one cursor) no longer closes the sheet or note around it.
- **Formulas and totals in databases**: a formula property works itself out
  for every row, written as in Excel (`=[@Price]*[@Qty]`, `SUM([Hours])`,
  IF, ROUND, COUNTIF, DATEDIF… in English or Portuguese, `,` or `;`), with
  Excel's errors; a totals row under a table (sum, average, min, max, count,
  empty, checked), each view its own. Never run as code: parsed and walked.
- **GitLab in the git integration**: gitlab.com or a self-managed GitLab,
  by token or by signing in (OAuth); lists from projects (subgroups too),
  issues both ways by iid (state, labels by name, assignees by id, due
  dates, milestones), comments as notes (system notes left out), webhooks
  with a token, merge requests linked by hand (read).
- **Databases**: a page becomes a database of the pages inside it — typed
  properties (text, number, select, multi-select, date, checkbox, person,
  link) edited in place, table and board views with filters, sorts and
  hidden properties, a row's values on its page. Values save as patches
  (two people editing a row don't overwrite each other). Exports write a
  table; Notion databases import as databases.
- **Pages as PDF; import from Notion and Apple Notes**: a page's ⋯ → Export
  as PDF prints a clean copy (pictures included) to save as PDF. **Import**
  takes Markdown files, a Notion export (.zip, nested zips too: the page
  tree, links between pages, pictures and files, databases as tables) and
  Apple Notes as exported to HTML, text or Markdown (folders as pages,
  checklists kept).
- **Task dependencies**: a task waits on others (finish-to-start, no loops)
  — set in its details or by dragging from one timeline bar to another;
  arrows on the timeline (red when too early); moving a task's end moves
  what waits on it, down the chain. Carried by export / import.
- **Charts: downloads and workload**: each chart downloads as a PNG (drawn
  on white with its title, workspace and date) or as CSV; the tasks shown
  download as CSV; a **Workload** chart shows everyone's open tasks by when
  they're due, each cell opening those tasks.
- **@-mentions in pages**: type @ for a person (told once), a page (a link,
  opened in the app) or a date (a chip opening the calendar); in both
  editors, as plain Markdown. **Linked from** at the bottom of a page lists
  the pages and tasks that link to it.
- **Page templates**: a new, empty page starts as meeting notes, class
  notes or a weekly review, or from any page made a template (`⋯` → Use as a
  template); `{{date}}`, `{{weekday}}`, `{{week}}`, `{{me}}`… are filled in.
- **Smart lists**: a task filter saved with a name, colour and icon, shown
  with Today and Scheduled (with its count). Yours, or shared with the
  workspace; its filter changes in place and is kept on the server; a task
  added there gets its tag, priority and person. Carried by workspace
  export / import.
- **Repeats in quick add**: "every other Tuesday", "every Monday and
  Friday", "every 3 days", "every weekday", and in Portuguese "terça sim,
  terça não", "todas as quintas", "de 15 em 15 dias"… The task starts on the
  first day the repeat falls on; custom rules show in words ("Every other
  Tuesday") instead of "Custom".
- **Quick Draw**: your own sketches, like Quick Notes — a tile with a **+**
  in the sidebar (and in the phone's tab bar, and ⌘K → New sketch).
- **Whiteboards** (a new module) and **drawings on notes**, with Excalidraw:
  hand-drawn shapes, arrows, text and images; saved as you draw (a stale
  save never overwrites a newer one), shown as pictures on cards, found by
  their words, carried by workspace export / import. Excalidraw (and React)
  load only when a drawing opens; its fonts come from Orbit itself.
- **Snooze** a notification (in the bell, or the Snooze button on a push):
  it comes back unread at that time.
- **Quiet hours**: nothing reaches devices or channels between two times —
  it waits, and one summary comes when they end; reminders can be let
  through.
- **Reminders on notes**: "remind me tomorrow at 9" on any note.
- **Git: instant updates and milestones**: a webhook (added by Orbit when
  the account may, else by hand with the address and secret shown) syncs a
  linked list the moment an issue changes; a task shows its issue's
  milestone and picks one in its details.
- **GitHub in the git integration**: connect a GitHub (or GitHub
  Enterprise) account by token or by signing in; lists from repositories
  (open / closed, or labels as columns), tasks linked to issues and pull
  requests, comments — both ways, as on Gitea. GitHub's issues have no due
  dates (they stay in Orbit) and its boards no REST API (use labels).
- **Two-way calendar sync (CalDAV)**: a workspace's calendar and a calendar
  in iCloud, Nextcloud, Fastmail or any CalDAV server stay in step — new,
  changed and deleted events both ways, right away from Orbit and every five
  minutes from the server; the later change wins; what Orbit doesn't keep
  (alerts, invitees, moved occurrences) is left as it was on the server.
  Owners set it up in Calendars; the `caldav_sync` flag (on) turns it off.
- **Move a workspace to another Orbit**: Workspace settings → Export
  workspace (a `.orbit.zip`), then New workspace → Import a workspace. New
  ids, links and files follow; members found by username or email join with
  their roles. `IMPORT_MAX_MB` caps the file.
- **Share into Quick Notes from a phone**: the installed app is a share
  target on Android (a link or text from any app becomes a Quick Note);
  `/share?title=&text=&url=` does the same for an iPhone shortcut.
- **Week and Day views: drag events** to another time or day, and their
  bottom edge to change the length (15-minute steps).
- **A time zone per event**: times typed in the event's zone ("10:00, New
  York"), shown in yours, with "Your time" in the sheet.
- **Public holidays on the calendar**: a workspace picks a country
  (Portugal, Spain, France, Italy, Germany, UK, Netherlands, Belgium, US,
  Brazil); its national holidays show as all-day entries, computed from
  their rules.
- **Exams and course pages**: mark a task as an exam and it counts down —
  in lists, as its course's next exam, in an Exams card on the overview;
  each course gets its own notes page in one click.
- **Workspace activity feed** on the overview: who added, completed,
  commented, joined — runs of the same thing as one line, kept 90 days.
- **Full-text search**: ranked results, accents ignored ("acao" finds
  "ação"), words found by their start, task comments included (they open
  their task); an SQLite FTS5 index kept up to date by triggers.
- **"Sign in with Gitea / Forgejo"**: the owner registers Orbit as an
  OAuth2 application on a server once; then people connect their own account
  with one click (no token to make or paste). Tokens sealed and renewed.
- **Git: nobody's change goes as someone else.** A change to a linked task
  is sent with its author's own account; members without one can only read
  the list's tasks — unless whoever linked it gives the list a **bot
  account** (Edit list → Members without their own git account), whose name
  then appears on git (comments signed with theirs). Failed changes are
  retried as their author.
- **Your own notification channels**: each person adds their own Discord,
  Slack or Teams webhook, Telegram chat, ntfy topic or Gotify app (Settings →
  Notifications); theirs alone, so they get the full text. Public https only,
  tested before they're kept, stored sealed. Flag `personal_channels` (on),
  with the kinds people may add chosen by the owner.
- **Shared notification channels get a ping, not the content.** Slack,
  Teams, Discord, Telegram, ntfy and Gotify — places the owner set up, which
  others may read — receive "Orbit: a reminder for you" and a link unless the
  person turns on **Include titles in shared channels**; email (the
  person's own) keeps the full text.
- **Comment counts** on task rows and board cards (💬 2).
- **Chips on task rows**, as in Plane: the date, priority and assignees at
  the end of each row (wide screens), each changed right there.
- **A task's activity** among its comments: created, renamed, dated,
  prioritised, assigned, moved, status, completed, reopened, notes edited
  (hide or show it).
- **Comments follow the git issue** on linked tasks, both ways: an Orbit
  comment goes to the issue (as its author with an account there, else
  signed "Name (in Orbit)" by the linker); the issue's comments come in, also
  edits and deletions.
- **Comments on tasks**, as in Planner: Markdown, by any member (viewers
  too), with @mentions (suggested as you type); the assignees, the creator
  and earlier commenters are told (one inbox entry per task while unread),
  the mentioned are told they were. A new notification kind, **Comments and
  mentions**. Authors edit theirs; owners can delete any.
- **Several assignees on a task** ("For" is now **Assignees**): each gets
  the reminders and the "assigned you" notification; filters, grouping and
  charts count each one; git sync carries all of them. The API takes
  `assignee_ids` (`assignee_id` still works, as the first one).
- **Clicking a task opens its details** (as in Plane); it's renamed there.
- **Task notes in Markdown** — rendered in the task's details, with
  checklists that tick; a click edits the source. Lists and boards show the
  first line as plain text.
- **Courses** (module) — subjects with teacher, room, colour and their
  weekly classes, shown as the week's timetable. Every class is a repeating
  event on the calendar (and in Today and calendar feeds) for the term;
  cancel one class from the calendar, change the rest in the course. Tasks
  tagged with the course's tag are its tasks.
- **Grades** (module) — your own marks per course (nobody else sees them),
  out of anything, with weights; weighted course and overall averages on the
  workspace's scale (20, 100, 10, 5); a goal per course and **What do I
  need?** for the next mark. Both modules are on in the School template.
- **Invite links** — a workspace's owners make a link (editor or viewer, 1
  to 30 days, one or more uses), shown once; whoever opens it joins with one
  click, or makes an account right there (not when the instance signs people
  in only with SSO). Links can be revoked and stop when their maker is no
  longer an owner; owners are told who joined. Flag `workspace_invites` (on).
  A sign-in that goes through SSO now comes back to where it was going (the
  link, say).
- **Read-only API tokens.**
- **Apple-style interface** — system font and colours, translucent sidebar,
  sheets, segmented controls, round checkboxes, light and dark; installable,
  with a bottom tab bar on phones. English and European Portuguese.
- **Metrics** — `orbit_users`, `orbit_workspaces`, `orbit_pages`,
  `orbit_tasks_open`, `orbit_notes`, `orbit_calendar_subscriptions_failing`;
  a Grafana dashboard and alert rules in `deploy/`.

### Changed

- Built on LB Admin's code (the blueprint stack): accounts, sign-in (password,
  two-factor, passkeys, SSO), roles, owner, feature flags, audit log, backups,
  notifications. Instance roles are now `admin`, `member` and `none`, and hold
  only instance privileges (`workspaces.create` is new); the server-scoped
  grants and scope rules are gone. See [docs/BLUEPRINT-FIT.md](docs/BLUEPRINT-FIT.md).

- **The integration webhook carries the audit events** (`X-Orbit-Event:
  audit.<action>`): accounts, roles, workspaces and their members, settings —
  never workspace content. See [docs/API.md](docs/API.md#live-updates-and-the-webhook).

### Fixed

- Quick add: pressing Enter then Escape at once no longer adds the task
  twice.
- Notion / Apple Notes import: fflate 0.8.3 (a malformed ZIP64 file could
  hang the unzipping).
- An empty page opened right after signing in now opens ready to write
  (it waited for the workspaces and opened read-only).

### Security

- **Calendar subscriptions can't stall the background jobs**: a feed's
  repeating events are expanded within a step budget (per series and per
  feed), and series repeating every minute or second are skipped.
- **Calendar-feed addresses stay out of the request log** (`/ical/…`).
- **Two-factor can't be removed by setting it up again**: setup is refused
  while it's on; turning it off still needs a code.
- **Impersonation leaves nothing behind**: while acting as someone, new
  sessions, API tokens, password and two-factor changes, passkeys, git
  accounts, push devices and calendar feeds are refused.
- **Password re-checks are throttled**: "confirm it's you" and changing your
  password go through the sign-in rate limit and count toward the account
  lockout, which they respect.
- **"Sign out everywhere" and an admin password reset revoke API tokens** too.
- **Images from other sites wait for a click** in pages (reading view and
  visual editor): they'd tell their site who reads the page, and when.
  Settings → Appearance → Images from other sites: Ask first / Always show.
  Fixed on the way: a page with an image on a line of its own couldn't be
  opened in the visual editor.
- **Read-only API tokens are read-only everywhere** (every write is refused,
  admin routes included).
- **Web Push and git servers can't be used to probe the LAN**: they go through
  a public-only guard (private networks refused; git servers on your network
  only when listed in `GIT_SERVERS`).
- **A linked git list stops using a departed member's token**: when whoever
  linked it leaves the workspace, it stops syncing and says why.
- Sign-in tokens are accepted only as HS256; HSTS is sent when Orbit serves
  TLS itself; the user lookup (adding members) is rate-limited; `go.mod`
  pins the Go toolchain (1.26.9).

### Removed

- LB Admin's proxy domain (proxies, lb-agent, lbctl, certificates, the lab)
  and the developer themes.

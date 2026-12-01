# Integrating with Orbit

Any app can show up in Orbit as a **connected app**: a card of its own (on
the person's Connected apps page, and on Today if they like), and its
notifications in their bell (and on their devices and channels). Orbit knows nothing about the app — only the two small formats on
this page. The person connects the app in **Settings → Connected apps**.

This guide uses a made-up app, **Plantwise** (it reminds you to water your
plants), at `https://plantwise.example.org`.

## What the person does

1. In Plantwise, they make a token for Orbit (however Plantwise does tokens).
2. In Orbit, **Settings → Connected apps → Connect an app**: a name
   (*Plantwise*), the app's **card address**, the token, and — if Plantwise
   should send notifications — **Let it send me notifications**.
3. Orbit shows an **incoming address** once. They paste it into Plantwise's
   settings.

Each person connects their own apps; nothing is shared between people.

## The card

Orbit's **server** asks for the card — the person's browser never talks to
the app, and the token never leaves Orbit's server (it's kept sealed).

```http
GET /api/orbit/card HTTP/1.1
Host: plantwise.example.org
Authorization: Bearer <the token the person made in Plantwise>
Accept: application/json
X-Orbit-Card: 1
```

The app answers with JSON:

```json
{
  "title": "Plantwise",
  "subtitle": "3 plants need water today",
  "link": "https://plantwise.example.org/today",
  "sections": [
    {
      "title": "Today",
      "progress": { "done": 2, "total": 5 },
      "items": [
        { "id": "fern",   "text": "Fern",     "done": true,  "toggle": true },
        { "id": "cactus", "text": "Cactus",   "done": false, "toggle": true, "note": "every 14 days" },
        { "id": "basil",  "text": "Basil",    "done": false, "link": "https://plantwise.example.org/plants/basil" }
      ]
    }
  ],
  "lines": [
    { "text": "Repot the monstera this week", "link": "https://plantwise.example.org/tasks/42" }
  ]
}
```

| Field | Required | What Orbit does with it |
|---|---|---|
| `title` | yes | The card's title (80 characters at most). A card without one is refused. |
| `subtitle` | no | A line under the title (160). |
| `link` | no | An icon by the title opens it (in a new tab). |
| `sections` | no | Up to 20, each with an optional `id` (keeps the person's folding of it while its title changes), `title`, `progress` (`done` of `total`, drawn as a bar) and up to 50 `items`. The person can fold any section; one all done folds by itself. |
| `items[].id` | for ticking | What Orbit sends back when the item is ticked. |
| `items[].text` | yes | The item (160). |
| `items[].done` | no | Shown ticked and struck through. |
| `items[].toggle` | no | `true`: the person may tick it from Orbit (a round tick); otherwise a dot. |
| `items[].note`, `items[].link` | no | A short note at the end; the item opens the link. |
| `lines` | no | Up to 8 plain lines under the sections, each optionally a link. |

Everything is **text**: Orbit shows no HTML. Links must be `http` or `https`
(anything else is dropped). Longer text is cut. The answer may be 128 KB at
most and must come within 8 seconds.

### Ticking an item

When the person ticks (or unticks) an item with `"toggle": true`, Orbit's
server sends a **POST to the same card address**:

```http
POST /api/orbit/card HTTP/1.1
Authorization: Bearer <the token>
Content-Type: application/json
X-Orbit-Card: 1

{ "item": "cactus", "done": true }
```

The app records it and answers with **the card as it is now** (the same
format as the GET). Orbit shows that answer.

### Errors

Answer `401` or `403` when the token is wrong (Orbit says *the app refused
the token*), any other status for other trouble (Orbit says what the app
answered). Orbit keeps the last error on the app in Settings.

## Notifications

The incoming address Orbit gave the person looks like:

```
https://orbit.example.org/api/v1/apps/incoming/<app id>#<secret>
```

The part after `#` is the **secret**: send it in the `Authorization` header,
not in the address.

```http
POST /api/v1/apps/incoming/<app id> HTTP/1.1
Host: orbit.example.org
Authorization: Bearer <secret>
Content-Type: application/json

{
  "title": "Water the cactus",
  "body": "It's been 14 days",
  "link": "https://plantwise.example.org/plants/cactus",
  "group": "watering"
}
```

| Field | Required | |
|---|---|---|
| `title` | yes, unless `refresh` | 200 characters at most. |
| `body` | no | 1000. |
| `link` | no | `http(s)`; opening the notification goes there. |
| `group` | no | Notifications with the same group within a few minutes fold into one unread entry (its count goes up) instead of piling up. |

Orbit answers `202` when it took the notification, `401` for a wrong address
or secret, `429` past **60 notifications an hour** for that app, `404` when
the instance has connected apps turned off.

The notification reaches the person as **From your apps** — in the bell,
and on their devices and channels as they chose in **Settings →
Notifications**, quiet hours included.

## Saying the card changed

Orbit fetches the card when the person opens a page that shows it, and
again when they come back to Orbit's tab. To have a change show at once —
something ticked in the app itself — send `refresh` to the same incoming
address:

```http
POST /api/v1/apps/incoming/<app id> HTTP/1.1
Host: orbit.example.org
Authorization: Bearer <secret>
Content-Type: application/json

{ "refresh": true }
```

Orbit tells the person's open pages that this app's card changed (only
which app — nothing of the card travels), and each fetches it again as
usual. Nothing goes in the bell. With a `title` as well, it's a notification
too.

Wait a few seconds after a change and send one `refresh` for a burst of
them. Orbit answers `202`, or `429` past **360 refreshes an hour** for that
app (apart from the 60 notifications). A `POST` with neither a `title` nor
`refresh` is a `400`.

## Where the app may live

Orbit's server fetches cards, so it refuses addresses that would reach its
own network: an app must be **public and use `https`** — unless Orbit's
operator names its server in **`APP_SERVERS`** (see
[Configuration](CONFIGURATION.md)), which allows a private address and plain
`http` (your own app on the LAN).

## Signing in

Connected apps don't need a shared sign-in: the card runs on the app's own
token, notifications on Orbit's secret, each belonging to the person's
account in its own app. To use one account for both, have both sign in
through the same identity provider (Authentik, Entra… — see the SSO guides).

## Calendars

Nothing to add here: if the app publishes an **ICS feed**, the person
subscribes to it in Orbit's calendar like any other.

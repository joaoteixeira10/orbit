# Orbit user guide

Orbit is a planner you host yourself: one **workspace** per part of your life
— school, work, home, a group — each with only the modules it needs (notes,
pages, tasks, a board, a timeline, charts, a calendar), shared with the people you choose. This guide
covers the app, task by task. To install or configure Orbit, see the
[README](../README.md) and [CONFIGURATION](CONFIGURATION.md). For scripts, see
the [API](API.md).

## Contents

1. [Sign in](#1-sign-in)
2. [Find your way around](#2-find-your-way-around)
3. [Workspaces](#3-workspaces)
4. [Today and the overview](#4-today-and-the-overview)
5. [Pages](#5-pages)
6. [Notes](#6-notes)
7. [Tasks](#7-tasks)
8. [Boards](#8-boards)
9. [Timeline](#9-timeline)
10. [Charts](#10-charts)
11. [Calendar](#11-calendar)
12. [Courses](#12-courses)
13. [Grades](#13-grades)
14. [Whiteboards](#14-whiteboards)
15. [Sheets](#15-sheets)
16. [Diagrams](#16-diagrams)
17. [Files and folders](#17-files-and-folders)
18. [Habits](#18-habits)
19. [Focus timer](#19-focus-timer)
20. [Goals](#20-goals)
21. [Journal](#21-journal)
22. [Bookmarks](#22-bookmarks)
23. [Web tabs](#23-web-tabs)
24. [Notifications](#24-notifications)
25. [Your settings](#25-your-settings)
26. [Administration](#26-administration)
27. [Owner controls](#27-owner-controls)
28. [On a phone](#28-on-a-phone)

---

## 1. Sign in

### With a user name and password

1. Open Orbit. You land on the **Sign in** card.
2. Type your **Username** and **Password**.
3. Click **Sign in**.

If your account has two-factor, a second step follows (see below).

### The first sign-in: set a new password

A new account, or one an admin just reset, has a **temporary password**. After
you sign in with it, a **Set a new password** box covers the page. You can't
skip it.

1. Enter the **Current password** (the temporary one).
2. Enter a **New password (min 8)** and type it again in **Confirm new password**.
   It must be a new one: the temporary password again isn't accepted (someone
   else knows it). Later changes, in your settings, may go back to an older
   password.
3. Click **Update password**.

You carry on in the same session. Your other sessions are signed out. **Sign
out instead** leaves without changing anything.

The very first account (the instance **owner**) works the same way. The
[README](../README.md) explains where its first password comes from.

### Two-factor: the code prompt

If you set up an authenticator app, the **Two-factor authentication** card
asks for a code.

- Type the 6 digits from your app into the **six boxes**. The cursor moves on
  by itself. Backspace goes back. ← and → move between boxes.
- **Paste** works: a whole code fills every box. Password managers and the
  browser's one-time-code autofill work too.
- The code is **sent as soon as the sixth digit is in**. You don't need to
  click **Verify** (it is there for the keyboard and screen readers).
- A wrong code clears the boxes and shows the error.

Other links on the card:

| Link | What it does |
|---|---|
| **Use a passkey** | Shown only if your account has a passkey. Confirms with the passkey instead of a code. |
| **Use a recovery code** | Swaps the boxes for one field (`xxxxx-xxxxx`). Type one of your recovery codes. Each works once. **Use authenticator code** switches back. |
| **Back** | Returns to the user name and password. |

If your account has a passkey but no authenticator app, you only see **Use a
passkey**.

### Two-factor required: set it up now

When an admin requires two-factor for you (or for everyone), a **Set up
two-factor authentication** box appears right after you sign in: "Your
administrator requires 2FA before you can continue."

- Scan the QR code, enter the code, and save the recovery codes (see
  [Two-factor](#two-factor) in Settings), **or**
- click **Set up a passkey instead**, if passkeys are on.

You carry on in the same session once it's done. **Sign out instead** leaves.

### With a passkey (no password)

If the owner allowed passwordless sign-in and your browser supports it, the
card shows **Sign in with a passkey**. Click it and confirm with Touch ID,
Windows Hello, a security key or your password manager. The browser may also
offer your passkey as soon as you click the **Username** field.

You add passkeys in **Settings → Passkeys** first.

### With single sign-on (SSO)

If the owner set up SSO, the card shows a button for each way in — **Sign
in with SSO**, **Sign in with Google**, **Sign in with Authentik**… It takes
you to that identity provider and back. A provider may be kept to some
email domains (your school's or company's): another account is turned
away. Your first SSO sign-in creates your
Orbit account. Its role comes from your provider's groups or the default
role (often `none`, which can see nothing until an admin gives you a role).

The owner may also:

- **hide the password form**, so only SSO (and passkeys) show, or
- **auto-start SSO**, so opening the page goes straight to the provider.

> **Escape hatch:** open `/login?local=1` (for example
> `https://orbit.example.org/login?local=1`). It shows every way in that is
> enabled, including the password form, and skips auto-start SSO. Use it when
> the identity provider is down.

Setting up SSO: [SSO-entra](SSO-entra.md), [SSO-authentik](SSO-authentik.md).

### Too many failed attempts

After **5** failed attempts in a row (wrong password or wrong two-factor code; a successful sign-in starts the count again), the
account is **locked for 15 minutes** (the defaults; see [CONFIGURATION](CONFIGURATION.md)).
While locked, sign-in says "invalid credentials" even with the right password.
Wait, or ask an admin to click **Unlock** on your row in **Admin → Users**.

### "Confirm it's you"

When the owner turns on **Step-up re-authentication**, some risky actions
first ask you to **Confirm it's you**: re-enter your **Password** and click
**Confirm**, or click **Use a passkey**. This covers security and SSO changes,
feature flags, ownership transfer and impersonation.

## 2. Find your way around

The **sidebar** on the left (a drawer behind the ☰ button on narrow screens):

- **Search ⌘K** (Ctrl+K on Windows and Linux) opens the **command palette**:
  type to find pages, tasks, notes, events, comments, whiteboards, bookmarks
  and your journal in all your workspaces (pages and tasks by their tags
  too) — the best matches first; accents don't matter and the start of
  a word is enough ("orc" finds "Orçamento") — jump
  to a workspace, or run an action (new page, new task, new note, new
  sketch, new workspace, light or dark appearance, settings, keyboard
  shortcuts; on the Board and in Tasks, the [task shortcuts](#keyboard-shortcuts)
  for the task in hand). Arrows move, Enter opens, Esc closes. A task opens
  in its panel: right where you are if its list is on screen (List, Board or
  Timeline), else its list opens, in the view it was last shown in, with the
  task open.
- **Today** and **Calendar**: across every workspace.
- **Quick Notes**: your own notes, in no workspace (see [Notes](#6-notes));
  its **+** starts one at once. **More** under it shows **Quick Draw** (your
  own sketches, with a **+** too) and **My files**; **Show less** folds them
  away again, and Orbit remembers which you chose.
- A **focus session** running shows under them, with the time left.
- **Favorites**: pages you starred.
- **Workspaces**: each with its icon and colour. The chevron shows its modules
  (and, under **Pages**, its page tree); the `⋯` opens its settings, modules,
  members and trash. **+** creates a workspace. **Drag** a workspace up or
  down to put them in your own order (on a touch screen, press a moment
  first), or use **Move up** / **Move down** in its `⋯`; the order is yours
  alone. A workspace's modules are in the order its owner gives them
  (`⋯` → **Modules**, drag by the grip).
- **Archived** workspaces gather at the bottom.
- Your **name** at the bottom opens Settings, Admin and Owner (if you may), the appearance switch, **Documentation**, the API reference,
  **Copy access token** (this session's token, 15 minutes, to use as a
  Bearer token in a shell), **Rotate token** (a new one for this tab; the
  old one, any copy of it and your other devices are signed out) and
  **Sign out**. The status line below it opens **About** (version,
  updates). The owner, and whoever holds **Check for updates** (the `admin`
  role does), see there whether a newer Orbit is out and when Orbit last
  looked, and **Check now**. The owner also chooses how often it checks by
  itself (**Check every** hour, 6 hours — the default —, 12 hours, day or
  week); the others see that choice. Everyone
  else sees the version, and *Online* in the status line.
- **Documentation** (`/docs`) has Orbit's guides in one place — this user
  guide, configuration, reverse proxies, SSO with Authentik or Entra,
  troubleshooting, security, the API for scripts and what's new — as the
  version you run has them. Search across them all at the top; links
  between guides stay on the page.

⌘\ (Ctrl+\) hides the sidebar; the panel button at the top brings it back.
**?** lists every keyboard shortcut (also ⌘K → **Keyboard shortcuts**);
the board's and the task lists' are in [Boards](#keyboard-shortcuts).
Everything updates live: when someone else changes a shared workspace, you see
it without reloading.

## 3. Workspaces

**Create one.** Click **+** next to Workspaces (or **New workspace** in ⌘K):

1. Pick a **template** — **School** (classes, assignments, exams), **Work**
   (projects on a board, meetings), **Personal** (reminders, appointments, a
   journal), **Shared** (shopping, chores, a common calendar) or **Blank**.
2. Name it, pick a **colour** and an **icon**.
3. Choose its **modules**: each template starts with a few (Blank with
   **Overview**, **Tasks** and **Notes**), and the rest are one switch away —
   **Pages**, **Tasks** (as a list, a board or a timeline, with charts — see
   Tasks), **Calendar**, **Courses**, **Grades**, **Whiteboards**, **Sheets**,
   **Diagrams**, **Files**, **Habits**, **Journal**, **Goals**, **Bookmarks**,
   **Web tabs** and the **Focus** timer. You can change them any time
   (`⋯` → **Modules**).
4. **Start with examples** creates the template's lists (with their board
   columns, e.g. *To do / Doing / Handed in*), a welcome page and a first
   pinned note, in the language you use Orbit in.
5. **Create**.

You need the **Create workspaces** privilege (the `member` role has it). Without
it you only see workspaces you're invited to.

**Settings** (`⋯` next to its name → Workspace settings), three tabs:

- **General** — name, description, colour and icon (saved as you type);
  **Task key** (with Tasks on; owners) — the letters of its tasks' short
  ids, *WEB* in *WEB-12* (see [Short ids](#short-ids-web-12));
  **Archive workspace** (read-only, moved to Archived; **Restore workspace**
  brings it back); **Delete workspace** (type its name to confirm — everything
  in it is deleted for everyone); **Export workspace** (owners) — a
  `.orbit.zip` with everything in it, to [move it to another
  Orbit](#moving-a-workspace-to-another-orbit). Members who aren't owners see
  **Leave workspace** instead.
  When the assistant (Your settings → **The assistant (built in)**) is set up, **Assistant**:
  **The assistant can use this workspace** — off, it can't see or change
  anything in it, for anyone (apps through MCP still can); and
  **Instructions for the assistant** — told to it whenever a member asks
  something ("answer in Portuguese", "pages here are lesson plans").
- **Modules** — turn modules on and off (turning one off hides it; nothing is
  deleted) and drag them to change their order in the sidebar.
- **Members** — invite an existing account by **username or email** as
  **Owner**, **Editor** or **Viewer**; change roles; remove members.
  **Groups** below: add a group (made by an admin) as owners, editors or
  viewers, and everyone in it is a member — "through Design" under their
  name. Someone in a group *and* added themselves has the higher of the two
  roles; taking the group out leaves them their own. Someone in only through
  a group leaves when the group goes or they leave it.

### Moving a workspace to another Orbit

On the old one: Workspace settings → **Export workspace** downloads
`<name>.orbit.zip`. On the new one: **New workspace** → **Import a
workspace…** → choose the file → **Import**. It arrives as a new workspace
with you as its owner: its lists and tasks (sub-tasks, notes, tags,
assignees, comments), pages (links between them still work), notes, events,
courses with their timetable, your own grades and goals, and the files on
all of them. With **Add its members who have an account here** on, the
people found here (by username, then email) join with the roles they had;
who isn't found is left out — their comments keep their name. Not carried:
calendar subscriptions (their addresses are secrets — add them again), git
links, invite links, the trash, and other people's grades. Importing the same
file twice makes two workspaces.
- **Invite links** (under Members, for owners) — for people who don't have an
  account yet, or whose user name you don't know. Choose the role (**Editor**
  or **Viewer**), how long the link lasts (1 to 30 days) and how many people
  can use it (once by default), then **Make a link** and copy it — it is shown
  only that once. Whoever opens it sees the workspace and who invited them:
  signed in, **Join workspace** is one click; otherwise they **Create an
  account** right there (unless your instance signs everyone in with SSO —
  then they sign in and open the link again) or sign in and come back. The
  list shows each link's uses and expiry; **Revoke** ends one. A link stops
  working when it expires, is used up, is revoked, or when whoever made it is
  no longer an owner. Opening a link again when you're already in doesn't use
  it up (an editor link does raise a viewer to editor). The owners are told
  who joined.

| Role | Can |
|---|---|
| **Owner** | everything, including settings, modules, members, archive and delete |
| **Editor** | add, change and delete pages, tasks, lists, events and subscribed calendars |
| **Viewer** | read |

A workspace is **private to its members** — instance admins can't open it.
It always keeps at least one owner. The sidebar lists workspaces in the order
you created or joined them.

## 4. Today and the overview

**Today** (the top of the sidebar) greets you and shows, across every
workspace:

- **Today** — overdue tasks (red) and tasks due today, with a round checkbox
  to complete them and ⓘ for details;
- **Up Next** — this week's events by day (the one happening **now** is
  highlighted), including subscribed calendars;
- **This Week** — tasks due in the next seven days;
- **Jot something down…** — a quick note to your own [Quick Notes](#quick-notes-your-own);
- **Pinned Notes** — your pinned notes (click one to open it), and **Quick
  Notes**, the latest of your own;
- **Recent Pages** — the last pages edited;
- **Habits** — your [habits](#18-habits) that count today, each with a
  round tick in its colour (a weekly one says how many times this week);
  shown when you have some in a workspace with Habits on.

Tasks show only when they're assigned to you or to nobody. A workspace's own
**Overview** (click its name) shows the same for that workspace, plus a card
per module, its members and an **Invite** button for owners.

**Activity** (on a workspace's overview): what its members did, newest
first — added a task, completed some, added a page, a note or an event,
commented, joined. A run of the same thing reads as one line ("Ana completed
3 tasks") with the first few as links. It keeps 90 days; muting a workspace
silences its notifications, not this.

## 5. Pages

**Create** a page with **+** next to **Pages** in the sidebar, **New page** on
the Pages screen, or ⌘K → *New page here*. Hover a page in the tree for **+**
(a page inside it) and `⋯` (Add to Favorites, Duplicate, Copy link, Move to…,
Move to Trash). Drag pages in the tree to reorder them.

**Pages are Markdown** (GitHub-flavoured). A page opens as it **reads** —
rendered like a README on GitHub — and you can tick its checkboxes right
there. **Edit** (or the **E** key, or a double click) opens it for writing;
**Done** goes back to reading. A new page opens ready to write.

**Databases.** A page can be a **database** of the pages inside it — a
reading list, a set of projects, recipes. On an empty page pick **Database**
(next to the templates), or `⋯` → **Turn into a database** on any page (its
pages inside become the rows). Each row is a page of its own — open it to
write in it; its values show under its title.
- **Forms** (the clipboard button over the table): a form asks for some of
  the database's properties — and the row's name — in your words, with help
  under a question and some required; each answer is a new row. Your
  workspace's people answer it in Orbit (**Open the form**; viewers too).
  **Public** gives it a link anyone can answer, without an account (the
  owner can turn public forms off). **Taking answers** off closes it; the
  rows it made stay when it's deleted.
- **Properties** are the columns: **+** at the end of the header adds one;
  click a column's name to rename it, change its type, edit a select's
  options (click a colour to change it), hide it in this view or delete it.
  Types: text, number, select, multi-select, date, checkbox, person (a
  member), link and **formula**.
- A **formula** works itself out for every row, as in Excel: `=[@Price]*[@Qty]`
  (`[@Name]` is this row's value; a name without spaces works bare:
  `Price * Qty`), `=IF([@Done], 0, [@Hours])`, `=[@Due] - TODAY()` (days
  left), `=[@Name] & " (" & [@Status] & ")"`. `[Name]` without the @ is the
  whole column: `=ROUND([@Hours] / SUM([Hours]), 2)`. Excel's function
  names work in English or Portuguese (`SUM`/`SOMA`, `IF`/`SE`,
  `ROUND`/`ARRED`…) with `,` or `;` between arguments: SUM, AVERAGE, MIN,
  MAX, COUNT, COUNTA, COUNTBLANK, COUNTIF, SUMIF, AVERAGEIF, ROUND,
  ROUNDUP, ROUNDDOWN, INT, ABS, MOD, POWER, SQRT, IF, IFS, IFERROR, AND, OR,
  NOT, ISBLANK, ISNUMBER, CONCAT, LEN, LEFT, RIGHT, MID, UPPER, LOWER, TRIM,
  SUBSTITUTE, TODAY, DATE, YEAR, MONTH, DAY, WEEKDAY, DAYS, DATEDIF, EDATE
  and NETWORKDAYS. A mistake shows Excel's way: `#DIV/0!`, `#NAME?` (an
  unknown name), `#VALUE!`, `#REF!` (a formula that needs itself). Under the
  formula, click a property for its value on this row or a total of its
  column — sum, average, min, max, count (the same sums the totals row
  shows, but over every row, whatever the filter) — and the **Functions**
  row puts in the common ones with the cursor inside. Typing a function's
  first letters lists those that fit (Tab puts one in), and inside its
  brackets its arguments show, the current one in bold. Results that are
  numbers line up on the right, like number columns. Filters, sorts and boards
  use a formula's result like any value.
- **Totals**: the row under a table — click under a column for its **sum**,
  **average**, **min**, **max**, **count** or **empty** (numbers and
  formulas), how many are **checked** (checkboxes), or how many rows (the
  name column). Each view keeps its own; they count the rows shown, so a
  filter narrows them.
- **Values** are edited right in the table: type text and numbers, pick a
  date, tick a box, choose a person; a select or multi-select opens its
  options (type a new one to add it).
- **New** (or the last row) adds a row: type its name, Enter.
- **Views** are tabs above the table: **+** adds a **Table** or a **Board**
  (cards in a column per option of a select property — drag a card to
  another column to change it; `⋯` → **Group by** picks the property).
  Double-click a view's tab (or `⋯`) to rename or delete it. Each view keeps
  its own **Filter** (rules that must all hold: *contains*, *is*, *>*,
  *is before*, *in the next week*, *is checked*…), **Sort** (one property
  after another, ascending or descending) and **Properties** shown. A row
  added under a filter like *Status is Done* gets that value, so it shows.

Views and properties belong to the database, so everyone sees the same
ones. **Turn back into a page** keeps the rows as pages. Exported as
Markdown, a database page gets a table of its rows, and each row its values
under its title; Notion databases come in as databases (see Import).

**Excel, CSV and Google Sheets.** The spreadsheet button by **Filter** has
**Download as Excel (.xlsx)** and **Download as CSV** — the view's rows,
filtered and sorted, with its columns — and adds rows from a file or a
Google Sheets link: a *Name* column (or else the first) names them, the
other columns fill the properties of the same name (a new option is added
to a select when needed), and columns it doesn't have become new
properties (numbers, dates, yes / no, choices or text, as they look).
Rows come in below the others, up to 2,000 at a time.

**@-mentions.** Type **@** in either editor for people, pages and dates:
- a **person** of the workspace goes in as `@username` — they're told
  (in the bell, and where they get comments), once per page;
- a **page** goes in as a link to it; clicking it opens the page here;
- a **date** — *today*, *tomorrow*, *yesterday*, a weekday (*friday*,
  *sexta*) or one written out (*2026-11-05*) — goes in as `@2026-11-05` and
  reads as a chip (*Thu 5 Nov*) that opens the calendar on that day.

It's all plain Markdown, so it reads the same anywhere. At the bottom of a
page, **Linked from** lists the pages that link to it, and the tasks whose
notes do.

**Templates.** A new, empty page offers **Start with**: **Meeting notes**
(agenda, notes, decisions, action items), **Class notes** (key ideas,
questions, a summary, what to review) or **Weekly review** (what went well,
what didn't, next week's priorities) — and any page of the workspace made a
template. Pick one and it fills the page (and its title, if it has none);
start typing instead and the choice goes away. To make your own, write a
page and choose `⋯` → **Use as a template** (again to stop). In a template's
title and text, `{{date}}`, `{{time}}`, `{{weekday}}`, `{{week}}` (ISO week
number), `{{monday}}` (this week's Monday), `{{year}}`, `{{iso}}`
(2026-10-23), `{{me}}` and `{{workspace}}` are filled in when it's used —
*Standup {{weekday}}* becomes *Standup Friday*. A template page's icon and
cover come along too.

You write in one of two editors, and switch any time with **Visual |
Markdown** at the top while editing. Your default is in **Settings →
Language & time → Edit pages in**. Others can use the other editor on the
same page: it's the same Markdown.

- **Visual** — like Notion. Type **/** on an empty line for the block menu:
  text, headings 1–3, to-do list, bulleted and numbered lists, quote, code
  block, divider, table, callout. Markdown shortcuts work too (`# `, `- `,
  `[] `, `> `, ``` ``` ```). Select text for the formatting bar: bold, italic,
  underline, strikethrough, code, highlight, link (⌘K), and turn into text or
  a heading. A **callout** is one of GitHub's five alerts — note, tip,
  important, warning, caution (click its icon to choose).
  Point at a block and a **handle** shows on its left: **+** adds a block
  under it (the **/** menu opens), and **⋮⋮** — drag it to move the block
  anywhere in the page, or click it for the block's menu: **Turn into**
  (text, a heading, a list, a to-do list, a quote, code, a callout),
  **Colour** (blue, green, purple, yellow or red: a callout of that kind, so
  the page stays plain Markdown; no colour takes it out again),
  **Duplicate**, **Move up**, **Move down**, **Delete**.
- **Markdown** — the page's source, coloured as you type. Enter continues a
  list, task or quote (an empty item ends it), Tab / ⇧Tab indent, ⌘B ⌘I ⌘E
  ⌘K make bold, italic, code and a link of every selection. It edits like
  Visual Studio Code — see below.

**Editing like VS Code.** The Markdown editor, task notes, the journal and
the text of notes and Quick Notes take Visual Studio Code's keys (⌘ on a
Mac, Ctrl elsewhere; ⌥ is Alt):

| Keys | Does |
|---|---|
| ⌥-click | another cursor (as many as you like); Esc goes back to one |
| ⇧⌥-drag | a box (column) selection |
| ⌘D | add the next occurrence of the selection (again: the one after) |
| ⌘⇧L | select every occurrence |
| ⌘⌥↑ / ⌘⌥↓ | a cursor on the line above / below |
| ⇧⌥I | a cursor at the end of each selected line |
| ⌥↑ / ⌥↓ | move the line (or lines) up / down |
| ⇧⌥↑ / ⇧⌥↓ | copy the line up / down |
| ⌘⇧K | delete the line |
| ⌘L | select the line (again: the next) |
| ⌘↵ / ⌘⇧↵ | a new line below / above (in a note ⌘↵ saves it) |
| ⌘] / ⌘[ | indent / outdent |
| ⌘/ | comment out (`<!-- -->` in Markdown) |
| ⌘C / ⌘X with nothing selected | copy / cut the whole line |
| ⌘U | undo the last cursor move |
| ⌘F, ⌘⌥F | find, and replace (match case, whole word, regular expression); F3 / ⌘G the next |
| Ctrl-G | go to a line |

Typing, pasting, ⌘B and Tab work at every cursor at once. Esc then Tab
moves on to the next field (Tab alone indents).

What Markdown has no syntax for is written the way GitHub shows it:
highlight as `<mark>…</mark>`, underline as `<u>…</u>`, callouts as
`> [!TIP]`. Markdown the visual editor can't edit — HTML blocks like
`<details>`, `<kbd>`, footnotes — is kept exactly as written and shown in it
as grey source. When the visual editor saves, the Markdown is tidied into one
style (`-` bullets, `**bold**`, one blank line between blocks).

Add an **icon** (emoji) and a **cover** (gradient or colour) from the header.

**Tags and properties.** Under a page's title: **+ Tag** adds a tag (type
it, or pick one the workspace has; Enter adds, Backspace removes the last)
and **+ Property** adds one of the page's own properties — a name and its
kind: **Text**, **Number**, **Date**, **Checkbox** or **Link** — whose
value you set right there. Any page has them (a database's rows have the
database's columns too). A tag is a link: it opens **Pages** showing the
pages with it; **Pages** has a bar of the workspace's tags (most used
first) to pick from, and `#word` in its filter looks among tags. ⌘K finds
pages by their tags and their properties' values. Downloaded as Markdown
(and in the Markdown zip), a page's tags and properties are its file's YAML
header — as Obsidian keeps them — and Markdown files brought in with one
get them back.

**As files.** A page's `⋯` → **Download as Markdown** (a `.md` with the title
as its first heading), **Copy as Markdown**, or **Download as PDF**: the
page on white with its title, the workspace and the date, as a `.pdf` file
(the text stays text, the links work). Its pictures are in it; for the
sheets, diagrams and whiteboards shown in the page you choose (and the
choice is remembered): **Sheets and diagrams drawn in** — a diagram or a
whiteboard as its picture, a sheet as a compact table (its column letters
and row numbers, only the rows and columns that hold something, at most 60
by 12), each in the middle of the page with its title kept with it — or
**Sheets and diagrams as links**, just their names, linked. **Download as
Word (.docx)** makes the same as a Word document (Word's own Title, Heading
and List styles, tables, pictures, links), with the same choice. On the Pages screen, **Export as Markdown (.zip)** downloads
every page as `.md` files in folders that follow the page tree — ready to
keep in git.

**Import** (on the Pages screen) brings pages in from elsewhere — pick the
files, or a `.zip` of them:
- **Markdown**: `.md` or `.txt` files; a first `# Heading` becomes the title.
- **Notion**: in Notion, `⋯` → **Export** → *Markdown & CSV*, with sub-pages,
  and pick the `.zip` you get (a zip inside it is opened too). The page tree
  comes along, Notion's ids leave the names, links between the pages point
  at the new ones, and pictures and files are uploaded to their page. A
  database comes in as a database: its columns as properties (numbers,
  dates, checkboxes and selects recognised), its rows as pages inside it
  with their values.
- **Apple Notes**: the Notes app itself only exports PDFs — export your notes
  as HTML or Markdown with an app such as *Exporter*, or ask Apple for a
  copy of your iCloud data (privacy.apple.com; Notes come as text files).
  Folders become pages with the notes inside; checklists keep their boxes;
  pictures in the notes (and files next to them) are uploaded.

It says how many pages and files came in, and names any file it couldn't
read.

**Saving** is automatic; the header says *Saving…* / *Saved* / *Edited … by
…* — click it (or `⋯` → **Page history**) for the page's history. ⌘S saves at once.

**Who's here.** At the top of a page (and of a sheet, a diagram, a
whiteboard), a dot with the initials of each other person who has it open
now — ringed when they're editing; hover for their name.

**Editing together.** Editing in the **Visual** editor, everyone editing the
same page edits it at once: each one's typing shows on the others' screens
as it happens, with their cursor and name in their colour. Nobody overwrites
anybody; the page saves once for everyone (by the first one there editing),
and its history keeps those saves. Saved another way meanwhile — in the
**Markdown** editor, by an assistant through the API, a version put back —
the people editing start again from that, with what they typed before it
kept in the history. (The Markdown editor still edits on its own: if
someone else saved the page while you were editing there, a banner says
**Someone else changed this page**: **Load theirs** — drops your unsaved
edits — or **Keep mine**, saving yours over theirs.)

**More blocks.** Type **/** for: **Toggle section** (a title that folds
what's under it when reading), **2 columns** / **3 columns** (side by side;
stacked on a phone), **Sub-pages list** (the pages inside this one, kept
up to date) and **Status** (a coloured badge — click it to change its words
and colour). In the page's Markdown they're written the way GitHub shows
them: `<details>`, `<div data-columns>`, `::pagetree`, `<span
data-status>`. Pasting from Google Docs, Word or Excel keeps bold, italics,
links, lists and tables.

**Glossary.** `⋯` → **Use as a glossary** on a page whose lines say
"**Term** — what it means" (or "**Term**: …", or a heading with a paragraph
under it): wherever the workspace's other pages use one of its terms, it's
underlined with dots, and pointing at it explains it.

**Recent changes (undo).** In Pages, **Recent changes** lists what you did
to pages in the last two weeks — made, moved, renamed, copied, put in the
trash — and **Undo** puts each back: a page made or copied goes to the
trash, a move or a rename goes back, a page from the trash comes out. If
the page changed since (someone wrote in it, it moved again), it asks
first.

**Side panel.** Wherever something is open, on the right (as Folio's): the
graph of what's open — a page, a sheet, a diagram, a whiteboard, a task
list, a folder — 1, 2 or 3 links deep, ⤢ for the whole graph (screens with
nothing open, such as Today or a workspace's home, have no panel); on a
page also its **outline** (its
headings, click one to go there) and its **notes** (its callouts and
checklist items; tick a box right there when you can change the page).
Each part folds. It opens by itself on a wide window (1440 px or more);
the tab at the right edge (or the list button on a page) opens it, ✕
closes it, and it stays as you leave it. On a narrower window it slides
over the page.

**Who can see a page.** A page's `⋯` → **Who can see it…**: **Everyone in
the workspace**, or **Only some people** (you, and whom you tick). It
counts for the pages inside it too; under a restricted page a page is seen
only by the people both let in — never more. To the others it isn't there:
not in the pages, search, Home, backlinks, the graph, files or exports. A
lock marks it in the sidebar and in its header. If none of the people it
lets in are left in the workspace, its owners see it.

**Share with a link.** A page's `⋯` → **Share with a link…** → **New link**
makes a link that opens the page to anyone who has it — no account. **Can
read** or **Can edit** (a guest edits the page's Markdown and saves; if
someone saved meanwhile, theirs is kept and the guest is told); **Pages
inside too** opens the pages under it as well (listed beside it); and how
long it works (until taken back, or a day, a week, a month). Guests see the
sheets, diagrams, whiteboards, pictures and files shown in those pages —
nothing else of the workspace. Take a link back (🗑) and it stops at once.
Each link also has a **For AI agents** address: the same page as clean
Markdown (`…/api/v1/shared/<link>/markdown`; with the pages inside, all of
them in one document) — a sheet as a Markdown table, a Mermaid diagram as
its code, links to the shared pages leading to their Markdown — for an
assistant or a script to read without an account.
The owner can turn guest links off for the whole Orbit (Owner → Feature flags).

**Publish as a website.** A workspace's owners can publish some of its pages
as a read-only website anyone can read, without an account: workspace
settings → **Publish**. Tick the top-level pages it shows (each with the
pages inside it, in the sidebar's order), turn on **Published** and
**Save**. It lives at `<your Orbit>/site/<address>` (the address starts as the
workspace's name, and can be changed), with the pages down the side, a
**search** across them, and the sheets, diagrams, whiteboards, pictures and
files they show. **Restricted** and **locked** pages never go on it, nor
what's inside them. Optionally:

- **Title**: the site's name (the workspace's, if empty).
- **Its own domain**, e.g. `docs.example.org`: point it at your reverse proxy
  and send it to Orbit like Orbit's own address (see
  [reverse proxies](reverse-proxies.md#a-websites-own-domain)); there only
  the website is served — no sign-in, nothing else of Orbit.
- **Let search engines list it**: off, they're asked not to (as guest links);
  on, they get a sitemap (`/site/<address>/sitemap.xml`, or `/sitemap.xml`
  and `/robots.txt` on its own domain).

Turn **Published** off and it stops answering at once (the settings stay). The
owner can turn websites off for the whole Orbit (Owner → Feature flags).

**Pages in a Git repository.** Workspace settings → **Publish** → *Pages in a
Git repository* copies the workspace's pages into a folder of a repository on
GitHub, GitLab or a Gitea / Forgejo server, as your own account there
(connect it first in Settings → Git): pick the server, the repository
(`owner/name`), the branch and the folder. Each page becomes
`<title>.md` (its sub-pages in a folder `<title>/` beside it), with its title,
id, dates and tags at the top; links between pages point at the files, and
the pictures and files in the pages go into `_files/`. Every copy is one
commit, writing only what changed. With **Copy by itself** it runs a few
minutes after the pages change; **Copy now** any time. It goes one way: what
is changed in the repository is overwritten by the next copy, and files the
copy didn't write (a README) are left alone. Restricted and locked pages, and
templates, stay out.

**Pasted in Slack, Teams or a chat**, an Orbit link shows a small preview: a
guest link shows its page's title and first words (it's public by your
choice); any other link shows only your Orbit's name and icon — never what's
behind it, since whoever sees the chat may not be allowed to open it. Set
`PUBLIC_URL` so the preview's links and picture point to the right address.

**Page history.** Every save of a page is kept, with who saved it — the
last 50 of each page, or as many as the owner sets (Owner → Page history,
5 to 1000). The history
lists them by day; pick one to read it as it was, with what changed since
the version before marked — added in green, removed in red (**Show
changes**). **Restore this version** puts it back (what the page was stays
in the history). Tick up to five versions — or add other pages as they are
now (**Compare with another page**) — and **Compare** shows them side by
side, each marked against the first. Deleting a page for good deletes its
history.

**Images and files.** Paste or drop an image or a file into a page (in
either editor), or type **/** → **Image or file**. An image shows in the page;
any other file becomes a link (📎) that downloads it. They're kept by Orbit
with the page — only the workspace's members can open them — and the page's
Markdown links to them; **Export** puts them in the zip next to the pages.
At most 25 MB a file (the owner can change it).

**Sheets, diagrams and whiteboards in a page.** Type **/** → **Sheet**,
**Mermaid diagram**, **draw.io diagram**, **Sketch** (a quick drawing with
Quick Draw's pens) or **Whiteboard** (the kinds the workspace has turned on) and a new one, named after the page, goes in at
that line and opens at once in a big editor over the page; **Done** puts it
back, shown in place. **/** → **Existing sheet, diagram or whiteboard**
picks one there is. Double-click one in a page (or its ⤢ button) to open
it over the page again — a whiteboard opens to look at (**View**), **Edit**
to draw. Each stays a document of its own (in its module, in Files and in
folders), so it can be in several pages and downloaded; in the page's
Markdown it is its link alone on a line, and pasting such a link shows it
too.

**Pages inside** a page are listed under it, with **Add a page inside**.

**Graph.** In the side panel, a small graph shows what the page links to
and what links to it — 1, 2 or 3 links deep (your choice is remembered); a
click on a dot opens that one, ⤢ opens the workspace's. **Graph** (in Pages,
in Files, or ⌘K) shows everything in the workspace and how it connects:
pages, sheets, diagrams, whiteboards, task lists, folders and the people
pages @-mention, joined by links (thicker when shown in the page), mentions
(dotted), sub-pages and what's in which folder (dashed). A task's links
count as its list's. Point at a dot to light it and its neighbours; drag to
move around, the wheel or the buttons to zoom; the kinds at the top show or
hide each kind; **Find by name** dims the rest. Files' details show the
small graph of a file or a folder too.

**Pages screen** (Pages in the sidebar): every page as a grid or a list,
sorted by **Recently edited** or **Title**, with a filter. **Trash** keeps
deleted pages (and the pages inside them) for **30 days**: **Restore**, or
**Delete for good**.

## 6. Notes

**Notes** are quick sticky notes: a few lines or a checklist on a coloured
card, for what you'd jot on a Post-it. Longer writing belongs in a page.

- **Take a note…** at the top: type a title and text, or click ☑ for a
  checklist. A click outside, **Close**, Esc or ⌘↵ adds it.
- **Images and files on a note:** open the note and use 📎 (or drop files on
  it). The first image shows on top of the card; other files are counted at
  its bottom.
- In a **checklist**, Enter adds an item, Backspace on an empty one removes
  it, and ticked items move under *N checked items*. Tick items right on the
  card.
- Hover a card for its tools: **pin** (pinned notes come first, and show on
  Today), **colour**, **checkboxes on / off** (a text becomes a checklist line
  by line, and back), and `⋯` → **Turn into page**, **Turn into tasks** (each
  open item or line becomes a task in the first list), **Copy text**,
  **Delete** (with **Undo** for a few seconds).
- **Turn into page** keeps the note as you wrote it: line breaks stay, lines
  starting with "- ", "* " or "•" become a list, "1. " a numbered one,
  "[ ] " / "[x] " tasks, "# " a heading, "> " a quote, web addresses
  links, a block between ``` lines code (as written, spaces and all) and
  `this` inline code. Anything else stays the text it was (a "*" is a star).
  The note's drawing comes too: a whiteboard of that workspace ("Drawing —
  the note's title"), shown on the page under the text.
- Click a card to open it larger; it saves as you type. **⤢ Bigger** (in its
  toolbar, and in the Quick Note box) opens notes wide, with room to write;
  **Smaller** goes back. It's remembered on this device. Emptying a note and
  closing it deletes it.
- **Draw** (🖌 in an open note): a drawing on the note — Excalidraw, nearly the
  whole window (see [Whiteboards](#14-whiteboards)); **Done** closes it, and
  its picture shows in the note and on its card (click it to draw more).
  **Remove the drawing** takes it off.
- **Remind me** (🔔+ in an open note): later today, this evening, tomorrow at
  9, next week, or a date and time. You get a reminder then (in the bell, on
  your devices); the note shows when, and the card too. ✕ takes it off. In a
  shared workspace's note, the reminder is yours alone.
- **Drag** cards to reorder them (between Pinned and Others to pin or unpin).
- **Search notes** and the colour dots at the top narrow the wall.

**Sums in notes**, as in iPhone's Math Notes: end a line with **=** and its
answer shows after it (`120 + 35 =` → 155); **Tab** writes the answer in.
Name a value on its own line and use it below (`rent = 650`, then
`rent * 12 =`); names can be a few words (`per person`). It knows + − × ÷
`*` `/` `^`, brackets, percentages (`80 + 10%` is 88, `20% of 80` is 16),
decimals with a dot or a comma (answers follow the note), and a currency sign
(€ $ £). Words before the sum are fine (`March: 650 * 3 =`). The cards show
the answers too, and the same works in **pages** (each paragraph, list item
or heading is a line; code blocks are left alone) and in **task notes**.

**Colours, as an editor shows them** (VS Code's way): a note is coloured by
what its text is, as you type and on its card.

- **Markdown**: headings, **bold**, lists, quotes and links in their colours,
  with the marks kept as written. A block between ``` lines is in a
  monospaced font with its code coloured: in the language named after the
  opening ``` (```` ```python ````), or the one the code clearly is (a line
  of shell is enough).
- **Code**: a note that is all code — JSON, YAML, a shell script, SQL,
  Python, Go, a Dockerfile, an nginx config… — reads like an editor:
  monospaced, coloured, indentation kept.
- **Plain text**: anything else, as before (sums work in every kind).

The kind is **guessed** from the text a moment after you stop typing; short
or unclear notes stay plain. The corner of an open note says which it is
(*Markdown*, *JSON*, *Plain text*…): click it to choose another, or **Detect
automatically** to go back to guessing. The choice is kept with the note.
**Turn into page** makes a code note one code block of its language.

### Locked notes and pages

Like a locked note on an iPhone: **⋯ → Lock** on a note or a page keeps its
text to you, encrypted with **your lock PIN** — even in a shared workspace.
The first time, Orbit asks you to set the PIN (Settings → **Locked notes and
pages**); after that one PIN locks and opens everything you lock.

- **What's encrypted:** a note's text and checklist, a page's text. It's
  encrypted **in your browser**; Orbit keeps only that. When you lock
  something, Orbit throws away its readable text, its search words, a page's
  history and its editing-together copy. Nobody can read it without your
  PIN: not the others in the workspace, not an admin, not a backup, search,
  the assistant or an app through MCP.
- **What isn't:** the title (it still shows, with a lock), a note's colour
  and pin, attachments and a note's drawing.
- **Opening it:** click it and enter your PIN. It stays open in that tab
  while you use it — until you reload, choose **Lock again** (Settings), or
  leave it alone for 10 minutes. Edits save encrypted. A locked page is
  edited by you alone (not together), and can't be shared by link, exported,
  made a template or a database.
- **Others** in the workspace see only that it's locked; they can't open,
  change, move or delete it.
- **⋯ → Remove lock** makes it ordinary again (readable to Orbit, searchable).
- **Forgot your PIN?** It can't be reset — that's the point. **Forget PIN**
  in Settings deletes the key and what it locked (locked notes are deleted,
  locked pages go to the trash, still locked).
- Locking needs Orbit opened over **HTTPS** (or on localhost): browsers only
  encrypt on a secure page. Over plain http Orbit says so.

### Quick Notes (your own)

**Quick Notes** (under Today and Calendar in the sidebar) is your scratchpad:
notes that belong to no workspace and only you see — for what comes up in the
moment. Jot one from anywhere:

- **Jot something down…** at the top of **Today**;
- the **+** on **Quick Notes** in the sidebar, or **⌥N** (Alt+N on Windows and
  Linux) on any page, or ⌘K → **Quick note**;
- the box on the Quick Notes page;
- **from another app on your phone** — see below.

**Share into Orbit**: on Android, once Orbit is installed (Chrome:
**Install app**), it's in the share sheet: share a link or text from any app
→ **Orbit**, and it's saved as a Quick Note, which opens (the title, the
text, the link once). Not signed in: sign in and it carries on. iPhone and
iPad don't let web apps into the share sheet; make a **Shortcut** instead
(Shortcuts → New → *Receive* **URLs and Text** from the **Share Sheet** →
**URL Encode** the input → **Open URLs**
`https://your-orbit/share?text=` followed by the encoded input), and it's in
the share sheet as that shortcut. Any address of the form
`/share?title=…&text=…&url=…` does the same.

They work like any notes (pin, colour, checklist, search). Today shows the
latest ones; pinned ones join **Pinned Notes**. When you know where one
belongs, `⋯` → **Move to…** a workspace you edit (or back to Quick Notes), or
**Turn into page** / **Turn into tasks** and pick the workspace.

### Quick Draw (your own)

**Quick Draw** (under **More** in the sidebar) is the same for drawing:
your own sketches, in no workspace, that only you see. Its **+** opens a new
one straight away (or ⌘K → **New sketch**). Sketches have a canvas of their
own, made for drawing by hand (whiteboards stay on Excalidraw, for diagrams;
sketches made before this canvas keep opening in Excalidraw). It saves as you
draw; Quick Draw lists them with their pictures (name, rename, delete).
**Move to…** (a sketch's `⋯`, or the button at the top of an open one) puts
it in a workspace that has Whiteboards, as one of its whiteboards — and a
whiteboard moves the same way to another workspace or back into your Quick
Draw (in a workspace's file browser: **Move to another workspace…**).

- **Pens**: pen, pencil (a rougher edge), marker, highlighter (see-through,
  it doesn't hide what's under it) and brush (thin at both ends). With a
  stylus (Apple Pencil, a Wacom pen…) they get thicker the harder you press.
  The slider sets the size (also `[` and `]`).
- **Colour**: the round button — a square of shades with a hue strip, the
  colour's code (`#ff3b30`), how see-through, the eyedropper (anywhere on
  the screen where the browser allows it, else a click on the sketch), the
  standard colours, the last ones you used, and **My colours**: **+** keeps
  the current one; they follow you to other devices (right-click or **×**
  forgets one).
- **Hold to snap**: finish a line and hold still a moment — a wobbly line
  becomes straight, a round loop a circle or ellipse, three corners a
  triangle, four a rectangle.
- **Eraser**: **Part** rubs out just what it touches (a line rubbed in the
  middle becomes two); **Whole line** wipes every line it touches, as
  Excalidraw's eraser does — the ring turns red. Pick one in the toolbar
  (remembered on this device), or **hold Shift** while erasing for the other.
- **Lasso**: draw round strokes or pictures to choose them; drag them to
  move them, or **This colour** (recolours them to the current colour),
  **Duplicate**, **Delete** (or the Delete key).
- **Bucket**: click inside a shape and what its lines close off fills with
  the current colour (and see-through setting), under the lines. Small gaps
  in a line still count as closed; it fills what's on screen, so zoom out
  first for a big shape. Fill a filled area again to change its colour (on
  top; ⌘Z takes it back).
- **Paper**: plain, lined, squared or dotted, in white, cream or night.
- **Layers**: you draw on the highlighted one; show, hide, rename (double
  click), reorder, make see-through, delete. **Put a picture or a PDF page
  under the ink** puts a photo, or the page you choose of a PDF, on a layer
  of its own just under the one you draw on, so the ink never touches it.
- **Moving around**: scroll or drag with the hand (or hold Space), pinch or
  ⌘-scroll to zoom; the percentage shows it all.
- **On a tablet**: once you've drawn with a stylus, fingers only move and
  zoom the paper, so your palm can rest on it. Tap with two fingers to undo,
  three to redo.
- **Full screen**: the last button at the bottom right — the sketch fills
  the whole screen, with its tools (on an iPhone, the whole window). Esc or
  the button again leaves.

Keys: P pen, N pencil, M marker, H highlighter, B brush, E eraser, L lasso,
G bucket, I eyedropper, ⌘Z / ⌘⇧Z undo and redo.

## 7. Tasks

**Views.** A workspace's tasks are one place, shown four ways — the switch
at the top of each: **List** (this section), **Board** (columns, see
Boards), **Timeline** (a Gantt chart, see Timeline) and, beside them,
**Charts**. Each list opens in the view you last showed it in (kept on your
account, so on every device): a project as a board, the shopping as a list.
**Today**, **Scheduled** and **All** can be a board too — a column per list,
their open tasks (open a list to move its cards between its columns) — and
a timeline; **Completed** and smart lists you saved are lists only. (Board,
Timeline and Charts used to be modules of their own: a workspace that had
any of them has Tasks, and their old addresses still open.)

The **Tasks** screen has two panes (two screens on a phone):

- **Smart lists**: **Today** (overdue and due today), **Scheduled** (with a
  date, by day), **All** (open, by list), **Completed** (by day completed).
- **My Lists**: the workspace's lists with their colour, icon and open count.
  **Add List** creates one (name, colour, icon, and its columns — see Boards).
- **Archive** a list you're done with but want to keep (a finished project):
  the pencil (**Edit list**) → **Archive**. It leaves My Lists, the board,
  the timeline, the charts, Today, the calendar (and calendar feeds) and
  reminders; its tasks stay, and search still finds them. **Archived lists**
  under My Lists unfolds them: open one to read it (no new tasks there), and
  **Restore** brings it back as it was. A list linked to a repository stops
  syncing while archived.

**Add a task**: **New Task** at the bottom of a section, type, Enter (the
field stays for the next one). **Quick add** reads, in English or Portuguese:

| Type | Gives |
|---|---|
| `today` / `hoje`, `tomorrow` / `amanhã`, `next week` / `próxima semana`, a weekday (`friday`, `sexta`) | the due date (a weekday means the next one) |
| `14:30`, `9h`, `2pm`, `at 18:00` / `às 18h` | the due time (today if no date) |
| `!`, `!!`, `!!!` | priority low, medium, high |
| `#maths` | a tag |
| `every day`, `every week`, `every month`, `every year` / `todos os dias`, `todas as semanas`… | repeats (also `daily`, `weekly`, `diariamente`, `semanalmente`… after the first word) |
| `every other Tuesday`, `every Monday and Friday`, `every weekday` / `terça sim, terça não`, `todas as quintas`, `dias úteis` | repeats on those days |
| `every 3 days`, `every other week` / `de 15 em 15 dias`, `a cada duas semanas`, `quinzenalmente` | repeats every so often |

So *Essay tomorrow 14:30 !! #maths* is "Essay", due tomorrow at 14:30, medium
priority, tagged maths. *Bins every other Tuesday 8h* repeats every second
Tuesday at 08:00, from the next Tuesday (today, if it is one). A repeat with
no date starts today, or on its first day. The task's **Repeat** shows the
rule in words ("Every other Tuesday").

**Complete** with the round checkbox (it fades after a moment; the eye button
shows or hides completed tasks). **Click a task** (anywhere but its
checkbox) to open its details — rename it there, in the title. At the top:
its short id, its list, the title, **Add notes…**, and a bar that says how its date stands
(*Overdue by 4 days* in red, *Due today*, *Due in 3 days*, *No date*) with
**Today**, **Tomorrow** and **Next week** to set it. Then:

- **Schedule** — **Dates** (the start, then the due date: click either to
  change or remove it), **Time** (**Add time**), **Repeat** (every day,
  weekday, week, 2 weeks, month, year).
- **Planning** — **Status** (pick one of its board's columns), **Priority**,
  **Estimate** (any length: hours and minutes, up to a week), **Exam** (in school
  workspaces), **List**, **Goal**, **Waits on**.
- **People & tags** — **Assignees** (one or several members — each gets the
  reminders; **+** adds one; alone in a workspace, **Invite people** opens
  its Members) and **Tags**.
- The git issue (where git is on) and **Sub-tasks**: click one's name to
  fix it (Enter keeps it, Esc puts it back), and drag one by its grip
  (⋮) into another order.

At the bottom: **Delete** (it deletes the task's files too) and **Start
focus** (a focus session on it at once, with the length you picked last —
in workspaces with the Focus timer; otherwise **Done**).

A task with sub-tasks shows a bar of how many are done (*1/3*) at the end of
its row; the sub-tasks stay folded under it until you click the bar, and the
ones you open stay open (in that browser).

**Activity** (beside the details on a wide window, as in Planner — it stays
in view while the details scroll; under them when narrow) is the task's
story, oldest first: who created it, what changed and what it was before
(*Priority: low → high*, *moved: To do → Doing*, the tags added and taken
off, the estimate, the sprint, the parent task; **Hide changes** leaves
only comments and files), its sub-tasks added, done and reopened, the **files** put on it (images as thumbnails;
click one to open it, **✕** removes it) and the **comments**. The box at the
bottom writes a comment — any member, viewers too — in Markdown; type **@**
to mention someone (pick them from the list); **⌘↩** or **Send** sends it.
Drop files on the box, or use its clip, to attach them to the task. The task's assignees, whoever made it and those who
commented before are told of a new comment; someone you @mention is told
they were mentioned. **✎** changes your own comment (it says *edited*); **🗑**
deletes it — owners can delete anyone's. The notification kind **Comments
and mentions** is in Settings → Notifications.

An edit of the notes says **show the change**: it opens the old and the new
text line by line, what went in green and what came out struck through.
Edits by the same person within ten minutes count as one. (Changes made
before 0.16.0 say only what the task became.)

**Notes** are Markdown, as pages are: **bold**, lists, `- [ ]` checklists,
links, code, quotes. They read rendered — tick a checklist's boxes right
there — and a click on the text (or a double click) shows the source to edit;
click outside, or **Esc**, to save. The notes box is always the same height,
empty or long, so the fields below stay put. Longer notes fade out at the
bottom and scroll inside it; **Show all** under them opens the box to fit
them all (**Show less** shrinks it back).
The task list and the board show the notes' first line as plain text. A task linked to a git issue keeps the
issue's body here, so it reads the same as on the server.

**Estimates**: how long a task should take — **Estimate** in its details,
or type it in quick add with a tilde: *Report ~2h*, *Call Ana ~15m*,
*~1h30*. It shows on the task's row, and the week planner uses it.

**Repeating tasks**: completing one moves it to its next date (counted from
its due date, like Apple Reminders) instead of closing it.

Inside a list, tasks are grouped by status (the list's open columns); drag
them to reorder or move between statuses. **Group by** at the top groups a
list (or All) by **due date** (overdue, today, this week, next week, later,
no date), **priority** or **person** instead; a task added under a group gets
its priority, person or date.
The same menu **sorts** the tasks within each group: **Default** (the
order you dragged them into, or by date), **Name (A–Z)**, **Newest first**
or **Oldest first** (by when they were added). The button shows the sort
(*Status · A–Z*); sorted, they can't be dragged. Both are remembered in that
browser. Sub-tasks keep their own order.

**Filter** (at the top of Tasks, Board, Timeline and Charts) narrows the tasks
by keyword, **due** (overdue, today, this week, next week, later, no date),
**progress** (not started, in progress, completed), **priority**, **assigned
to** (me, unassigned, a member), **tags** and **lists**. Choices of one kind
are "any of"; kinds combine. A workspace has one filter, kept in your browser
and shared by the four views; the badge shows how many kinds are on and ✕
clears it.

**Smart lists** keep a filter with a name. Set a filter, then **Save as smart
list…** at the bottom of its popover (or **Add Smart List** under My Lists);
give it a name, colour and icon. It shows under **Smart Lists**, next to
Today and Scheduled, with how many open tasks match. Open it and the tasks
that match show grouped by list (or **Group by** as usual); the **Filter**
button now changes the smart list itself, saved as you go, so it's the same
on your other devices. A task added in a smart list gets its tag, its one
priority and its one person, so it shows there. The pencil renames it,
changes its look, or deletes it (the tasks stay).

A smart list is yours alone unless you turn on **Share with the workspace**
(editors and owners can): then every member sees it, and you and the
workspace's owners can change it. If you leave a workspace, your own smart
lists go; shared ones stay. They travel with a workspace's export.

**Start date.** Besides its due date a task can have a **Start date** (in its
details): when work on it begins. Lists then show it as a span (*Mon –
Friday*), and the Timeline draws a bar from start to due. A start after the
due date moves the due date along (and the other way round); a repeating
task's start moves with it.

### Short ids (WEB-12)

Every task has a **short id**: its workspace's **key** and a number —
*WEB-12*, the twelfth task made in it. The key starts as the workspace
name's initials (*Web Launch* → *WL*; a one-word name, its first three
letters), one your other workspaces don't have; the owner changes it in
Workspace settings → **Task key** (a letter, then up to five letters or
digits). Changing it changes every id; the numbers stay. A task keeps its
number when it moves to another list, and a deleted task's number is never
given again. A task linked to a git issue shows its **#123** too.

The id is on each card of the Board and at the top of the task's details:
click it there to copy a link, `https://<your Orbit>/t/WEB-12`, that opens
the task (when two of your workspaces share a key, the link asks which).
⌘K finds a task by its id (*web-12* works too), and the
[assistants](#25-your-settings) and the API take it wherever they take
a task.

### Git: issues as tasks

Connect your account on **GitHub**, **GitLab** or a **Gitea** / **Forgejo**
server first, in **Settings → Git**. Where the owner set it up, click **Sign in
with \<server\>**: you sign in on the server, approve Orbit, and come back
connected — nothing to copy. Otherwise give the server's address and a
personal access token:

- **GitHub** (the **GitHub** button fills in `https://github.com`; a GitHub
  Enterprise server's address works too): a *fine-grained token* (GitHub →
  Settings → Developer settings → Personal access tokens) with the
  repositories you want and *Issues: read and write*, *Metadata: read* — or a
  classic token with the *repo* scope.
- **GitLab** (the **GitLab** button fills in `https://gitlab.com`; a
  self-managed GitLab's address works too): a *personal access token*
  (your avatar → Preferences → Access tokens) with the *api* scope.
- **Gitea / Forgejo**: make one in the server's *Settings → Applications*
  with *issue: read and write*, *repository: read*, *user: read*.

Orbit acts as you, with your account; everyone connects their own.

**A list from a repository.** **Add List → From a Git repository…**, pick
the repository and how its issues are laid out:

- **Open and closed** — open issues in one column; closed ones are done.
- **Labels as columns** — pick labels (in order) that are steps, like
  *Doing* and *Review*; an issue sits in its label's column (or **Open**
  with none of them), and moving the task changes its label.
- **Project board** — one of the repository's boards, with its columns
  (Gitea servers whose API has project boards; the sheet tells you
  otherwise). On **GitHub**, a project board linked to the repository: the
  options of its **Status** field are the columns, and moving a task sets
  its issue's Status (adding it to the board if needed). The account needs
  GitHub's `project` scope — signing in with GitHub asks for it (sign in
  again if the account was connected before). With a token instead: an
  organization's board takes a fine-grained token whose owner is the
  organization, with **Organization permissions → Projects: read and
  write**; a board owned by your own account needs a classic token with
  `repo` and `project` (fine-grained tokens can't reach those). Moves made on GitHub come in with the next sync (GitHub
  sends no repository webhook for them). Not on GitLab, whose issue boards
  are lists of labels anyway: use labels.

Then it goes both ways. Title, description, due date, labels (shown as
tags; tags that aren't labels stay Orbit's own), who it's for (a member who
connected the same server) and the column reach the issue as soon as you
change them; completing a task closes its issue. Changes made on git come
back every few minutes, or at once with **Sync now** in **Edit list**,
which also shows when it last synced and why it failed, if it did. (GitHub's
issues have no due date: there a task's date stays in Orbit. On GitLab,
projects in subgroups work as well, and a merge request linked to a task by
hand is read — its state, merged or not — but not changed.) A **new
task** in the list opens an issue. A new **issue** on the repository
notifies the workspace's members (**Issues from git**), adds a line to its
Activity (*ana opened an issue*, or the author's git login when they're no
member), and one assigned to someone there tells them as **Assigned to
you**. **Deleting** a task leaves its issue
alone (and it doesn't come back). Each task shows its issue's number in
green (open) or purple (closed): click it to open the issue. If git refuses
a change (the server is down, the token expired), the change is kept, you're
told, and it is sent again by the next sync. **Stop syncing** in **Edit
list** keeps the tasks.

**Instant updates.** Changes made on git come within three minutes; with
**Edit list → Instant updates → Turn on** they come at once: the repository
tells Orbit of every change to its issues (a webhook). If your account
administers the repository, Orbit adds the webhook itself; otherwise it
shows an **address** and a **secret** for its admin to add in the
repository's *Settings → Webhooks* (content type JSON; the *Issues* and
*Issue comment* events) — the secret is shown only then. The row says when
the last change came. Orbit must be reachable from the git server: a Gitea /
Forgejo on your own network posts only to public addresses unless its
`app.ini` allows yours (`[webhook] ALLOWED_HOST_LIST = private`, or Orbit's
host).

**Pictures and files.** Pictures in an issue's comments — and on Gitea the
files attached under a comment — come into the task as its files, and the
comment shows them. A file added to the task (the 📎 in its activity) goes
to the issue as a comment with the file: attached under it on Gitea,
uploaded to the project on GitLab; on GitHub, which doesn't take files from
apps, the comment only names it. Deleting the file in Orbit removes that
comment. Pictures from other sites stay links (shown after a click).

**Milestones.** A task of a linked list shows its issue's milestone on its
row; in its details, **Milestone** picks one of the repository's open
milestones (or none), and the issue follows.

**Whose name is on git.** Everyone works as themselves: a change goes to
git with **the account of the person who made it**. Nobody's change ever
goes as someone else — not as whoever linked the list either. So a member
who hasn't connected their own account on that server **can only read** the
list's tasks (the details say so; sub-tasks stay editable). To let them
work anyway, whoever linked the list (or an owner of the workspace) can give
it a **bot account** in **Edit list → Members without their own git
account**: create a user on the server for this (say *orbit-bot*), give it
access to the repository, and paste its token. Their changes then appear on
git as the bot, and their comments are signed with their name ("**Rui** (in
Orbit):").

**One task, one issue.** In any other list, a task's details have an
**Issue** field: paste the address of an issue or pull request. Closing the
issue — or merging the pull request — completes the task, and completing
the task closes the issue.

## 8. Boards

The **Board** (Tasks' **Board** view) shows a list's tasks as columns — the
list's **statuses**. The strip at the top switches lists; **Edit list**
changes the list; **New list** adds one.

- **Drag cards** between and within columns (a long press on touch screens).
  Dropping a card in a **done** column (marked ✓) completes it; taking it out
  reopens it.
- **Add a card** at the bottom of a column.
- A column's `⋯`: rename, **Limit** (how many cards it should hold; the
  count shows *4/3* in red when it's over — it doesn't stop you), colour,
  mark as done / open, archive, delete (its cards move to another column;
  you're asked first).
- **Drag a column** by its header to move it (a long press on touch screens;
  at the edge the board scrolls along). With the keyboard: **Tab** to the
  header, then **⇧←** / **⇧→**.
- **Archive a column** you don't need every day, like last year's done: `⋯` →
  **Archive column**. It leaves the board and the list for everyone, with its
  cards in it. **Archived**, above the board, shows the archived columns again
  for you, until you press it once more or leave the list; `⋯` → **Restore
  column** (or **Edit list**) brings one back for good, where it was. Nothing
  goes into an archived column by itself: what you complete goes to the done
  column in use. Open tasks in one are still open, so they stay in Today, the
  calendar and reminders.
- **Swimlanes** (the lanes menu by **Filter**, remembered in this browser):
  **by person** — a lane for each member (a card with two people shows in
  both) and *No one* — or **by priority**. Drag a card into another lane to
  give it that person (in place of the lane's it left) or that priority;
  the **+** in a cell adds a card there. A lane's name folds it.
- **Add column** at the end.
- Click a card for its details (same as in Tasks).

A list needs at least one open and one done column that aren't archived. The Board and Tasks show
the same tasks: completing a task in one moves it in the other.

### Keyboard shortcuts

On the Board and in Tasks, single keys act on a task: the one open in its
panel, else the card or row with the keyboard focus (**Tab** to it), else
the one under the mouse.

| Key | Does |
| --- | --- |
| **J** / **K** (or **↓** / **↑** on a card) | The next / previous task: down the column on the Board, down the list (into the next section) in Tasks |
| **H** / **L** (or **←** / **→** on a card) | The column on the left / right (the same place in it, or its last card); in Tasks, the section above / below |
| **N** | New task (on the Board, a card in the first column) |
| **O** | Open or close its panel (**Enter** opens a focused card too) |
| **⇧←** / **⇧→** | Move it to the column (status) on the left or right |
| **X** | Mark it done, or not done |
| **0** – **3** | Its priority: none, low, medium, high |
| **I** | Assign it to you, or take you off |
| **R** | Rename it (its panel opens with the title to type over) |

With nothing in hand, **J** starts at the first task. The task you're on
from the keyboard is lit in the accent colour (a ring and a tint on the card
or the whole row), and the page scrolls it clear of the bar on top. With a
task open,
**J** / **K** (and **H** / **L**) open the next one in its place, so you can
read down a column without closing it; when the panel closes, the keyboard
focus is back on the card you were on.

They do nothing while you type in a field, while another sheet or menu is
open, or on a phone. Each one is also a command in ⌘K, with its key beside
it (the task it acts on is shown under it). A card moved keeps the focus, so
**⇧→ ⇧→** walks it across the board; what each key did is read out to screen
readers. **?** shows them all, with a switch to turn the single keys off in
this browser (for a screen reader or voice control that sends keys of its own;
⌘K → **Keyboard shortcuts** turns them back on).

### Sprints

A **sprint** is a time box of a list — a week or two — with the tasks you
mean to finish in it; the others wait in the list's **backlog**.

- **Sprints** (by **Filter**, on the Board and on a list in Tasks) makes the
  first one: a name, its first and last day, a goal. After that the same
  place is a menu: **All tasks**, **Backlog**, each open sprint (the one
  running today marked *now*), and **Sprints…**. A list with a sprint
  running today opens on it; the choice is remembered in this browser.
- A card or task added while a sprint is shown goes in it; a task's
  **Sprint** (in its details) moves it to another or to the backlog.
- **Sprints…** lists them with their days, goal and progress (*3 of 8
  done*). Open one for its **burndown** — how many of its tasks were still
  open at the end of each day, against the straight line to zero — and to
  **Close sprint**: its unfinished tasks go to another open sprint or the
  backlog. **Delete** sends its tasks to the backlog.
- On a [git-linked list](#git-issues-as-tasks) a sprint can stand for a
  **milestone**: the issues with that milestone are its tasks, and a task
  put in it gets the milestone (closing it into another milestone sprint
  moves the issues to that milestone).

## 9. Timeline

The **Timeline** (Tasks' **Timeline** view) is a Gantt chart of the list it
was opened from — or, from **All**, **Today** or **Scheduled**, of those
tasks in every list — grouped by list
(the list's row shows its overall span; its chevron folds it). Each task is a
bar from its start to its due date in its list's colour; a task with only a
due date is a one-day bar. Late tasks are ringed in red, completed ones
striped, and sub-task progress is a line along the bottom of the bar.

- **Weeks / Months / Quarters** zoom; **Today** scrolls back to today (the
  red line). The chart grows as you scroll past either end.
- **Drag a bar** to move the task (start and due move together); drag its
  **left or right edge** to change the start or the due date. A label shows
  the dates while you drag. On a touch screen, hold a bar a moment first.
  With the keyboard: ← → move a focused bar a day, ⇧← ⇧→ change its length.
- Click a bar or a title for the task's details; the round checkbox completes
  it; **New Task** adds one starting today.
- A task with **no dates** has an empty row: hover it and click a day to
  schedule it there.
- The eye button shows or hides completed tasks; **Filter** applies.

**Dependencies.** A task can **wait on** others: it starts after they're
due (finish-to-start). An arrow runs from the end of each bar to the start
of what waits on it — red when the waiting task starts too early. To link
two, hover a bar and drag the small circle at its end onto the task that
waits on it; or, in a task's details, **Waits on** → pick a task (✕ on a
chip lets go of it). When a task's end moves — a bar dragged, a date
changed anywhere — what waits on it moves as many days (keeping its length,
and never starting before everything it waits on is due), and so on down
the chain; a note says how many moved. Completed tasks and tasks without
dates stay put. A task can't wait on one that (in the end) waits on it.

## 10. Charts

**Charts** (the button beside Tasks' views; the switch there goes back to
the list) shows how the workspace's work is going, like Microsoft Planner:

- **Open**, **Late**, **Due this week** and **Completed** (last 7 days);
- **Status**: not started (in a list's first column), in progress (in a later
  open column), late (past its due date) and completed;
- **By list**, **By priority**, **By tag** and, in shared workspaces, **By
  person** — bars split by status;
- **Trend**: tasks created and completed per week over the last 12 weeks;
- **Workload** (shared workspaces): everyone's open tasks by when they're
  due — overdue, today, this week, next week, later, no date — darker the
  more there are, red where they're late. A task for two people counts for
  both.

Hover (or focus) any part for the numbers. Click a part to open Tasks
filtered to it — e.g. a list's *Late* segment shows that list's overdue
tasks, a Workload cell that person's tasks then. **Filter** applies to every
chart.

**Download** (the arrow on each chart) saves it **as a picture (PNG)** — the
chart on white with its title, the workspace, the date and whether a filter
was on, the same from any screen — or **as numbers (CSV)** for a
spreadsheet. The table button at the top saves **the tasks shown** as CSV:
title, list, status, priority, who it's for, start, due, tags, created and
completed dates.

## 11. Calendar

**Calendar** in a workspace shows its events, its subscribed calendars and
its tasks with a due date. **Calendar** at the top of the sidebar shows every
workspace together, in each workspace's colour (the key is under the title).

- **Day**, **Week**, **Month** (top right), **‹ Today ›** to move. Today is
  the red circle; in Day and Week a red line marks the time.
- **New event**: **+**, or click an empty slot (Week, Day) or a day (Month).
  Title, location, **All-day**, **Starts** / **Ends**, **Time zone**, **Repeat**, **Alert**
  (none, at time of event, 5–30 minutes, 1 hour, 1 day before), colour (or the
  workspace's), notes. From the merged calendar you also choose the workspace.
- **Open an event** to edit it. A repeating event opens at the occurrence
  you clicked; **Save** asks: **Only this event** (it becomes an event of its
  own, the series skips that day), **This and following events** (the series
  ends before it and carries on, changed, from there — a repeat of "10
  times" keeps counting) or **All events** (a new time moves the whole
  series by as much). **Delete** on a repeating event asks the same: **this
  event only**, **this and following**, or **all events**.
- **Plan** (Week and Day): fits your open tasks — for you or no one, due by
  the last day shown or undated, with an estimate — into the free part of
  your **working hours** (days and times, remembered in this browser),
  around timed events, tasks at a set time and your other blocks: the
  earliest due first, then the most important; a long one is split across
  gaps, and what doesn't fit is said. A task without an estimate can get
  one right there. **Apply** puts them on your calendar as **time blocks**
  (striped; yours only — the tasks don't change; click one for its task).
  Planning again replaces them; **Clear the plan** removes them.
- **Drag** an event to another day in Month to move it (not repeating ones).
  In Week and Day, drag it to another time or day (15-minute steps; it shows
  where it will land), or drag its **bottom edge** to make it longer or
  shorter. With a mouse or a pen; on a touch screen, open it and change the
  times.
- **Time zone**: an event's times are typed in its zone — this device's
  unless you pick another ("10:00, New York"). The calendar always shows
  events in your time; when the zone is another, the sheet shows **Your
  time** under the times, and people who can only view the event see its
  times there too. Repeats keep their time in the event's zone.
- **Tasks** appear on their due date with a checkbox; tick them right there.
  In a workspace each list is a calendar of its own, in the list's colour;
  on the merged calendar they take the workspace's colour.

**The side panes**, as in Outlook (on a wide window; narrower, they open over
the calendar):

- **Left** (the button left of the month's name): a **small month** — click
  a day to go there in the view you're in; the days on screen are shaded —
  and the **calendars**, each with a tick to show or hide it: every
  workspace on the merged calendar; in a workspace, **Events** (its own
  events), **each list** (its tasks with a date) and each subscribed calendar
  (**+** subscribes to another), and **Holidays**. On the merged calendar the
  arrow beside a workspace opens its parts — **Events**, each list, each
  subscribed calendar — each with its own tick, so a list (say *Shows*) can
  stay in its workspace's calendar but out of the merged one; the
  workspace's tick then shows a dash. **A calendar's colour**:
  point at it and click the palette; pick a colour, or **Its own colour** to
  go back. The colour is yours only — others keep theirs, and the list or
  workspace keeps its own. An event given a colour of its own keeps it.
- **Right** (the button at the top right): **Calendar** lists what's coming,
  day by day for two weeks (Today and Tomorrow always); **Tasks** lists the
  open tasks — late, today, upcoming, without a date. **Drag a task** onto a
  day (Month) or onto an hour (Week, Day) to give it that date and time; a
  task already on the calendar drags to another day too.

Each pane remembers whether it's open. Which calendars you hid is kept with
your account, so every device shows the same.

**Holidays**: in a workspace's calendar, the left pane's **Holidays** picks a
country (its owners choose): its national public holidays show as grey
all-day entries — Portugal, Spain, France, Italy, Germany, the UK (England
and Wales), the Netherlands, Belgium, the United States, Brazil. They're
worked out from their rules (Easter and the days that follow it, "the last
Monday of May", weekend substitutes), not fetched; regional holidays aren't
included. Untick **Holidays** to hide them.

**Subscribe to another calendar** (editors; **Calendars** in a workspace's
calendar): **Add calendar**, paste its **address** (`https://…` or
`webcal://…`), name it, pick a colour, **Subscribe**. Orbit fetches it at once
(a wrong address is reported straight away) and then every hour; its events
show read-only. Where to find the address:

- **Google Calendar**: the calendar's *Settings and sharing* → **Secret
  address in iCal format**.
- **iCloud**: share the calendar as a **Public Calendar** and copy its link.
- **Outlook**: *Settings → Calendar → Shared calendars → Publish a calendar* →
  the **ICS** link.
- A school timetable or a holidays calendar: their *.ics* / *webcal* link.

Orbit stores the address encrypted and shows only its host. **Refresh now**
fetches again; a failed refresh shows its error in red and keeps the last good
events.

**Sync both ways with iCloud, Nextcloud…** (owners; **Calendars** in a
workspace's calendar → **Sync with iCloud, Nextcloud…**): the workspace's
calendar and one calendar on a CalDAV server become one — add, change or
delete an event on either side and it shows on the other (right away from
Orbit, within five minutes from the other app; **Sync now** to not wait).

1. **Server**: **iCloud** (`https://caldav.icloud.com`), **Fastmail**, or your
   Nextcloud's address (`https://cloud.example.org/remote.php/dav`); any
   CalDAV server works (Radicale, Baïkal, mailbox.org…).
2. **Username** and an **app password** — iCloud needs an *app-specific
   password* (account.apple.com → Sign-In and Security → App-Specific
   Passwords); Nextcloud: *Settings → Security → App passwords*. Orbit keeps
   it encrypted.
3. **Find calendars**, pick one, **Sync**. The first sync brings both
   together: that calendar's events come in, this workspace's go up.

Edited in both places before a sync, the later change wins. What Orbit
doesn't keep — another app's alerts, invitees, an occurrence moved on its own
— stays on the server as it was. Classes of courses stay in Orbit only.
**Stop syncing** leaves the events in both places.

**Sync both ways with Google Calendar** (owners; once the instance's owner
has set up signing in with Google — Owner → Integrations → **Google Calendar**):
**Calendars** → **Sync with Google Calendar** takes you to Google to sign in
and allow access to your calendars; back in Orbit, pick which of your Google
calendars becomes this workspace's, and **Sync**. It then works exactly as
above (Orbit keeps the sign-in sealed and renews it by itself; signing out
of Orbit or changing your Google password doesn't stop it — **Stop syncing**
does, or removing Orbit's access in your Google account).

**More calendars of the same account**: once a calendar is synced, the
sync panel's **Add another calendar of this account** lists the account's
other calendars; each one added is a calendar of its own in the workspace
(its name and colour in the left pane, its own tick), synced both ways. A
new event's **Calendar** picks which one it goes in (**Events** is the
workspace's own); choosing another for an event moves it there on the other
side too. A calendar the account may only read (Google's birthdays, one
shared with you read-only) only comes in: its events open read-only in
Orbit. **×** beside one stops syncing it: its events leave the workspace
(they stay on the other side).

**Instant updates from Google**: when Orbit has a public `https` address
(`PUBLIC_URL`, reachable from the internet), it asks Google to tell it of
every change to that calendar, and syncs it at once instead of within five
minutes. The sync panel says so (*Changes made on Google come at once*), or
why not; Orbit renews the request by itself every few days, and **Sync now**
tries again at once. Without it, the five-minute sync goes on as before.

**See Orbit in your phone's calendar**: Settings → [Calendar
feeds](#calendar-feeds).

## 12. Courses

**Courses** (a module; on in the School template) is your subjects: each with
its teacher, room, colour, and its **weekly classes**.

- **New course**: a name (and a short name for the timetable, like *MAT*),
  teacher, room, colour. **Add a class** for each weekly class: the day, the
  times, a room when it isn't the course's, and a type if you like (*Lab*).
- **Term**: the classes repeat every week from **From** to **Until** (leave
  them empty: from today, for good).
- The page shows the **timetable** of the week (today's column is tinted)
  and a card per course. Click a class or a card to open the course.
- **Every class is on the calendar** — the workspace's, the merged one, Today
  and your calendar feeds — and alerts can't be set on them. A class opens
  read-only there: **Open the course** to change it; editors can **Cancel this
  class** (only that one — a holiday, a sick teacher). Changing a class's day
  or time brings cancelled ones back.
- **Task tag**: tasks tagged **#tag** (the short name in lower case, unless
  you choose another) belong to the course. Its card shows the next ones and
  how many are open; quick add takes the tag too (*Exercises friday #mat*).
- **Weight in the overall average** — credits or a coefficient (Grades).
- **Notes page** (the page icon on a course's card) opens the course's own
  page — made the first time, named after the course — for class notes.
- **Exams**: in a task's details, switch on **Exam** (in workspaces with
  Courses or Grades). An exam shows a red *Exam · In 4 days* in lists, as
  **Next exam** on its course's card (tagged with the course's tag), and in
  an **Exams** card on the overview counting down the next ones (60 days).
- **Delete course** removes its classes from the calendar and everyone's
  grades in it; its tasks stay.

Editors change courses; viewers see them.

## 13. Grades

**Grades** (a module; on in the School template) keeps **your** marks in each
course. They are yours alone: in a shared workspace the other members, owners
included, don't see them. Viewers keep their own too.

- **Add a grade** under a course: what it was (*Test 1*), the date, the mark
  and what it's out of (the workspace's scale by default — you can enter
  78 / 100 in a course marked out of 20), and its **weight** (×2 counts twice).
  Click a grade to change it; **×** removes it.
- Each course shows its **weighted average** on the workspace's scale, in red
  below half. **Overall average** weighs each course by its weight.
- **Goal**: the average you aim at in a course. **What do I need?** tells
  what the next mark (of the weight you give) must be to reach it — or that
  any mark will do, or that it's out of reach (and what full marks would give).
- **Marks out of** — 20 (Portugal), 100, 10 or 5. The workspace's owners set
  it; averages and goals follow.

## 14. Whiteboards

**Whiteboards** (turn the module on in Workspace settings → Modules) are
drawings you make by hand, as on paper or a real whiteboard: sketches,
floor plans, diagrams, mind maps. They use **Excalidraw**.

- **New whiteboard** opens an empty one, as big as the window; name it at the
  top. The toolbar has shapes (rectangle, diamond, ellipse), arrows and
  lines, a pen, text, images and the eraser — each with its key (R, D, O, A,
  L, P, T, E); the panel on the left sets colours, line width, style and
  roughness. Scroll or pinch to zoom; hold Space and drag to move around.
- It **saves itself** a moment after each change (*Saving… / Saved* at the
  bottom). **Drawing together:** with others on the same whiteboard (or
  sketch), each stroke, shape or picture shows on everyone's screen as it's
  made, and nothing anyone drew is lost; it saves once for everyone. Their
  initials show at the top.
- The list shows each one's picture; `⋯` → **Rename** or **Delete**. ☰ →
  **Export image** saves it as PNG or SVG.
- Search (⌘K) finds a whiteboard by its name and the words written on it.
- Viewers see whiteboards without changing them.

A **drawing on a note** works the same way: see [Notes](#6-notes).

## 15. Sheets

**Sheets** (a module: turn it on in the workspace's settings) are
spreadsheets, like Excel or Google Sheets. **New sheet** opens an empty one;
**Import** brings in an Excel file (`.xlsx`) or a CSV as a new sheet, and
**From Google Sheets** one from its link — in Google Sheets first
**Share** → **General access** → *Anyone with the link*, so Orbit can fetch
it (Orbit asks Google only for that spreadsheet, as an Excel file). To go
the other way, download as Excel and in Google Sheets use **File** →
**Import** → **Upload**.

**Cells.** Click a cell and type — a number (`1,234.5`, or `1234,5` in
Portuguese), a percentage (`15%`), euros (`€12`), a date (`2026-11-05` or
`05/11/2026`), `TRUE`/`FALSE`, or text (start with `'` to keep a number as
text). **Enter** goes down, **Tab** right, the arrows move; **Enter**, **F2**
or a double click edits what's there; **Esc** cancels; **Alt-Enter** is a new
line inside a cell. **Delete** clears the selection. Drag, ⇧-click or
⇧-arrows select a range; ⌘-arrows jump to the edge of the data; ⌘A selects
it all. The bar above shows the cell's address and what's in it (and edits
it too).

**Formulas** start with `=` and are Excel's: `=SUM(B2:B20)`,
`=B2*$C$1`, `=IF(B2>100, "big", "small")`, `=VLOOKUP("Food", A2:B10, 2,
FALSE)`, `=Rates!B2` (another tab), `='My tab'!A1:A5`, `=SUM(B:B)` (the
whole column). While writing one, **click a cell** (or drag over several)
to put its reference in. Typing a function's first letters lists the ones
that fit, each with what it does (↑ ↓ to choose, **Tab** or **Enter** puts
it in with its bracket, **Esc** hides the list); inside its brackets a line
shows its arguments, the one you're writing in bold — as in Excel. Function names work in English or Portuguese
(`SOMA`, `SE`, `PROCV`…), with `,` or `;`. Besides the database ones (see
Databases) there are VLOOKUP, HLOOKUP, XLOOKUP, INDEX, MATCH, CHOOSE,
PRODUCT, MEDIAN, SUMIFS, COUNTIFS, AVERAGEIFS, PI, LN, LOG, LOG10, EXP,
CEILING, FLOOR, TRUNC, SIGN, VALUE, ISTEXT, ISERROR, TEXTJOIN, REPT, PROPER,
FIND, SEARCH and EOMONTH. A mistake shows Excel's way (`#DIV/0!`, `#N/A`,
`#REF!` — also a cell that needs itself).

**Filling and copying.** The small square at the corner of the selection
drags a **fill**: formulas move their references (`$` keeps one fixed),
numbers going up by a step continue (1, 2 → 3, 4, 5), anything else repeats.
⌘D fills down from the top cell, ⌘R right. ⌘C / ⌘X / ⌘V copy and paste —
between sheets with their formulas and looks; with Excel, Numbers or Google
Sheets as values.

**Rows and columns.** Right-click a row number or a column letter to insert
one before or after, or delete the selected ones — formulas everywhere
follow, as in Excel (a reference to a deleted cell becomes `#REF!`). Drag a
column letter's edge to resize it. More rows and columns appear as you
scroll.

**Looks.** The toolbar: undo / redo (⌘Z, ⌘⇧Z), bold (⌘B), italic (⌘I),
left / centre / right, the **number format** (general, number with two
decimals, whole number, euros, percent, date) and **keep the top rows in
view** (freezes the rows above the selected one).

**Tabs** are at the bottom: **+** adds one, a double click renames it, a
right click deletes it.

It saves itself a moment after each change. If someone else saved the sheet
meanwhile, theirs is kept and shown (with a note). `⋯` (top right):
**Copy link**, **Download as Excel (.xlsx)** — every tab, with formulas
(in Excel's English), formats, widths and the frozen rows — or **Download
this tab as CSV**, and **Delete sheet**.

**In a page**: paste the sheet's link (`⋯` → Copy link) on a line of its
own and the page shows the sheet there (a tab at a time, up to 50 rows and
15 columns), with **Open**.

## 16. Diagrams

**Diagrams** (a module: turn it on in the workspace's settings) are of two
kinds. **New diagram** → **draw.io diagram** opens the
[draw.io](https://www.drawio.com) editor inside Orbit with all its shapes —
flowcharts, org charts, networks, UML, floor plans, drawn by hand.
**New diagram** → **Mermaid diagram** is written as text and drawn for you
([Mermaid](https://mermaid.js.org)): the text on the left, the drawing on
the right (one above the other on a phone), redrawn as you type, with what
is wrong in the text said under it. **Templates** starts from a flowchart,
sequence, class, state, entity-relationship, Gantt, timeline, pie chart or
mind map. On a flowchart the drawing edits the text too: click a box to
pick it, **Node** adds a box (joined to the one picked), **Connect** then
two boxes adds an arrow between them. **Import** brings in a draw.io file
(`.drawio`, or an `.svg` draw.io saved with the diagram inside) or a
Mermaid file (`.mmd`).

It saves itself as you draw: the diagram, a picture of it (shown in the
list and in pages) and its labels (so search finds it by the words in its
shapes). If someone else saved it meanwhile, theirs is kept and shown (with
a note). Viewers see the picture. `⋯` (top right): **Copy link**,
**Download as draw.io (.drawio)**, **Download as SVG** (opens again in
draw.io, the diagram is inside), **Download as PNG** and **Delete diagram**. A
Mermaid diagram downloads as its text (**.mmd**), an SVG or a PNG.
Downloaded files open in the draw.io desktop app and on drawio.com, and
diagrams drawn there come back in with Import.

**In a page**: type **/** → **Mermaid diagram** or **draw.io diagram**, or
paste the diagram's link (`⋯` → Copy link) on a line of its own: the page
shows its picture there, and a double click opens it over the page (see
[Pages](#5-pages)).

**Where the editor comes from.** The draw.io editor loads from draw.io's own
address (`embed.diagrams.net`) unless the instance owner sets another in
**Owner → Integrations → Diagrams (draw.io)** — for example their own draw.io
container, so nothing is loaded from outside (see
[Configuration](CONFIGURATION.md)). With draw.io's own, the diagram is still
handed to the editor inside your browser and saved only in Orbit.

## 17. Files and folders

Files, sheets, diagrams, whiteboards and pages live in **folders**, and
folders go inside folders. A workspace has one set of folders for all of
them: **Sheets** shows its sheets in them, **Diagrams** its diagrams,
**Whiteboards** its whiteboards, and **Files** (a module of its own) shows
them all together — with every file: those uploaded there, and the
attachments of pages, tasks and notes. A folder's tile says what it holds of every kind
("1 page · 2 sheets · 1 list"), whichever of them shows it; its `⋯` →
**Open in Files** shows everything in it.

- **Pages in folders.** A page's `⋯` → **File in a folder…** puts it in one
  (its sub-pages stay under it in Pages); **New → New page** in Files makes
  one in the folder shown. Pages not filed anywhere are only in Pages.
- **Every list has its own folder** (its project), made with it, named and
  coloured as it (renamed with it while the folder keeps the list's name; a
  folder of that name at the top with no list is used instead of a second
  one). Deleting the list keeps the folder and what's in it. **Files** is on
  by default in a workspace with tasks, pages, sheets, diagrams or
  whiteboards (turn it off in the workspace's settings).
- **A folder is a project** when it has a task list: its `⋯` → **Task
  list…** picks one (or **New list** named after the folder) — or, from the
  list's side, its edit sheet (the pencil in Tasks, **Edit list** on the
  board) → **Folder**: one there is, **New folder** named after the list,
  or **No folder**. Inside the
  folder, the list shows with its progress (*3 open · 5 done*) and buttons
  to its **List** and **Board**; the list, in Tasks, shows its folder and
  what's in it, a click away. One list per folder: picking a list another
  folder has moves it here.

- **Where you are** is the path at the top (click a part to go back up). A
  new sheet, diagram or whiteboard goes in the folder shown, and so do files
  brought in.
- **New folder** makes one here. A folder's `⋯` (or a right click): open,
  rename, move, its colour, details, delete. **Deleting a folder deletes
  nothing in it**: what it held moves up to where the folder was.
- A file's `⋯` (or a right click): open, rename, **Make a copy**, **Move
  to…**, download (Excel, draw.io or Excalidraw), copy its link, details,
  delete. Or **drag** a file or folder onto a folder, or onto a part of the
  path, to move it there.
- **Tiles** or a **List** (name, kind, when it changed, size), sorted by
  last change or name; your choice is remembered.
- **Details** (ⓘ) shows, on the right, the folder you're in or the one
  chosen: what it holds and its size, or a file's kind, size, place, and
  who created and last changed it, and when.
- In **Files**, **New** makes a sheet, diagram or whiteboard, and
  **Import** brings in Excel or CSV files (as sheets), draw.io files (as
  diagrams) and Excalidraw files (as whiteboards), several at once.

**Files of every kind.** In **Files**, **Upload** adds any file (a PDF, a
photo, a Word document…) to the folder shown, as it is — or drop files from
the computer onto the page, or onto a folder. A picture shows as its
thumbnail. A draw.io (`.drawio`), Mermaid (`.mmd`) or Excalidraw
(`.excalidraw`) file becomes a diagram or a whiteboard instead, as with
**Import** (when the workspace has that module), since only Orbit's editors
open them.

**Shown in place.** A click on a file — in Files, on a task or a note, a
file's link in a page, a search result — opens it over what you're doing
(Esc closes it): a **PDF**'s pages; a **Word** document (.docx) as a page to
read (headings, lists, tables, pictures, links); an **Excel** file's tabs or
a CSV as a table; a **PowerPoint** presentation's slides (their text and
pictures where they sit — charts and effects aren't drawn); pictures,
videos and audio; Markdown and text. A file with versions has a menu to see
an older one; **Download** gets the real file, and **Open the task** (or
page, note) goes to what it's on. Each file also has an address of its own
(`/w/<workspace>/f/<file>`).

**Found by what they say.** ⌘K finds files by their name and by what's
in them: the words of Word, Excel, PowerPoint and OpenDocument files, of
text files, and of PDFs (read by the app when one is uploaded through it).
A file in the trash, or on a page you can't see, isn't found.

- **Attachments are where what they're on is**: a file on a task shows in
  its list's folder, one on a page in the page's folder, a note's at the
  top — each saying *On the task "…"*; its `⋯` → **Open the task** (or page,
  note). It moves when its task moves to another list, or its page to
  another folder; to file it apart, move what it's on.
- **Versions.** A file of the same name added to the same place (the same
  folder, task or page) is its **next version**, not a second file: its
  tile shows *v2*, *v3*… `⋯` → **Versions** lists them (when, who, size), to
  download one or **Make current** again. Links to the file — a picture in
  a page too — always show the current version.
- **The trash.** Deleting a file (anywhere: in Files, on a task or a page)
  puts it, every version, in the **Trash** for 30 days: **Trash** at the
  top of Files lists them (where each was, when it goes), to **Restore** or
  **Delete now**. When a task, note or page goes for good, its files go to
  the trash too — as files of their own, saying what they were on — and
  restore into the folder they showed in.
- **Unfiled** at the top of Files shows everything that's in no folder.
- **Space used** — Details (ⓘ) at the top of Files says how much this
  workspace's files take, and the whole Orbit's (of its limit). The same
  file kept in several places counts once.

**My files** (under **More** in the sidebar) is your own drive, in no
workspace, that only you see: your Quick Draw sketches, files you upload
there, and your Quick Notes' attachments (at the top) — in folders of your
own, with the same versions, trash, Unfiled and moving as a workspace's
Files. **New sketch** starts one in the folder shown. A sketch moved into a
workspace leaves its folder; a Quick Note moved there takes its files.

## 18. Habits

**Habits** (a module: turn it on in Workspace settings → Modules) are things
you want to do again and again — read, run, practise the piano. They're
**yours alone**: in a shared workspace each member has their own, and nobody
sees anyone else's.

- **New habit**: a name, an emoji, a colour, and how often — **Every day**,
  **Some days** (pick the weekdays) or **Times a week** (say 3, any days).
  **Remind me** at a time: on the days it counts, if it isn't done yet.
- Each habit is a row with this week's days: **tap a circle** to mark that
  day done (tap again to undo); today's has a ring while it's still to do.
  Days a habit doesn't ask for are faded. The top says how many are done
  today.
- The **streak** (🔥) counts the days in a row it was done (only the days it
  asks for), or for *times a week* the weeks in a row that reached it. Today
  not done yet doesn't break it — the day isn't over.
- Open a habit (click its name) for **the last year** — a square a day —,
  its **best streak** and how often it was done in the **last 30 days**.
  **Edit** changes it; **Archive** puts it away (with its history; **Bring
  back** later), **Delete** removes it and its history.

## 19. Focus timer

**Focus timer** (a module) is for working in focused stretches — the
Pomodoro way: 25 minutes on one thing, then a break.

- Pick a **length** (15, 25 or 50 minutes, or your own: **+** adds one, from
  1 to 180 minutes — it stays on the list, on all your devices, until you
  **remove** it) and, if you like, **a task** of the workspace, then
  **Start**. The length you picked last is picked again next time. The dial counts down; the sidebar shows
  what's running and how long is left, wherever you are in Orbit. It goes on
  in your other tabs and devices, and survives closing the page.
- When the time is up you're told (*Time for a break*), on your devices too.
  **Stop** ends it early: the time so far still counts.
- The time is **logged on the task**: its details say *Focused 1 h 25 min*,
  and have **Focus on this** to start a session on it. Below the dial,
  **Today** lists today's sessions; the top says how long you focused today.
- One session runs at a time: starting another ends the one running.

## 20. Goals

**Goals** (a module) are what a workspace works towards by a date — a
launch, an exam, a trip.

- **New goal**: a name, an emoji, a colour, **By** (the date; or none) and
  why. Each goal is a card: how far along it is, the date and the days left
  (or past), and how it's doing — **On track**, **Behind** (well under
  where the time gone says it should be), **Overdue**, **All done**.
- Its progress comes from its **tasks**: open the goal to add a **New task**
  towards it, add one you have (**Add a task towards it…**), tick them, or
  take one away. In any task's details, **Goal** picks the goal it counts
  towards. A goal with no tasks has a **Progress** slider instead.
- **Mark achieved** puts it with the **Achieved** goals (folded at the
  bottom); **Delete** removes it — its tasks stay.

## 21. Journal

The **Journal** (a module) is a page a day — what happened, how it went.
It's **yours alone**: in a shared workspace each member writes their own,
and nobody reads anyone else's (search finds yours for you only).

- It opens on **today**; pick another day in the month on the left (◀ ▶ for
  other months). Each day you wrote shows its mood under its date.
- **How it went**: one of five faces (tap again to take it off).
- Write in the box — Markdown, as in pages (lists, `**bold**`, checklists).
  It **saves as you write**; a day you've written opens to read, and
  **Write** (or a double click) to change it. A day with nothing in it is
  removed.
- **On this day** shows the same date in earlier years — what you wrote a
  year ago, two years ago…

## 22. Bookmarks

**Bookmarks** (a module) keep links worth coming back to.

- **Paste a link…** and **Keep**: Orbit reads the page — its title,
  description, site and picture — and shows it as a card. Tick **Read
  later** first to keep it for later. (Orbit fetches the page and its
  picture itself, once: looking at your bookmarks never tells the site. Only
  public sites are read; a link to your own network is kept as typed.)
- A **click** opens the link in a new tab; a *read later* one is then read.
  The 🔖 on a card marks it *read later* or read.
- **All / Read later** and the **#tags** narrow the wall. `⋯` → **Edit**
  (title, description, tags, notes, read later), **Read the page again**,
  **Delete**.
- Search (⌘K) finds bookmarks by their title, description, site, address
  and notes; choosing one opens the link.

## 23. Web tabs

**Web tabs** (a module; formerly *Apps*) shows your other tools —
a Gitea, a Grafana, a wiki — inside the workspace, one **tab** each,
full-size. Only on the **sites Orbit's owner allows** (Owner → Integrations → Web
tabs). Not to be confused with [connected apps](#connected-apps), which are
yours alone and send Orbit a card and notifications.

- **Add tab** (editors): its **address** (any page on an allowed site) and
  a **name** (the site's, if you leave it empty). It opens as the last tab.
- Click a tab to switch. A tab you've opened **stays loaded**: going back
  to it doesn't load it again. **↻** reloads it; **↗** opens it in a tab of
  its own.
- `⋯` → **Edit** (name, address), **Move left / right**, **Remove**
  (it goes from the workspace; the site isn't touched).
- **The site keeps its own sign-in**: you sign in to it inside the tab, as
  you would in its own. Orbit never hands it anything. A browser keeps that
  sign-in only when the site and Orbit share a domain (for example
  `gitea.example.org` and `orbit.example.org`); on unrelated domains some
  browsers (Safari) block it, so open the site in its own tab instead.
- **A site that won't be shown inside another** (Gitea, by default, says
  `X-Frame-Options: SAMEORIGIN`) says so in words, with **Open in a new
  tab**. Its administrator can let Orbit show it: allow Orbit's address in
  its `Content-Security-Policy: frame-ancestors`, and drop or change its
  `X-Frame-Options` (in Gitea, `X_FRAME_OPTIONS` in `app.ini`; in Grafana,
  `allow_embedding = true`). A page that sends you to another, not allowed,
  address (often a sign-in page) is said too.
- If the owner later takes a site off the list, its tabs stay but show
  that it isn't allowed any more.

### Connected apps

**Settings → Connected apps** links another app you use to Orbit — yours
alone, not the workspace's: a **card** of its own, and its
**notifications** in your bell. Any app that follows
[Integrating with Orbit](INTEGRATIONS.md) can be connected.

Once one is connected, **Connected apps** joins Today, Calendar, Quick
Notes and My files at the top of the sidebar (and in ⌘K): a page of your
own with every connected app's card. Nobody else sees it. Your apps are
listed on the side (a row above, on a phone): **All apps** shows every card,
an app shows its own. **Manage** opens Settings → Connected apps.

- **Fold** what you don't need: the arrow by a card's name folds the whole
  card; a section's name folds that section (a section all done folds by
  itself). Folding is kept on this device, the same on Today and the page.
- **Connect an app**: a **name**, the app's **card address** (the app tells
  you; leave it empty for notifications only), a **token** you made in the
  app for Orbit (kept sealed, never shown again), and **Let it send me
  notifications** — Orbit then shows an **incoming address** once: paste it
  in the app's settings.
- **The card** shows what the app says — a title, sections with progress
  bars, items you can tick (the app is told), links back to it. Orbit's
  server fetches it, never your browser. It's always on the Connected apps
  page; **Also show its card on Today** puts it on Today too.
- **The card stays current**: an app that says its card changed (with its
  incoming address) has it fetched again on your open pages straight away;
  any card is fetched again when you come back to Orbit's tab.
- **Its notifications** reach you as **From your apps** (Settings →
  Notifications decides devices and channels; quiet hours apply). **New
  address** makes another (the old one stops); **Stop notifications** ends
  them.
- **Disconnect** removes the card and the address; nothing changes in the
  app.
- An app must be public and use https, unless Orbit's operator allows its
  server (`APP_SERVERS`). The owner can turn connected apps off (Owner →
  Feature flags).

## 24. Notifications

Everything lands in the **bell** (top of the sidebar; top bar on a phone),
with a red count of what's unread. Click one to open what it's about; **Mark
all as read** clears the count. What you get:

- **Reminders** — a **task with a due time** reminds whoever it's for (else
  whoever created it) at that time, in your time zone (a date alone doesn't
  remind); an **event with an Alert** reminds every member of its workspace
  before each occurrence.
- **Assigned to you** — someone gives you a task (when they create it, or
  later), or an issue of a [git-linked list](#git-issues-as-tasks) is
  assigned to you on GitHub, Gitea or GitLab.
- **Workspaces** — someone adds you to a workspace, changes your role or
  removes you.
- **Shared workspace activity** — the other members adding tasks, pages,
  notes and events, completing tasks, joining. A burst of the same thing by
  the same person is one notification (*Ana added 4 tasks*). To quiet a
  workspace, `⋯` next to its name → **Mute activity**.
- **From your apps** — what your [connected apps](#connected-apps) send
  you. Reaches your devices by default.
- **Issues from git** — someone opens an issue on a repository a list of the
  workspace is linked to: its new task, and who opened it. Several within a
  few minutes are one notification (*3 new issues on team/app*). Not for the
  issues a list finds when it's first linked, and in the bell only unless
  you choose more. Muting a workspace quiets these too.
- **Daily summary** — when turned on, every morning at the time you choose:
  today's events, the tasks due today and the overdue ones. Nothing is sent on
  an empty day.
- **Note reminders** — the ones you set on a note.

**Snooze**: the 🕒 on a notification in the bell (on a phone it's always
there) → in an hour, later today, tomorrow, next week, or a date and time. It
leaves the bell and comes back, unread and sent to your devices again, at
that time. Where the system shows buttons on notifications (Android, Windows,
macOS Chrome), a push has a **Snooze 1 h** button.

**Settings → Notifications** chooses where each kind goes besides the bell:

- **This device** — **Turn on** makes notifications appear as system
  notifications, even with Orbit closed (Web Push). **Send a test** checks it.
  Each browser or installed app is its own device; your devices are listed
  with **Remove**. A device that can't be reached for more than 3 hours
  (a laptop asleep) skips the pop-ups it missed — they're all in the bell —
  and opening Orbit closes the ones already read elsewhere. On iPhone and iPad, add Orbit to the Home Screen first and
  turn it on from there.
- **What reaches you** — per kind, a switch for **Devices** and, when the
  owner set up channels, one for **Channels**. By default, what's about you
  reaches your devices and others' activity stays in the bell.
- **Daily summary** — on or off, and the time.
- **Quiet hours** — from and to (22:00 – 07:00 by default, in your time
  zone): in between, nothing reaches your devices or channels — it waits in
  the bell, and when the quiet hours end one summary comes (*5 notifications
  while it was quiet*, with the first ones). **Let reminders through** keeps
  tasks due and events starting coming.
- **Your channels** — which of the owner's channels (email, ntfy, Telegram,
  Discord, Slack, Teams, Gotify) to use. **Email** goes to your own address,
  with the full text. The others are one chat, topic or webhook the owner set
  up, which other people may read: by default they get only a ping — *Orbit:
  a reminder for you* and a link — never titles, names or workspaces. Turn
  on **Include titles in shared channels** to send them the full text.
- **Your own channels** — add your own Discord, Slack or Teams webhook,
  Telegram chat (bot token and chat id), ntfy topic or Gotify app — the kinds
  the owner allows: **Add a channel**, fill it in, **Test and add** (a test message is sent first).
  They're yours alone, so they get the full text, like email. Addresses must
  be public `https://` (not your local network); afterwards only the server
  is shown, with **Send a test** and remove. Your first one turns on Channels
  for reminders, assignments, comments and workspaces under **What reaches
  you**.

Notifications sent outside the app (devices, channels) are written in the
language you last used Orbit in. The bell keeps 90 days.

## 25. Your settings

Your name at the bottom of the sidebar → **Settings**. Its sections come in
groups, and one group shows at a time — pick it in the list on the left (on
a phone, in the row at the top): **Personal** (Account, Language & time,
Appearance), **Notifications**, **Connections** (Connected apps, Git,
Calendar feeds, Assistant — those the owner turned on), **Security**
(Password, Two-factor, Passkeys, Locked notes and pages, Active sessions) and
**For developers** (API tokens, Assistants (MCP)). A link such as
`/settings#git` opens at that section. The sections:

- **Account** — photo, display name, email. A photo you pick opens to be
  framed first: drag it into place (or the arrow keys), zoom with the slider,
  the buttons, the mouse wheel or two fingers, **Rotate** a quarter turn,
  **Center**. **Use this photo** keeps what's in the circle at once, as a
  small square picture; **Remove photo** takes it away.
- **Locked notes and pages** — set, change or forget your lock PIN (see
  [Locked notes and pages](#locked-notes-and-pages)).
- **Appearance** — **Light**, **Dark**, **Automatic** (as the device) or
  **Day & night** (light by day, dark by night, from the times you set —
  07:00 and 20:00 by default — by this device's clock); a personal **accent
  colour** (without one, a developer theme's colour, else the season's or
  holiday's — Autumn's amber, Halloween's orange — else the organisation's,
  else Orbit's blue). **Background**: what's behind the page — **Plain**, **Glow** (soft
  light of your accent's colours from the corners), **Dots** or **Grid** (the
  glow over a faint dot or line grid that fades toward the edges) or
  **Aurora** (wider, stronger bands of colour); it stays still as you scroll,
  the cards on it stay solid, and a holiday or season theme lends its
  colours (with liquid glass, its landscape shows instead). **Liquid glass**: from **Solid** to **Clear** — the sidebar, the
  bars, windows, popovers and menus as glass over a soft wash of colour (and,
  with a holiday or season theme on, a landscape behind the cards); what they
  hold stays solid. **Animations** (on by default): motion as you work —
  switching between light and dark or to another theme (a developer,
  holiday, season or event theme, chosen or starting at midnight: the new
  look sweeps up from the bottom, its picture loaded first; the accent and
  the background crossfade), opening a page, ticking a task, lists
  that rearrange, counts, windows and menus. Off keeps everything still (as
  does reduced motion set on the device); a theme's own effects follow
  **Theme effects** instead. **Editors**: **Sheets**, **Diagrams (draw.io)** and
  **Whiteboards** each **As the theme**, or always **Light** / **Dark** —
  say Sheets and draw.io light in a dark Orbit (draw.io takes it when it
  next opens). **Event themes** (when the server has a theme shelf): on, the
  look of a premiere or a launch on its days (with what's on now or next
  under it), or off to keep your own; the banner they bring closes for the
  day with ×. A pack you turned on with its secret word shows as **Your
  secret theme**, with **Turn off**.
  When the owner lets each person choose, **Developer theme**: as the
  instance (the default), none, or one of the seven themes — for you only.
  Likewise, when the owner allows each, **Holiday theme** and **Season
  theme**: your own — as for everyone, off, automatic (each in its days) or
  one of them always.
  While a holiday or season theme is on, **Theme effects**: what drifts
  across — snow, bats, confetti, petals or leaves, and the landscape's mist —
  on (the default) or off; the theme's colours stay. The same switch sits at the foot of the sidebar while a
  holiday shows (**Let it snow**, **Spooky effects**, **Confetti**…).
  **Images from other sites** in pages: **Ask first** (the default — they
  show as "Image from example.org — show" until you click; one click shows
  that site's images for the rest of the session) or **Always show**. Such an
  image tells its site who reads the page, and when.
- **Language & time** — **English** or **Português**; **Time zone** (for
  reminders; "This device" by default); **Week starts on** Monday or Sunday;
  **Time format** 13:00 or 1:00 PM.
- **Reminders** — notifications on this device; **Also send reminders**
  through the channels you tick.
- **Git** — your accounts on GitHub, GitLab, Gitea or Forgejo: the server's address
  and a personal access token (see [Git: issues as tasks](#git-issues-as-tasks)).
  Connecting the same server again replaces the token; the bin icon
  disconnects.
- <a id="calendar-feeds"></a>**Calendar feeds** — **New feed**: a private
  address with your events (and tasks with a due date, unless you untick it)
  from all your workspaces or the ones you pick. The address is shown **once**:
  copy it, or **Open in Calendar**. Add it in Apple Calendar (*File → New
  Calendar Subscription*), Google Calendar (*Other calendars → From URL*) or
  Outlook (*Add calendar → Subscribe from web*). Anyone with the address sees
  those events: revoke a feed (bin icon) to stop it.
- <a id="two-factor"></a>**Password**, **Two-factor** (authenticator app, recovery codes),
  **Passkeys**, **API tokens**, and **Active sessions** when the owner turned
  them on.

**API tokens**: **New token**, a name and an expiry. **Read-only** lets the
token read your workspaces but not change them. **Limit this token's instance
privileges** keeps only the admin privileges you tick — none ticked, no admin
work (unlimited, it can do everything you can). **Limit which workspaces it
reaches** gives it only the workspaces you choose, each **Read** or **Read and
change**, and **Your own things** (Today, Quick Notes, My files, connected
apps…) as one more choice: the others aren't there for it, and it never
reaches your password, two-factor, passkeys, devices, other tokens or new
workspaces. Your tokens list what each one reaches. The token is shown once.
See [API](API.md).

**Assistants (MCP)**: Claude, ChatGPT, Cursor and other assistants that
speak MCP (the Model Context Protocol) can use Orbit as you — nearly
everything you do in a workspace: pages (and their trash, copies, history,
favourites, forms), task lists, tasks, boards, comments and smart lists,
events and subscribed calendars, notes and their checklists, goals,
bookmarks, sheets (read and written), Mermaid diagrams, whiteboards (read,
sticky notes added), files and folders, courses and grades, your own habits
(tick a day), journal and focus timer, your notifications, a workspace's
settings and members, its activity and graph; search; and ask
Orbit's own guides how something is done (`orbit_help`: "set up SSO with
Authentik" gets the guide's steps). Settings →
**Assistants (MCP)** gives the address (`https://<your Orbit>/mcp`) and
how to add it in each. Not through it: the instance's and your account's
settings (users, roles, sign-in, tokens, backups). The assistant then sends you to Orbit to allow it:
**Read and change**, or **Only read**. Allowing it makes it an API token of
yours, named after it ("OAuth: Claude"), listed under API tokens — revoke
it there to cut it off. An assistant that takes a header can use an API
token instead (`Authorization: Bearer orb_…`).

**The assistant (built in)**: when the owner set one up, **✦** beside the
inbox, the round ✦ button in the bottom-right corner, or ⌘J / Ctrl+J opens a
chat window in that corner (the whole screen on a phone); **expand** puts it
large in the middle of the screen (Esc brings it back). Ask about your Orbit — "what's due this week?", "sum up
this page", "what did we decide about the logo?" — and it looks it up with
Orbit's own tools, as you (it sees only what you can see), showing what it
looked at ("Searched for "logo"", "Read a page") above its answer, which
appears as it's written; links in the answer open the page or list. It knows
the page you're on ("this page"). Under each message is when it was sent, and
under each answer how long it took (while it works, a count of the seconds).

Below the box you type in, **Ask** or **Agent** (remembered):

- **Ask** — it reads and answers; it never changes anything.
- **Agent** — it can also make changes: "make a Launch list with tasks for
  the venue and the invites", "move everything due today to Friday". Nothing
  changes as it works: it lines the changes up and shows them in one card,
  each ticked. Untick what you don't want and **Approve** (or **Discard**
  them all); the ticked ones are made, as you, and the card then shows what
  was made. A change that deletes is in red. What it changes says so: a
  page's history shows **via the assistant**, and the audit log has an
  `assistant.apply` entry.

**Files.** **📎** in the box (or dropping files on the window) attaches up
to 10 files to your next message; they stay with the conversation, yours
alone (click one in your message to download it). The assistant reads what
they say — text and Markdown, Word, PowerPoint, Excel and OpenDocument
files, and a PDF's text (read in your browser, as Files does; a scanned PDF
has none) — a short one at once, a long one a part at a time. Ask it to sum
one up or answer from it. In Agent mode it can also line up, on the same
card:

- **Put a file in Files** — the file itself goes into a workspace's Files
  (a folder, if you say): "put these three draw.io files in Escola". A
  draw.io, Mermaid or Excalidraw file becomes a diagram or a whiteboard
  there; anything else goes as it is. It never passes through the model.
- **Make a page from a file** — a page with the file's text as it is
  (Markdown kept; a PDF's or a document's text as paragraphs), however long.
  For something rewritten — summed up, or one page per chapter — ask for
  that: it reads the file and writes the pages (better with a large model,
  or for short files).

Deleting the conversation deletes its files (what was put in Files stays).

A workspace's owners may keep the assistant out of it, or give it
instructions for it, in its settings (General → **Assistant**).

**Your own model.** When the owner lets people use their own, Settings →
**Assistant** sets up yours: your Claude, Gemini or OpenAI key, or your own Ollama
(public, with https — or one of the servers on Orbit's network the address
field suggests). **Use my own model** switches the assistant to it; the
window then shows its name with "· yours". There's no daily limit on yours,
and what the assistant reads of your Orbit goes to that service. The key is
sealed and never shown again.

Your conversations are kept for you: the clock icon lists them — open one to
carry on, delete one, or **Delete all**; **+** starts a new one. The owner may
set a daily number of messages (the window says how many are left).

## 26. Administration

Your name → **Admin** appears when you hold an admin privilege. Its pages
are in the list on the left (a row at the top on narrower screens):
**Users**, **Groups** and **API tokens** (need **Manage users**), **Roles** (**Manage
roles**), **Audit log** (**View audit log**), and **Branding** /
**Notifications** when the owner delegated them. Admin screens update live.

**Audit log**: every sign-in (failed ones too), account, role, workspace and
membership change, and every change of the owner's settings — one row each:
**When** (in your time zone and clock), **What** (in plain words: "Signed in",
"Changed the security policy"), **Who** (the name, with how and from where
under it), **Details** (what it was done to, and for a settings change which
fields became what — never a secret), **Result** (OK, or Failed with the error
and reason; failed rows are tinted). Above it: a **search** (who, what,
where), **Show** (Everything, Sign-ins and security, Failed sign-ins,
Accounts, roles and groups, Impersonations, Workspaces and pages, Git, Google
and the assistant, Owner, settings and backups), **Verify integrity** (checks
the tamper-evident chain) and **Download CSV** (what is shown). Show →
**Impersonations** lists each start and end (returned, or its time ran out)
and what was done in between — under the person's name with a **via
<admin>** pill.

> Admins manage **accounts**, not content: they can't open other people's
> workspaces.

### Users

The table shows **Username** (with **you** on your own row), **Type** (`SSO`
or **Local**), **Email**, **Roles**, **Status**, **Last sign-in** (for
example "3 days ago", or **never**) and **Actions**.

> **Who can act on whom.** Nobody can change the **owner's** account from here
> (the owner does it in Settings), and only the **owner** can change an
> **admin's** account: admins can't reset, disable, sign out, edit or delete
> each other. The server refuses it ("only the owner can change an admin's
> account").

Status chips:

| Chip | Meaning |
|---|---|
| **active** | Can sign in. |
| **disabled** | Can't sign in or use API tokens. |
| **locked** | Too many failed sign-ins. Hover it to see until when. |
| **temporary password** | Must choose a new password at the next sign-in. |
| **two-factor** | Has TOTP and/or a passkey (hover it to see which). |
| **two-factor not set up** | Two-factor is required but not done yet. |

**Create a user**

1. Click **New user**.
2. Fill **Username**, **Display name** and **Email**.
3. Leave **Generate a temporary password** ticked (recommended). Or untick it
   and type a **Password (min 8)**, and choose whether to **Require password
   change on first login**.
4. Pick **Roles** — leave them alone for the default, `member` (can create
   workspaces); untick everything for none (only workspaces they're invited to).
5. Tick **Require two-factor** if the user must set up an authenticator or a
   passkey at the first sign-in.
6. Click **Create user**.

With a generated password, the **User created** box shows it **once**. Click
**Copy password** and hand it over safely. The user must choose a new one at
the first sign-in.

SSO users don't need creating. They appear at their first SSO sign-in.

**Row actions** (icon buttons; hover for the name):

| Action | What it does |
|---|---|
| **Edit** | Change display name, email, roles, **Disable account**, **Require two-factor**; **Reset 2FA** (clears a lost authenticator); **Reset passkeys** (removes all their passkeys). |
| **Unlock** | Shown only when locked. The user can sign in again at once. |
| **Reset password** | Local accounts only. **Generate a temporary password** (shown once), or type one and choose **Require a new password at next sign-in**. The user is signed out everywhere. |
| **Force sign-out** | Signs the user out of every device. They must sign in again. |
| **Disable** / **Enable** | Disable asks first, then signs the user out everywhere. They can't sign in or use API tokens until enabled. Enabling does not bring old sessions back. Not shown for yourself. |
| **Impersonate** | Only when the owner turned on impersonation and you hold **Impersonate users**. Signs you in as that user for up to 15 minutes, in its own amber theme — a frame round the window, a tinted sidebar and a bar saying whose account it is, over every other theme — so it's never mistaken for your own session; you see their workspaces; **Return to my account** brings back yours. Not for yourself, disabled users or the owner; only the owner may impersonate an admin. Actions show `via <you>` in the audit log. |
| **Delete** | Removes the account for good. Not shown for yourself. Workspaces the user was alone in are deleted with it; in shared ones another member (an editor first) becomes owner if they were the last. |

Safety rules the server enforces:

- Only the owner can create an admin or give or take the `admin` role.
- You can't disable or delete the last active admin, or disable yourself.

### Roles

Roles give **instance** privileges — running Orbit, not access to
workspaces. Each role is a card with its **Members** and **Access**. Built-in
roles (can't be edited):

| Role | Privileges |
|---|---|
| `admin` | everything except the owner-gated privileges (superuser) |
| `member` | **Create workspaces** (the default for new accounts) |
| `none` | nothing — only workspaces they're invited to (the default for new SSO users) |

**New role**: a name, a description, and its privileges: **Create
workspaces**, **Manage users**, **Manage roles**, **View audit log**, **Check
for updates**, and —
granted only by the owner — **Impersonate users**, **Manage branding**,
**Manage notifications**. Add or remove members from a role's card.

### Groups

Teams, classes, departments: **Admin → Groups** (needs **Manage users**).
**New group**: a name, a description, and **roles** its people hold — on top
of their own. Add and remove **people** on its card. A workspace's owners
add the group to the workspace with a role (its Settings → Members →
**Groups**); the card lists where it is. Someone who joins the group gets
all of it at once; who leaves loses it (what they have of their own stays).

- Only the **owner** can give a group the `admin` role (or an owner-only
  privilege), or change a group that has one — as making admins is theirs.
- A change that would leave a workspace without an owner is refused.
- Groups from your identity provider (marked **From sign-in**) keep their
  people from there.

### API tokens

Every user's API tokens: **Name** (with its prefix), **Owner**, **Limits**
(read-only, or the privileges it keeps), **Last used**, **Expires**. The bin
icon **Revoke**s one; anything using it stops at once.

## 27. Owner controls

The instance **owner** is one account with the final say: the first admin,
until they transfer it. Your name → **Owner** has its pages in the list on
the left (a row at the top on narrower screens), by topic:

- **Instance**: **Feature flags**, **Branding**.
- **Sign-in & security**: **Security**, **SSO**, **Security alerts**.
- **Connections**: **Notifications**, **Assistant**, **Integrations**
  (Google Calendar, draw.io, Web tabs).
- **Data**: **Backups**, **Danger zone**.

### Feature flags

Only the owner changes them. A new Orbit starts lean — the integrations
off, for you to turn on; an Orbit from before 0.16 keeps the flags it had
(the integrations on).

| Flag | Default | What it turns on |
|---|---|---|
| **Active sessions** | off | **Settings → Active sessions** for every user. |
| **User impersonation** | off | **Impersonate** for holders of **Impersonate users** — which shows that user's workspaces. |
| **Calendar subscriptions** | on | Subscribing workspaces to outside calendars. |
| **Calendar feeds** | off | Private ICS feeds in Settings. |
| **Git integration** | off | GitHub, GitLab, Gitea and Forgejo accounts in Settings, lists made from repositories, tasks linked to issues. Under it, **Sign in with GitHub, GitLab, Gitea or Forgejo**: for each server, Orbit's OAuth2 application (its kind is told from the address — github.com, gitlab.com — or chosen) — on Gitea / Forgejo create one in Site administration → Applications (or Settings → Applications), *confidential*; on GitHub (server `https://github.com`) an *OAuth App* in Settings → Developer settings; on GitLab an application in Preferences → Applications (or Admin → Applications) with the *api* and *read_user* scopes — with the **redirect URI** shown here as its callback, and paste its client ID and secret. People then connect with one click. |
| **Personal notification channels** | off | Each person adds their own Discord / Slack / Teams / Telegram / ntfy / Gotify channel. Under it, tick **which kinds** people may add — whether or not you set up a shared one; a channel of a kind you untick is kept but gets nothing. |
| **Invite links** | on | Owners make links to their workspaces; people join through them, making an account if they need one. Off: existing links stop working. |
| **Two-way calendar sync** | off | Workspace owners keep the workspace's calendar in step with a CalDAV calendar (iCloud, Nextcloud, Fastmail…) or Google Calendar. |
| **Guest links** | on | Editors open a page (and what's under it) to anyone with its link, without an account. |
| **Public forms** | off | Editors give a database's form a public link: anyone with it can add a row. |
| **Websites** | off | A workspace's owners publish some of its pages as a read-only website. |
| **Connected apps** | off | Each person connects other apps: their cards on Home, their notifications in the bell. |
| **Step-up re-authentication** | off | **Confirm it's you** before security and SSO changes, feature flags, backups, owner transfer and impersonation. |

### Integrations

**Google Calendar**: lets workspace owners sync with their Google calendars.
In Google Cloud, create a project, turn on the **Google Calendar API** and
the **CalDAV API**, set up the OAuth consent screen, and create an **OAuth
client ID** (*Web application*) whose authorised redirect URI is the address
the card shows; paste its client ID and secret, **Save**. The secret is kept
sealed with the master key. **Remove** turns it off (syncs already linked
stop at their next run).

**Diagrams (draw.io)**: the address the Diagrams module loads the draw.io
editor from — draw.io's own (`embed.diagrams.net`, the default), or your
own draw.io container. **Use the default** goes back to `DRAWIO_URL` (or
draw.io's own).

**Web tabs (other sites)**: the sites workspaces with the [Web tabs](#23-web-tabs)
module may show inside Orbit, one per line — `https://gitea.example.org`,
`http://grafana:3000` (with its port), or `https://*.example.org` for all
its subdomains. Only these may be framed (Orbit's Content-Security-Policy
names exactly them), and a tab's address must be on one. Until you save
the list, `EMBED_SITES` gives it. Each site must also let Orbit show it (see
[Web tabs](#23-web-tabs)). Orbit tabs already open show a newly allowed site after a
reload.

### Assistant

The model behind the built-in assistant (off by default).
**Claude (Anthropic)** with an API key (the model starts as
`claude-opus-5-5`), **Gemini (Google AI Studio)** with a key made at
aistudio.google.com → Get API key (the model starts as
`gemini-flash-latest`; any Gemini model's name works, e.g. a Pro one),
**OpenAI, or a server that speaks its API** (OpenAI's,
LM Studio, vLLM… — its address ending in `/v1`, a key if it needs one), or
**Ollama** (its address, e.g. `http://ollama.lan:11434`, the model's name,
e.g. `qwen3.6:35b-a3b`, and the **context size** — how much of each request
the model reads, 16384 tokens unless you say; Orbit's instructions and tools
alone are some 7,000, and with less the model misses them). For Agent mode,
pick a model good at using tools. **Messages per person a day** (0: no limit) — with
your key, that's what you pay for. The key is sealed with the master key and
never shown again (**Remove the key**); saving asks for your password again
when step-up is on. What the assistant reads to answer is sent to that
model's service: for nothing to leave your network, use an Ollama of your
own. For Claude, Anthropic's server-side fallback is on: if the model
declines on safety grounds, Anthropic answers with another model in the same
call. **Let people use their own**: each person may then set up their own
model in Settings → **Assistant** and use it instead of this one — or as the
only one, with the assistant itself off. Your daily limit doesn't apply to
theirs. Their address must be public and use https, unless it's on a server
listed in `AI_SERVERS` (see [Configuration](CONFIGURATION.md)).

### Backups

One encrypted archive of the whole database — accounts, roles,
every workspace and its content, settings and the audit log.

- **Download a backup now**: sealed with `ORBIT_MASTER_KEY` (restore it with the
  same key), or tick **With a passphrase** (12+ characters, typed twice) to
  keep it apart from the key. Either way the secrets inside — two-factor, SSO
  and notification secrets, calendar addresses — stay sealed with
  `ORBIT_MASTER_KEY`.
- **Automatic backups**: every N hours, keeping the N newest, to a
  **directory** in the container (mount a volume there) or an **S3** bucket
  (keys in `BACKUP_S3_ACCESS_KEY` / `BACKUP_S3_SECRET_KEY`). **Run now** tests
  the destination. Each one is then **test-restored**: read back from where it
  went, opened with the key, checked and brought up to this version on the
  side, nothing live touched. The card says "Restore tested"; a backup that
  fails the test counts as failed (and is tried again in an hour).
- **Restore a backup**: a backup of this same Orbit, from the card — pick the
  file (it says when and by which version it was made), its passphrase if it
  has one, **Restore…** and confirm. Everything becomes the backup's;
  the **audit log stays as it is**, with the restore in it; everyone, you too,
  signs in again. A backup of **another** Orbit install (another
  `ORBIT_MASTER_KEY` or database): stop Orbit and run `orbit restore-backup`
  (see [Configuration](CONFIGURATION.md#commands-in-the-binary)); the old
  database is kept as a copy.
- **Files** (attachments, pictures) are in the archive when they're kept in
  the database (the default). Kept in a directory (`UPLOAD_STORE=dir`), each
  automatic backup copies the new ones into `files/` beside its archives;
  kept in S3, back the bucket up there. The card says which applies (see
  [Configuration → Uploads](CONFIGURATION.md#uploads)).

### Security alerts

Get a message when one of these happens:

- **Impersonation started**
- **Ownership transferred**
- **Admin role granted**
- **Security/SSO config changed**
- **Session token reuse (possible theft)**

Under **Notify via**, tick the channels (set them up in **Notifications**
first). With email, **Alert email recipient** defaults to the owner's email.

### Danger zone

**Transfer ownership**:

1. Pick an active user in **Select a user…**.
2. Click **Transfer ownership**.
3. Type the user's name to confirm, and click **Transfer ownership**.

> You lose owner-only access at once. Only the new owner can give it back.

### Branding

**Application name**, **Accent colour**, **Show logo / application name in
sidebar**, a **Custom login page message**, and your own **logo** and
**favicon** (without them Orbit shows its planet icon).

**Privacy and terms**: the instance's **privacy policy** and **terms of
service**, in Markdown, public at `/privacy` and `/terms` and linked from the
sign-in page. Left empty, the privacy policy is Orbit's own text (what it
keeps, the accounts people connect, Google's Limited Use statement), in each
reader's language — **Start from Orbit's text** puts it in the box to adapt
(e.g. to add who to contact); empty terms mean no terms page. Google asks
for the privacy policy's address (and `PUBLIC_URL` as the home page) before
it lets people sync their Google Calendar (Owner → Integrations → Google Calendar).

**Developer themes** (off by default): turn on **Enable developer themes** and
pick one of seven — **Steel Blue**, **Gold Leaf**, **Blood Red**, **Ink**,
**Forest Green**, **Royal Purple**, **Ember Orange**. A
theme sets the accent colour for everyone (the accent picker is locked, with a
note) and brings the UBonito Orbit crest (the blackletter "U" on Orbit's ring)
and the blackletter **UBonito** wordmark. Under **Apply the theme's assets — or
keep your own**, choose per asset: **Logo / mark** (theme crest, or your logo /
the default), **Wordmark** (UBonito or the app name), **Favicon** (the theme's,
or yours / the default). **Ink** follows light and dark mode (a bone crest in
light mode, a dark one in dark mode); the others look the same in both. While a
theme is on, **Show logo** and **Show application name** are greyed out: the
theme always shows its crest and wordmark. A personal accent (Settings →
Appearance) still wins over the theme's colour for that person, never over its
crest or wordmark. Turning the themes off puts everything back. Links and
titles use a darker or lighter shade of the theme's colour where the colour
itself would be hard to read on the page.

With a theme, the **sign-in page** stands on the theme's dark background, and
a phone or computer that installs Orbit (or adds it to the Home Screen) gets
the theme's crest as its app icon.

**Let each person choose** (under the switch): everyone can then pick another
theme, or none, for themselves in **Settings → Appearance → Developer theme**.
The theme chosen here stays the default and the sign-in page's.

**Live preview** shows the result before you save — the tab, the sidebar brand
and a button; **Save branding**.

**Holiday themes** (off by default): for a few weeks around a holiday, Orbit
dresses up for everyone — every page and the sidebar in the holiday's colours
(light and dark, over a developer theme too), its own mark in place of the
logo, the Today tile in its pattern, and falling snow, bats, confetti or
petals; on the overviews (your Home and each workspace's) also lights,
bunting or things on threads along the top and art on the cards, and by your
greeting a countdown ("51 days to Christmas"; New Year's in hours on 31
December). Christmas also puts a snowy pine forest with a glowing cabin behind
the page (a moonlit night in dark mode, a snowy afternoon in light). Pick **Off**, **Automatic** — each in its season:
Halloween 25–31 October, Christmas 20–26 December, New Year's Eve
27 December – 1 January, Easter Palm Sunday – Easter Monday, Santos Populares
10–14 June, Lunar New Year three days before to four days after (the card
says which shows now) — or one of the six, shown now whatever the date. It's saved at
once. With **Let each person choose** on (each card, holidays and seasons,
has its own), everyone can pick their own holiday or season theme, or none,
in **Settings → Appearance** (yours stays the default); otherwise each person can turn off only the falling part (**Theme
effects**). Dialogs and menus keep Orbit's
look; with reduced motion set on the device, nothing falls and nothing
moves.

**Season themes** (off by default): the whole app in the season's colours,
with petals, summer light, leaves or snow drifting across, things hung on the
overviews and, with liquid glass on, a landscape of the season behind it.
Pick **Off**, **Automatic** — spring 20 March – 20 June, summer 21 June –
22 September, autumn 23 September – 20 December, winter 21 December –
19 March — or one of the four, shown now whatever the date. A holiday theme
in its days shows instead. With **Let each person choose** on, everyone can
pick their own season theme, or none, in **Settings → Appearance**.

**Event themes** (only when the server has a theme shelf, `THEME_SHELF_URL`):
a look for a day or a few — a premiere, a launch, a birthday — made without a
new version of Orbit. Each comes as a pack on the theme shelf: its colours (one
look, dark or light, whatever each person's own), a picture behind the page,
its crest in the sidebar and the browser tab, a wordmark in place of the
app's name (a pack can also hide Orbit's own mark or name for its days),
a font, pictures falling as
the holiday themes' snow, and a line across the top of the page. On its days
everyone has it, over a holiday, season or developer theme, unless they
turned event themes off in **Settings → Appearance**; when two overlap, the
shorter one shows, then one made for Orbit over one for every app. The card
lists the shelf (the branch and commit it's on, when it last answered, or
since when it hasn't) and every pack with its days — **On now**, **Not shown
today** (another pack wins the day), coming, or **Past** — any **clash**
(packs on the same days where only the start date or the folder name
decides, most likely a mistake to fix on the shelf), and the ones the shelf
refused, with why. **Preview for me** shows a pack to you alone, whatever its days
(**Stop** on the banner, or the button again, ends it); **Check now** asks the
shelf at once (otherwise every 2 minutes). **Turn on for everyone** puts a
pack on for everyone now, whatever its days, until its **Last day** or until
**Stop**; it wins over the calendar, and each person's own switch still
applies. A pack can also have a **secret word**: whoever types ↓ ↓ ↑ ↑ → ← → ←
and then the word (anywhere but a text field; no Enter: it's on a second
after the last letter) gets that pack, for
themselves, until they turn it off in **Settings → Appearance**. The card
marks those packs (**Secret word**; never the word itself), and **Secret
words** turns them off for Orbit. A pack is data only — colours,
pictures, fonts, words — checked by the shelf and again by Orbit, and served
from Orbit's own address; how to write one is in the themes repo's README.

> Try ↑ ↑ ↓ ↓ ← → ← → B A anywhere in Orbit.

### Notifications

The channels reminders and alerts can use. **Your channels** (with how many
of the eight are set up) lists them, each with what it sends to and how it
did last — **Working**, **Failed** (and why: the last test or delivery
went wrong) or **Not tested yet** (new, or its settings changed since).
**Add a channel** (with a search) lists the rest, by kind: chat, push,
email, developer. **+** or **Edit** opens a channel's window: fill its
settings, **Send a test** (it saves first; email goes to your own address)
and **Save**. **×** removes one: its settings are cleared and nothing more
goes to it.

| Channel | Settings |
|---|---|
| **Email (SMTP)** | Host, Port, Username, Password, From address, Use STARTTLS |
| **Discord** | Webhook URL |
| **Telegram** | Bot token, Chat ID |
| **ntfy** | Server URL, Topic, Token (optional) |
| **Gotify** | Server URL, App token |
| **Microsoft Teams** | Workflow URL: in the Teams channel, **Workflows → "Send webhook alerts to a channel"**, and paste its URL. Messages come as an Adaptive Card. |
| **Slack** | Webhook URL of a Slack app's **Incoming Webhook** |
| **Integration webhook** | URL, Signing secret. A signed JSON POST for every audit-log event — accounts, roles, workspaces and their members, settings; never workspace content (HMAC-SHA256 in `X-Orbit-Signature`, the event in `X-Orbit-Event`). See [API](API.md#live-updates-and-the-webhook). |

Each user picks which of these their reminders also go to (Settings →
Reminders).

### Security

| Switch | Effect |
|---|---|
| **Sign a device out after it's unused for** | 1, 7 (the default), 14, 30 or 90 days. A signed-in device stays so while it's used — each use starts the count again — and one left unused this long signs in again. Applies to the devices already signed in. |
| **Enforce two-factor authentication** | Every local user without two-factor must set it up at the next sign-in. SSO accounts are exempt (the provider handles MFA). |
| **Hide password login** | Hides the user name and password form when SSO is on. It is always back at `/login?local=1`. |
| **Auto-start SSO sign-in** | Opening the sign-in page goes straight to the SSO provider. Skipped at `/login?local=1`. Needs SSO on. |
| **Allow passwordless passkey sign-in** | Shows **Sign in with a passkey**. Passkeys as a second factor work either way. |

> Before you hide the password form or auto-start SSO, test an SSO sign-in in
> a private window, and bookmark `/login?local=1`.

### SSO

**Single sign-on**: the identity providers people sign in with, each its own
button on the login page. **Sign-in providers** lists them, each with what
it points to (the issuer, allowed domains, groups claim) and how it did last:
**Last sign-in** (when), **Failed** (when, and why under it — a refused
client secret, an address outside the allowed domains, a SAML response
refused…), **No sign-in yet** or **Off**; **Edit** and **×**. **Add a
provider** has starting points — each fills in what it can (the name, the
id, the groups claim, where to look at the provider and the issuer's usual
shape) and can be used again: **Authentik**, **Keycloak**, **Microsoft Entra
ID**, **Any OpenID Connect**, **Google** and **SAML 2.0**. A provider is set
up in its own window. **Google** adds Google sign-in; the OpenID Connect ones
any other; **SAML** adds one
that speaks SAML 2.0 (ADFS, Okta, Entra, Shibboleth…) — give it the
identity provider's **metadata URL** (or paste its metadata), and give the
identity provider the **Entity ID** and **Reply URL (ACS)** shown; its
**groups** and **roles attributes** work as the claims below. For each: a **name**
for its button and an **id**, the on/off switch, **Issuer URL** with **Check
the issuer** (not for Google), **Client ID**, **Client secret** (write-only), **Redirect
URL** (register this exact URL at the provider, for example
`https://orbit.example.org/api/v1/auth/oidc/callback` — the same for all),
then:

- **Allowed email domains**: only accounts with a verified email of these
  domains sign in (Google: of your Google Workspace domain too). Empty:
  anyone the provider lets through.
- **Groups claim** (e.g. `groups`): each sign-in puts the person in exactly
  the groups the provider names — made here as needed, marked **From
  sign-in** — so giving such a group roles or workspaces (Admin → Groups)
  follows your directory.
- **Role claim** and **Default role**: roles by name from a claim, else the
  default role.

New users are created at their first sign-in, one account per provider. The
first provider (id `default`) is the one from before there could be
several: its people keep their accounts.

**Provisioning (SCIM)** (its row under the providers: **Off**, **Last used**
when the identity provider last called it, or **Refused a request** — a
wrong or missing token — and **Edit**): so Okta or Microsoft Entra make,
change and deactivate accounts and groups here as in their directory (rather
than at a first sign-in). Turn it on, give the identity provider the **SCIM base URL**
and a token (**Make a token**, shown once), and the **role of a new
account**. It changes only what it made — never someone's own account;
removing someone there deactivates them here (their work stays). See
[SSO-entra](SSO-entra.md#9-optional-provision-accounts-and-groups-with-scim).

Step-by-step guides: [SSO-entra](SSO-entra.md) (Microsoft Entra ID) and
[SSO-authentik](SSO-authentik.md).

## 28. On a phone

Open Orbit in Safari and **Share → Add to Home Screen** (Chrome on Android:
**Install app**). It opens full screen, without the browser bar. On a phone:

- the sidebar is behind ☰ (top left); ⌕ (top right) opens search;
- a **tab bar** at the bottom holds the current workspace's modules (or Today,
  Calendar, Quick Notes and Quick Draw);
- the calendar's Month shows dots, with the chosen day's list underneath;
- Tasks show the lists first, then a list;
- the Timeline keeps a narrow column of names; hold a bar to drag it;
- boards scroll sideways one column at a time; long-press a card to drag it;
- **Share → Orbit** in other apps saves a link or text to Quick Notes
  (Android; on iPhone, a shortcut — see [Quick Notes](#quick-notes-your-own)).

Orbit needs a connection: it doesn't work offline yet ([roadmap](ROADMAP.md)).

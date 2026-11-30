---
name: lurk
description: Read-only access to the chat the user is signed into on this Mac — Slack workspaces and Signal Desktop. Catch-up digests across both, plus per-source listing, history, threads, and search. Use when the user asks you to look at, check, catch up on, summarize, or search their Slack or Signal (a channel, DM, thread, conversation, or workspace). Also sees live Signal group calls and, only where the user has allowed it, joins, starts or leaves one from Signal Desktop. Reads their own desktop sessions; never sends messages.
---

# lurk

Read-only visibility into the chat the user is signed into on this Mac:

- **Slack** — every workspace signed into the **Slack desktop app**. Reuses the
  user's own session (the per-team `xoxc-` token from Local Storage plus the `d`
  session cookie from the encrypted Cookies DB, decrypted with the "Slack Safe
  Storage" Keychain key) to call Slack's Web API.
- **Signal** — the local **Signal Desktop** store. Reads the SQLCipher-encrypted
  `db.sqlite` directly, with the DB key recovered from `config.json` via the
  "Signal Safe Storage" Keychain secret.

**Read-only by design.** Slack calls are restricted to an allowlist of read
methods; Signal only ever runs `SELECT`s against a *copy* of the database. No
code path posts, replies, reacts, edits, deletes, or marks anything read. Do not
try to make it write — that is not what the user authorized.

**One exception, off by default:** Signal group calls (see [Calls](#signal-calls)
below). lurk refuses to join, start or leave one unless the user's config names
that conversation.

## Running it

```
~/.claude/skills/lurk/lurk [--json] <command> [...]
```

If the binary is missing, reinstall from a clone: `make install`. (A rebuilt
binary has a new code identity, so macOS re-prompts for Keychain access once —
click **Always Allow**.)

## Commands

```
lurk summary [--hours 24] [--workspace s] [--no-slack] [--no-signal]

lurk slack workspaces
lurk slack summary  <ws> [--mentions-hours 24] [--threads-hours 8]
lurk slack mentions <ws> [--user U…] [--hours 48] [--count 50]
lurk slack users    <ws> [--filter s]
lurk slack channels <ws> [--filter s] [--types t]
lurk slack history  <ws> <#channel|ID> [--limit n] [--oldest ts] [--cursor c]
lurk slack replies  <code|permalink> [--limit n]
lurk slack replies  <ws> <#channel|ID> <thread_ts> [--limit n]
lurk slack search   <ws> <query> [--count n]
lurk slack file     <ws> <fileID|url_private> [--out path]
lurk slack raw      <ws> <method> [k=v ...]

lurk signal conversations [--filter s] [--dms|--groups] [--limit n]
lurk signal history <conv> [--limit n] [--before rowid]
lurk signal search  <query> [--conv c] [--count n] [-C n | -A n -B n]
lurk signal file    <ref> [--out path]
lurk signal summary [--hours n]
lurk signal whoami
lurk signal raw     <SELECT ...>
lurk signal calls
lurk signal call join  <conv> [--mic] [--camera]
lurk signal call start <conv> [--mic] [--camera] [--ring]
lurk signal call leave

lurk scope
```

- `--json` (anywhere in the command) emits raw JSON instead of formatted text.
- `<ws>` is a case-insensitive substring of a Slack workspace name or URL.
- `<conv>` is a Signal conversation id, or a substring of a contact/group name
  or phone number. Ambiguous substrings list the candidates.
- Slack channels can be `#name` or an ID (`C…`/`D…`/`G…`).

## Which command to reach for

**"Catch me up" / "anything I've missed?" → `lurk summary`.** It spans every
signed-in Slack workspace *and* Signal in one digest, ordered by how personally
addressed things are: mentions of the user first, then unread DMs and
conversations, then threads they're in, then ambient unread channels. Narrow it
with `--workspace` or `--no-signal` when the user names one place.

A source that can't be read (signed out, app not installed) is reported on
stderr and skipped, not fatal — check stderr before telling the user a source
was quiet, since "skipped" and "nothing waiting" mean very different things.

**"Did I answer X?" → `lurk slack mentions <ws>`.** For each recent mention it
expands the whole thread and flags whether the user has since replied, sorting
**unanswered mentions to the top**. `summary` and `search` surface the mention
but never the user's *own* reply one level down, so a handled mention looks
identical to a waiting one there — this command is the one that tells them apart.
Use `--user U…` to ask the same question about a teammate.

**Reading a specific conversation** → `slack history` / `slack replies` /
`signal history`. **Finding something** → `slack search` (Slack's own search
syntax) or `signal search` (substring over message text).

**Reading the conversation *around* a Signal hit** → `signal search` takes
grep's context flags: `-C n` (or `--context n`) shows n messages on each side of
every match, and `-A n` / `-B n` set the after/before sides independently. With
context the hits are grouped by conversation and the matched line is marked with
`>` — so a match from days ago comes back with the exchange it sat in, without a
second `history` call to reconstruct it. (Slack threads already travel with their
replies; this is the flat-conversation equivalent for Signal.)

**Opening a thread you just saw** → `slack search`, `history`, and `mentions`
tag each thread with a short `[code]`. Pass it straight to `slack replies <code>`
— no need to copy a `thread_ts`. Codes are stable for the session (`--json`
carries them as `lurk_code`/`code`); a full permalink works too, and is the
durable form to keep across sessions. Prefer the code over transcribing a
16-digit id — it's the same thread with far less to get wrong.

**Getting the actual image/file behind a message** → `lurk slack file <ws>
<fileID>`. Text output marks non-text content with `[image]`, `[file]`, or
`[attachment]` lines under the message, carrying the alt text and URL — enough to
know something is there and often enough to read it, but a chart still needs
fetching before you can describe it. `--json slack history`/`replies` expose each attachment's
`id` (and `url_private`); pass either to `slack file` to download the bytes (an
authenticated read-only GET, restricted to Slack's file hosts). Without `--out`
it saves to the temp dir under the file's own name and prints the path, which you
can then read/view; `--out -` streams to stdout.

Signal works the same way: `signal history`/`search` tag each message's
attachments inline, e.g. `[image: shot.png — fetch with: lurk signal file 4821]`
(`--json` carries them as an `attachments` list). Run the printed command to save
a decrypted copy. A tag saying `not on this Mac` means Signal Desktop never
downloaded it and it has likely expired from Signal's servers — say so rather
than retrying.

**Reactions are replies.** A 👍 is often the whole answer to "Approve?", so read
them before concluding nobody responded. `signal history` ends each message's line
with its reactions, who and when: `{👍 Sam 09:15, Kim 09:31 · ❤️ me 09:20}`.
`signal search` shows counts only (`{👍2 ❤️}`); its `-C` context lines show the full
form. `--json` carries a `reactions` list (`emoji`, `from`, `from_me`, `at`, with `at`
null on old reactions). A conversation whose latest activity is a reaction
previews as `Sam reacted 👍 to "Approve?"`.

## Signal calls

**"Is a call on?" → `lurk signal calls`.** Read-only, always allowed. It lists
live group calls and says whether this Mac's Signal is on one (`--json` gives
`live`, `desktop`: `none|lobby|joined`, and `signal_running`).

Read it carefully before reporting:

- A live call means *someone* is on it — not necessarily the user. They may be
  on it from their phone, or not at all.
- `signal_running: false` (or the "isn't running" line) means calls **can't be
  seen**, not that there are none. Signal Desktop has to be running when a call
  starts for lurk to ever notice it.
- A call can be up to a couple of minutes stale. Group calls only; 1:1 calls
  don't show up.

**Joining, starting, leaving → `lurk signal call …`.** These press Signal
Desktop's own buttons, so they are real actions other people see:

- **Only do it when the user asked for it**, for that conversation. "Check if a
  call is on" is not a request to join one.
- `join` only joins a call that is already running; `start` only starts a new
  one. Neither falls through to the other — pick the one the user meant.
- **Starting notifies the whole group**, every time. It doesn't ring phones
  unless you pass `--ring`; only pass it if the user said to ring people.
- Entering is muted with the camera off. Pass `--mic` / `--camera` only if asked.
- If this Mac is already on a call or has a lobby open, `join`/`start` refuse and
  say so. Report that; don't `leave` first unless the user asked you to.
- After `join` or `start`, the Mac stays on the call until someone leaves.
  Don't walk away from it: `leave` when the user's purpose is served, or tell
  them it's still connected.

**When it's refused for permission**, the error prints the exact
`signal-calls <conversation>` line and the file to add it to. Relay that and
ask; do not add the line yourself, and do not press Signal's buttons some other
way. That line is the user's decision about where an agent may act.

Other refusals are worth relaying verbatim, since each names its fix: Signal
Desktop not running, its window closed, the chat not visible in Signal's list,
the call window minimized, or the terminal lacking Accessibility permission
(System Settings → Privacy & Security → Accessibility).

## Scope: what this machine lets you read

Most machines have no scope configured and everything below is moot — lurk reads
whatever the user is signed into, as it always has.

Where a scope *is* configured, a config file lists the workspaces, channels, and
Signal conversations lurk may read; every command is bound by it, and each run
prints `N results excluded by scope` on stderr.

**Treat that count as information, not noise.** It's what distinguishes "scope
hid this" from "nothing was waiting" — say which it was rather than reporting a
quiet day.

**When something is refused, the error names the exact line that would allow
it.** Relay that to the user and ask; don't work around it, and don't retry the
same read another way. `slack raw` and `signal raw` are refused outright while a
scope is in force, by design — that's not a bug to route around.

Looking up who someone is stays available under a scope: `lurk slack users <ws>`
lists the whole workspace directory (id, display name, real name, and which one
is you), and `lurk --json slack workspaces` carries your own member ID as
`user_id`. Use those to turn a `<@U123>` into a name, or to tell the user's own
messages apart from everyone else's — not `slack raw`.

`lurk scope` prints which file applies and resolves it against the live sources,
so a channel named in the config that matches nothing simply won't be listed.
That's the first thing to run when a digest looks emptier than expected.

If the user asks you to *set up* a scope, the format is one entry per line:

```
# work only
slack Acme Corp              # a whole workspace, by name, ID, or subdomain
slack widgets/#eng           # just this channel
signal Team Chat             # by conversation name, ID, or phone number
```

Save it as `~/.config/lurk/scope`, or anywhere with `$LURK_CONFIG` pointing at
it. It's an allowlist: anything unnamed is unreadable, including a whole source
— a Slack-only file excludes all of Signal. Use `lurk slack channels <ws>` and
`lurk signal conversations` to get exact names first, then `lurk scope` to
confirm the file resolves to what the user meant. A `$LURK_CONFIG` pointing at a
missing file always fails loudly; for an unattended setup also set
`LURK_REQUIRE_SCOPE=1`, so running with *no* config fails too rather than
quietly reading everything.

## Limitations worth knowing before you report a gap

1. **Desktop sessions only.** Slack shows only workspaces signed into the
   desktop *app* (browser-only sessions don't count); Signal reads only Signal
   Desktop, never a phone. If something the user expects is missing, that's the
   usual reason — they sign in on the desktop app and it appears automatically.
2. **Free-tier Slack workspaces gate history.** `conversations.history` and
   search return empty (`"is_limited": true`) even though channel and user
   metadata read fine. That's Slack's plan limit, not a failure — say so rather
   than reporting the channel as empty.
3. **Keychain access.** Reading the "Slack/Signal Safe Storage" secrets triggers
   a native macOS prompt on first run after a rebuild. In Claude Code this may
   also need a Bash permission rule for `security find-generic-password`.
4. **Signal search is substring, not full-text.** Signal's FTS index uses a
   custom tokenizer this engine can't load, so `search` scans message bodies
   with `LIKE` — predictable, but no stemming or ranking.

## Notes

- Credentials live in memory only; the Signal DB copy lands in a temp dir and is
  deleted on exit. No message content is written to disk or logged; the only
  file lurk keeps is the cached latest version number (below).
- **Updates:** once a week lurk checks GitHub for a newer release and, if
  there is one, prints `lurk vX is available … run <path>/update.sh` on stderr
  every run until upgraded. Tell the user and offer to run that script with
  `--yes` (it rebuilds in ~30s); never upgrade without their go-ahead.
  Installs kept current by a sync tool have no `update.sh` and never print this.
- Slack tokens rotate when the user signs out or Slack forces re-auth; stale
  tokens are validated and dropped each run, so it self-heals.
- This reads the user's *own* accounts using their *own* local sessions. It is
  not a sanctioned Slack or Signal integration — fine for personal read-only
  use, not something to point at anyone else's data.

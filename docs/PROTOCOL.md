# AO2 Protocol — as implemented by AsyncAO

Reference: AO2-Client 2.11 source (which wins every conflict) and live server
behavior. It is implemented in `src/protocol`, `src/courtroom` and `src/network`.

AsyncAO speaks both wire formats, the classic FantaCode (below) and JSON, through
[aolib](https://github.com/AO-Underground/aolib), which owns the encoding. The
client finds out for each frame which one it is, and answers in the same.

## Transport

WebSocket text frames only (`ws://` / `wss://`), one packet per frame.
Legacy raw-TCP framing is **deliberately not implemented**.

```
HEADER#field1#field2#…#%
```

Field escaping (apply on send per field; unescape after `#`-split on
receive), in AO2-Client's exact order:

| Char | Escape |
|---|---|
| `#` | `<num>` |
| `%` | `<percent>` |
| `$` | `<dollar>` |
| `&` | `<and>` |

Quirk kept for compatibility: `SC` character entries are split on `&` and
then percent-decoded *again* per sub-element (AO legacy double decode).

## Handshake (fast-loading; the only flow modern servers use)

| Server → client | Client replies | Notes |
|---|---|---|
| `decryptor#…` | `HI#<hdid>` | FantaCrypt is dead; HI goes plain. `<hdid>` is per-server: `asyncao-` + sha256(this server's address + the device hash) — see `src/identity` |
| `ID#<player id>#<software>#…` | `ID#AsyncAO#<version>` | |
| `PN#<cur>#<max>[#desc]` | `askchaa` | player counts; the reply is what requests SI (webAO handshake.ts; AO2-Client networkmanager.cpp `join_to_server`) |
| `FL#<feature>…` | — | see Features |
| `ASS#<url>` | — | asset repo URL, percent-decoded (2.9.2+) |
| `SI#<chars>#<evidence>#<music>` | `RC` | begin fast loading |
| `SC#<name[&desc]>…` | `RM` | character list |
| `SM#<areas…><music…>` | `RD` | split at the first audio-extension entry |
| `DONE` | — | joined; char select usable |
| `CharsCheck#…` | — | taken flags (`-1` = taken) |
| `PR#<id>#<type>` | — | live player roster change: type `0` join, `1` leave (PlayerStateObserver; streamed from connect, no opt-in) |
| `PU#<id>#<type>#<data>` | — | live player field: type `0` OOC name, `1` char folder, `2` showname, `3` area id, `4` IPID (extension — see below); UID-keyed |
| `PV#<id>#CID#<char id>` | — | our character confirmed |
| `BN#<background>[#pos]` | — | background change |
| `MC#<track>#<char id>#…` | — | music / area transfer |
| `CT#<name>#<text>` | — | OOC chat |
| `KK/KB/BD#<reason>` | — | kick / ban notices |
| `checkconnection` | `CH#<char id>` | keepalive |

Outgoing actions: `CC#<player id>#<char id>#<hdid>` (pick character),
`MS#…` (chat), `CT#<name>#<text>` (OOC), `MC#<track>#<char id>` (music
**and** area transfers — an area name in place of a track moves rooms),
`ZZ[#reason]` (mod call).

Iniswap: the `char_name` field of outgoing `MS` is the folder receivers
stream sprites from; it need not match the server-slot character (servers
relay it as-is). AsyncAO takes it from the character that is worn —
the slot, `CC`, and `PV` are untouched.

Desk visibility: the outgoing `MS` `desk_mod` (field 0) is the SELECTED emote's
char.ini `desk_mod` (the optional 5th `[Emotions]` field), defaulting to **show**
(`1`) when the emote omits it — AO2 `get_desk_mod` parity (an absent field reads
as a non-hide value). Only an explicit `0`/`3`/`5` hides the desk.

## `PU` type 4 — the mod-only IPID field

Stock `PU` carries no IPID, which is the one field a moderator needs and the only
reason a client has to fall back on polling `/gas` for a roster it already has
live. AsyncAO accepts **`PU#<id>#4#<ipid>`** as a dedicated field.

Because 2.11 addresses `PU` by position, adding a type is backward compatible: a
client that doesn't know type 4 falls through its switch and ignores it.

Notes for server authors:

- **Send it per recipient, only to authenticated moderators.** `PU` is written
  per client, not broadcast once, so this is a routing decision the server owns.
  Sending IPIDs to every client would deanonymize every player to every other
  player regardless of what any client's UI chooses to display — a modified
  client sees whatever it is sent.
- **The value is opaque.** Akashi uses 8 hex characters; Athena/Nyathena use a
  longer base64-ish token. AsyncAO shows it as it is, so any
  server's format works.
- Escape it like any other text field.

Some servers put the IPID in brackets behind the name instead. AsyncAO shows that as part of the name.

## Rate limits and close codes

Servers limit how much a client may send. Akashi counts packets per second: by default it warns at 20 and disconnects
at 40 (10 and 20 in older configurations). Joining and logging in takes about 16.
Nyathena counts out-of-character messages per IP (`ooc_rate_limit`) and all messages per client (`message_rate_limit`);
its sample has 4 in 1 s and 20 in 10 s.

Nyathena often closes the connection before its explanation is sent, and always with code **1000 and no reason**, also for a
kick, a ban or a shutdown. A close without a reason therefore says nothing about why.

## Features (`FL`), wire names

`yellowtext flipping customobjections fastloading noencryption deskmod
evidence cccc_ic_support arup casing_alerts modcall_reason looping_sfx
additive effects y_offset expanded_desk_mods auth_packet prezoom
custom_blips`, one of `auth_password auth_basic` (see Logging in), and from Akashi
`command_packets several_players settings_list` — matching is case-insensitive.

Gating rules implemented:
- MS fields ≥ 15 are honored only with `cccc_ic_support`.
- Pair `^order` is sent only with `effects`.
- `x&y` offsets are sent only with `y_offset` (else x-only).
- Custom objection names (`4&name`) require `customobjections`.
- `flipping` gates whether pair/self flips are rendered.

## Logging in (`auth_password`, `auth_basic`)

AO2 only has `AUTH` from the server: `AUTH#1#%` after a login as a moderator,
`AUTH#0#%` when it failed, `AUTH#-1#%` after a logout. With one of these features,
the client can send `AUTH` too, in place of a command in the OOC chat:

| Feature | Client → server |
|---|---|
| `auth_password` | `AUTH#<password>#%` |
| `auth_basic` | `AUTH#<username>#<password>#%` |

- A server announces **exactly one** method, the one that it uses, in addition to
  `auth_packet`. The packet does not name it again.
- Another `auth_<name>` is free for other methods. A client that does not know the
  name, or finds more than one, says so and leaves it to the server's commands.
- Fields are escaped as usual. In JSON it is
  `{"$header": "AUTH", "credentials": ["<username>", "<password>"]}`.
- The answers stay those of AO2. `AUTH#1#%` is only for moderators: a login to the
  account of a player is confirmed in the OOC chat. So is everything else, such as
  a wait after too many attempts.
- Servers should count failed attempts the same way as for their command.

## Commands as packets (`command_packets`, Akashi)

`CMD#<ooc name>#<command>#<argument>…#%` runs a slash command without an OOC
line around it. The command has no slash, and the line is split at every single
space with empty parts kept: the server can put it together again, which a
password starting with `/` needs. Without the feature the line goes out as `CT`.

`CML#%` (sent after `DONE`) asks for the commands we may use. The server answers
`CML#<json>#<json>…#%` and from then on sends the whole list again whenever it
changes: another area, a login or logout, changed permissions. Each field is one
command:

```json
{"name": "area_lock", "aliases": [], "description": "…", "forms": [
  {"usage": "/area_lock <mode>", "description": "…", "arguments": [
    {"name": "mode", "type": "choice", "description": "…", "choices": ["open", "closed"]}]}]}
```

Argument types are `text number yes_no choice duration person` or any other name
the server defines; optional keys are `optional rest separator secret default min
max choices meanings list`. `choices` are all values of a `choice`, and suggestions
for every other type; `meanings` runs parallel to them, like the names of areas
for their numbers. `list` names where values come from. For `person character
song command` the server sends only the name, because the client has them, and
for `setting_page setting setting_value` they come from `STL`.

An argument with a `separator` takes several values with that text between them:
`","` for `/kick 4,7,12 loud`, `" "` for `/grouppair 4 7 12`. All other keys then
describe one value. With a space it is always the last argument and has `rest` too;
with a comma, `rest` says that the values may contain spaces, like character names.

`group`, `icon` and `section` of a command are optional: the group it shows in, the
picture of that group (the names are under Settings below, and also `home hammer gag`)
and the heading above several groups. The groups show in the order in which they first
come in the list.

The list drives the hints above the OOC field (Tab takes one; a setting turns them off) and the
panel of commands. It is only a help: the server checks every command.

## Settings (`settings_list`, Akashi)

`STL#%` asks for the pages of settings we may open and `STL#<page>#%` for one of
them. The answers are `STL##<json>…#%` with `{"page": "server", "title":
"Server"}` and `STL#<page>#<json>…#%`. The page is `area` (the one we stand in),
`server` or `plugin/<id>`. After the first question the server sends a list again
whenever it changes; a page without entries is one we may not open (any more).

```json
{"name": "Dice/max_dice", "title": "Max dice", "group": "Dice", "type": "number", "description": "…",
 "value": "100", "min": 1, "command": ["config", "server", "Dice/max_dice"]}
```

`group` is the heading a setting belongs under, and may be missing. `icon` is the
picture of that group, on its first setting: `gear`, `person`, `chat`, `dice`,
`page`, `lock`, `shield`, `list`, `disk`, `globe`, `picture`, `scales`, `note`,
`grid`, `star`, `heart` or `folder`. `STL` only shows. A change is a slash command, sent as `CMD`:

- `command`: append the new value.
- `commands`: whole commands for single values, like `{"locked": ["area_lock"]}`;
  the key `""` clears the setting. They go before `command`.
- `refusal`: why we may not change it; there is no command then.

| `type` | Value |
|---|---|
| `yes_no` | `yes` or `no` |
| `choice` | one of `choices` |
| `number`, `decimal` | a whole number, or one with decimals; maybe with `min` and `max` |
| `time` | a time of day like `04:30` |
| `text`, `long_text` | one line, or several |
| `url` | a web address |
| `color` | the number of an RGB color, `16711680` is red |
| `list` | texts with commas between them |
| `table` | a JSON list of objects, only to look at |

An unknown type is edited as `text`. `secret` entries have `is_set` in place of a
value, and `restart` means that a change counts after a restart. Refusals by the
command itself come as OOC text.

## Several players on one connection (`several_players`, Akashi)

| Client → server | Server → client |
|---|---|
| `AP#%` asks for one more player | `AP#<id>#%`, or `AP#-1#<reason>#%` |
| `@<id>#RP#%` makes an added player leave | |

After the answer the new player gets what joining shows, from `CharsCheck` to
`DONE`; the handshake and its lists are not repeated. While a connection has
more than one player, a packet about one of them starts with its number, in both
directions: `@12#MC#song.opus#3#%`. An unmarked packet from the server is for
all of them (`PR`, `PU`, `KK`, `AUTH`, …); an unmarked one from the client is
from the first player. With a single player nothing is marked.

The connection belongs to its first player: when that one leaves, all do. In
AsyncAO each player has a tab of its own beside the tabs of other servers.

## Sprite look and animated text (`message_extras`)

Akashi, Nyathena and AsyncAO have it. `MEX` carries what AsyncAO 2 hid as
invisible characters in the chat text. `MS` stays as it is.

| Client → server | Server → client |
|---|---|
| `MEX#%` (sent after `DONE`) asks for them | |
| `MEX#<look>#<text effects>#%` right before our `MS` | `MEX#<look>#<text effects>#<partner's look>#%` right before that `MS` |

```
Client:  MEX#tint=ff8800;opacity=80#0.5.shake#%
Server:  MEX#tint=ff8800;opacity=80#0.5.shake#opacity=50#%
```

A `MEX` belongs to the packet that follows it. If that is not an `MS` of the same
player, it is dropped. A message without a `MEX` has no look and no effects:
nothing is remembered from earlier messages, so a client sends its look with
every message. With nothing to say there is no `MEX`.

**Look**: options with `;` between them, each at most once. An option without `=`
is a switch. A client skips options and values it doesn't know, and brings
numbers into their range.

| Option | Value |
|---|---|
| `tint` | a color like `ff8800` |
| `filter` | `grayscale invert sepia posterize red green blue solarize threshold duotone warm cool neon infrared pixelart` |
| `split` | `<percent>.<color>`: with `tint` and `filter=grayscale`, the color below that height (1 to 99, from the top) |
| `rainbow` | switch: goes through the colors, in place of `tint` |
| `opacity` | percent, 25 to 100 |
| `brightness` | percent, 20 to 200 |
| `scale` | percent, 50 to 150 |
| `rotate` | degrees, 0 to 359 |
| `mirror`, `glow`, `wobble`, `spin`, `shadow` | switches |
| `outline` | a color, or a switch for white |
| `motion` | `orbit bounce sway drift shake spiral pendulum` |
| `path` | 2 to 16 points of two hex digits, x and y on a 16 × 16 grid with `88` in the middle: `path=4888c8`. In place of `motion` |
| `glitch` | `classic heavy torn static echo`, and maybe its two colors: `heavy.ff0000.0000ff` |

**Text effects**: `<start>.<length>.<effect>` with `;` between them, at most 8. They
count the Unicode characters of the message in this `MS` as it is sent, color codes
and other markup included, after `<num>` and the other escapes are undone. The effects
are `shake wave rainbow bounce sway shiver wobble tremble float pulse gradient blink
sparkle`.

**What the server does**

- It sends `MEX` only to players who asked, and only for messages they get.
- It copies both fields without reading them, so new options need no new server.
  A field longer than 500 characters is left out.
- It leaves the text effects out when it changed the message text. Spaces at the start
  and the end don't count as a change, and effects don't count spaces at the start.
- It remembers the look of a player's last message, and adds it as the partner's
  look when the message shows that player as the partner.
- If it hides who is speaking or shows another character, it leaves the look out.
- `MEX` has this form on JSON connections too.
- A `MEX` and the `MS` after it count as one packet for the rate limit.

AsyncAO sends and shows looks and effects only on servers with `message_extras` in `FL`.

## MS — in-character message

Incoming indices (AO2-Client `CHAT_MESSAGE` enum): minimum **15** fields,
maximum **32**.

| # | Field | Parsing notes |
|---|---|---|
| 0 | desk_mod | non-numeric legacy `chat` → 0; EX modes 2–5 |
| 1 | pre_emote | `-`/empty = none |
| 2 | char_name | sprite folder |
| 3 | emote | `(a)`/`(b)` prefixes added client-side |
| 4 | message | |
| 5 | side | `def pro wit jud hld hlp jur sea` or unique pos |
| 6 | sfx_name | `0`/`1` = none |
| 7 | emote_mod | 0 idle, 1 preanim, 5 zoom, 6 preanim-zoom; legacy 2→1, 4→6, junk→0 |
| 8 | char_id | validated −1 ≤ id < len(chars) |
| 9 | sfx_delay | ms |
| 10 | objection_mod | `1` holdit `2` objection `3` takethat `4` custom; 2.8: `4&<name>` |
| 11 | evidence_id | |
| 12 | flip | `1` = mirrored |
| 13 | realization | |
| 14 | text_color | palette index |
| 15 | showname | overrides folder name |
| 16 | other_charid | `<id>` or 2.8 `<id>^<order>`; −1 = unpaired |
| 17 | other_name | pair folder; empty disables pairing |
| 18 | other_emote | pair plays looping `(a)<emote>` |
| 19 | self_offset | `<x>` or 2.9 `<x>&<y>`, percent of viewport |
| 20 | other_offset | same forms |
| 21 | other_flip | |
| 22 | immediate | preanim alongside text |
| 23 | looping_sfx | |
| 24 | screenshake | |
| 25–27 | frame_screenshake / _realization / _sfx | per-frame effect packs |
| 28 | additive | append to previous message |
| 29 | effects | `effect|folder|sound` |
| 30 | blipname | custom blip set |
| 31 | slide | 2.11 slide toggle |

### Pairing semantics (golden-tested)

- Active pair = `other_charid != -1` **and** `other_name` non-empty.
- `^0` → **speaker renders in front** (default when no `^`); `^1` → speaker
  renders behind the partner.
- Offsets move sprites by percent of viewport width/height (−100..100).
- Pair partner always plays the looping idle `(a)` animation.
- Pair display is skipped while the speaker zooms (emote_mod 5/6).

### Outgoing MS is asymmetric

The client never sends `other_name`, `other_emote`, `other_offset`,
`other_flip` — the server injects the partner's data when relaying. The
outgoing CCCC block is exactly: showname, other_charid(±`^order`), offset,
immediate. Field count therefore varies by server features (15 bare → 28
full).

## Music list — display name vs wire name

`SM` has the music entries as the server names them, and `MC` and `sounds/music/<track>` need them unchanged. What the
player sees is only for display: the part after the last `/`, without the last ending. For a web address it is the name
of the file, without the query.

- **Headings**: an entry whose shown name is the entry itself, so one without an ending or a folder, starts a category.
  Areas end at the first entry with an audio ending; the entry right before that one is the first heading.
- **Stopping**: AO2 has no packet for it, so the client asks for `~stop.mp3`. That entry, and any that reads "stop"
  without its `=`, is not listed.

## Asset URL conventions (webAO-mirrored)

```
characters/<char>/char_icon.png        icons (PNG only by default)
characters/<char>/(a)<emote>.webp      idle    — (b) talk, bare preanim
characters/<char>/<shout>.opus         shout cries
characters/<char>/<shout>_bubble.webp  bubbles (fallback misc/default/)
background/<bg>/<part>.webp            defenseempty, stand, …
sounds/general/<sfx>.opus
sounds/blips/<blip>.opus               blip set — then sounds/general/sfx-blip<blip>
                                       (AO1 legacy), then sounds/general/<blip>
sounds/music/<track>                   track name carries its extension
```

A blip name walks all three spellings, each in the lowercase identity casing then
the authored one: AO2's `get_blips` probes the same three against a
case-insensitive local disk (`text_file_functions.cpp:515-527`), and the char.ini
key it came from (`blips` or the legacy `gender`) does not choose between them —
`get_blipname` returns a bare name (`:487-514`).

All segments lowercased and encodeURI-escaped (parentheses literal). Side →
part mapping and the 2.8 unique-position convention (`<pos>` /
`<pos>_overlay`) follow AO2-Client `path_functions.cpp`.

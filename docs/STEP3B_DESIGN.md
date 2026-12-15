# Step 3b design: one session per tab, and the scene

Written by an agent from `docs/STEP3B_REQUIREMENTS.md` (version 3) and `CLAUDE.md`, without seeing the
restructuring plan's target, then compared with it and amended on 2026-12-15; the amendments are in
"Changes after the comparison" at the end and override the text above them. Requirement numbers are
written R1, R2, ... and RJ1 ... for section J. Diagrams: https://claude.ai/artifact/FBfQhh37MZL7L4FCJtQs8M
Block diagrams in the tree: `docs/STEP3B_ARCHITECTURE.md`.

## 0. What today's code does that drives this design

Facts found in the code, each one a reason for a decision below.

- `ui.App` embeds `sessionState` by value (`apptypes.go`, about 750 lines of fields). A background tab is a
  `courtTab` holding its own `sessionState` by value; `parkActive`/`activateTab` move whole structs, and the
  pinned pane (`drawFullClient` in `app_room.go`) and the theme editor preview (`beginEditorPreviewPass`) swap the
  live `a.sessionState` out and back in. This is the copying R43 forbids.
- `sessionState` mixes four kinds of state: protocol state (`conn`, `sess`), player choices and drafts
  (`icInput`, `icColor`, `sidePref`, `emoteIdx`, ...), view state (`icScroll`, `showEvid`, `favBoxX`, ...) and graphics
  memory (`msRaster`, `iconPages`, `emoteBtnOn`, `glyphCache`, ...).
- Two copies of the message rules: `handleSessionEvents` + `pushIC`/`pushOOC` for the active tab, and
  `routeBackgroundEvent` for background tabs (`tabs.go`). R45.
- A background tab keeps no `courtroom.Courtroom`; `activateTab` rebuilds one with `buildRoom` from
  `Session.Background`, `Session.LastIC` and `Session.MusicTrack`. Lasting effects (WT/CE splash, testimony badge,
  evidence popup) live in `sessionState` (`wtceName`, `testimonyOn`, `evShowImg`), not in the scene, so they are lost
  or duplicated.
- `courtroom.Scene` already exists and `render.Viewport.Render(ren, *courtroom.Scene, rect)` reads it. But the viewport
  also calls back into the courtroom (`OnPreanimDone`, `OnPreanimStart`, `OnFrameShown`), and the chat box text is
  drawn by `ui` from `sessionState.msRaster`, so the stage is not drawn by one piece of code (R40, R46).
- `courtroom.Courtroom` plays sound directly through an `AudioSink`, including music (`PlayMusic`). Silence for the
  pinned pane is done by building its room with `courtroom.NopAudio`.
- `protocol.Conn` is one player's side; the shared `socket` routes marked packets to per-player channels in
  `deliverLoop`, which blocks per player. Broadcast packets reach every player's channel separately, so the UI cannot
  tell that two copies are the same packet (RJ3).
- Auto reconnect is one countdown on `App` (`autoReconnectAt`), only for the active tab; background drops are never
  reconnected, and `App.Background` (used while minimized) deliberately does not poll reconnects.
- The main loop (`cmd/asyncao/main.go`) is one SDL thread. `App.Background(dt)` runs while minimized or idle and
  pumps every connection, so background work already continues when minimized (R16).
- The HDID must be derived inside `internal/ui` at the dial (hard rule 11 exception).

## 1. Packages and types

Import direction, lowest first. An arrow means "may import". Nothing below `internal/ui` imports SDL.

```
protocol  <-  connection  <-  courtroom  <-  tab  <-  tabs  <-  ui  <-  cmd/asyncao
scene  <- courtroom, render, ui
render (SDL) <- ui
```

### `internal/scene` (new, plain data, no dependencies but `theme` colour type and `time`)

- `scene.Scene`: everything the stage shows: background, desk, positions, speaker/pair/group layers, shout,
  speedlines, slide, chat box text and reveal count, chat skin, text effects, flash and shake remainders, overlay,
  and the lasting effects that today live in `ui`: `Splash` (WT/CE), `Testimony bool`, `Evidence` (shown image),
  `HP [2]int`. Moved out of `courtroom` so that `render` imports `scene` and not `courtroom`.
- `scene.Feedback`: what drawing learned that the message logic needs: `PreanimDone`, `PreanimLength`,
  `FrameShown` (speaker source frame), `Missing []string` (bounded). Plain value.
- Must not know: protocol, sessions, tabs, SDL, sound.

### `internal/protocol` (changed)

- `protocol.Conn` becomes one per socket again. `Incoming()` gives every packet once, with `Packet.Player` (the mark,
  `-1` for everybody) and `Packet.Seq` (a per-socket counter set by `readLoop`). `Conn.SendAs(player, p)` adds the mark.
- The list of players, `AddPlayer` bookkeeping and `left` channels move to `connection`. `deliverLoop` keeps its job
  (never block `readLoop`), but hands each packet to one channel.
- Must not know: who reads the packets, tabs, alerts.

### `internal/connection` (new) — one server connection (R53a)

- `connection.Connection`: the socket (`*protocol.Conn`), the address as entered, server name, HDID (handed in by
  `ui`), keepalive payload, login state (`LoggedIn`, rights), mute state of the connection, the ordered list of
  players on it (`[]Player`, first player first, capped by `maxPlayersPerConnection`), pending `AP` requests, and the
  connection status.
- `connection.Player`: the server's number for the player and the `PlayerID` (a small integer the tab holds).
- `connection.Status`: `Connecting`, `Live`, `Reconnecting{Attempt, NextAt}`, `Ended{Reason}`.
- `connection.EndReason`: `Dropped`, `Kicked`, `Banned`, `Closed` (by us), `Refused` (dial failed), with the text.
- `connection.Reconnect`: the retry policy (delays from today's `autoReconnectDelay`, no attempt cap: it never gives
  up, never after kick or ban). Pure function of the end reason, the setting and the clock.
- `Connection.Next(budget int, fn func(p protocol.Packet, to []PlayerID))`: drains up to `budget` packets, handles
  connection packets itself (`ID`, `AP` answers, `KK`/`KB`/`BD`, `AUTH`), and calls `fn` once per packet with the
  players it is for. The callback form keeps it allocation-free and keeps `connection` ignorant of tabs.
- Must not know: tabs, logs, the stage, SDL, settings beyond what it is handed.

### `internal/courtroom` (changed)

- `courtroom.Session` stays the protocol state of **one player** (character list, areas, music list, roster,
  evidence, timers, last IC message, music track, my char id). Its `send` becomes the tab's player-marked send.
  Connection-wide facts (`ModGranted`) are read from the connection, not copied in `ForAddedPlayer`.
- `courtroom.Courtroom` produces a `scene.Scene`. Changes:
  - `Courtroom.SetView(v View)` with `ViewHidden`, `ViewSilent`, `ViewAudible`. A state change, not a dependency
    setter. Hidden: each message is applied settled on arrival (the `beginCaughtUp`/`RestoreMessage` path): resting
    sprites, full text, lasting effects recorded, one-off effects (shake, flash, shout, sounds) dropped, no asset
    requests. Silent: full lifecycle, no sound calls. Audible: today's behaviour. Switching from audible to anything
    calls `Silence` and finishes a typing message (R3, R5).
  - Music leaves `Courtroom`: it only records `Scene.MusicTrack` and reports the change; `tabs.Music` decides what
    plays (section 4).
  - `Courtroom.Apply(fb scene.Feedback)` replaces the three viewport callbacks.
- Must not know: tabs, which tab is on screen, SDL, the music channel.

### `internal/tab` (new) — one player-tab (R45, R48)

- `tab.Tab`: owns
  - `Session *courtroom.Session` and `Room *courtroom.Courtroom` (the room exists for the tab's whole life, in
    every view);
  - `Logs tab.Logs`: IC log, OOC log with speakers and server flags, private-message threads, area logs, sequence
    numbers, `Unread`, `ReadMark`;
  - `Draft tab.Draft`: IC/OOC/PM drafts, sent history and recall, next-message choices (colour, effects, preanim,
    flip, shout, sound, evidence to present), character, iniswap, position, selected emote, showname;
  - `Prompts tab.Prompts`: login/password prompts the server opened and what the player typed in them;
  - `Status` (copied from its connection each pump: live, reconnecting, ended with reason), `Name`, `Colour`,
    `CustomLabel`;
  - its `connection.PlayerID` and a pointer to its `*connection.Connection` (for sending and status only).
- `Tab.Handle(p protocol.Packet, onScreen bool, out *tab.Alerts)`: the one place that decides what a packet does to
  the tab: session update, room event, log lines, transcript lines, unread count (only when `!onScreen`), the
  "reconnected" and "disconnected" lines, area moves applied at once, prompts held (R14), and alert requests written
  to `out` (friend, callword, mod call with the IC context clip). It does not play anything.
- `Tab.Send...` methods build outgoing packets from `Draft` (IC, OOC, PM, music, mod call) — the pinned pane's chat box
  uses the same methods on the pinned tab (R35).
- Injected through `tab.New(deps tab.Deps)`: `Transcript` (interface; implemented by `ui`'s existing transcript writer
  goroutine), `ServerMemory` (interface; `config.Prefs` implements `RememberServerBackground` etc., keyed by address,
  last write wins, R8), `AlertRules` (friends, callwords, OOC options, read from prefs once per frame as a value).
- Must not know: other tabs, the music channel, SDL, panes, which tab is active (only the `onScreen` flag it is
  handed).

### `internal/tabs` (new) — the set of tabs

- `tabs.Set`: the ordered tabs, the active one, the pinned one, the connections, the tab limit, and `tabs.Music`.
  Methods: `Open`, `AddPlayer`, `Activate`, `Pin`, `Unpin`, `Swap`, `Move`, `Close`, `ClosesWith(t) []*tab.Tab`
  (RJ6), `Pump(now)` (section 2), `Advance(dt)` (calls `Room.Update` on the active and pinned tabs only).
- `tabs.Music`: the music owner rules as a pure state machine. Input: track changes per tab, activation, close,
  disconnect, the "Music across tabs" setting. Output: a `tabs.MusicPlan{URL, Loop, Effects, Resume bool}` that `ui`
  applies to `render.Audio`.
- `tabs.AlertSink` interface (implemented in `ui`): `Alert(kind, server, character, text)`, `SaveModcallClip(...)`.
  The set calls it once per packet per connection after collapsing (RJ3).
- Must not know: SDL, panes, drawing, widget ids.

### `internal/render` (changed)

- `render.StageView`: the `Viewport` plus the chat box drawing (`MessageRaster`, `AnimatedText`, glyph cache) that
  today lives in `ui`. `StageView.Draw(ren, *scene.Scene, layout render.StageLayout) scene.Feedback`. Every place that
  shows a stage uses it: main pane, pinned pane, replay, scene maker, exports, editor preview (R40).
- `StageView.Rebind()` clears held-previous sprites, sticky scenery and animation state, so a view that moves to
  another tab can never show the old tab's picture (R6).
- `render.Audio` stays the one sound device: short sounds, blips, alerts, one music channel.
- Must not import `courtroom` or `tab`; reads `scene` only.

### `internal/ui` (changed)

- `ui.pane`: one per visible stage: `main` and `pinned`, plus one each for replay, maker, export and the editor
  preview while they are open. Holds `*render.StageView`, the texture pages of emote buttons, icons and thumbnails,
  and the log wrap caches. Bound to a `*tab.Tab` (or to a room without connection). Rebinding frees or rebuilds its
  graphics memory; background tabs therefore hold none (R51).
- `ui.tabScreen`: per-tab view state that is plain data: which panels and lists are open, scroll offsets, floating
  box positions, which list the A/M button shows. Kept in `App.screens map[tab.ID]*tabScreen`, capped by `tabs.MaxTabs`.
- `ui.App`: app-wide state only (settings, lobby, theme, window, menus, the `tabs.Set`, the panes). No embedded
  session. Draw functions take `(t *tab.Tab, ts *tabScreen, p *pane)` as arguments; there is no "current session"
  field to swap.
- The HDID is derived in `ui` at the dial and handed to `connection.Dial`.

## 2. How a packet travels

Common part, for every case:

1. `protocol` `readLoop` goroutine reads a frame, splits the player mark, decodes, stamps `Seq`, and puts it in the
   bounded backlog (as today). `deliverLoop` moves it to the connection's one `Incoming` channel and wakes the main
   loop with the SDL wake event.
2. Main loop, in `App.Frame` and in `App.Background` (so minimized windows work, R16): `tabs.Set.Pump(now)`.
3. For each connection, `Connection.Next(budget, fn)`. Budget: unlimited for connections that carry the active or
   pinned tab (today's active dispatch pass), `connectionDispatchBudget` (64, today's `tabPumpBudget`) packets per frame for the
   others (R50). Order inside a connection is arrival order (R41).
4. `Connection` handles its own packets first: `ID` (first player's number), `AP` answers (admit the next waiting
   player or report the refusal), `KK`/`KB`/`BD` (end with `Kicked`/`Banned`), `AUTH` (login state for everybody).
   Then `fn(p, to)` with the players the packet is for: the marked player, or all players for an unmarked one.
5. `tabs.Set` calls `t.Handle(p, onScreen, &alerts)` for each of those tabs, in player order, with one reused
   `tab.Alerts` value for the packet.
6. After the last tab, `tabs.Set` plays the collapsed alerts once through `AlertSink`: one sound, one notification,
   one mod call clip per packet, naming the server and the first receiving tab's character (RJ3, R13).

Then by case:

- **Active tab**: `onScreen` is true, so no unread. `Room` is in `ViewAudible`: the message is queued. Each frame,
  `tabs.Set.Advance(dt)` runs `Room.Update(dt)`; the main `pane` draws `t.Room.Scene` with `StageView.Draw`, which
  returns `scene.Feedback` that the pane hands to `t.Room.Apply` before the next update. The log panel draws
  `t.Logs`.
- **Background tab**: `onScreen` false, so unread counts (IC always, OOC by the setting, R12). `Room` is in
  `ViewHidden`: the message settles at once in its scene, no sound, no asset request. Logs and transcript are written
  by the same `Handle` call as the active tab. Nothing draws. Its chip reads `t.Logs.Unread` and `t.Status`.
- **Pinned tab**: `onScreen` true (R15: no unread). `Room` in `ViewSilent`: full lifecycle, no sound (R17). The
  pinned `pane` draws it exactly like the main pane, at its own rectangle.
- **Several players on one connection**: one `Incoming` channel, one budget. A marked packet reaches one tab. An
  unmarked one reaches each tab in order; each logs it, the alert plays once. A kick ends the connection and every
  tab on it reads `Ended{Kicked}` on the same pump (RJ5).

## 3. Where state lives

| State | Per player-tab (`tab.Tab`, `ui.tabScreen`) | Per connection (`connection.Connection`) | Per server, remembered (`config.Prefs`, keyed by address) | App-wide |
|---|---|---|---|---|
| Socket, keepalive, reconnect attempts, end reason | | yes | | |
| Login, moderator rights, connection mute, HDID | | yes | auto-login credentials | |
| Players on the connection, pending `AP` | | yes | | |
| Alert collapse for one packet | | yes (per pump) | | |
| Character list, areas, music list, roster, evidence, timers, current area and track | `Session` | | | |
| Stage (`scene.Scene`), message queue | `Room` | | | |
| IC/OOC/PM/area logs, unread, read mark, transcript writer | `Logs` | | | |
| Drafts, sent history, next-message choices, char, iniswap, position, emote | `Draft` | | last character | |
| Server prompts and their input | `Prompts` | | | |
| Panels open, scrolls, floating boxes, A/M list toggle | `tabScreen` | | | |
| Chip colour, custom name | `tab.Tab` | | | |
| Last background, asset origin, visit time, volume profile, server settings | | | yes | |
| Learned asset formats and folder casing | | | per asset host | |
| Graphics: stage view, chat raster, texture pages, wrap caches | | | | per `pane` (main, pinned, tool rooms) |
| Music owner and the music channel | | | | `tabs.Music`, `render.Audio` |
| Settings, friends, callwords, volumes, window, font zooms, theme library, media and texture caches, lobby, debug log | | | | yes |

This table, with the type names, goes into the package documentation of `internal/tabs` (R44).

## 4. Music, reconnect, closing, alerts

### Music (`tabs.Music`, R18-R22, RJ2)

State: `owner *tab.Tab` (nil = silence), `acrossTabs bool`, and per tab its `paused` position (seconds and the
time it paused). One plan at a time, applied by `ui` to the one `render.Audio` music channel (R18).

- Across tabs **off**: owner is always the active tab. Switching away records the leaving track's position and stops
  the channel; switching back resumes from that position if the tab's track is unchanged, otherwise plays the new
  track from its start (R19).
- Across tabs **on**: only the active tab becomes owner, when its own server starts a track or when there is no
  owner. A background tab's track change is followed only if that tab is the owner (R20, RJ2: owner is a tab, not an
  address).
- Owner closed or disconnected: stop; then the active tab's own track starts if it has one (R21, R31).
- Toggling the setting applies the rules at once (R22): on → owner becomes the active tab if there is no owner;
  off → if the owner is not the active tab, stop it and play the active tab's track.
- `~stop` from the owner's server clears the owner.

### Reconnect (R23-R28, RJ4, RJ5)

- On drop, `Connection` goes to `Reconnecting` unless the reason is `Kicked`, `Banned` or `Closed`. Every tab on it
  copies the status; the chip shows "reconnecting"; the main pane shows the drop over the frozen stage only if the
  active tab is on it (R23); the pinned pane closes with an on-screen line naming the server and reason and the tab
  stays as a background tab (R26).
- `tabs.Set.Pump` polls each reconnecting connection's `NextAt`, in `Frame` and in `Background`. It dials through
  the same off-thread dial `ui` uses today (no freeze, #115), with the same HDID.
- On success: the first player's tab gets a new `courtroom.Session` (handshake again); its `Logs`, `Draft`,
  `Prompts` and `tabScreen` are untouched and `Handle` writes a "reconnected" line (R27). After the handshake is
  ready, the tab re-picks its character and position from `Draft`. Then the connection sends one `AP` per added
  player in the old order; each answer binds to the next waiting tab; a refusal ends that tab with the server's
  reason and ✕ (RJ4). Login is replayed once by the connection (RJ7).
- On giving up: `Ended{Dropped}`, ✕ on the chip, reason in the OOC log, shown when opened (R24). Disconnected tabs
  keep their logs until closed (R28).

### Closing (R31, R32, RJ6)

`tabs.Set.Close(t)`: for an added player, send `RP` marked for it and remove it from the connection; for the first
player, `ClosesWith(t)` lists the added players' tabs, `ui` asks before closing naming them, then the connection
closes and every listed tab closes too. For each closed tab: `tabs.Music` releases ownership (then R21), the
transcript closes, the panes bound to it unbind (and free their graphics memory), `App.screens` drops its entry.
After closing the active tab, `Activate` picks the previously active tab from a short history (`activeHistory`,
capped by `tabs.MaxTabs`), else the lobby; the screen switch happens before the next draw, so no half-built screen.

### Alerts once per connection (RJ3)

Handled in the pump (section 2, step 6): alerts are collected per packet across the tabs it reached, and played
once. Mod call clips use the IC log of the first tab that reported it.

## 5. The scene

- Type: `scene.Scene`, plain data, owned by value inside each `courtroom.Courtroom`.
- Produced by: `courtroom.Courtroom` only (the message logic), on the main loop, in message order (R46, R49).
- Read by: `render.StageView.Draw` (pointer, read only), the log browser's clip export, tests. Drawing returns
  `scene.Feedback`; it holds no pointer to the courtroom and cannot change it (R46).
- Tests: the stage rules (positions, pairs, desks, backgrounds, shouts, effects, server-family rules) run as
  `courtroom` tests that feed `protocol.ChatMessage` values and compare `scene.Scene` values; no window (R47).
- Rooms without a connection each own a `courtroom.Courtroom` built with no session and their own `pane`:
  - Theme editor preview: a courtroom fed the canned demo messages, `ViewSilent`, offline media; its log is a
    `tab.Logs` value it owns. It is not in `tabs.Set`, so it cannot change a tab (R38). This removes
    `beginEditorPreviewPass`'s session swap.
  - Replay and scene maker: a courtroom fed recorded messages; `ViewAudible` with `render.Audio`, as today (R39).
  - Exports (GIF, comic): a courtroom stepped by the export's clock and a `StageView` drawing into a target texture.
- R40 check: one golden-picture test per reference message, drawn through `StageView.Draw` by each of the six
  callers at the same size, compared to one stored picture.

## 6. Threads

- **Main thread (SDL, locked)**: window and events, every `sdl`/`ttf` render call, texture creation and upload
  (`render.Pump`), `StageView.Draw`, and all message logic: `tabs.Set.Pump`, `tab.Tab.Handle`,
  `courtroom.Session.HandlePacket`, `Courtroom.Update`, `tabs.Music` decisions (R49). Also reconnect timing.
- **Other goroutines (no SDL)**: per socket `readLoop`, `deliverLoop`, `writeLoop`, `keepaliveLoop` (existing,
  bounded channels); dials (one per pending dial, capped by the tab limit); media fetch and decode pools; the
  disk cache writer; the preferences saver; transcript writers (one per open tab, capped by the tab limit); toasts.
- **SDL audio thread**: SDL3_mixer playback (`internal/audio`); music decoding through `mix.Decoder` as today.
  `render.Audio` methods are called from the main thread only.
- Packets cross threads only through the bounded `Incoming` channel; the wake event (`ui.EnsureWakeEvent`) is the one
  SDL call made off the main thread, and `SDL_PushEvent` is documented thread-safe.
- Minimized: `App.Background` runs `tabs.Set.Pump` and `Advance` every `minimizedNap`, so tabs, alerts and
  reconnects continue (R16).

## 7. Requirements to design

| Req | Met by |
|---|---|
| R1 | Tab created by `tabs.Set.Open` only after the dial succeeds; the lobby holds the pending dial with Cancel (today's `pendingDial`). |
| R2 | `tab.Draft`, `tab.Logs`, `tab.Prompts`, `ui.tabScreen` live per tab and are never reset by a switch; no copies (R43). |
| R3 | `Activate` changes only: room views (`SetView`), `tabs.Music`, `Unread = 0`, keyboard focus. |
| R4, R5 | Background rooms in `ViewHidden` settle each message; lasting effects are in `scene.Scene`; one-off effects dropped; leaving `ViewAudible` finishes the typing message. |
| R6 | `pane` rebinding calls `StageView.Rebind`; panes read the bound tab's scene and logs only. |
| R7, R8 | Tabs share nothing but `ServerMemory` (prefs by address, last write wins). |
| R9, RJ8 | Chip label = server name, character, area from `t.Session`; memoised per tab. |
| R10, R11 | Same `Tab.Handle` for all tabs; pump runs for every connection every frame. |
| R12 | `Handle` counts unread when `!onScreen`; OOC by setting; `ReadMark` set at the first unread line. |
| R13 | `AlertSink` gets server and character. |
| R14 | Prompts kept in `tab.Prompts`, shown when the tab is on screen; area and position moves applied in `Handle`. |
| R15 | Pinned is `onScreen`. |
| R16 | Pump in `App.Background`. |
| R17 | `ViewSilent`/`ViewHidden` make no sound calls; alerts go through `AlertSink`. |
| R18-R22 | `tabs.Music` (section 4). |
| R23-R28 | `connection.Status`, `connection.Reconnect`, tab status lines (section 4). |
| R29, RJ9 | `tabs.Set` counts tabs whose status is not `Ended`; `AddPlayer` counts as opening. |
| R30 | `Move`, `Pin`, `Swap`; colour and custom name on `tab.Tab`. |
| R31, R32 | `tabs.Set.Close`, `activeHistory`. |
| R33 | `config.OpenTab` list saved from `tabs.Set` (address, and for added players the first player's address and order). |
| R34-R36 | Pinned `pane` bound to the tab; sends via `Tab.Send...`; pinning only changes the room view. |
| R37 | Layout rule in `ui`; written down from today's floating window first (see question 1). |
| R38, R39 | Rooms without connection (section 5). |
| R40 | `render.StageView` used by all six; golden pictures. |
| R41 | One channel per connection, drained in order. |
| R42 | Behaviour list written in step 0, checked in the last step. |
| R43 | No embedded session; functions take the tab. |
| R44 | Table in section 3 in `internal/tabs` docs. |
| R45 | `tab.Tab.Handle`. |
| R46 | `scene.Scene` + `scene.Feedback`; `render` cannot import `courtroom`. |
| R47, R48 | `courtroom` and `tab`/`tabs` tests without SDL (they import no SDL package). |
| R49 | Section 6. |
| R50 | `connectionDispatchBudget`. |
| R51 | Graphics memory only in `pane`. |
| R52 | `StageView.Draw` and panes keep today's reuse; no maps or closures built per frame; chip labels memoised. |
| R53 | Section 8. |
| R53a | `connection.Connection` vs `tab.Tab`. |
| R54-R57 | Step 0 and last step; the hidden-view settle path keeps background work small for R55. |
| RJ1 | Every player is a `tab.Tab`. |
| RJ2 | `tabs.Music.owner` is a `*tab.Tab`. |
| RJ3 | Per-packet alert collapse in the pump. |
| RJ4, RJ5, RJ7 | Connection reconnect replays `AP` in order and login once; kicks end every player. |
| RJ6 | `ClosesWith` and the confirmation. |

Requirements I think are unclear or in conflict:

- **R19 "pauses ... continues on return"**: today the track keeps running silently (ducked) and is unducked on return,
  so it continues from where it would be now, not from where it paused. With one music channel and two tabs each
  wanting a track, a real pause means stopping and later seeking back (a refetch from cache). Which is meant?
- **R24 and R16 against today's rule** that auto reconnect never runs while minimized (`App.Background` comment: a
  silent reconnect strands the player at character select). R16 asks background tabs to keep running when minimized,
  and R24/R27 ask reconnect to restore position and character, which removes the reason for that rule. I propose
  reconnecting while minimized for all tabs; please confirm.
- **R37 and the word "pane beside"**: today the pinned tab draws in a movable floating window (`clientWin`), not a
  side pane. R37 describes a side-by-side split. These are different features.
- **R51 and R56**: "holds no images in graphics memory" — the shared `render.TextureStore` (app-wide, by URL, LRU) may
  still hold a background tab's textures until evicted. I read R51 as "the tab owns none"; if it means "the store
  must drop them", R56 (switch no slower) gets harder.
- **R30 colour**: today the colour is keyed by server address (`tabColors`), so two tabs on one server share it.
  Per-tab colour follows R7; per-server follows today. Which one?
- **RJ4 "connects the first player again"** assumes the first player's tab is still open. If the player closed
  that tab, RJ6 closed the others too, so this holds.

## 8. Steps from today's code

Each step ends with `go test -race ./...` passing, the client working, and the benchmarks run side by side.

0. **Write down and measure** (risk: low). The behaviour list (R42), today's pinned-window behaviour (R37), numbers
   R54-R57, and the new background benchmark (R55). Convert the source-scan tests that later steps would break
   (`themeeditorpreview_test.go`, `allocgate_test.go` census) into behaviour tests.
1. **Stop copying the session** (risk: medium). `App` embeds `*sessionState`; `courtTab` holds a pointer; switching,
   the pinned pass and the editor preview repoint instead of copying. Graphics fields are still released on park,
   as today. (#141 and #84 turned out not to come from the copy.) Risk: code that relies on `t.state = sessionState{}` resets and
   on zero values after park.
2. **Lasting effects into the scene; rooms that live with their tab** (risk: medium-high). Move splash, testimony,
   evidence display and HP to `courtroom.Scene`; add `Courtroom.SetView` with the hidden settle path; every tab keeps
   its room; `activateTab` stops calling `buildRoom`. Courtroom tests for hidden settling. Risk: the message
   lifecycle is subtle (wait gates, additive text, slides); a settled message must match today's `RestoreMessage`.
3. **One message path** (risk: medium). Create `internal/tab` with `Logs`, `Prompts` and `Tab.Handle`, moving
   `routeBackgroundEvent` and the logging/alert half of `handleSessionEvents` into it. `ui` keeps the screen half.
   Tab tests without a window. Risk: missing a side effect that only one of the two copies had; the step 0 list
   catches it.
4. **The drawing reads only the scene** (risk: medium). Add `internal/scene` (move `Scene` and its parts), add
   `render.StageView` with the chat box drawing moved from `ui`, replace viewport callbacks by `scene.Feedback`,
   introduce `ui.pane` for main and pinned; graphics fields leave `sessionState` (R51). Golden pictures for R40.
   Risk: allocation in the moved chat box code; `BenchmarkRenderFrame` guards it.
5. **Connections** (risk: high). `protocol.Conn` back to one queue per socket with `Player` and `Seq`; new
   `internal/connection` with players, `AP` admission, kicks, login state; per-connection dispatch pass and alert collapse
   (RJ3). Risk: the race-prone socket code; keep `readLoop` non-blocking and the backlog bounds; the `players_test.go`
   behaviours move to `connection` tests.
6. **Tab set, music and reconnect** (risk: medium-high). `internal/tabs` with `Set` and `Music`; reconnect for every
   tab including added players; closing rules and confirmation; tab limit; chips. Remove `musicTabDucked`,
   `musicOwnerKey`, `musicAwait*`, `autoReconnect*` from `App`. Risk: music edge cases (awaited downloads, one-shot
   tracks); write `tabs.Music` tests first from section 4.
7. **Drafts and view state out of `sessionState`** (risk: high, by size). Move player choices into `tab.Draft` and
   view state into `ui.tabScreen`, one screen at a time (char select, then IC controls, then panels). Draw functions
   take the tab; the embedded pointer is deleted at the end; the pinned pass and the editor preview stop repointing.
   Risk: hundreds of field references; do it in several commits, each compiling and passing.
8. **Rooms without a connection** (risk: low-medium). Preview, replay, maker and exports own their room and pane
   (could run after step 4 if preferred).
9. **Check** (risk: low). Walk the behaviour list, rerun R54-R57 against step 0, write the section 3 table into the
   package docs (R44).

## 9. Decisions (2026-12-15)

1. R37: the pinned tab stays a floating window. A `pane` only needs a rectangle.
2. R19: music works as today: a background tab's track goes silent and comes back where it would be by now.
3. R16/R24: every tab may reconnect while the window is minimized.
4. R51: the shared texture cache may keep a background tab's images until it evicts them.
5. R30: the tab colour belongs to the tab.
6. R33: "Restore tabs" asks for added players again with `AP`, in the old order.
7. The per-socket `Seq` and player mark stay in `protocol.Packet` (decided by Claude: `readLoop` already splits the mark).
8. Step 1 may land before the larger split (see the changes below for #141).

## Changes after the comparison

- **`courtroom` does not import `connection`.** Connection-wide facts a session needs (moderator rights) are handed
  to it as plain values by `tab`, so the message logic knows nothing about connections. The import line in section 1
  becomes `protocol <- courtroom <- tab <- tabs <- ui` and `protocol <- connection <- tab`.
- **#141 is its own fix, before step 1.** Its cause is not the copy: `activateTab` rebuilds the room and the char.ini
  reload sets the position from the char.ini over the player's `/pos` (`internal/ui/app_room.go:1076-1079`). A
  reactivation must keep the chosen position. Step 2 removes the rebuild altogether.
- **Lasting effects are a defect of today's code,** not only a design choice: the WT/CE splash, testimony badge,
  shown evidence and HP live in the tab state (`wtceName`, `testimonyOn`, `evShowImg`), so they are lost or doubled
  on return. Step 2 moves them into the scene.
- **Several players on one socket go back to one queue per socket** (section 1, `protocol`). This reverses part of
  the several-players code on purpose: per-player channels give each player its own copy of an unmarked packet, so
  nothing can tell that two copies are one packet, and RJ3 needs that.

## Notes from building it

- **#84 is not a tab bug** (step 1): the A/M button flips between areas and music only, as AO2's does.
- **Bug 4 was the frame marks, not the copy** (step 1): the `drawn*`/`frame*` fields moved from `sessionState` to
  `App`.
- **The testimony badge lives in `courtroom.Session`** (step 2), next to the HP bars, rather than in the scene: it is
  protocol state the session already sees for every tab, so background tabs keep it with no extra routing. The WT/CE
  splash and the evidence popup are timed one-off effects and stay on the tab state until step 4 moves the drawing.
- **A hidden room keeps the latest message and background** (step 2) and stages them settled when shown, instead of
  settling each message as it arrives; it asks for no art while hidden.
- **Rooms read their own tab** (step 2): `roomState` gives each room's char.ini, effect and side lookups its tab's
  state, which also fixed the pinned window resolving characters on the active tab's server.
- **Step 3 is one handler inside `ui`** (`handleTabEvent`, `tabevents.go`). The logs it writes are still fields of
  `sessionState`, so a separate `internal/tab` package would have to reach back into `ui`; it moves out with the logs
  in step 7, when `tab.Logs` exists.
- **Step 4 in progress: the chat's graphics live on a pane, not a tab** — `render.StageView` wraps one `Viewport` and
  owns the cached chat raster/animated text, its glyph cache and its cache key; `ui.pane` holds one per visible stage
  (main, pinned, replay, editor preview), and `App.pane` follows the pass that is drawing. A parked tab therefore
  releases its chat text and icon/emote/player page caches, and a preview or replay pass can never write into the live
  tab's raster. `StageView.Rebind` clears every layer's animation state, held-previous sprite and sticky scenery (and
  releases the chat text) when a pane moves to another tab or replay; it runs on tab park, room activation, pin change
  and replay start. The IC/OOC/area wrapped-log caches and the pinned pane's own wrap cache also live on the pane, so
  main, pinned and preview stages never share wrapped rows. Still in `ui`: the chatbox skin/showname/egg drawing, which
  moves into `StageView.Draw` with the rest of step 4; the golden-picture check is not written yet.
- **Step 5 extraction landed:** `protocol.Conn` is one transport per socket again, with one `Incoming` queue and
  `SendAs(player, p)` for the wire mark; `Packet.Player` (`NoPlayer` for unmarked) and `Packet.Seq` are stamped by
  the read loop. `internal/connection` owns the connection: ordered `Player`s with stable `PlayerID`s, pending and
  capped `AP` admission/refusals, `ID`/`AUTH`/mute state, `KK`/`KB`/`BD` end reasons, `Status`, the reconnect policy,
  and `Connection.Next(budget, fn)` routing (one shared queue, budgeted background drain). The UI tabs, add-player
  path, dial/send/receive and auto-reconnect decision now use it; several players keep their own tabs/logs, AP order,
  first-player close ending the others, kick/ban ending every player without reconnecting, and alert-side-effects are
  collapsed to the first receiving tab per packet. Still to come in step 6: the full `internal/tabs` set and `tab`
  types, and moving the remaining per-tab pump state there.
- **Step 5 reconnect/status slice landed:** `connection.Config` carries `AutoReconnect` and an optional `Now` clock.
  With it on, a transport drop moves `Connection` to `Reconnecting{Attempt:1, NextAt:now+ReconnectDelay(0)}` instead
  of `Ended`; `MarkReconnectFailed` advances the attempt/backoff, and kick/ban/close still end it and never retry.
  `Redial` runs the off-thread dial with the same address/HDID/options, `AttachReconnected` installs the socket with a
  fresh first player and keeps the added players' stable IDs in old order, `ReplayAddedPlayers` sends one `AP` per
  waiting player once (answers bind to the next waiting tab, refusals carry `Replay`/the target tab), and
  `TakeLoginReplay` consumes the reconnect login once. `ui.pollConnectionReconnects` runs from `Frame` and
  `Background`: it lands retry dials, replaces the first player's `courtroom.Session` while keeping that tab's logs
  and draft fields, restores the draft character/position/iniswap on `EventReady`, logs the reconnected line, replays
  auto-login once, and binds replay `AP` admissions/refusals to the existing added-player tabs (a refused background
  tab is latched dead with the server reason and chip ✕). The legacy App-level `autoReconnectAt` path remains for
  connections with auto-reconnect off (and its existing tests). Gaps: still no `internal/tabs` set, so reconnect is
  driven from the UI tab list rather than `tabs.Set.Pump`; the old App-level timers cannot be deleted yet; refused
  active added players leave to the lobby rather than keeping a dead chip; pending `AP` requests that were unanswered
  at the drop are not replayed.
- **Step 8 is partly done early** — the theme editor preview and replay already own their panes; the scene maker preview
  now has its own `makerPane`, and each GIF/WebP/comic export job owns a pane (`exportGraphPane`) that is released on
  finish/cancel. They no longer borrow or mutate the live tab's viewport.
- **Step 6 first slice landed:** `internal/tab` holds a minimal `Tab` value (ID, name, colour, custom label, connection
  and player id, session/room pointers, copied status). `internal/tabs` has the pure `Music` policy (owner/active tab,
  `Music across tabs`, per-tab track and paused position, one `MusicPlan` per input, returning a resume position where
  the tab's track would be by now) and `Set` (ordered tabs, active history for closing back to the previous tab,
  pin/unpin/swap/move, `ClosesWith`/`Close` including added-player tabs on a shared connection, limit clamp and
  dead-tab reaping), with package tests. The UI still drives its existing `courtTab`/`sessionState` fields and App-level
  music/reconnect timers until the wiring slice; reconnect polling, close confirmation and chips moved in the rest of
  step 6, and the music playback fields are now replaced by `MusicPlan` application.
- **Reconnect gaps closed:** `Connection.AttachReconnected` carries unanswered AP requests across a drop too — a
  pending replay target keeps its place in the waiting order, a fresh `AddPlayer` is asked again from the first player
  after the waiting players, and `RemovePlayer` cancels that waiting tab's pending request. An active reconnect keeps
  its room and screen during the fresh handshake instead of flashing character select (the room is rebuilt when the
  draft's character is confirmed). A refused replay for the active added-player tab no longer tears the tab down to
  the lobby: it is latched dead and, after the dispatch pass, the client lands on the server's first-player tab, leaving
  the refused tab as a dead chip whose log holds the reason.
- **Chips follow R9/J8/R30/RJ6:** a chip labels the server, then the tab's character and area when known (each part
  clipped), including added players instead of "· player N"; chip colours live on `courtTab` so two tabs on one
  server colour independently; the close confirmation names the added-player tabs that close with the first player's
  tab. A tab whose connection is reconnecting shows "(reconnecting)" on its chip (R24). Shift+click on a chip opens a
  rename modal; a custom label replaces the server-name part (blank restores it), keeping character and area. The
  legacy App-level `autoReconnectAt/Tries` countdown, its lobby strip and stop-retry button are removed; the settings
  toggle updates open connections through `Connection.SetAutoReconnect`, and reconnect remains connection-driven.
- **Music owner is a tab:** the App-level `musicOwnerKey` server-key stamp is gone; `tabs.Music.Owner()` identifies the
  owning tab (mapped through `courtTabForRef`), so a second tab on the same server is a distinct owner for volume
  profiles and background track following. `tabs.Music.TrackChanged` now lets the active tab's own track take over the
  stream under "Music across tabs" (R20), while a background non-owner remains bookkeeping only.
- **Music plans drive playback:** `ui/musicplay.go` applies `tabs.MusicPlan` (`MusicPlay` with optional `ResumeSec`,
  `MusicStop`) through `render.Audio.PlayMusicAt`/`StopMusic`; `render.Audio.MusicPosition` supplies the paused
  position. `parkActive`/`activateTab`/`allocateTab`/`closeActiveTab`/`closeParkedTab`, `EventMusic`, dead connections,
  `Disconnect`, the cross-tab toggle and turning streaming off all feed the policy; the App-level `musicOwner`,
  `render.Audio.MusicPosition` supplies the paused position, and `putRoomOnScreen` no longer re-announces the same
  track (which used to restart it at 0 instead of resuming), while `buildRoom` suppresses seed playback so the
  resumed track is not restarted when a room is created. The App-level `musicOwner`,
  `musicTabDucked`, `musicAwaitURL`, `musicAwaitSince` and `musicStartedAt` fields and the duck/await helpers are
  deleted. `tabs.Set` is bridged into `ui/tabset.go`: `Set.Sync` mirrors membership/active/pinned, `Set.Pump` and
  `DialFinished` schedule retries, `Set.Move` reorders chips, `Set.Pin`/`Unpin` own pinning, `Set.Open`/`Full` own tab
  admission/limit and `Sync` records active history; the `a.tabs` slice stays the UI's read-only view for drawing and
  per-tab state, while close paths keep their UI cleanup (transcripts, rooms, panes) alongside the music policy's
  `Closed` transition. `Set.Advance` is not used by the viewport pipeline (which needs `Viewport.Update`/`Room.Apply`).
- **Set per-frame hooks:** `Set.Advance(dt)` steps only the active and pinned rooms; `Set.Pump(now, dial)` copies each
  connection's status into its tabs and starts one retry dial for a due reconnecting connection whose first-player
  tab is open, keeping it marked until `Set.DialFinished(c)`. Both are covered by package tests. The UI now bridges its
  tab list to the set (`ui/tabset.go`): `Set.Sync` updates membership/active/pinned from the UI view, reconnect polling
  runs through `Set.Pump`/`DialFinished`, and chip reordering calls `Set.Move`; `Set.Advance` is not used yet because
  the UI viewport pipeline steps rooms through `Viewport.Update` + `Room.Apply`.


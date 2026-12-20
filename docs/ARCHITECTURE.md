# AsyncAO Architecture

## Packages added by the restructuring (step 3b)

The package map with roles is in CLAUDE.md. The packages the Step 3b work added:

- `internal/scene` — the Scene value the message logic produces and drawing reads (stage data, sprite style, text
  effects, scaling); no SDL.
- `internal/sound` — sound and music URL/looping rules shared by courtroom and render; no SDL.
- `internal/connection` — one server connection: socket queue, reconnect policy and backoff, login/rights/mute
  state, players and pending `AP` admission, kick/ban ending; no SDL.
- `internal/tab` — one player-tab model: its `Logs`, `Draft`, `Prompts`, send builders and the alert values a packet
  collects; no SDL.
- `internal/tabs` — the tab set (ordered mirror, active/pinned, return history, retry pump, close-with rules) and
  the `Music` owner policy; no SDL.
- `internal/audio` — `SoundChannel` and `MusicChannel` playing off the frame loop; SDL mixer only.

## Screenshots and frozen benchmarks

Render a screen through the production App construction, system font database and software renderer with local-only assets and a temporary data folder:

```bash
go test -v -tags screenshot -run '^TestScreenshot$' ./internal/ui/ -args -screen=about -size=1280x720 -size=1920x1080 -scroll=0,1500 -out=../../_scratch/shots
```

Repeat `-size` or separate sizes with commas; `-scroll` accepts comma-separated logical-pixel offsets. Output paths are relative to `internal/ui`, the test binary's working directory. `-hover=<element id>` and `-theme=<folder>` select hover and a custom theme. Captures default to 500ms on the fake clock so entry animations have finished; `-at=150ms` selects an exact offset instead. Element ids and exact scrolling apply to markup screens (currently About).

The `About*` benchmarks load `internal/uikit/testdata/bench/about`, a frozen copy of the default About markup and CSS. Design changes therefore do not move benchmark numbers; replace the copy only with old and new benchmark numbers recorded alongside it. Behavioral About tests continue to use the live theme.

## Thread model

```
┌────────────────────────────── main / render thread (LockOSThread) ─────────────────────────────┐
│ SDL init → event poll → session reducer → courtroom Update(dt) → viewport anim clocks          │
│ → pump.Frame (texture uploads, budgeted)                                                       │
│ → destroy-queue drain (budgeted) → UI screens → Render → Present                               │
└───────────────▲───────────────────────▲──────────────────────────▲────────────────────────────┘
                │ decoded chan (64)      │ audio chan (64)          │ warning chan (32)
        ┌───────┴────────┐      ┌────────┴─────────┐      ┌─────────┴────────┐
        │ decode pool    │      │ asset manager    │      │ (same manager)   │
        │ max(2,NumCPU/2)│◄─────┤ tier walk on     │      └──────────────────┘
        │ magic sniffing │ jobs │ fetch pool       │
        └────────────────┘      │ workers (16, two │
                                │ lanes, epochs)   │
                                └───────▲──────────┘
                                        │ singleflight HTTP / local mounts
        other goroutines: WebSocket read loop → incoming chan (256, drained per frame)
                          prefs saver (debounced 250 ms, tmp+rename)
                          disk cache writer (bounded queue 256, tmp+rename)
                          1 Hz metrics sampler
```

**Rule zero:** only `internal/render`, `internal/ui`, `cmd/asyncao` touch SDL,
and only on this thread. The decode pool outputs plain `image.RGBA`; texture
creation, destruction (via the bounded destroy queue) and font rasterization
all happen here.

### Windows beside the main one

They all run on the same locked thread as the main window, and are opened by `BeginToolFrames` and drawn by
`DrawToolWindows` (`internal/ui`). There are two kinds:

- **Tool windows** (`toolwindow.go`): server settings, commands, quick commands. Each has a system title bar, its own
  renderer and its own `Ctx`, and draws with them.
- **Popups** (`popupwindow.go`): the sprite preview, Sprite Style, Pair and others that can also be inside the main
  window. They have no system frame. The same code draws a popup in both places: for a window it draws into a texture of
  the main renderer, with the popup's own `Ctx` and geometry, and the result is copied into the window. That is why a
  popup can use every texture the main window has. To let another floating panel have a window, add a row to
  `popupKinds`.

Things to know about several windows:

1. **Closing one of them posts only `WINDOWEVENT_CLOSE`, never `SDL_QUIT`,** and SDL does not destroy it.
2. **Closing the *main* window while another is open also posts no `SDL_QUIT`**, so `mainWindowShouldQuit` (quit.go)
   treats `WINDOWEVENT_CLOSE` with the main window's id as a quit.
3. **Every event goes to the window whose id it carries** (`HandleToolEvent`). Mouse coordinates are relative to the
   window, so an event in the wrong `Ctx` would hover and click things at random.
4. On **Wayland** a program cannot place its windows or ask where the mouse is, so there the system moves a popup
   (`Window.SetDragArea`) and its place is not remembered.

## Frame pacing & the event-driven loop

`platform.FrameScheduler` decides when the main loop draws and how long it sleeps. Whatever needs a
frame says why and from when; the frame cap then says how soon that can be. Nothing asked means
nothing drawn, so with the idle rate off a still screen costs no frames at all.

A pass of the loop in `cmd/asyncao/main.go`:

1. Read the events. An event always draws, since its input is gone with the pass.
2. Draw with `App.Frame` if a frame is due (`Due`), else run `App.Background`: packets, uploads, room.
3. `App.RequestFrames` sets the cap and each reason's next frame (`internal/ui/frames.go`): the
   stage's next picture, the message, the caret's blink, a timer's next second and so on. A reason
   that has ended drops its request.
4. After a frame, sleep out the cap without reading events, so a flood of mouse motion can't beat it.
   Then sleep until something is due (`Sleep`), at most `App.MaxSleep`; an event or a wake ends it.

Who asks, and how:

- **A one-off change** calls `App.Scheduler.Invalidate(reasonDamage)`, from any goroutine. It wakes the
  loop if it sleeps past that. `PushWake` alone only runs a pass: it is for results that `Background`
  picks up, which then asks for a frame if something changed.
- **Something that moves outside the stage** (animated theme art, a looping preview, text effects) calls
  `App.NoteAnimating` from where it draws, on every frame it moves. Never from a state flag: a preview
  left behind by a screen switch has nobody to clear its flag, and the client would draw forever.
- **The stage** answers `Viewport.NextAnimDue`. Every pass gives it the time that passed, drawn or not, so
  it runs at its own speed at any frame rate.

With the background rate off, an unfocused window is paused: requests wait until it has the focus again.

### Sound has its own clock

No sound waits for a frame. `internal/audio` plays them, and `render.Audio` fetches and keeps the files on a
goroutine of its own, so one that arrives starts there and then.

- **`SoundChannel`** plays short sounds, now or at times given in advance, which it keeps to the sample. There is
  one each for blips, shouts, effects and alerts. `SoundOptions` says what happens when every voice is taken or
  a file comes late.
- **`MusicChannel`** plays a song while it downloads, with loop points and a crossfade. The song's goroutine decodes
  ahead and starts, restarts and ends it.
- **Every sound has a track of its own**: SDL3_mixer keeps a little of a track's last sound prepared, which would be
  heard in front of the next one.
- **Text and blips share one set of times.** When a message begins to type, `Courtroom` hands all its blips over
  at once; the text then shows what belongs to the time that passed. After a stall it catches up with the sound
  (`App.NoteStall`); after the computer slept, both go on where they were.
- **A phase ends on time.** `App.UntilPhaseEnd` brings the loop back when a shout, a slide or a pause is over, also
  while it sleeps out a low frame cap.
- A room that stands still, as the live one does during a replay, is silent (`Courtroom.Silence`) and goes on from
  where its text is.

### Wire producers are never gated on window state

`App.Frame` runs only when the window draws; `App.Background` runs while it is
minimized (that branch `continue`s before `Frame` is ever reached). So a producer
that runs in `Background` while its consumer runs only in `Frame` accumulates for
the whole occlusion and then flushes as one burst on the first restored frame.
That is precisely how an idling minimized client disconnected itself: the live
roster queued a `/gas` OOC command every 3 s from `Background`, while
`processOOCQueue` — the drain — ran only in `Frame`. (That poll was deleted
outright on 2026-08-08 — see KNOWN-ISSUES.md, "The automatic roster poll is
gone" — so the class now has no producer left at all; the two invariants below
still bind every remaining automated sender.) Servers
count OOC per IP and kick on breach; the kick closes the socket synchronously
while its explanation is still queued asynchronously, so the client sees a bare
close carrying no reason at all.

Two invariants, either of which alone would have prevented it:

- **A queue whose producer can run in `Background` must also be drained in
  `Background`** — so the send rate is identical in every window state, instead
  of being a function of whether the window happened to be on screen.
- **Every automated wire sender is paced at the DRAIN, not at queue time.**
  Scheduling only spaces lines that are *created* apart; a backlog comes due all
  at once and leaves in one pass. `processOOCQueue` releases at most one line per
  `oocSendMinGap`, measured against the previous actual send, and pollers consult
  `oocQueuePending` before enqueuing so a slow drain cannot stack duplicates of
  the same command.

`maybeFollowJump` (`internal/ui/follow.go`) is the same shape still standing: it
runs from `Background`, and `jumpToArea` sends an unpaced `MC`. It is safe only
arithmetically — `followJumpDebounce` (2 s) is 0.5 packets/s against a typical
server budget near 1.4/s, and the feature is opt-in — so anything added beside it
inherits the hazard.

**The frame clock is real time even while minimized.** `a.now()` reads `frameNow`,
and `Background` restamps it (`1d759ce`, first tagged v1.74.5) so timer-driven work
— the music-await self-heal, the resume-seek elapsed math — is not wedged at the
last foreground timestamp. The side effect is that every `a.now()`-debounced poller
now genuinely fires with no window on screen. Before that commit the clock froze, a
3 s debounce could never elapse, and at most ONE `/gas` left per occlusion — which
is why older builds could idle all day, and why this bug class stayed hidden.
Anything that debounces off `a.now()` must be safe to run unattended.

**A close code is not a diagnosis.** Nyathena wraps every client in
`websocket.NetConn`, whose `Close()` is hardcoded to
`Close(StatusNormalClosure, "")` — so a kick, a ban and an ordinary cleanup all
emit an identical `1000` with an empty reason. It means "some server code called
close()" and nothing more. Four releases were spent reading intent into that
string. Connection debugging starts on our side — what we sent, at what rate, from
which loop — and instruments the client before it interprets the close.

## Asset pipeline (spec §8)

```
media.Get(assets.ChainKey(base, type), Now|Later, flags, alts...)     any thread, never blocks
  └─ asked already → the same Asset; texture uploaded, or failed to decode lately → nothing is asked
     known missing → warns again, costs no request          (textures are kept by BASE, so the check is by base)
  on the media goroutine, one name at a time (base, then each alt):
       its files: the format the host was seen to use first, then the formats it lists (assets.Hosts)
       memory → disk cache → the player's folders, in every format → web (assets.Web)
       found → the format is learned, the bytes stay in memory (web files on disk too) → decode
       every name absent → Missing → assets.Results.Warnings → the debug log
       a host failed     → Failed: counted, and the next ask tries again
  decode pool: sniff magic bytes (never extensions) → RGBA frames;
               STILL assets capped at maxDecodedAssetBytes (T1 budget / 4, the
               cache.MaxDecodedAssetBytes single source of truth — one landing
               page can never evict even half the main tier); ANIMATED assets
               are not decimated to fit T1 (#110): the decoder DOWNSCALES each
               frame to fit a fixed 500 MiB budget
               (cache.DefaultMaxAnimatedDecodedAssetBytes) so every authored
               frame stays resident at a smaller on-screen size — smooth
               without the memory hog; an animated page larger than the main
               LRU tier overflows into an eviction-exempt map
               (TextureStore.oversized, capped at 500 MiB) instead of being
               refused; fixed-cell types
               (char icons → 64 px, emote buttons → 40 px) thumbnail at
               decode, so a 500×500 pack icon costs ~16 KB of T1 instead of
               ~1 MB and a 4000-char roster fits the texture budget whole
  render pump: live-message uploads immediate; speculative ≤ 16 textures /
               4 MiB per frame (bytes protect 16 ms; the count just bounds
               tiny-upload bursts). A page the LRU refuses is destroyed +
               reported, never leaked.
  audio types skip decode entirely: bytes → `render.Audio` (SDL3_mixer decodes opus/ogg/mp3/wav)
```

### Sprite name chain (AO2-Client `CharLayer::load_image`)

Packs ship idle/talk sprites as `(a)<emote>`/`(b)<emote>` **or** as bare
`<emote>` files (`1.webp`, `2.webp`, …). `Courtroom.begin` therefore uses
`media.Get` with the prefixed name and the bare one as an alt: the bare spelling is probed only
after every format of the prefixed one 404s, the asset keeps the prefixed
base as its identity (scene layers, T1 key), the 404 cache stops the extra
probe from repeating inside its TTL, and once resident the T1 short-circuit
costs zero probes. Extension learning is unaffected — whichever spelling
hits records the host's format as usual.

### Demand-driven loading (visible = demand, not speculation)

Connect-time bursts are capped (`charIconWarmup` = 128): a 4000-character
server would only shed itself out of the 256-slot low lane. Instead, the
char grid and the emote picker demand exactly what is on screen: at most
`charIconAskPerFrame` (32) submissions per frame from a shared budget, one
re-ask per asset per `charIconRetryInterval` (2 s) — shed jobs are never
re-run by the pool, so the cadence self-heals backpressure, and loaded
textures stop asking via the store lookup that precedes every ask. The
live scene gets the same treatment at HIGH priority (`healScenery`): an
evicted background/desk re-demands on the same cadence, and the viewport
holds the last-resident scenery (`syncAnimSticky`) until the replacement
texture actually lands — a position flip never blanks the viewport.

Hovering any character cell warms its
char.ini as raw bytes (`media.Get` with `assets.RawKey`: memory + disk), so the eventual pick loads
its emote list from memory instead of paying an RTT.

### Conclusive misses (the cadence has to terminate)

The demand loop above only ever ended on T1 residency, and an asset the
server does not have can never become resident. A roster whose characters
ship no `char_icon` and no `emotions/button<N>_off` art therefore re-asked
for every one of them every 2 s for as long as the grid was on screen.

The media system's `Missing` state records the resolution chain — base + type + the alt spellings probed after
it — the first time every candidate 404s. `media.Get`
consults it first; a hit warns and costs no request.
`demandAsset` consults it too and reports "this can never arrive", which is
what lets a permanently blank cell stop holding the frame pump awake.

The network client's 404 cache does not and cannot do this job. It is 1024
entries at a 5 min TTL, so a large roster evicts its way back onto the wire,
and it sits at the BOTTOM of the pipeline — a hit there still costs the pool
job, the resolver walk and two failed disk reads above it. That overhead,
not the requests, is what took the framerate down.

A missing asset is asked again once `MissingTTL` passes. Before that, a change
to either input of the finding — the byte source, or the candidate list it was
measured against — forgets it, and the flushes live inside the setters that make
those changes so no call site can forget them:

| Event | Scope |
|---|---|
| `config.FormatGeneration` moves (format order, fallback toggles) | all |
| `installAssetOrigin` (connect / reconnect / mounts change) | that origin |
| `App.setFolders` with a **different** mount set, `App.lookInFoldersAgain` (focus gain, reordering the folders) | all |
| Settings > Cache > **Retry missing assets** | all |

The first row is not a call at all: every entry carries the format generation
it was recorded under, and any operation that reads or extends the set retires
a stale one first. It has to be structural rather than a flush call, because
adding the server's real format in Settings > Assets is the FIRST thing a user
does when sprites look missing — and this gate sits above the resolver, so a
memory that ignored the change would make that setting do nothing, silently
and for the rest of the session.

A transport error is never recorded: `walkCandidates` reports it and ends the
pass before the exhaustion path, so a timeout or a 5xx leaves the asset
probeable. Only "every candidate returned 404" is a finding — and not even
that while the offline gate is closed, as it manufactures the 404s.

## Cache tiers (§9)

| Tier | Holds | Budget | Keying | Eviction |
|---|---|---|---|---|
| T1 | `*sdl.Texture` pages + frame timing | 64 MiB (Σ w×h×4) | asset **base** | byte-budget LRU → destroy queue on render thread |
| T2 | raw fetched bytes | 128 MiB | full URL | byte-budget LRU |
| T3 | disk blobs | unbounded, user-clearable | `xxhash64(full URL)`, sharded `assets/<xx>/<hash>` | manual / Clear button |

T3's root is an atomic pointer, so `DiskCache.Relocate` moves the cache while
the client runs: reads and writes switch to the new root at once, then the old
blobs are renamed over (copied across drives) or deleted, and the old root is
removed. A blob not moved yet reads as a miss and is fetched again. The
player's folder is never the root itself: `DiskRootIn(dir)` nests
`<dir>/AsyncAO/assets`, and nested old/new roots are refused.

Full-URL keys make per-server separation structural: two servers (or two
local mount sets — their origin embeds a mount-list hash) can never collide.

Two generation counters keep hot paths lock-free without staleness:

- `AssetPreferences.FormatGeneration` — bumped by format mutators; the
  resolver's miss path serves probe lists from an atomic per-generation
  snapshot (70 ns/op, 1 alloc — identical to the learned path).
- `TextureStore.Generation` — bumped on upload/eviction/purge; each viewport
  layer caches its `*TexturePage` against it, so steady-state rendering does
  zero LRU operations and a cached pointer can never outlive its textures
  (destroys happen later in the same frame, after the generation check).

## Resolution engine (§6)

`learnedTable` is an immutable `map[host]*[AssetTypeCount]string` behind an
`atomic.Pointer`. Reads: one load + map index + array index (~68 ns, 1 alloc —
the joined URL). Writes: copy-on-write + CAS retry loop; a successful learn
marks preferences dirty for the debounced saver. Learned entries persist
per `<host>|<type>` and survive restarts (warm start = N probes for N assets).

### The player's folders (`media.Folders`, v2.1.0)

Local mount folders and `.zip` packs are one source in the media chain, asked
in the order **memory → disk cache → folders → web**, under the server's own
URL. Folders save traffic; they do not override a copy the server already sent
and the disk cache holds. `local://m-<hash>/<rel>` is the origin for recordings,
evidence images and Local-only mode; with layering on, the same folders also
answer for each open tab's asset origin (the URL builder's, so a missing
trailing slash still matches).

**Read lazily.** `Mount` reads nothing, so it runs on the render thread. A
folder is listed the first time a file in it is needed, and the listing (a
*page*) answers after that. A miss re-checks a page once it is older than
`folderTrust` (30 s), and one stat of the folder's modified time decides whether
to list it again. `Stale` ends every page's trust: the UI calls it on window
focus gain (rate limited by `localRecheckMinInterval`) and from **Check folders
now**. A `.zip` pack is opened and indexed the first time it is needed and never
changes under a page afterwards. No mounts: nothing is read.

**Invariants.**

1. **Identity is the server's base.** Folder bytes are delivered under the
   server's URL everywhere downstream (T1 key, warnings, scene layers).
2. **A folder hit never teaches the learned table**, never answers
   `extensions.json`, and never writes T3 or T2 under the server's
   URL: those would outlive the folder as the server's own content.
3. **A folder failure is never a server failure.** A decode error sets the file
   aside (`Folders.SetAside`, cap `folderBadCap`) so the server's copy is fetched,
   and never marks the server's base failed. Mounting a different set clears
   the set-aside files.
4. **A folder change asks again for missing assets**, keeping the web's 404
   memory (hard rule 6).

**Text too (issue #72).** `char.ini` and `effects.ini` come from the folders
like the art beside them, so a character's emotes and metadata match its
sprites. A parsed ini is UI state no texture invalidation touches, so an edited
`char.ini` (seen on focus gain through `Folders.Changed`) calls
`forgetParsedINIs` and reloads the active character's ini in place rather than
rebuilding the room, because `buildRoom` re-arms the roster poll whose OOC
`/gas` is the known flood-kick vector.

**Edits.** `Folders` records each file it reads (path, modified time, size; a
`.zip` member by its pack's). On focus gain the UI asks `Folders.ChangedURLs` off
the render thread and drops only the textures of files whose copy on disk
changed, so an alt-tab with nothing edited reloads nothing.

**Folder checks.** `internal/ui/basescan.go` reads each folder in the Asset
source list (which media folders it holds, and the two off-by-one-level
corrections) so its row shows a pill per kind of media, or "Not an AO base" with
the folder that would work. `foldercheck.go` runs one scan at a time off the
render thread (hard rule 2) and keeps reports only for folders still listed
(hard rule 4).

**Name order, not source order.** Each spelling is asked of every source
before the next spelling (`Get(key, urgency, flags, alts...)`), so a legacy
bare-named pack cannot serve one file as both `(a)` idle and `(b)` talk over a
server that ships proper `(a)`/`(b)` art.

`safepath` guards both kinds of mount: symlinks are never followed, zip entry
names get the same escape guard, and a zip header's uncompressed size is treated
as the attacker-controlled hint it is. No new module dependency: `archive/zip`
is stdlib.

## Network (§7)

- `singleflight.DoChan` keyed by URL — concurrent identical fetches share one
  upstream call; a caller's context cancels only that caller's wait.
- Negative cache: expirable LRU (1024 entries / 5 min). Cached 404s never
  touch the wire. It is the last line, not the first: the pipeline stops a
  known-absent asset in `media.Get` (see *Conclusive misses*) so a repeat
  demand costs no pool job either.
- Transport: 16 conns/host, 8 idle, 90 s idle timeout, compression off
  (assets are pre-compressed), TLS session cache, 2 s TLS handshake cap.
  HTTP/2 engages automatically on https hosts; plain-http AO hosts ride tuned
  HTTP/1.1 keep-alive.
- DNS pre-resolve at server connect + lazy 5 min refresh inside the dialer —
  **skipped entirely when a proxy would carry that host.** Behind a proxy the
  transport dials the *proxy* and the proxy resolves the origin, so warming the
  local cache would publish the server's name to this machine's resolver for no
  benefit. Privacy property, not an optimisation.
- Per-host exponential backoff (500 ms → 30 s) on transport failure.

### Proxy (`internal/netproxy`)

`netproxy.Factory` is the socket factory: **every outbound HTTP and WebSocket connection is opened by it**, so what Settings shows and
what the client does cannot disagree. `cmd/asyncao` builds one and injects it. A golangci rule
(`.golangci.yml`) rejects `http.DefaultClient`, `http.Client`, `http.Transport` and `net.Dial` elsewhere.

- Each configuration is one read-only `Network`, published through an `atomic.Pointer`. `Apply` builds a new one off the
  render thread and swaps it in. Callers ask for `Current()` per connection, so a changed setting applies to the next
  connection, and an open connection keeps its route until it closes.
- Clients are selected by `Kind`. `Web` uses `Transport.Proxy`, so `http://` is forwarded and `https://` is tunnelled with
  `CONNECT`. `Game` always tunnels with `CONNECT`, as a forward proxy cannot carry a WebSocket. `network.Client` builds
  its own tuned client per `Network`, through its DNS cache.
- A policy has **one proxy**, and a per-scheme OS setting uses its `https` entry first. A proxy that allows `CONNECT` only
  to port 443 cannot carry `ws://`.
- `internal/platform` supplies the machine's settings: **environment first, OS second**, because an env var is an explicit
  per-launch instruction and the OS setting is ambient. They include the bypass list, matched by `platform.ProxyBypass`.
  Automatic detection alone counts as no proxy.
- Settings offers three modes: the machine's settings (the default), no proxy, and manual. Direct and manual ignore the
  machine entirely. Manual uses the typed address and a typed bypass list, which shares the OS list's matcher. A missing or
  unreadable address blocks connections, except to bypassed hosts and loopback, which is always direct.
- HTTP/2, connection reuse and TLS session resumption work as usual, through tunnels too. Plain `http://` stays HTTP/1.1.
- `Factory.Check` backs the Settings test button: one connection, reporting whether the setting, the proxy or the
  destination failed. It always tests the way `Game` connects.
- Fetch pool: 16 workers (fetches are RTT-bound; the transport is sized
  for 16 conns/host and h2 bases multiplex them over one connection —
  spec §7's original 8 halved cold-viewport fill for nothing), HIGH lane
  (live message — never sheds, and refuses new work when full so the
  frame thread never waits) and LOW lane
  (speculation — sheds **oldest** job when full).
  Epoch counter cancels queued jobs on room/server change; cancelled jobs
  still get `Run(stale=true)` so no waiter hangs.

### Known-length reads (documented deviation)

spec §7 suggested pooled read buffers. Payloads are retained indefinitely
by T2/T3, so a pooled buffer could never return to its pool — pooling would
add one copy and zero reuse. Known-length responses therefore read with a
single exact-size allocation + `io.ReadFull` (no growth, no copy); unknown
lengths accumulate in a pooled scratch buffer copied out once.

## Protocol (§ + AO2-Client 2.11)

WebSocket text frames; `HEADER#field#...#%` with `<num>/<percent>/<dollar>/<and>`
escaping. Fast-loading handshake only — and loading is **client-initiated**:
`decryptor→HI, ID→ID, FL, PN→askchaa, SI→RC, SC→RM, SM→RD, DONE` (without
askchaa every server waits forever; only the askchar2 paging is legacy).
MS parsing honors `MS_MINIMUM=15`, gates fields ≥ 15 on
`cccc_ic_support`, normalizes legacy emote mods, and parses pairing
(`id^order`, `x&y` offsets) with AO2-Client's exact z-order semantics
(`^0` = speaker in front). Outgoing MS reproduces AO2-Client's feature-gating
ladder and its asymmetry (the server injects partner fields when relaying).

Outbound automation carries its own named ceilings, independent of the frame
rate: `oocSendMinGap` (1 s) is the hard floor between two automated OOC lines —
login flows, macros and the live-roster poll share one queue — and
`macroQueueCap` (32) bounds the pending backlog (rule §17.4). Both are enforced
where the queue drains, for the reasons above.

## UI kit contract (`internal/ui`)

Immediate-mode over one per-frame input snapshot — **order is law**:
`BeginFrame` (clears the snapshot) → `HandleEvent` per polled SDL event →
draw pass reads it. Feeding events before `BeginFrame` erases every click
before any widget sees it (this shipped once; `TestInputSnapshotOrder`
pins the contract). Mouse coordinates refresh from motion/button events,
so a release hit-tests where it actually happened.

- Clicks fire on left-button **release** over the widget.
- Clipboard: Ctrl+V appends (flattened to one line), Ctrl+C copies,
  Ctrl+X cuts — focused text field only; SDL keeps control chords out of
  TEXTINPUT so nothing double-inserts.
- `VScrollbar` is the only drag-aware widget: `Ctx` tracks the held left
  button plus a drag-owner id, pressing the track centers the thumb there
  (one click to the bottom of a 4000-char list), and its return value
  clamps wheel scrolling to content.
- `HoverPreview` (3 s dwell, right-click instant) pops the full sprite:
  char select previews idle, the emote picker previews the TALKING (b)
  sprite — what plays when the message sends.
- Emote buttons draw `emotions/button<N>_off|_on` art (its own
  `EmoteButton` asset type, WebP-first, Settings-toggleable) with the
  `_off` art + accent ring standing in while `_on` streams.
- Ctrl+A arms select-all on the focused field: the next typed/pasted
  text replaces the whole value, backspace clears it, Ctrl+C/X act on
  everything; a highlight shows while armed.
- Screens never do disk I/O on the render thread: theme-folder scans,
  char.ini fetches, the native folder picker (Browse → PowerShell
  FolderBrowserDialog) and dropped-path resolution (SDL DROPFILE) all
  run on goroutines and land via polled channels, like the lobby fetch.
- The Studio tab's ".demo → video" **Import** button opens an **in-app
  file browser** (`demobrowser.go`) on **every OS** — the demo picker moved
  in-app after the native dialog's foreground fragility failed live (a
  GUI-subsystem `CREATE_NO_WINDOW` child couldn't reliably win foreground
  rights, so the `OpenFileDialog` opened behind the app or not at all). The
  browser is a modal overlay drawn last in `drawSettings` on the kit's layer
  list; it lists directories + `.demo`/
  `.aorec` files read by **one bounded loader goroutine per navigation**
  (never per-frame `ReadDir` on the render thread), and a pick routes into
  the shared import tail (`importDroppedRecording` →
  `importRecordingToVideo`) — the same path drag-and-drop uses. The
  shell-out mechanism itself remains for the **theme folder picker**
  (`browseForFolder`, a `FolderBrowserDialog` the in-app browser doesn't
  replace today); the in-app browser is the proven escalation path if that
  one ever fails foreground the same way.
- **Overlays make a single-pass kit occlusion-aware**
  (`internal/uikit/overlays.go`). Because the pass is immediate-mode, a widget drawn
  early cannot know a widget drawn later will paint over it — so chrome
  clicks leaked through to the theme underneath. The fix follows the
  house idiom of *publishing a rect others consult* (the layer list and
  overlay registry) rather than inventing a paradigm: overlays register
  the rect they actually paint in a **bounded** fixed-size registry on
  `Ctx` (§17.4 — no slice growth, no map, no per-frame alloc), and
  `hovering()` consults it alongside the layer and clip checks. It is
  **frame-scoped and self-healing** (cleared in `BeginFrame`, so it can
  never strand and freeze the UI), **pass-scoped** so a later overlay
  doesn't inherit an earlier
  one's fence, and **mark-scoped** for the occluder's own hit tests so
  fences already in force still apply to it — which is what lets the
  registry nest for the menu bar's panes and submenus. An occluder whose
  position depends on a latched flag must publish **inside** the pass
  that sets the flag, never from a site that also runs on frames where
  that pass didn't draw.
- **One reserved top chrome band, measured in one place**
  (`chrometop.go`). `topChromeH()` = menu bar (`menubar.go`) + the docked
  server-tab strip (`tabs.go`), and **every screen offsets its content by
  it** — no screen may hardcode `menuBarH` or `tabBarH`. Both halves
  self-zero (the menu bar in the full-window modes that preempt the
  screen dispatch — gif export, replay, scene maker; the strip
  when there are no sessions or the user has dragged it out of the band),
  so a screen never has to ask *which* chrome is showing. The strip has
  exactly two draw sites — inside the courtroom pass, beneath a layout
  editor's banner, or over everything in `App.Frame` — arbitrated by a
  latch taken once at the top of the pass, because re-deriving the
  predicate at each site let them double-paint on the dismiss frame and
  drop the paint on the arm frame. `screenDispatchPreempted()` and
  `editorDrawSiteRuns()` are the shared predicates: the arrow-key nudge
  (`layoutnudge.go`) claims a key only when an armed editor's own draw
  really reaches the screen, using the *same* conjunction the strip's
  paint site does, so keyboard and paint can never disagree about who
  owns the frame.
- **Character select owns a second design canvas, deliberately outside
  `a.themeRects`** (`charselectlayout.go`, `charselectgrid.go`,
  `charselectwidgets.go`). AO2's char select is its own fixed-size canvas
  (`setFixedSize` from `char_select`, default 714x668) and disagrees with
  the `courtroom` rect on most real themes. Reusing `a.themeRects` was
  blocked twice over: every key there becomes a draggable, persistable
  box in the *courtroom* layout editor, and the courtroom design space
  drops or clamps any key outside `courtroom`'s bounds — which silently
  discards `spectator` and truncates `char_select` under the stock theme.
  So the screen keeps its own rect map with the stock AO2 table as a
  **per-key** fallback (AO2 falls back to its default theme key by key,
  not file by file), and shares only `fitDesignCanvas` with the courtroom
  so both honour one `ThemeFit`. Widget rects take the canvas *scale*;
  the character grid maps each cell through the canvas *rect*, because a
  scaled cell plus a scaled gutter round independently and the error
  accumulates across a row.

## Courtroom knobs (all persisted, all live)

- **View − +** resizes the viewport (40–85 % of the window width;
  default 66 ≈ the original 2/3) — log column and chat box reflow.
- **Text − +** zooms the IC message box (100–250 %): a dedicated scaled
  font slot in `Ctx`, raster invalidates on zoom/width change, box
  height grows with the zoom.
- **Log − +** scales log/OOC/music/area list text (75–200 %); the label
  cache keys by font identity so scaled labels cache like any other.
- **Box − +** scales the IC/OOC input field height (75–200 %).
- **OOC tab** (Log | Music | Areas | OOC): full scrollable OOC history
  plus the IC showname (live — outgoing messages read it per send) and
  the permanent OOC name, both persisted.
- **Volumes** (Settings): music/SFX/blip 0–100, heard at once,
  also by what already plays.
- **Format order** (Settings): ticking picks the probe set, clicking an
  order chip promotes that extension one slot toward "probed first".
- The pairing panel picks partners from a searchable click-to-pick list
  (the old one-by-one cycle was unusable against 4000-char rosters).
- While minimized the loop runs `App.Background` (session pump **plus the
  OOC automation drain**, no drawing) at a 50 ms nap — keepalives keep
  flowing at ~0 % GPU, and queued automation keeps leaving at its paced
  rate rather than piling up for the restore. The drain there is
  load-bearing, not incidental: its producers run in `Background` too
  (see "Wire producers are never gated on window state").
- The renderer sets `BLENDMODE_BLEND` for draw ops at startup: alpha
  fills (chat box, taken overlay, selection highlight) actually blend —
  SDL's default NONE silently rendered them opaque.

## Wardrobe & iniswap (custom characters)

`setIniswap` wears any character folder without taking a server slot: outgoing `MS` carries the folder in
`char_name` (AO2-Client `set_iniswap` semantics — servers relay it, receivers stream it like any speaker), and the
emote list reloads from that folder's `char.ini`. Picking a character or disconnecting clears it. The theme's
`iniswap_dropdown` lists the player's own character and the folder worn now.

The Wardrobe saves characters for the player, across servers:

- **Data:** `config.Wardrobe`, its own `wardrobe.json` beside the prefs file, written by a debounced
  temp-file-and-rename flush (one write per burst, like the Jukebox), loaded off the main thread. An entry is keyed by
  its character folder (never the display name), carries any number of folders, a nickname and a last-worn time;
  folders carry a name, the server key they were made on, an icon or image and a colour. Caps: 4096 entries,
  200 folders. Folder images are copied into `wardrobe-icons/` beside it, so moving the original can't break a
  folder; they load off-thread and live in T1 under `wardrobe://` keys. On first start the old per-server lists in
  `config.json` merge into it once; `config.json` itself is left unchanged.
- **What the window shows:** `internal/ui/wardrobe` (no SDL) filters, sorts and groups entries, and parses the
  server's list. The window rebuilds its list only when the store's revision, the query or the server changes, so
  painting allocates nothing per frame.
- **The server's list:** `<asset origin>/iniswaps.ini`, AO2's name for it (courtroom.cpp:5349), fetched once per
  server through `assets.Raw` (a media request: memory, disk cache, folders, web), at most 4096 names.
- **Drawing:** rounded shapes and line icons come from `ui/shapes.go`, white masks rasterised once with
  `golang.org/x/image/vector` and tinted per draw, so they cost a few copies and no allocation.
- **Character select** is the same panel, drawn as the `ScreenCharSelect` screen when the theme has no usable
  character grid (`charSelectPlan`). It lists the server's characters before `wardrobe.json` has loaded.
- **The themed grid's ★** reads a lowercase membership set rebuilt only when the store's revision moves.

`docs/WARDROBE_REMOVED.md` lists what the previous Wardrobe did and what the new one left out.

## Lobby data

The master list JSON is parsed in full — `ip`, ports, `players`, `name` and
`description`. Starring a server persists name + URL + **description** into
the saved servers (`config.FavoriteServer`), and `MergeFavorites` synthesizes
entries for private servers so the lobby shows their descriptions even with
the master list unreachable. The live master description wins for servers
still listed.

## Pairing fast path (§11)

`Courtroom.begin` prefetches the speaker's idle/talk/preanim AND the pair
partner's idle sprite at HIGH priority in the same instant; the pool runs them
on parallel workers and singleflight dedups any overlap, so paired cold load
≈ single cold load (test-gated). Render draws pair layers by `SpeakerInFront`,
offsets as percent of viewport, flips via `RendererFlip` — no extra cost over
a solo sprite.

## Dependency justifications (§2 + additions)

| Dependency | Why |
|---|---|
| SDL3, SDL3_ttf, SDL3_mixer (CGO, our own binding in `internal/sdl`, `ttf`, `mix`; no Go module) | **replaces `veandco/go-sdl2` (restructuring steps 2b–2c):** go-sdl2 has no SDL3 version, and the purego SDL3 bindings call through reflection and may allocate per call, which breaks the zero-allocation render loop. Our binding wraps only the calls AsyncAO makes, with `#cgo noescape` on the per-frame ones. SDL3_mixer replaces the SDL Mixer X fork: its tracks, loop points and fades cover what the fork existed for. |
| `hashicorp/golang-lru/v2` (+expirable) | thread-safe LRU; wrapped only for byte accounting |
| `golang.org/x/sync` singleflight | fetch dedup (v0.20.0, matching the Go 1.25 directive) |
| `cespare/xxhash/v2` | fast non-crypto cache keys |
| `kettek/apng` | test-only: encodes APNG fixtures. The client decodes APNG itself (`internal/assets/apng.go`), one frame at a time through `image/png`, so a frame's pixels exist only until they are composited; the library decodes every frame before returning |
| `golang.org/x/image` | pure-Go WebP fallback + embedded Go font |
| `golang.org/x/net/html` (tokenizer only; added in UI_MARKUP_PLAN phase 1a with its first caller) | **addition (theme format v2):** themes, chatbox skins and effects are HTML. The reader is strict HTML: invalid HTML is a load error with file and line, never repaired. The x/net tokenizer gives tokens with HTML's rules for attributes, raw text and all named entities, and nothing more; our own tree builder sits on it and reports every error with its line, because `html.Parse`'s full HTML5 tree construction repairs invalid markup silently and keeps no line numbers. It is maintained by the Go team, is already in most Go programs' dependency graphs, and is pure Go. Writing a tokenizer with entity handling ourselves means more code to fuzz for no gain. Only the `html` package is imported; `html/atom` comes with it. |
| `coder/websocket` | **addition:** AO2 ≥ 2.11 is WebSocket-only; stdlib has no WS client. Zero-dependency, maintained, context-aware. |
| MSYS2 `libavif` (CGO, no Go module) | **addition (user request):** `.avif` as a probe format — native dav1d/aom decode for stills *and* AV1 image sequences, bound exactly like the libwebp CGO shim (~100 lines). The pure-Go alternatives embed a WASM runtime (gen2brain/avif → wazero), the opposite of this project's soul. CGO-less builds degrade to a descriptive decode error; sniffing (`ftyp` + `avif`/`avis` brands) stays pure Go. |
| ~~System `ffmpeg`~~ (runtime, no Go module, no CGO) | **removed 2026-11-07:** the 🎥 Video export streamed frames into an external `ffmpeg` and fed it server audio to mux; the export, its audio mux and subtitle sidecars were taken out with it. GIF, WebP and Comic exports need no external program. |
| OpenDyslexic font (embedded asset, no Go module) | **addition (user request, M9):** the "dyslexia-friendly font" toggle bundles `internal/ui/fonts/OpenDyslexic-Regular.otf` via `//go:embed` (~172 KB) so it works for every user with no separate install — a path-on-disk preset only helped the few who'd installed it. SIL OFL 1.1 (license shipped alongside as `OpenDyslexic-LICENSE-OFL.txt`; embedded unmodified, so the Reserved Font Name clause is satisfied). Applied only to the IC/OOC chat + log text (the existing override-chain scope), so chrome widget metrics are untouched. |
| **Proxy support — NO dependency added** (`internal/netproxy`, stdlib only) | **rejection record, because this rule exists to capture rejections as much as additions.** Honouring the OS proxy needs two things: OS discovery and a bypass matcher. Discovery is free: stdlib `syscall` on Windows exports `RegOpenKeyEx`/`RegQueryValueEx`/`RegCloseKey`/`HKEY_*`; macOS uses `os/exec` + `scutil`; Linux has no OS setting to read. **`golang.org/x/net` and `golang.org/x/sys` are NOT in `go.mod`** — either would be a brand-new direct require, so neither is "already there". Rejected candidates, all permissive and therefore AGPLv3-compatible (licence was never the deciding factor): `x/net/http/httpproxy` — the stdlib copy is *vendored* and unimportable, and it is measurably wrong for this job (against a real Windows `ProxyOverride`, `<local>` is inexpressible and `10.*`/`172.16.*`/`192.168.*` can never match an IP literal, so a LAN AO server silently goes to the proxy); `mattn/go-ieproxy` — needs cgo on macOS, so a `CGO_ENABLED=0` mac build silently reports "no proxy", is a no-op on Linux, pulls three x/ modules, and ships that same broken bypass translation; `rapid7/go-get-proxied` — cleanest of the bunch, but its API is a per-call `GetProxy()` with a fresh WinHTTP round trip each time, which cannot sit on an asset transport under hard rule 2, so it would have to be wrapped in the snapshot we are writing anyway; `libproxy` — LGPL C library, so cgo plus a runtime `.so` plus relinking obligations, for a Linux case that env vars already solve. |
| ~~RmlUi 6.3 + FreeType + lavapipe + the Vulkan loader~~ (CGO/C++, no Go module) | **removed 2026-11-14:** RmlUi was dropped before it was ever linked, and with it the SDL_GPU renderer on Vulkan, which existed so RmlUi could share its device. lavapipe and the Vulkan loader went with SDL_GPU. SDL's own renderer draws, and its software renderer is the CPU path on every platform (restructuring plan, Status 2f and Part 5d "Renderer"). |
| `golangci-lint` v2 (CI-ONLY tool, NOT a linked dependency) | **addition (no-magic-numbers rule, CLAUDE.md rule 9):** runs `mnd` over the packages listed in `.golangci.yml`, plus the `forbidigo` and `depguard` layer rules. A package joins that list once clean and never leaves it, so the rule is enforced without a codebase-wide sweep. staticcheck keeps its own step and is not duplicated. Pinned (`v2.13.2`) for the same reason as staticcheck; never imported, never in `go.mod`. Rejected alternative: a hand-written literal scanner — that would be a source-scanning test, which rule 11 forbids. |
| `josephspurrier/goversioninfo` (BUILD-TIME tool, NOT a linked dependency) | **addition (Defender false-positive mitigation):** generates the committed Windows VERSIONINFO resource (`cmd/asyncao/versioninfo_windows.syso` from `versioninfo.json`) that gives the `.exe` real CompanyName/ProductName/FileDescription/LegalCopyright metadata. A blank-provenance unsigned Go binary is a small heuristic signal in the `Bearfoos.A!ml` false positive (docs/DEFENDER-FALSE-POSITIVE.md); the resource lowers that surface at zero runtime cost. Run via `go run …@v1.4.0` (the same pin as `scripts/package.sh`; never imported — it does not enter `go.mod` and nothing links it); the syso is committed so a normal build needs no tooling, and `scripts/package.sh` regenerates it per release. |

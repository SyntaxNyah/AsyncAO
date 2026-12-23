# CLAUDE.md — AsyncAO

Guidance for Claude (and humans) working in this repository. Read this before
touching anything.

> "The spec" / "spec §N" in code comments refers to the original engineering
> spec (PROMPT.md), removed from the working tree at project completion.
> Read it any time with: `git show fab9392:PROMPT.md`

> **The Go client is not being developed further.** Current work is the C++/Qt 6
> port in `cpp/` on branch `qt-port`. Start or continue Go work, including the
> steps in `docs/RESTRUCTURING_PLAN.md`, only when asked; read that plan's
> **Status** section first.

## What this is

AsyncAO is a **maximum-performance Attorney Online 2 client in Go** (CGO for
SDL3 + libwebp). Two pillars: **zero-fallback asset streaming** (exactly one
network probe per asset by default, learned formats per server) and **every
millisecond counts** (lock-free hot paths, three cache tiers, zero-allocation
render loop, every cache capped). Plus full AO2 ≥ 2.6/2.8 **pairing**.

WebSocket-only. **Legacy raw-TCP AO servers are deliberately unsupported** —
the server list hides them unless asked, with a guide for their owners. Never
add TCP framing back.

## Hard rules (violations get rejected — spec §17, kept in force)

1. **SDL calls follow SDL's documented thread safety.** A call may run off the
   main thread when SDL documents it as thread-safe and it does not interfere
   with another thread's use of the same object; off-thread rendering is allowed
   on those terms. A call SDL documents as main-thread-only stays on the locked
   main thread. SDL is reached through our own binding packages, `internal/sdl`,
   `internal/ttf` and `internal/mix`, the only cgo code that includes SDL headers.
   Only `internal/platform/host`, `internal/render`, `internal/text`, `internal/uikit`,
   `internal/ui` and `cmd/asyncao` may import the binding.
   `internal/assets`' decoder outputs plain `image.RGBA`.
2. **No synchronous disk I/O** on render/decode/resolver paths. Preferences
   use the debounced saver; the disk cache has one async writer goroutine.
3. **No per-asset preference writes** — learning marks dirty, the saver flushes.
4. **No unbounded** goroutines, channels, queues, or caches. Everything has a
   named cap.
5. *(Removed; the number stays so other rules keep theirs.)*
6. **Never re-probe a cached 404** inside its TTL; singleflight collapses
   duplicate in-flight fetches.
7. *(Removed; the number stays so other rules keep theirs.)*
8. **Race-detector clean.** `go test -race ./...` must pass before any commit.
9. **No magic numbers, ever** — production and test code alike. Every number
   is a named `const` (or an `iota` enum when the values form a set), never a
   variable; local `const` when one function uses it. Exemptions, and only
   these: `0`, `1`, `-1` as structural values (empty, start, offset, sentinel);
   `2` for halving/doubling in geometry (`(w-tw)/2`); values inside a named
   data table or struct literal whose table and field names already say what
   they mean (theme preset RGB rows, AO-spec index tables). Enforced by
   golangci-lint's `mnd` linter on every package by default; `.golangci.yml`
   lists the legacy packages still being cleaned, and a package leaves that
   list once clean and never returns. A new package is enforced from its
   first commit.
10. **No push, no PRs from automation.** Local commits only; the user pushes.
11. **Tests prove behaviour through the public API.** No `go/ast` or
    source-scanning tests: a test that parses this package's own files to
    pin where, or in what order, production code calls something is pinning
    implementation, not behaviour, and is rejected. Invariants are enforced by
    compiler boundaries (`internal/`, unexported types, and compile-time checks
    `var _ I = (*T)(nil)`) or behavioural tests — never by a test that parses
    source. No comment cites a test file by name; such a citation rots and is
    deleted with the test it points at.

    **Permanent exception — the HDID privacy gate** (`internal/ui/hdidgate_test.go`):
    the per-server HDID is derived from the address being dialled, at the call;
    every wrong answer is a well-shaped id, so no behavioural test can distinguish
    it. It is keyed by function name for any receiver, and is removed the day the
    id becomes a value the session constructor is handed. Keep the HDID derivation
    inside `internal/ui` so this gate keeps seeing it.

12. **KISS, DRY, dependency injection** — for every type in every package.
    A type exists only if it owns behaviour or is plain data with one meaning;
    no forwarding methods; no interface with a single implementation unless it
    crosses a package boundary or breaks a cycle. One implementation per concept:
    shared value coercion and parsing live in `internal/helper/<category>`
    (`value`, `text`, `parse`); Go `slices`/`maps` replace hand-rolled loops; a
    config range is clamped in `normalizeSettings` only. DI is constructor
    injection where an object has ≥2 implementations (test fakes count) or
    crosses a boundary; no setters after construction except documented cycle
    breaks; no mutable package globals (`sync.Once` registries, constant
    tables, and registries filled only while packages initialise and never
    changed afterwards, such as config keys, excepted); `cmd/asyncao/main.go`
    is the single composition root.
13. **Common names only.** Identifiers, comments, commit messages and docs use
    the plain words a developer new to the project would expect — no invented
    jargon or metaphors (not "seam", "lift", "ratchet", "latch", "census",
    "teeth", "oracle", "slot", "mailbox"). The preferred-term table lives in
    `docs/RESTRUCTURING_PLAN.md` (Part 2c). Existing jargon is renamed when its
    code is touched anyway, never in a rename-only sweep.
14. **Wired in, or not there.** New exported API under `internal/` must have a
    production caller in the same commit; `tools/unusedapi` (run by lint.yml)
    fails on any new one, and its baseline `.unusedapi-baseline.txt` only
    shrinks. An extraction deletes what it replaces in the same step: no
    second copy kept "for now", no bridge or adapter that outlives the step.
15. **Claims are checked by a tool, not written by the worker.** The agent that
    does a step does not tick its box or write "done", "verified" or "no
    slower": it leaves the acceptance tests green and the gates passing
    (`go test -race`, lint, `tools/unusedapi`). See the "Who may tick a box"
    rules at the top of `docs/RESTRUCTURING_PLAN.md`.
16. **The main thread never waits on another goroutine.** Code a frame can reach only tries a send or receive
    (`select` with `default`) and comes back next frame; shared mutexes are held for a short copy-in/copy-out,
    never across work. A wait that is meant, such as the bounded first-frame prepare, runs through
    `internal/mainwait`, which records an overrun for the slow-frame log and F3, and
    a test fails on any wait the frame path makes.

## Build & test commands (Windows dev box)

```powershell
# one-time deps (MSYS2 UCRT64 + SDL3, SDL3_ttf, SDL3_mixer + libwebp)
powershell -ExecutionPolicy Bypass -File scripts\setup-deps.ps1
# build + stage DLLs
powershell -ExecutionPolicy Bypass -File scripts\build.ps1 -Release
```

For raw `go` commands **PREPEND** `C:\msys64\ucrt64\bin` to PATH — never
append it. `C:\ProgramData\mingw64\mingw64\bin` on the system PATH ships a
rival libwinpthread/libgcc_s_seh: with ucrt64 appended, cc1.exe loses the DLL
race and dies silently (STATUS_DLL_NOT_FOUND, cgo.exe exit 2) and race-built
test exes abort at startup (TSan "failed to allocate ... error code: 87").
Then set `CGO_ENABLED=1`,
`CC=C:\msys64\ucrt64\bin\gcc.exe`, `CGO_CFLAGS=-IC:\msys64\ucrt64\include`,
`CGO_LDFLAGS=-LC:\msys64\ucrt64\lib`,
`PKG_CONFIG_PATH=C:\msys64\ucrt64\lib\pkgconfig`.

```bash
go test -race -count=1 ./...                       # full gate
gofmt -w . && go vet ./...                         # before every commit
golangci-lint run ./...                            # v2.16+ (older ones can't read Go 1.27 export data)
go -C tools run ./unusedapi -baseline ../.unusedapi-baseline.txt ..   # rule 14
go test -run=NONE "-bench=." -benchmem -count=6 ./internal/render/ ./internal/uikit/ ./internal/ui/
```

Pure-Go leaf packages (cache, config, network, protocol, theme, …) test with
`CGO_ENABLED=0`, but `assets` (libwebp/libavif decode) and everything that
imports it — `courtroom`, `logbrowser`, `archive`, `render`, `uikit`, `ui` — needs cgo.
SDL packages use the dummy video driver headlessly (`SDL_VIDEODRIVER=dummy`;
they skip if SDL is unavailable).

AsyncAO needs SDL 3.4 or newer (per-renderer default texture scale mode).
MSYS2, Homebrew, Fedora and Arch package it; Debian/Ubuntu build it with
`scripts/build-sdl3.sh`, and CI's Linux/macOS jobs use the cached
`.github/actions/setup-build` build with the same versions and mixer options.
SDL3_mixer loads some codecs on demand, so no import table names them: the
Windows build scripts stage `libopusfile-0.dll` explicitly. A test that opens
an SDL3_mixer device must close it before `sdl.Quit`, or the process dies with
heap corruption.

## Package map

| Package | Role | SDL? |
|---|---|---|
| `internal/safepath` | the ONE copy of the zip-slip / symlink / `..` / depth guards (shared by mounts and theme bundles) | no |
| `internal/netproxy` | the socket factory: opens every outbound connection (direct or through an HTTP proxy) by the one configuration | no |
| `internal/mainwait` | records the main thread's waits that overrun their bound (slow-frame log, F3) | no |
| `internal/saver` | the one background file writer: a change schedules one whole-file replace (temp file + rename) | no |
| `internal/config` | preferences + debounced atomic saver; favorites; local mounts; the Wardrobe's `wardrobe.json` | no |
| `internal/cache` | ByteBudgetLRU (T1/T2) + async disk tier (T3, xxhash full-URL keys; downloads arrive in `partial/` and are adopted when complete) | no |
| `internal/network` | dedup HTTP client (singleflight, 404 TTL, backoff, DNS warm), master list + tiers + direct connect | no |
| `internal/assets` | AssetType enum and the parts `NewMedia` builds `media.Manager` from: `Cache` (memory, disk, pinned scenery), `Folders` (the player's), `Web` (the only way to the network), `Hosts` (formats, extra hosts, `learned.json`), `Results` (what the render thread and audio get); decode pool (magic-byte sniffing), WebP/AVIF CGO binding + fallback, Markov prefetcher | no (decoder is SDL-free by rule) |
| `internal/media` | the media system every asset request goes through: `Manager` owns every table on one goroutine, `Get` is safe from any thread, pools run single steps; sources memory → disk cache → `Folders` (the player's folders and .zip packs) → web; music opens as a `Stream` (downloaded as it plays) instead of bytes | no |
| `internal/protocol` | AO wire (delegated to aolib-go: FantaCode + JSON), MS 2.6/2.8 parse/build, pairing semantics, FeatureSet, WebSocket conn | no |
| `internal/packetutil` | thin bridge over aolib-go: FantaCode primitives, enum maps, typed-parser dispatch, MS both-wire codec | no |
| `internal/courtroom` | session handshake reducer, message lifecycle state machine, typewriter pacing, URL conventions, char.ini | no |
| `internal/theme` | AO2 theme INIs (design/fonts/sounds), asset lookup ladder | no |
| `internal/metrics` | 1 Hz sampler (heap, GC p99, hit rates), cold-load report | no |
| `internal/sdl`, `ttf`, `mix` | our cgo binding to SDL3, SDL3_ttf and SDL3_mixer (Go-style names, Rect/event/display conversion at the boundary); `mix.Decoder` reads a Go reader, for music decoded off the main thread | **yes** |
| `internal/audio` | plays sounds and music apart from the frame loop: `SoundChannel` (short sounds, now or at planned times) and `MusicChannel` (songs while they download, loops, crossfades) | **yes** (mixer) |
| `internal/text` | the text system: font bytes, the faces opened from them (each on its own locked thread) and measurement; `texttest` builds one for tests | **yes** (ttf) |
| `internal/render` | TextureStore (T1), viewport compositor, message raster, upload pump, `Audio` (the sound files, and the channels that play them) | **yes** |
| `internal/uikit` | the immediate-mode kit: `Ctx`, widgets, text and font fallback, overlays, input; `style` and `layout` hold the SDL-free cascade and layout engine | **yes** |
| `internal/ui` | the screens (server list, char select, courtroom, settings, about), drawn with `internal/uikit` | **yes** |
| `internal/ui/wardrobe` | what the Wardrobe window lists: filtering, sorting and grouping saved characters, and parsing the server's `iniswaps.ini` | no |
| `internal/platform`, `platform/host` | what the machine is and can do (no SDL); process setup, SDL startup, hardware and shutdown (host only) | host only |
| `internal/platform/toast` | desktop notifications: WinRT toasts under AsyncAO's own AppUserModelID and icon on Windows, none elsewhere until SDL 3.6 | no |
| `cmd/asyncao` | flags, composition root, main loop | **yes** |

## Reference repos (read-only, sibling directories)

- `../AO2-Client` — **canonical protocol & courtroom semantics. It wins every
  conflict.** Key files: `src/datatypes.h` (CHAT_MESSAGE enum),
  `src/courtroom.cpp` (pairing/emote-mod/queue), `src/packet_distribution.cpp`
  (handshake), `src/network/websocketconnection.cpp` (framing).
- `../webAO` — asset URL conventions (`characters/<x>/(a)<emote>.<ext>`,
  `background/`, `sounds/{music,blips,general}`; PNG sprites are unprefixed).
- `../AO-SDL`, `../ferris-ao-switch` — SDL2 thread-model references.

Protocol gotchas already encoded in code/tests — don't "fix" them:
- Pair order `^0` = **speaker in front**, `^1` = speaker behind (the spec's
  table was inverted; AO2-Client wins — see `internal/protocol/pairing.go`).
- Outgoing MS is **asymmetric** to incoming: the client never sends
  other_name/other_emote/other_offset/other_flip (server injects them).
- Fields ≥ 15 are honored only with the `cccc_ic_support` feature.
- Wire escaping: `#%$&` → `<num>/<percent>/<dollar>/<and>`, decode after
  `#`-split; SC entries get an extra decode after `&`-split (AO legacy).
- `.webp.animated` does not exist. Animation = VP8X ANIM flag at decode time.
- Loading is **client-initiated**: the server only sends SI in reply to our
  `askchaa` (sent on PN). Only the askchar2 *paging* is legacy — drop the
  askchaa reply and every server hangs at "handshaking".
- Sprites have two spellings: `(a)X`/`(b)X` **or** bare `X` (AO2-Client
  CharLayer::load_image probes both). The alts passed to `media.Get` own that
  chain; the prefixed base stays the asset's identity everywhere.
- MS evidence ids are shifted by 1 on the wire (0 = none, legacy); LE
  shares SC's lossy double-decode — a literal `&` in evidence text cannot
  round-trip, don't "fix" the parse order.
- CASEA/SETCASE were removed upstream ("No longer used", serverdata.h) but
  tsuserver-family servers still send them — we implement the legacy 2.6–2.9
  wire deliberately.
- 2.10 custom shouts: AO2-Client *scans the local* `custom_objections/`
  dir; a streaming client can't, so the char.ini `[Shouts]` `<stem>_name`
  keys are the discovery source. Receive strips a trailing extension from
  `4&<name>` (other clients send their dir-scan filename).
- Evidence images are EXACT URLs (`evidence/<file.ext>` — the extension
  ships in the LE name): `assets.ExactKey`, never the format-probing path.
- Theme chatbox skin candidates are `chat` → `chatbox` → `chatblank`
  (courtroom.cpp:3328) — the stock default theme has NO chatbox.png.
  Theme text colors apply only while the theme's own skin drew: they're
  designed for that skin (black-on-paper), not our flat dark panel.
- `extensions.json` at the asset origin (webAO convention) is the format
  manifest; it is read on every connect and sets that host's formats and
  their order, as written. `.webp.static`/`.webp.animated` pseudo-suffixes normalize to .webp.
- Theme textures live in T1 under `theme://<stem>` keys; the scheme prefix
  can't collide with asset URLs. They heal on eviction via themePage.

## Environment gotchas (this dev machine)

- If CGO linking suddenly fails with `collect2: cannot find 'ld'`, check
  that `C:\msys64\ucrt64\bin\ld.exe` exists. If binutils went missing,
  restore it with `pacman -S mingw-w64-ucrt-x86_64-binutils`.
- `go.mod` pins `go 1.27.0` and `golang.org/x/sync v0.20.0`, and
  `.github/actions/setup-build` must use the same Go minor version; don't let
  `go get` bump either without bumping the other.
- devkitPro's MSYS2 at `C:\devkitPro\msys2` belongs to other projects — never
  touch it; AsyncAO uses `C:\msys64`.
- WebP test fixtures were generated with msys2's `cwebp`/`img2webp`,
  AVIF fixtures with `avifenc` (see test/fixtures/).
- **Never round-trip Go sources through Windows PowerShell 5.1 pipes**
  (`Get-Content | Set-Content`): the default codepage mangles UTF-8
  (→ mojibake arrows/dashes). It happened once; the fix was a cp1252
  reverse round-trip via [IO.File]. Use the Edit tooling or `-Encoding`
  with [IO.File] reads/writes.
- In PowerShell 5.1, **quote Go flags containing `=.`** (e.g.
  `go test "-bench=." ...`): unquoted, the parser splits it into a bare
  `.` package argument and the run fails with "no Go files in <root>".
- CGO deps now include `mingw-w64-ucrt-x86_64-libavif` (AVIF decode);
  build.ps1 stages libavif-16/aom/dav1d/yuv/rav1e/SvtAv1Enc DLLs.

## Conventions

- Comments are the exception: none when the code says it, one line otherwise,
  more only for a real trap. Keep what code cannot show: an invariant, a reason
  something must or must not happen, an OS or library quirk, the AO2-Client source
  spot for protocol behavior. Doc comments are one sentence. Bug stories, playtest
  reports, what the code used to do and how it got here belong in commit messages.
  Trim by content, never by length: length-based rounds lost the reasons and were
  reverted (47e3f7d7).
- Every `media.Get` call site for an asset carries an `// AssetType: X` comment.
- Tests pin behavior, including performance gates (`testing.AllocsPerRun`).
- Cache keys are full URLs (host included) — per-server separation is
  structural. Never key by bare path.
- New dependencies require a written justification in docs/ARCHITECTURE.md.
- Milestone-sized local commits; never push.
- Naming: name length is proportional to scope. Receivers are 1–2 letters,
  identical for every method of a type, and never shadowed by params.
  Single-letter locals are allowed only within ~15 lines of their declaration
  or from the conventional set (`i`, `j`, `k`, `n`, `err`, `ok`, `t`, `b`,
  `x`, `y`, `w`, `h` in geometry, `r`/`w` for `io.Reader`/`io.Writer`). In
  functions over ~60 lines, anything referenced across more than ~15 lines gets
  a descriptive name. The same short name means the same type throughout a
  package; struct fields and package-level names are descriptive. Prefer
  splitting a long function to renaming inside it.

# ROADMAP — requested features

Playtest-driven backlog (Skrapegropen / Discord). Newest requests at the top of
each section. This is the single place every ask is captured so nothing is lost;
items move to `docs/FEATURES.md` as they ship.

**Standing constraints (every item):**
- **Zero performance degradation** — nothing added may cost the live render loop;
  `BenchmarkRenderFrame` must stay at **0 allocs/op**. New work lives off the hot
  path (settings, popups, overlays, off-thread I/O).
- Commits stay local until the maintainer pushes; `go test -race ./...` is green
  before each commit; document every shipped item in `docs/FEATURES.md`.

---

## Planned

- **Bake character icons at the theme's cell size (#20 follow-up).** The themed
  char-select grid draws cells at AO2's `button_width` scaled by the canvas
  factor, but the icon TEXTURE is still decoded once at 64 px and scaled on copy
  into whatever cell the theme asks for. That is what AO2 itself does —
  `AOCharButton::setCharacter` applies the icon as a `border-image: … stretch
  stretch` into the 60x60 button — so it is parity, not a shortcut, and on the
  shipped Native 1:1 default the cell is 60 px against a 64 px bake, i.e. a
  6% downscale nobody can see. It only becomes visible on a theme whose canvas is
  upscaled well past 1:1 (Crop, or Custom zoom). Making the bake size
  theme-driven is NOT a small change: the decode size is not part of the cache
  key, a decode that failed once is not tried again, so icons that failed
  once would never re-decode at the new size, a mass re-fetch on a
  several-thousand-character roster is a disk-tier burst, and the same textures
  feed at least nine other draw sites — several at 18–22 px. It needs the size in
  the key and a per-size page, not a global flip.
- **A zero-allocation gate for the character-select screen (#20 follow-up).**
  Every other whole-screen draw has one; this screen cannot pass one yet. The
  grid layout itself is now alloc-free (`charSelectGridPlan`, `cellAt`,
  `charHoverID` and the cached heading are all gated), but `drawCharCell` still
  rebuilds each visible character's icon URL from scratch every frame, and that
  URL depends on the session's asset origin, so caching it means invalidating on
  an origin change as well as on a roster change. Worth doing — it is the last
  per-cell allocation on the screen — but it is a cache with a second
  invalidation source, not a one-line fix.
- **Categories in the character list (#20 follow-up).** AO2 groups its
  char-select name list by category, and the category is read from each
  character's own `char.ini` (`get_category`), not from the wire. A streaming
  client would have to fetch one INI per character to build that grouping — on a
  four-thousand-character server that is four thousand requests to draw a list.
  It needs a server-side or manifest-side source before it can be built.
- **Character passwords (`char_password`, #20 follow-up).** AO2's char select has
  a password box and sends its contents in a `PW` packet immediately before the
  character-pick packet. AsyncAO implements no `PW` anywhere, so the themed
  char-select screen deliberately leaves that theme rect empty: a password box
  that collects a secret and drops it would be worse than none. The rect itself is
  parsed and resolved, so the field can appear the day the packet exists. Its
  sibling `char_passworded` is a filter checkbox that stock AO2 itself leaves
  dead — the filter branch is commented out with a note that character
  passwording is unimplemented — so it is omitted for the same reason and would
  only become meaningful alongside real `PW` support.
- **Log and list fonts at the theme's scale (#25 sibling).** The chatbox's
  showname and message already scale with the theme's canvas the way AO2 does
  (`chatboxfit.go`, `foldCanvasFontPct`). The IC log, the server log, the music
  list, the area list and the music name do not. Each of them also carries the
  user's own Ctrl+wheel zoom and re-wraps through caches keyed on it, so this is
  a larger visible change, and a panel resized by dragging would re-wrap and
  re-raster every line. `foldCanvasFontPct` and `themeLayoutCache.textPct` work
  for any element already. Two things checked before, so they are not redone:
  - AO2 does not clip the message to the chatbox, and 8 corpus themes overhang it
    (`CCSmol`, `Mobile` and `HDF-Fullscreen (1080p)` the most), so the clip stays
    on the chatbox rect.
  - The showname is NOT vertically centred in AO2: `setAlignment` with a
    horizontal flag clears Qt's vertical centring, so the text sits at the top,
    as it does in AsyncAO. Do not centre it.
- **Read `lobby_design.ini` (theme follow-up).** Half the reference themes ship a
  lobby layout AsyncAO never opens: only `courtroom_design.ini`,
  `courtroom_fonts.ini`, `courtroom_sounds.ini` and the penalty INI are read. The
  lobby is therefore the one screen an imported theme cannot place at all.
- **Aspect-lock the CLASSIC (non-themed) layout (Native-fit follow-up).** The
  theme-fit modes only govern the THEMED courtroom: `themeLayout`
  (`internal/ui/theme_layout.go`) transforms an AO2 theme's design canvas, and
  its new **Native 1:1** default reproduces stock AO2 exactly, because AO2 never
  scales — its window *is* the canvas. The classic layout has no design canvas at
  all: `fracToRect` (`internal/ui/classiclayout.go`) lays every box out as a
  fraction of the live window, so its proportions follow the window shape rather
  than a fixed one. Giving it the same "keep the authored proportions" guarantee
  means choosing a reference canvas for a layout that was never authored against
  one, and re-deriving every slot's anchor from it — a redesign of the classic
  layout model, not a fit mode, which is why it was deliberately left out of the
  Native-fit change. **Not to be confused with** the existing **4:3 lock** in the
  classic layout *editor* (guarded by `a.classicEditKey == slotViewport`): that
  keeps the STAGE box 4:3 while you drag it, is unrelated to theme fit, and stays
  exactly as it is.
- **Carry the theme-import window snap on the theme result itself.** The snap is
  armed as a generation number held beside the apply (`themeResizeArmGen` in
  `internal/ui/app.go`) and spent when the apply carrying that generation lands.
  Because the theme pipeline publishes through a single slot and newest wins, an
  apply started AFTER the armed one — a texture-eviction repair, a server binding
  its own theme — can land first and annihilate the armed result, and the snap is
  then simply lost (it disarms cleanly; nothing misfires, and the manual
  **Settings → Window → Theme's design size** button is one click away). Moving
  the intent onto the result object instead of naming its generation would make
  the snap survive that race outright, but it means threading a UI decision
  through the off-thread load, so it was left out of the pass that fixed the
  stranding.
- **Pace every automated wire producer reachable from `App.Background`
  (v1.82.0 follow-up).** The minimized-disconnect fix paced the OOC automation
  queue at its **drain**: `processOOCQueue` (`internal/ui/macros.go`) releases at
  most one line per `oocSendMinGap`, and `App.Background` drains it as well as
  `App.Frame`, so the send rate is identical whether the window is focused,
  unfocused or minimized. That closed the live-roster `/gas` poll
  (`internal/ui/liveroster.go`), but the *class* is general: anything reachable
  from `App.Background` puts packets on the wire at a rate that otherwise depends
  on whether a frame was drawn, and servers rate-limit per IP and kick on breach
  — a kick that arrives as a bare close with no reason, which is what made this
  one so expensive to find. One instance is left: **follow-a-player**, where
  `maybeFollowJump` (`internal/ui/follow.go`) rides the session-event drain and
  `jumpToArea` (`internal/ui/playerlist.go`) sends its `MC` area transfer through
  `Session.RequestMusic` **unpaced**. It is safe as it stands —
  `followJumpDebounce` is 2 s (0.5 MC/s) against a typical server budget of
  ~1.4 messages/s, and following is opt-in (`FollowEnabledOn`) — so this is
  hardening, not a live bug. The work: generalize the drain-time floor beyond OOC
  into one paced send path for automated packets, and make "does it go through
  the paced path?" the standing review question for every new
  `Background`-reachable producer. Zero hot-path cost — a timestamp compare on a
  drain that already runs.
- **The rest of `effects.ini`.** The system shipped in v1.90.0. Still out:
  the HP bar's `hp_increased_effect` / `hp_decreased_effect` playing named
  effects (`courtroom.cpp:4937-4965`, a small hook now the engine exists),
  per-misc `scaling`, and webAO's `rain*` CSS particles.
- **Per-element theme fonts — remaining attributes (#39 follow-up).** The main
  slice **shipped**: `courtroom_fonts.ini` now drives the **family, point size and
  bold** of `showname`, `message`, `ic_chatlog`, `server_chatlog`, `music_list`,
  `music_name` and `area_list` in every layout variant, and the family resolver
  gained the tiers real themes actually need (the theme's own `fonts/` subfolder,
  a recursive base `fonts/`, and the OS font folder for a theme that just says
  "Arial"). What is still deliberately NOT applied:
  - **`<id>_sharp`** — AO2 renders a "sharp" element with `QFont::NoAntialias`
    (`courtroom.cpp:1237`). Parsed into `theme.FontSpec.Sharp` and deliberately
    NOT applied: measured to be a no-op at the sizes it targets and a legibility
    regression where it would actually bite, with a colour artefact on top. Full
    reasoning and measurements in `docs/KNOWN-ISSUES.md` — do not rebuild it from
    an older spec without reading that first.
  - **`<id>_outlined` / `_outline_color` / `_outline_width`** — AO2 outlines only
    `AOChatboxLabel` (`courtroom.cpp:1282-1290`). Unmodelled in `FontSpec`
    entirely, and the better next target in the same `set_font` body now that
    colour has landed: a bigger visible delta on the same widget than `_sharp`.
  - **The `get_color` colours:** `ic_chatlog_selfname_color`, `*_sender_color`,
    `ic_chatlog_timestamp_color` and `label_color`. They go through
    `AOApplication::get_color` (`text_file_functions.cpp`), not `set_font`, so
    they do not belong on `FontSpec`. The per-element `<id>_color` of the logs
    and lists shipped (`internal/ui/themeink.go`).
  - **`clock_N`, `evidence_*`** — no distinct AsyncAO surface yet.
    (`debug_log` and the `ms_chatlog` rect DID gain one — the themed debug panel —
    and both are wired.)
  - **Per-character `get_chat(p_char)` font overlay** (AO2
    `text_file_functions.cpp:562`) — a character's `misc/` folder can override the
    chatbox fonts; AsyncAO applies only the theme's.
  - **`fonts/` in the player's folders** as a resolver tier (AsyncAO's analogue
    of AO2's `Options::mountPaths()`; the folders are `assets.Folders`).
  - **Design-resolution font scaling.** AO2 multiplies its INI point sizes by a
    FIXED user option (`Options::themeScalingFactor`, default 1.0) and does not
    track the window, so neither do we: a theme stretched far from its design
    resolution keeps its declared point sizes and the per-panel Ctrl+wheel zoom
    is the user's knob. Revisit only if the field asks — it would mean folding
    `themeLayoutCache.scaleX/scaleY` into `elemPct`, which must be quantized or a
    drag-resize rebuilds every font set (and purges the label cache) per pixel.
- **Screenshot annotator** — quick arrows, boxes and text on a captured
  screenshot before sharing. The natural entry point is an "Annotate last
  screenshot" action in Extras and the Ctrl+Space palette, with the marks
  rendered through `render.CaptureTarget` and saved as `-annotated.png`.
- **Sharp text effects above 100% UI scale.** Text is rasterized at the
  device's size, so it is sharp at any UI scale, except messages with text
  effects: the animated text path (`AnimatedText` / `GlyphCache`, `msAnim`)
  still uses the logical face and is soft above 100%. A message uses either
  `msAnim` or `msRaster`, never both, so this can be changed on its own.

## Future / larger tracks (not scheduled)

- **Real shaders for the screen effects.** Vignette, scanlines, grain,
  chroma / glitch and depth of field are approximated with cached textures
  (`internal/render/postfx.go`), as SDL's renderer has no shader stage that the
  client uses. SDL_GPU was tried and dropped on 2026-11-14 (restructuring plan,
  step 2f); revisit only if the effects clearly need it.

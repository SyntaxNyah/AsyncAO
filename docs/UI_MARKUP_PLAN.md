# AsyncAO markup UI plan

Handoff document for the agent that builds `internal/uikit` and the markup UI on it: themes
written as HTML and CSS, read, laid out and painted by Go. This plan replaces steps 4 and 5 of
`docs/RESTRUCTURING_PLAN.md`; phase 0 amends that file to point here. Read `CLAUDE.md`, then `docs/RESTRUCTURING_PLAN.md` (its Status and
"Who may tick a box" rules apply here too), then this file. Continue at the first unchecked
step in **Status**.

The design was worked out with the maintainer on 2026-12-17. Its explainer page, with live
examples, is https://claude.ai/artifact/Kd7LWECg8bR71kcXE57aLQ. Where this file and the page
differ, this file wins.

## How to use this file

- Every phase has: **Goal**, **Needs**, **Work** (ordered, with files), **Code** (sketches to
  follow, not to paste blindly), **Tests**, **Done when**, **Stop and ask when** (failure states)
  and **Traps**.
- The decisions in Part 1 are made. Do not reopen them, and do not "improve" them on your own.
  If the code makes one impossible, stop and write down why (see "Stop and ask when").
- Numbers in this file (caps, budgets) are starting values. In code each becomes a named
  `const` (rule 9); change a value only with a measurement in the commit message.
- Words: rule 13 applies. This file says "content element" where the explainer page said
  "slot", and "check" where people say "gate". Use the same words in code. The theme format's
  `<slot>` element is the exception: it keeps HTML's own name.
- Do not tick boxes in **Status**. Leave the tests green and the checks passing; the maintainer
  or a separate review pass ticks them (RESTRUCTURING_PLAN.md, "Who may tick a box").
- Local commits only, as described in CLAUDE.md. Never push.

## Status

- [ ] 0. Format spec, plan amendment, dependency note, acceptance cases
- [ ] V1. Viewport rework part 1: one chatbox drawer in `render.Viewport` (this is the open
      item of RESTRUCTURING_PLAN step 3b)
- [ ] U. `internal/uikit`: the kit extracted, the input model, the layer stack, shared pieces
      (was RESTRUCTURING_PLAN step 4)
  - [ ] U1. Kit files lose their `App` methods; `newTestApp` replaces the `&App{…}` test literals
  - [ ] U2. `Ctx` gets its exported API; `git mv` to `internal/uikit`; CLAUDE.md rule 1 and package map
  - [ ] U3. Press and release with capture; act-on-press opt-in
  - [ ] U4. Scroll routing
  - [ ] U5. Layer stack replacing the four hand-kept panel lists
    - [ ] U5a. Floating windows and dropdown lists on the layer list
    - [ ] U5b. Dialogs, menus and editors on the layer list
    - [ ] U5c. Every remaining surface on the layer list; Escape by layer
  - [ ] U5d. Direct pointer reads through the layer list; paint-order workarounds checked
  - [ ] U6. `AsyncResult[T]`, toast, navigation, key capture, frame state
    - [ ] U6a. `Ctx` split into named parts
    - [ ] U6b1. Retained layers, close options and focus scopes
    - [ ] U6b2. Drag API, frame lifetime and the per-frame decision record
    - [ ] U6c. Navigation, keys, async results, toast and frame state
  - [ ] U7. Logical units: the renderer is never scaled (`SetScale` and the scale overrides deleted)
- [ ] 1. One screen end to end: About from markup (with the rest of old step 5: layout, nine-slice,
      scroll container, text layout, font database)
  - [ ] 1a. Markup reader (`internal/theme`)
  - [ ] 1b. CSS reader (`internal/theme`)
  - [ ] 1c. Values, selectors and cascade (`internal/uikit/style`)
  - [ ] 1d. Layout: block, flex, absolute, text (`internal/uikit/layout`)
  - [ ] 1e. Draw list and painting (`internal/uikit`)
  - [ ] 1f. Theme package loader and the embedded default theme
  - [ ] 1g. Font database
  - [ ] 1h. About screen wired; its hand-placed drawing deleted
- [ ] V2. Viewport rework part 2: transitions and keyframes, chatbox skin documents and the legacy skin reader
  - [ ] V2.0. Motion and due-time integration
  - [ ] V2.1–4. New and legacy skin readers, lookup and golden runners
  - [ ] V2.5–8. Skin runtime, default chatbox and old converter deletion
- [ ] E. Effects: self-contained effect folders, configs, stock effects, several at once
- [ ] 2. Character select: templates, repeat, grid, variants, scrolling only visible rows
  - [ ] 2.1. Record the Wardrobe roster baseline
  - [ ] 2.2. Templates, params, slots and scoped styles
  - [ ] 2.3. Repeat row binding and actions
  - [ ] 2.4. Grid tracks, areas, spans and auto-placement
  - [ ] 2.5. Visible-row layout and row reuse
  - [ ] 2.6–8. Wardrobe bindings, variants, modules and old drawing deletion
- [ ] 3. Inputs and menus: server list, settings, Wardrobe
  - [ ] 3.1. Controls and two-way `bind`
  - [ ] 3.2. Keyboard, focus, IME and select behaviour
  - [ ] 3.3. Tabs, dialogs and tool windows
  - [ ] 3.4. Shared widgets
  - [ ] 3.5. Shared colour palette
  - [ ] 3.6. Server list, settings and Wardrobe dialogs
- [ ] 4. Courtroom, module by module; player resizing and `user.css`; old AsyncAO themes refused
  - [ ] 4.1. Go-drawn elements and courtroom modules
  - [ ] 4.2. Courtroom controls and bindings
  - [ ] 4.3. Server/area/subtheme/sound runtime
  - [ ] 4.4. Resize edges and `user.css`
  - [ ] 4.5. Generated settings sheet
  - [ ] 4.6. Edit mode
  - [ ] 4.7. Old-theme refusal and deletion
- [ ] 5. Theme authoring: reload on change, the theme report, `.aotheme` for the new format
  - [ ] 5.1. Version 2 reload
  - [ ] 5.2. Version 2 theme report
  - [ ] 5.3. Version 2 `.aotheme` round-trip and callers
- [ ] 6. Redraw only what changed (was a request inside old step 5)
- [ ] Later: UI creator (not planned here)

**Where work stopped (survey at `a7870fd0`, 2026-12-20; boxes intentionally unticked).** Done in
code and behavioural tests: 0, V1, U1–U6c (including U5a–d, U6b2 and U6c), 1a–1h, 2.2 templates
and 2.4 grid; U5's three paint-site decisions intentionally remain until their screens become
markup, and 1d is complete for About rather than for every later screen. U7 is partly done:
device-size font raster/cache invalidation exists, but renderer scaling and scale overrides
remain in main, render, UI, export, popup and partial-frame paths. V2.0 motion is partly done:
transitions/keyframes, delay/direction/iterations, pause and `NextDue` exist, but the running-
animation cap and viewport skin/effect due-time integration do not. Repeat (2.3) binds rows but
instantiates every row up to its cap, with no visible-row pool; 3.2 has document-order focus but
not the remaining IME/select/submit behaviour; 3.4 has immediate-mode widgets but not the shared
markup widgets; 4.1 has the generic Go-element host and About mascot only; 4.3 parses root
attributes and links but has no session/subtheme/sound runtime; 6 has rectangle partial redraw,
not per-module retained textures, and the whole `App.Frame` still runs. Not started: V2.1–8,
E, 2.1 and 2.5–8, 3.1, 3.3, 3.5–6, 4.2, 4.4–7 and 5.1–3. U7 and 2.3 D1 are About's release
leftovers; the next work follows the 2.3 waves below. The survey was read-only; this amendment's
checks are run separately.

Order: 0 → V1 → U → 1 → (V2, then E, alongside 2) → 2 → 3 → 4 → 5 → 6 is the dependency order,
not a requirement to serialize file-disjoint jobs. The 2.3 decision below approves parallel
waves. RESTRUCTURING_PLAN step 6 (config typed keys) and step 7 (feature loop) may interleave
with phases 2–4; where a phase moves a screen that step 7 also extracts, extract the feature
first (step 7's "API first, extract, move"), then give it markup.

## 2.3 delivery waves (decided 2026-12-20)

2.3 ships the whole of this plan: U7, V2, E and phases 2–6. 2.3 D2 approves 26 file-disjoint jobs
in eight waves; the job ids are the work units, and shared default-theme files have one owner in
a wave. 2.3 D1 makes the written format in `THEME-FORMAT.md` and this plan the contract later jobs
inherit.

| Wave | Jobs | Result |
|---|---|---|
| 1 | J01–J04 | Finish U7; new/legacy skin readers and runners; Wardrobe baseline and visible-row repeat; safe v2 `.aotheme` pack/inspect/extract |
| 2 | J05–J08 | Skin lookup/runtime/default chatbox; Wardrobe markup; effect/config readers; controls, two-way bind, tabs/dialogs, focus and shared form engine |
| 3 | J09–J13 | Legacy/new effect model without the picker (2.3 D4 moves that UI to phase 4); server list, settings and Wardrobe dialogs; subtheme/ST/sound/settings-sheet engine |
| 4 | J14–J16 | Running effects and triggers; phase-3 screen integration; early v2 reload/report engine |
| 5 | J17–J18 | Courtroom shell, `viewport` and IC/OOC `chat-log`; subtheme picker and generated appearance-settings UI |
| 6 | J19–J21 | IC controls, emotes/evidence/timers/penalty bars; side-panel logs/music/areas; resize edges, `user.css` and edit mode |
| 7 | J22–J25 | Reload/report integration; central courtroom wiring; old-theme refusal/deletion; v2 pack import/catalog/picker callers |
| 8 | J26 | Per-module retained textures and the final redraw integration, replacing or extending rectangle partial redraw |

2.3 D3 requires J01 to remove `SetScale` everywhere, including export, offscreen and partial paths;
today's rectangle partial redraw stays until J26. 2.3 D5's module-texture memory cap is decided
when phase 6 measures it. 2.3 D6's conditional approvals (new Go-drawn elements, effect format
additions, legacy-skin effects outside chatbox UI, or new dependencies) come back to the
maintainer for the job concerned.

---

## Part 1 — Decisions (made; do not reopen)

| Topic | Decision |
|---|---|
| Structure and look | HTML for structure, CSS for look. No JavaScript of any kind. Everything that acts is Go. |
| Top file | `layout.html` is the theme's top file. It declares screens and places modules. |
| Themes are whole units | No parent theme, no fallback to the default theme or the client, no partial theme replacing one image. The one exception is a subtheme, which ships inside its theme (next row). |
| Subthemes (2026-12-17) | Option A of Part 2.10: a look-only overlay inside the theme (CSS, images, fonts; never markup). The server's `ST` packet selects one. The player's Settings pick wins when set; when it is unset (nil), `ST` applies; with neither, no subtheme. There is no "server" setting value. |
| Missing parts | What a theme leaves out is not loaded and does not appear; the theme report lists it. A minimal theme is valid. New themes start as a copy of the default theme. |
| Theme metadata | In `layout.html`'s `<head>`: `<title>`, and `<meta>` `author`, `license`, `version`, `description`, `format`. A newer major `format` is refused. |
| Old themes | AO2 themes are refused today. Old AsyncAO themes (`asyncao_theme.ini`) are refused from phase 4 on. No converter. |
| HTML parsing (strict, 2026-12-19) | Exactly HTML's rules, no stricter and no looser: what HTML accepts loads, invalid HTML is a load error with file and line, never repaired. Tags HTML lets you leave out may be left out: the `<html>`, `<head>` and `<body>` start and end tags, `</option>` (corrected 2026-12-19). Any other element needs its end tag, and end tags close the innermost open element only; `/>` is allowed only on void elements (`img`, `input`, `link`, `meta`, …). Attribute values need no quotes, as in HTML. Built on `golang.org/x/net/html`'s **tokenizer** with our own tree builder (its full parser repairs everything silently and keeps no line numbers). Unknown tags, attributes, properties or binding names are load errors with file and line. |
| Where code lives | Parsing in `internal/theme` (no SDL, fuzz tested). Selector matching, cascade and layout in SDL-free `internal/uikit/style` and `internal/uikit/layout`. The kit (today's `Ctx` and widgets), bindings, painting and input in `internal/uikit`. No other new packages. |
| uikit in this plan | RESTRUCTURING_PLAN steps 4 and 5 are done here (phases U and 1), so there is one plan for the kit, its layout engine and the markup on top. Their requirements (issues, input model, export surface, `AsyncResult`) carry over unchanged. |
| Reuse | Inside each theme: `base.css` → tokens → component tokens → variants → templates → one-offs. `style=` may set only custom properties (`--x`). |
| Motion (2.3 D1, 2026-12-20) | The written format follows the engine: `transition`, `animation`, `@keyframes`, `transition: all`, length transitions, colours, opacity, shadows, `translate`, `scale`, 2D `transform` functions and `transform-origin`. Length changes relayout; transform and shadow changes repaint. Unsupported interpolation and unsupported value forms give positioned load notices, never silent ignoring. See `THEME-FORMAT.md` section 7. |
| CSS load problems (2.3 D1, 2026-12-20) | Unknown properties, at-rules and bindings, invalid arithmetic, filters, relative/fixed positioning and other unsupported forms are load errors. Unsupported pseudo-elements, unsupported values of otherwise supported properties, cap overflows and unimplemented interpolation are load notices; the affected rule or value is skipped or capped and reported. |
| Per server (2026-12-18) | `[server]` and `[area]` attribute selectors on the screen root. `server` is the server's name as the tab shows it (the list entry the player connected through: master list, favorite or direct connect), so a renamed favorite no longer matches. `area` is the area's ID: its 0-based position in the server's area list, the number `PU` sends and `ARUP` counts by (AO2 has no other area ID), so it shifts if the server reorders its areas. A server that never sends `PU` area updates
(`session.go` `puAreaID`) gives no `area` attribute. |
| Per character | Nothing in the window UI changes with the speaker. No per-character player override. |
| Player layout | Per theme. Players resize at any time (splitters); moving and hiding modules happens in an edit mode. Saved to `user.css`, which sets only custom properties the theme reads, plus `display: none` for modules the player hid. |
| Key bindings | Belong to the app, not the theme. No `hotkey` element or attribute, no key parameters. The app's key settings map keys to the same Go actions buttons call. |
| U6c navigation and keys (2026-12-20) | Generic `uikit.Navigation[S]` holds the current and one previous screen; same-screen navigation is a no-op. App keeps the once-per-frame transition observer. `Chord` is a key plus Ctrl/Shift/Alt and reads saved names unchanged. `Keymap` maps action id to chord, ordered with first win and conflicts reported; App dispatches action ids through its gates, and buttons and keys share those ids. One `KeyCapture` handles Escape before layers and cancels capture only; contextual keys stay local. Quick-connect obeys `HotkeysEnabled` like every hotkey. |
| U7 scale decisions (separate D1–D7 numbering, 2026-12-20) | D1: display scale is always applied per window; Auto adds window fit on top. D2: float32 geometry scale and raster caches keyed by actual font size. D3: SDL window coordinates, pointer divided by user scale only, display scale applied at paint, each window queried. D4: explicit target scale passed to draw and raster caches, with own `Ctx` per window. D5: render APIs take scale and share one projection helper. D6: int32 logical rects in U7, float32 with the phase-1 draw list. D7: query scale on `DISPLAY_CHANGED` or pixel-size change, and on `MOVED` only after display index change. U7's pre-2.3 internal split: J1 uikit+sdl+host, J2 render+UI text/export, J3 cmd+config+UI app/settings/windows; scale/target API first. |
| Phase 2 implementation (2026-12-20) | Split Wardrobe drawing into main roster versus dialogs (phase 3 deletes dialogs); pull minimal text-input bind and the reorderable-list control forward; hover preview uses hover/leave actions and a shared overlay. Rows are flattened with identity `{source,group,slot,char}`; asset-valued `img` bindings call `media.Get` with initials/loading fallback. Search scroll resets on every filter change. Wardrobe state stays app-wide and char-select state per tab; Wardrobe settings become CSS custom properties and classes. Split: A engine, B roster model, C screen/theme/input. |
| About 1h (2026-12-20) | Compile the screen on the theme worker (`uikit.CompileScreen`) and make its instance on the game thread (`NewScreenInstance`). Each frame is `BeginFrame` → events (`HandleEvent`) → paint, hit-testing the current tree without relayout per event. About links are six `RowSource` lists (`about.links.*`); wheel-only scrolling stays. `rotate()` joins the CSS transform subset so Mayo stays markup with a CSS wiggle and bound caption; roamers are the Go-drawn `mascot`. Move/rename `aboutMaxColW`/`aboutFlatLine` for Help/Changelog rather than deleting them; keep `mayoPNG`/`decodeMayoRGBA` for the window icon. |
| CSS growth (2026-12-20) | Grow toward full CSS. The decision is that supported behaviour follows CSS and anything not yet supported is a positioned load notice, never silently ignored. The current engine still has load-error cases for unknown properties/at-rules and invalid forms; `THEME-FORMAT.md` section 7.2 records that existing distinction. The current engine already includes functional selectors/pseudo-elements, broader math, gradients, box-shadow, outline, sticky, contain, `@supports` and length motion. Remaining priority work includes filters, relative/fixed positioning, full stacking/containment and further CSS forms; each addition updates this written contract first. |
| Theme escape | `-theme=default` startup flag. Players can also edit the config file. |
| Theme that fails to load (2026-12-18) | Refused, like any theme with a load error; there is no rescue by the embedded default theme (themes are whole units). At startup AsyncAO shows the theme's problems in a message box and how to start with `-theme=default`. A failed reload while running keeps the last good tree (phase 5). A theme that loads but leaves out a screen, even one the player needs, is valid; the report lists it. |
| Chatbox | Drawn by the viewport (`render.Viewport`), not by window markup. |
| Effects (2026-12-17) | A first-class feature in their own place, `effects/`, shared by every server, theme and character; not part of a theme (no effect or effect media in a theme) and not tied to a character. Every effect is a self-contained folder: always `effect.json` (title, icon, sound, loop), `effect.html` (parts only, even one image) and `effect.css`, plus its media: consistency over shorter files. JSON where JSON works; nothing added to HTML or CSS: `z-index`/`translate`/`scale` over viewport variables (2.14). A config (`effects.json`) is the list of effects a character offers; shared configs live in the library, a character may carry its own. AsyncAO ships stock effects, realization among them, played when the MS realization field is set. Several effects may play at once. Penalty bar changes are the theme's own CSS, not effects. |
| Effects and AO2 (2026-12-19) | AO2-compatible on the wire and in what plays, one model inside (2.14). Realization is the effect named `realization`, found like any effect; the realization field plays it only when the message names no effect (`courtroom.cpp:4174`, `:4193`). Its sound is `char.ini realization=`, else the effect's own; themes no longer name a realization sound. Old content is looked up as AO2 does: `themes/default/effects/`, then the `misc/` folder, before the stock effects. |
| Effect names (2026-12-19) | An effect's name, its folder and every name in a config are lowercase for lookups, as webAO does; `title` is what the player sees, in any casing. |
| Effect sound on the wire (2026-12-19) | Old-format effects keep AO2's wire both ways: send the `effects.ini` sound name, or `0` when the message also plays an emote sound (`courtroom.cpp:2307-2318`); on receive play the field from `sounds/general/`, `0` silent (`courtroom.cpp:4174-4191`). New-format effects send the field empty and play their own file. |
| Character select (2026-12-19) | The standard character select is the Wardrobe window. Phase 2 makes it markup; phase 3 its dialogs (add, folders, iniswaps); the AO2-canvas select (`charselectlayout.go`, `charselectgrid.go`) is deleted in phase 4 with old themes. |
| Per-tab bindings (2026-12-19) | Bindings to per-tab state are getters that read the state of the courtroom being drawn (the pinned split draws two in one frame, `app_room.go`); nothing is rebound per pass. Pointer bindings (`TextValue(&x)`) only for app-wide state. |
| Player appearance settings (2026-12-19) | Generated as custom properties in a settings stylesheet applied after `user.css`: panel fonts, the dyslexia font, part tints, the chrome preset, chatbox opacity, tint and size, name colours. UI scale stays the unit conversion (U7). The `Col*` globals and `applyThemePalette` are deleted; hand-drawn UI that stays (tooltips, toasts, menu bar, debug panel) reads the same resolved values from the screen root's computed style. |
| Pop-out windows (2026-12-19) | Markup screens in tool windows draw through a texture on the main renderer, as popups do (`popupwindow.go`); one TextureStore. |
| Theme images (2026-12-19) | Decoded on the theme worker as today, with today's downscale (longest side ≤ 1920 px, sources ≤ 32 MiB); keys `theme://<theme>/<relative path>`. Caps start at today's values and are set from the default theme's measured use, the numbers in the commit message. |
| Per-server bound theme (2026-12-19) | Dropped: `themeBound` and the server's saved theme are deleted in phase 4. `[server]` selectors give per-server looks inside one theme. |
| Upgrade path (2026-12-19) | A saved pick that is an old AsyncAO theme is reset once to the built-in default, with a toast saying why. The built-in theme is always `default`; a `themes/default` folder on disk is listed as a separate theme under its own title. |
| GIF export chatbox (2026-12-19) | Export uses the skin, through the one drawer; boxes are computed for each export's own size. |
| Default chatbox (2026-12-19) | The default theme ships `chatbox/`, reading the chatbox opacity, tint and size settings as variables from the settings stylesheet. |
| About's mascot (2026-12-19) | The `mascot` box is the whole About scroll area; the portrait is markup and its click goes to the mascot. The roamers stay. |
| Frame realization (2026-12-19) | `_framerealization` starts the `realization` effect at that frame, as `\f` does; screenshake stays where it is. |
| Effect titles (2026-12-19) | `title` is required in `effect.json`; an effect without one is left out and reported. AO2 has no separate title (the dropdown shows the ini `name`, `courtroom.cpp:5620-5623`), so the legacy reader uses `name` as written. |
| Words | "Viewport" (AO2's own word) for the picture where the scene, characters and chatbox are drawn; never "stage" (2026-12-17). The code type `render.StageView` folds into `render.Viewport` in V1. |
| Chatbox skins | Their own category, not part of themes. A skin is `chatbox.html` and/or `chatbox.css` in the theme's HTML/CSS subset, with no actions, bindings, templates or modules. A theme may ship a default chatbox in its `chatbox/` folder (new format only). A character's skin replaces it whole while the Character chatboxes setting is on; never mixed. |
| Skin lookup | `char.ini chat=` names the skin. `chatboxes/<name>/` first, then the old `misc/<name>/`; the player's folders, then the server. The new format wins. |
| Old AO2 skins | Read by a legacy reader that writes the same document; it fills gaps with AO2's stock values. New-format skins: what is left out is not drawn. |
| `chatbox.html` optional | A skin with only `chatbox.css` gets `<chatbox><showname></showname><message></message><arrow></arrow></chatbox>`. |
| Content in HTML | `<shout>` and `<speedlines>` are elements in `chatbox.html`; `<img>` for extra parts. Looks stay in CSS. |
| Content elements | `showname`, `message`, `arrow`, `char-icon` (speaker's icon), `evidence` (evidence being presented). The viewport fills them. |
| Viewport attributes | `<chatbox>` gets `side` (`def`, `pro`, `wit`, …) and `pair` (while paired); classes `typing`, `done`, `idle`, `no-showname`. |
| One-file skins | A skin may be one `chatbox.html` with its own `<style>`. |
| Skin files | `url()` reaches only the skin's own folder. No other folder, no references elsewhere. |
| Viewport rework | Part 1 (RESTRUCTURING_PLAN step 3b): one drawer taking a laid-out list of boxes, filled from today's skin data. Part 2 (after phase 1): skin documents. |
| Markup input (2026-12-19) | A markup screen routes input from its own laid-out tree before it paints, as Qt Quick does: the topmost box under the pointer this frame, with an open `<dialog>` or popover as a node on its layer. The previous-frame layer list stays only for immediate-mode code (Go-drawn insides, hand-drawn chrome). Workarounds that exist because input ran before the tree was known (the pre-screen dialog flags, pre-published floats, latches) are not rebuilt for markup. |
| Binding changes (2026-12-19) | Each frame, every bound value is read into a table indexed by binding and compared with last frame's; changed values mark their nodes. Style and layout rerun only for marked subtrees; lists change through `Version()`. No change signals. Pinned by a benchmark: an idle screen re-styles and re-lays-out nothing. |
| Nested handlers (2026-12-19) | The innermost element with a handler for an event gets it; nothing bubbles to its ancestors. |
| 2.3 scope (2026-12-20) | 2.3 ships the whole of this plan: U7, V2, E and phases 2–6. |
| 2.3 delivery (2.3 D2, 2026-12-20) | Parallel waves of file-disjoint jobs: 26 jobs in eight waves, using the J01–J26 split in “2.3 delivery waves” above. Shared files have one owner in a wave. |
| U7 and redraw (2.3 D3, 2026-12-20) | U7 removes `SetScale` everywhere, including export, offscreen and partial paths. Today's rectangle partial redraw stays until phase 6 replaces it with per-module retained textures. |
| Effect picker (2.3 D4, 2026-12-20) | The effect picker becomes markup in phase 4, not in E. E owns the effect model and runtime; the courtroom phase owns the picker UI. |
| Phase 6 cap and approvals (2.3 D5–D6, 2026-12-20) | The module-texture memory cap is decided when phase 6 measures it. Conditional approvals come back to the maintainer per job: new Go-drawn elements, effect JSON/element/attribute/CSS additions, legacy-skin keys affecting non-chatbox UI, and dependencies beyond `x/net`. |

### Assumptions to confirm in phase 0

These are not decided. Phase 0 writes them into THEME-FORMAT.md as **proposed** and asks the
maintainer; do not build on them until answered.

1. *(Withdrawn 2026-12-18: "never fail closed on UI" is removed; see "Theme that fails to load"
   in the table above.)*
2. *(Answered 2026-12-17: subthemes, Part 2.10 and Part 1.)*
3. *(Decided 2026-12-17.)* **Sounds**: the table in 2.13.
4. *(Answered 2026-12-17: penalty bars must allow images.)* Penalty bars are markup over the
   bound value, so a theme can use one image per value as AO2 does
   (`<img src="images/defensebar{court.defense.value}.png">`), segments over
   `court.defense.segments`, or both. No Go-drawn bar (Part 2.11).
5. *(Decided 2026-12-17.)* **Which screens exist before phase 4.** Until phase 4, screens already moved come
   from the embedded default theme when the selected theme is an old AsyncAO theme; the
   courtroom draws as today. A selected v2 theme is used whole for moved screens, and the
   courtroom draws as with no theme.

---

## Part 2 — Format reference (what THEME-FORMAT.md v2 must say)

Phase 0 turns this part into `docs/THEME-FORMAT.md` version 2. The examples below are the
acceptance examples: the default theme and the golden tests use them.

### 2.1 Theme folder

```
themes/<name>/
  layout.html            required: <head> metadata, <body> with <screen> elements
  tokens.css             palette, spacing, radius, fonts, durations (custom properties)
  base.css               one complete look for every element, state and variant, made of tokens
  style.css              screen arrangement (grid areas, media queries)
  modules/*.html         one module per file
  templates/*.html       reusable elements
  images/  fonts/        files reached by url() and src=
  chatbox/               optional default chatbox (chatbox.html and/or chatbox.css)
```

Only `layout.html` is required. Everything else is reached by `<link>`, `<module src>`,
`url()` or `src=`, always as a relative path inside the theme folder, checked with
`internal/safepath` (no `..`, no absolute paths, no symlinks out, depth cap).

### 2.2 layout.html

```html
<!doctype html>
<html>
<head>
  <title>Night Court</title>
  <meta name="format"  content="2">
  <meta name="version" content="1.4">
  <meta name="author"  content="Someone">
  <link rel="stylesheet" href="tokens.css">
  <link rel="stylesheet" href="base.css">
  <link rel="stylesheet" href="style.css">
  <link rel="templates"  href="templates/buttons.html">
</head>
<body>
  <screen name="courtroom">
    <module src="modules/viewport.html"    class="viewport"></module>
    <module src="modules/side.html"        class="side"></module>
    <module src="modules/ic-controls.html" class="controls"></module>
  </screen>
  <screen name="charselect">
    <module src="modules/charselect.html"></module>
  </screen>
  <screen name="about">
    <module src="modules/about.html"></module>
  </screen>
</body>
</html>
```

Screen names are a fixed list owned by Go (`servers`, `charselect`, `courtroom`, `settings`,
`about`, `wardrobe`, …). An unknown name is a load error; a missing screen is listed in the
theme report and shows nothing.

### 2.3 Elements

| Group | Elements |
|---|---|
| Structure | `html`, `head`, `body`, `screen`, `module` (`src` or inline), `template` (`name`, `params`), `slot`, `repeat` (`model`, `as`), `tabs`/`tab` (`title`), `dialog` (floating panel on the layer stack) |
| Plain | `div`, `span`, `img` (`src`), `button`, `option` (inside `select`), `link`, `meta`, `title`, `style` |
| Kit controls | `input` (`type=text | checkbox | range | color`), `textarea`, `select` (Part 2.11) |
| Go-drawn | `viewport`, `chat-log` (`source="ic|ooc"`), `mascot` (Part 2.11) |
| Text | Text content with `{binding}` inside it; `{{` and `}}` for literal braces |

Attributes on any element: `id`, `class`, `style` (custom properties only), `if`,
`class.<name>="{bool binding}"`, `on-click`, `on-right-click`, `on-submit`, `on-wheel`, `bind`
(inputs only), `disabled="{bool binding}"`, `title` (tooltip). A template instance also takes
its declared params.

`dialog` also takes `close` (`escape`, `outside`, both, or none). The innermost element with a
handler for an event gets it; ancestors' handlers for the same event do not run. An open
`dialog` keeps keyboard focus inside it and gives it back on close; Tab follows document order.

Not allowed: `<script>`, `on*` attributes other than the list above, `href` on anything other
than `<link>`, any URL with a scheme (`http:`, `file:`, `data:`).

### 2.4 Bindings and actions

- `{name}` reads a value the Go side registered: `server.name`, `ic.message`, `char.name`
  inside a `repeat … as="char"`. Names resolve to indices at load; a frame never looks up a
  string.
- `bind="ic.message"` is two-way for `input` (every `type`), `textarea`, `select`.
- `if="server.can_flip && !ic.locked"`: `!`, `&&`, `||`, parentheses, `==`/`!=` against a
  string or integer literal. Compiled at load into a small program; never parsed again.
- Actions: Go actions registered by features (`ic.send`, `ic.shout(objection)`,
  `charselect.pick({char.id})`, `music.play({track.name})`) and built-in UI actions:
  `toggle(#id)`, `show(#id)`, `hide(#id)`, `screen(name)` (`screen(back)` returns to the previous screen), `set(name, value)`.
- Arguments are literals or bindings; checked against the action's declared parameter count
  at load.

### 2.5 Templates and modules

```html
<!-- templates/buttons.html -->
<template name="shout-button" params="shout tint=var(--accent)">
  <style>
    .shout     { font-style: italic; font-weight: 800; }
    .shout img { object-fit: contain; }
  </style>
  <button class="shout" style="--button-ink: {tint}" on-click="ic.shout({shout})">
    <img src="images/{shout}.png"/>
  </button>
</template>

<template name="panel" params="title">
  <div class="panel">
    <span class="panel-title">{title}</span>
    <slot></slot>
  </div>
</template>
```

- A template is used by its name as a tag: `<shout-button shout="objection"></shout-button>`. A param with
  `=` has a default; a param without one is required (load error when missing).
- `<slot></slot>` is replaced by the instance's child nodes (HTML's name for it; one unnamed slot per template).
- A `<style>` inside a template or module applies only inside its instances (scoped).
- Instantiation depth is capped (`maxTemplateDepth`); a template that uses itself is a load
  error.

### 2.6 repeat

```html
<div class="roster">
  <repeat model="charselect.characters" as="char">
    <button class="char" class.taken="{char.taken}" on-click="charselect.pick({char.id})">
      <img src="{char.icon}"/>
      <span class="name">{char.name}</span>
    </button>
  </repeat>
</div>
```

The body is laid out once per row of a Go list. Inside a scroll container, only visible rows
are laid out and drawn, when the body has a fixed size (a `height`, or an `aspect-ratio` in a
grid with fixed tracks). A body without a fixed size is laid out whole, up to
`maxRepeatRowsLaidOut`, and the theme report says why it is slow.

### 2.7 CSS subset

The current engine contract is written in `THEME-FORMAT.md` section 7; this table is the plan's
short index to it, not a smaller subset for later jobs.

| Area | Supported |
|---|---|
| Selectors | Universal, tag, class, ID and attribute selectors (all attribute operators and `i`/`s` flags); descendant, child and sibling combinators; structural, state and root pseudo-classes; `:not()`, `:is()`, `:where()`, relative `:has()` and the four nth forms with An+B/`of S`; `::before`/`::after` at selector end; `[server=…]`, `[area=…]` on `screen`; nesting with `&` |
| Box and paint | Dimensions, margins, padding, borders/radius, aspect ratio and `box-shadow`; backgrounds with images and linear/radial/repeating gradients; border images, object fitting, text, opacity, colours, fonts, `outline` and its longhands, generated `content`, `text-shadow` |
| Layout | Block/flex/grid, flex and grid properties, absolute and sticky positioning, insets and sibling z-index ordering; overflow and `contain` (`layout`, `paint`, `size`, `inline-size`, `style`, `content`, `strict`) |
| Values | Logical `px`, `%`, `em`, `rem`, `vw`, `vh`, `vmin`, `vmax`, `ch`, `ex`, `cqw`, `cqh`, `fr`; `var()`, `attr()` in generated content, length `min()`/`max()`/`clamp()`, nested mixed-unit `calc()` with all four operators and precedence; colours and `url()` |
| At-rules | `@font-face`, `@keyframes`; `@media` width/height/aspect-ratio (legacy and range forms), orientation and reduced motion; `@supports` declaration conditions with `not`/`and`/`or` |
| Motion and transforms | `transition` including `all`, `animation` including play state, `@keyframes`, length and colour interpolation, shadows, `translate`, `scale`, `transform`, `transform-origin`; all listed 2D transform functions, including rotate, skew and matrix; CSS timing functions |
| Theme-only | `-ao-resize-edge: left|right|top|bottom --var` |

JavaScript, key bindings, floats, tables, ordinary inline-block flow, `!important`, filters,
relative/fixed positioning, unsupported functional pseudo-classes, number-only top-level math,
custom media queries, mixins and `@extend` are load errors. Unsupported pseudo-elements and
unsupported values or interpolation of otherwise supported properties are positioned load
notices; section 7.2 of `THEME-FORMAT.md` lists the distinction and the affected-value behaviour.

`display: block` lays children out top to bottom, each as wide as the content box (it is the
same algorithm as a column flex container with `align-items: stretch` and no growing; use one
implementation for both). An element whose children are only text and `span` is a paragraph:
its text wraps to its width, with each `span`'s colour and weight. Generated inline content
joins the paragraph; generated block content gets a box.

Known differences from a browser, listed in THEME-FORMAT: `display: block` has no margin
collapsing and no inline flow; `opacity` multiplies each draw's alpha instead of drawing the
element to a separate layer first, so overlapping children of a translucent element show
through each other; transforms have a configurable origin and 2D hit-testing; `contain` bounds
layout invalidation but does not yet clip paint or create full CSS stacking contexts.

### 2.8 Chatbox skins

```html
<!-- chatboxes/butterfly/chatbox.html -->
<link rel="stylesheet" href="chatbox.css">        <!-- or a <style> here -->
<chatbox>
  <div class="body"><message></message><arrow></arrow></div>
  <div class="plate"><char-icon></char-icon><showname></showname></div>
  <img class="ribbon" src="ribbon.webp">
</chatbox>
<shout name="objection" src="shouts/objection.webp"></shout>
<shout name="holdit"    src="shouts/holdit.webp"></shout>
<shout name="takethat"  src="shouts/takethat.webp"></shout>
<speedlines side="pro"  src="lines/prosecution.webp"></speedlines>
<speedlines side="def"  src="lines/defense.webp"></speedlines>
```

```css
/* chatboxes/butterfly/chatbox.css; the viewport is the container: cqh is 1% of its height */
chatbox { position: absolute; inset: 66% 3% 3% 3%; transition: opacity 200ms; }
chatbox.idle { opacity: 0; }
.body   { position: absolute; inset: 22% 0 0 0;
          border-image: url("body.png") 12 fill; padding: 5cqh 3% 2cqh; }
.plate  { position: absolute; left: 2%; width: 30%; height: 32%; z-index: 2;
          border-image: url("plate.png") 8 fill;
          display: flex; align-items: center; justify-content: center; }
showname { font: 700 4.2cqh "Inter"; color: #1b1216; }
message  { font: 4.4cqh "Inter"; color: #ffffff; }
arrow    { position: absolute; right: 3%; bottom: 10%; width: 3cqh; height: 3cqh;
           background: url("next.png"); opacity: 0; }
chatbox.done arrow { animation: blink 900ms steps(2) infinite; }
chatbox.no-showname .plate { display: none; }
chatbox[side=pro] .plate { border-image-source: url("plate-red.png"); }
@font-face { font-family: "Inter"; src: url("fonts/inter.ttf"); }
@keyframes blink { to { opacity: 1; } }
```

`@font-face` in a skin from the player's folders registers its font; in a skin from a server it
is not loaded (a notice), and `font-family` names fonts the player has. Fonts are never loaded
from a server.

Elements allowed in a skin: `chatbox` (root, exactly one), `div`, `img`, `showname`,
`message`, `arrow`, `char-icon`, `evidence`, `shout` (`name`, `src`, `sound`), `speedlines` (`side`,
`src`), `link rel=stylesheet`, `style`. Nothing else.

Multi-piece chatboxes are ordinary markup and CSS. These must all work and are golden cases:
- one image, nine-sliced: `border-image: url("box.png") 48 fill / 8cqh round`;
- nine separate images: a 3×3 grid (`grid-template-columns: auto 1fr auto`,
  `grid-template-rows: auto 1fr auto`), corners as fixed-size `img`, edges tiled with
  `repeat-x`/`repeat-y` backgrounds, a tiled centre;
- a plate that grows with the name (end caps plus tiled middle in a `display: flex` row) and
  a body that grows upward with the message (anchored with `bottom`, `max-height`).

The message box is sized from the **whole** message, not the part typed so far, so the box
does not grow while text appears. Past `max-height`, the text scrolls as in AO2.

### 2.9 user.css

Written by AsyncAO under the config folder at `themes/<theme>/user.css`. Applied after the
theme's CSS. Allowed content, and nothing else:

```css
/* written by AsyncAO for Night Court 1.4; safe to edit by hand */
:root {
  --side-width:    41.5%;
  --side-area:     controls;
  --controls-area: side;
}
#music { display: none; }
```

A custom property the theme does not read, or a rule of another kind, is skipped and listed
in the theme report; the rest applies.

### 2.10 Subthemes (decided 2026-12-17: option A, selected by `ST`)

**Why subthemes are allowed.** "Themes are whole units, no parent theme" was decided to stop one shipped
theme from borrowing from another (version skew, half-drawn screens). Subthemes are a different
case: a variant that ships *inside* its theme, so it can never be out of step with it. They are
real today, so v2 needs an answer.

**Today.**
- AsyncAO: Settings → theme picker has a subtheme dropdown (`SubthemeName` in preferences). A
  subtheme is a folder `themes/<name>/<sub>/` whose files win over the theme's; anything it
  leaves out comes from the theme. The saved pick is kept across theme changes, as in AO2.
- A server can be bound to a theme (`themeBound`, from the server's saved info).
- AO2: same folder overlay (`path_functions.cpp:190-192`, also for `misc/`). The server's `ST`
  packet picks the subtheme when the player's subtheme setting is "server", which is AO2's
  default (`packet_distribution.cpp:617`, `options.cpp:512-521`). AsyncAO does not handle `ST`.

**Options.**

| | What a subtheme may do | For | Against |
|---|---|---|---|
| **A. Look-only overlay (chosen)** | Lives in `themes/<name>/subthemes/<sub>/`, declared in `layout.html`. Overlays **CSS, images and fonts** by relative path, plus an optional `subtheme.css` applied after the theme's sheets. Markup files (`layout.html`, modules, templates, `chatbox.html`) cannot be overlaid: a load error. | Structure is the theme's, so bindings, `user.css`, resize variables and the theme report are valid for every subtheme. Covers what subthemes are used for (night mode, a case's colours and art). Ships and packs with the theme. | A subtheme cannot rearrange screens; that needs a second theme. |
| B. Full overlay, AO2's model | Any file, markup included. | Most power; closest to AO2. | Each subtheme is effectively its own theme: `user.css` and the report must be per subtheme; a markup overlay can break bindings the base relies on. |
| C. Cross-theme inheritance | `<meta name="extends" content="other-theme">` | Small derived themes. | Reopens the whole-units decision; separately shipped themes drift apart. Not recommended. |
| D. No subthemes | `[server]`/`[area]` selectors and per-server theme binding only. | Nothing new to build. | Loses a feature players and servers use today. |

**How it works.**

```html
<!-- layout.html <head> -->
<link rel="subtheme" href="subthemes/night/" title="Night">
<link rel="subtheme" href="subthemes/turnabout-1/" title="Case 1">
```

```
themes/night-court/subthemes/night/
  subtheme.css          applied after the theme's sheets, before user.css
  tokens.css            replaces the theme's tokens.css (same relative path)
  images/bg.webp        replaces images/bg.webp
```

- The active subtheme's name is set as an attribute on every screen root, so the theme's own
  CSS can also react: `screen[subtheme=night] .side { … }`.
- Selection: the player's subtheme setting is a name or unset (nil). There is no "server"
  value, unlike AO2. When set, it wins. When unset, the subtheme is the last `ST` packet's from
  the active tab's server, kept per tab (a tab switch changes it; a new session clears it).
  With neither, no subtheme. A name the theme does not declare (from either source) means no
  subtheme; the picker says so for the player's pick (as the "(not in this theme)" row does
  today), and an undeclared `ST` name is listed in the theme report.
- The cascade becomes: theme sheets → subtheme sheets → `user.css`. `user.css` stays per
  theme, shared by its subtheme views, because the structure is the same.
- Switching subtheme reloads looks only: restyle, relayout and repaint, no new binding pass.
- `.aotheme` packs include `subthemes/`.

**Where it lands.** All of it in phase 4 with the courtroom: reading `<link rel="subtheme">`,
the overlay, selection, `ST` and the picker change. Before then nothing would select a subtheme
(rule 14).

### 2.11 Kit controls and Go-drawn elements

Every element is one of three kinds. The kind decides who draws what.

| Kind | Who draws | The theme controls | Children |
|---|---|---|---|
| Markup elements (`div`, `span`, `img`, `button`, structure elements) | uikit, entirely from CSS | everything | yes |
| Kit controls (`input` of every `type`, `textarea`, `select`) | uikit's shared control code; parts are styled by CSS | box, colours, borders, radius, fonts, states (`:hover`, `:focus`, `:checked`, `:disabled`, `:open`), `caret-color`, `accent-color` and a fixed list of part properties (`--selection-bg`, `--thumb-size`, `--track-bg`, `--check-image`, …) | label text only |
| Go-drawn elements | the feature's Go code | the box (position, size, visibility, z order), `opacity`, the standard properties the element lists, and the custom properties it declares | none |

**Definition.** A Go-drawn element is an element whose inside a theme cannot express with
markup and CSS, or could express only by giving up behaviour or speed the client needs. The
theme places and sizes it; Go draws and handles its inside.

**An element is Go-drawn only when at least one of these holds**, and the reason is written
next to it in THEME-FORMAT.md:
1. Its pixels change from frame to frame by rules that are not CSS: scene compositing,
   sprite animation, the typewriter, the viewport's own effects.
2. It shows an unbounded, growing text history with selection, copying, link hit-testing and
   per-line colour runs, where markup's per-node cost would be too high.
3. It runs its own physics or free movement (the roaming mascot).

**An element is not Go-drawn** when `repeat`, `img`, text bindings and CSS can draw it,
even if Go supplies all the data: emote buttons, evidence, timers, penalty bars, the music and
area lists, character select. Those are markup over bindings, so themes can restyle them.
Adding a Go-drawn element needs the maintainer's approval and a line saying which rule above
it meets.

**The list** (everything else is markup or a kit control):

| Element | Rule | Attributes | Custom properties (starting list) | Events |
|---|---|---|---|---|
| `viewport` | 1 | none | none; reads `object-fit` (`contain`, `cover`) and `background` | none (viewport input stays in Go: clicking through messages) |
| `chat-log` | 2 | `source="ic|ooc"` | reads `font`, `line-height` and `color`; `--log-name-color`, `--log-time-color`, `--log-selection-bg`, `--log-link-color` | `on-name-click` |
| `mascot` | 3 | none | none | none |

**Rules every Go-drawn element follows.**
- It reads its state from the feature that owns it (one owner per piece of state); the element
  keeps only drawing caches.
- It draws only inside its box, clipped; it never draws over other elements. Overlays go
  through the layer stack.
- Its custom properties are declared with a kind and default; the theme report lists the ones
  a theme sets that the element does not declare.
- Drawing allocates nothing in steady state (`AllocsPerRun` per element).
- It reports when it next needs a frame (`NextDue`), so an idle screen sleeps.
- One element per tag; a second view of the same data is a second instance, never a second
  implementation.

### 2.12 misc folders: AO2's mini-themes (kept for now)

`misc/<name>/` is its own category: an AO2 mini-theme for the viewport, shipped by servers and
packs. It is not a theme, not part of one, and never draws window UI. It is still needed, so
legacy readers keep reading it; each reader fills the same structure the new formats fill, so
everything after reading is one path.

| Named by | What AsyncAO uses from it | AO2 source | Reader today | New format |
|---|---|---|---|---|
| `char.ini chat=` | chatbox skin (`chat`/`chatbox`/`chatblank` image, `courtroom_design.ini`, `courtroom_fonts.ini`, `chat_config.ini`), shout images and shout sounds | `courtroom.cpp:3328`, `:2729`; `path_functions.cpp:310` | `MiscChatboxCandidates`, `ChatboxChatConfigIni`, `ChatboxFontsIni` (`internal/courtroom/urlbuilder.go`) | `chatboxes/<name>/` (2.8); `chatboxes/` wins |
| `char.ini effects=` | overlay effects (`effects.ini`, art, icons) | `text_file_functions.cpp:772`, `courtroom.cpp:5608` | `OverlayEffectMisc*` (same file) | effect packs and configs (2.14); a library config `effects/<name>.json` wins |
| background `design.ini misc=` | Witness Testimony, Cross-Examination, verdict banners and their sounds (`courtroom_sounds.ini`) | `courtroom.cpp:4869-4932` | not read: AsyncAO takes these from the theme today | none yet |

Rules:
- Lookup: the player's folders, then the server (`misc/<name>/`). AO2's theme-local
  `themes/<t>/misc/<name>/` path does not exist in v2: themes have no `misc/`.
- What a misc folder leaves out falls to AO2's stock values (the legacy readers' rule); a theme
  never fills it, and misc never fills a theme.
- A misc reader exists only while its use has no new format. When one exists (as for
  chatboxes), the new format wins and the misc reader stays for old content until the
  maintainer retires it.
- Reading the background's `misc=` for banners and sounds is new work (phase 4, with the
  courtroom), matching AO2. Sound order: 2.13.

### 2.13 Sounds: who may set which

Decided 2026-12-17. Each sound is looked up in this order; the first source that names a file
wins. "Stock" is AO2's stock sound in the server's `sounds/general/` (content, not a theme).

| Sound | Order |
|---|---|
| Objection, Hold it, Take that, custom shouts | character folder → chatbox skin (new: `<shout … sound="…">`; old: the `chat=` misc folder) → stock |
| Realization | `char.ini [Options] realization=` → the `realization` effect's own sound (2.14) |
| Witness Testimony, Cross-Examination, Not Guilty, Guilty | the background's `design.ini misc=` folder → theme → stock |
| Evidence presented | theme → stock |
| Penalty bar up, down | theme → stock (AO2 has no stock value: none plays) |
| Mod call, callword, case alert | app setting → stock |
| Blips, emote sounds | character (`char.ini`, the message) |

A theme declares its sounds in `layout.html`'s `<head>`, files inside the theme folder:

```html
<link rel="sound" name="witness_testimony" href="sounds/testimony.opus">
<link rel="sound" name="evidence_present"  href="sounds/present.opus">
<link rel="sound" name="penalty_up"        href="sounds/hp-up.opus">
```

Names are a fixed list owned by Go (`witness_testimony`, `cross_examination`,
`not_guilty`, `guilty`, `evidence_present`, `penalty_up`, `penalty_down`); an unknown name is a
load error. A subtheme may overlay the files (2.10). Sounds are loaded and played through
`render.Audio` as today; the alerts move from theme keys to app settings in phase 4.

---

### 2.14 Effects (decided 2026-12-17)

Explainer with a working viewport: https://claude.ai/artifact/XLnCn8FkqRqdzT1R9MiiAC.

**Library.** Every effect is a self-contained folder; a config is only a list of effects.

```
effects/
  court.json               a shared config
  hearts/                  one effect
    effect.json            what it is
    effect.html            what it shows
    effect.css             where it sits and how it moves
    heart.webp  love.opus  icon.png
  rain/                    the same three files, even for one image
    effect.json  effect.html  effect.css  rain.webp  icon.png
characters/Mira/effects.json   a character's own config (optional)
themes/default/effects/        old format, AO2's default theme as content: legacy reader
misc/<name>/effects.ini        old format: legacy reader
(stock)                        embedded: realization, the stock config
```

An effect's name is its folder name, lowercase: names from messages, configs and `effects.ini`
are lowercased before every lookup, as webAO does (`title` keeps any casing). An effect is looked
up in this order, each place in the player's folders, then on the server:

1. `effects/<name>/` (this format).
2. Old content, in AO2's order (`get_effect`, `text_file_functions.cpp:841`): AO2's default
   theme, `themes/default/effects/` (`effects.ini` and the image `<name>`, which servers host for
   webAO), then the misc folder, `misc/<folder>/` (`effects.ini` and the image `<name>`).
   `<folder>` is the message's folder field; when empty, the speaker's `char.ini effects=`
   (`text_file_functions.cpp:836-839`); for realization started by the realization field or `\f`,
   the speaker's `char.ini chat=` (`do_flash`, `courtroom.cpp:3181-3190`). Each key is taken from
   the first `effects.ini` that sets it (`text_file_functions.cpp:866-884`); an image no
   `effects.ini` names plays with AO2's empty-key behaviour (chat layer, no stretch, no loop).
3. Stock.

Themes hold no effects and no effect media; `themes/default/effects/` is old content on the
server or in the player's folders, never the selected theme.

**Always the same three files** (decided 2026-12-17: consistency over shorter files). JSON for
what the effect is, HTML for what it shows, even one image, CSS for where it sits and how it
moves. Nothing added to HTML or CSS. A missing file is a load problem; `effect.css` may be empty.

```json
// effects/hearts/effect.json
{ "title": "Hearts", "icon": "icon.png", "sound": "love.opus" }
// effects/rain/effect.json
{ "title": "Rain", "icon": "icon.png" }
```

| effect.json key | Meaning |
|---|---|
| `title` | required: name in the picker; an effect without one is left out and reported (legacy: the ini `name` as written) |
| `icon` | optional: picture in the picker; a file in the folder (legacy: `icons/<name>`, `courtroom.cpp:5628`) |
| `sound` | plays each time the effect plays: when it starts, and again at each repeat (each loop of an animated image with `loop`, each iteration of an infinite animation; with several, the longest); a file in the folder (old content: an AO2 sound name) |
| `loop` | `true`: animated images repeat until the next message; otherwise as the file says |

Unknown keys and wrong types are load problems with file and key, read with `encoding/json`
into a typed struct (no `map[string]any`).

```html
<!-- effects/hearts/effect.html: parts only, no document, head or links;
     effects/rain/effect.html is the one line <img class="sheet" src="rain.webp"> -->
<img class="h" src="heart.webp" style="--x: 18%; --d: 0ms">
<img class="h" src="heart.webp" style="--x: 46%; --d: 180ms">
```

```css
/* effects/hearts/effect.css, read automatically; :root is the effect, sized to the viewport */
:root { translate: var(--speaker-x) 0; scale: var(--speaker-flip) 1; }
.h { position: absolute; left: var(--x); bottom: 30%; width: 9cqh; height: 9cqh;
     animation: rise 1400ms ease-out var(--d) both; }
@keyframes rise { 0% { opacity: 0; } 20% { opacity: 1; }
                  100% { translate: 0 -45cqh; opacity: 0; } }
```

`effect.html` holds only `img` and `div` with `class` and `style=` (variables only).
`effect.css` is the theme subset. As in skins (2.8), `src=` and `url()` reach only the effect's
own folder. The viewport provides variables, no properties:

| Viewport variable | Meaning | Replaces (effects.ini) |
|---|---|---|
| `--behind`, `--character`, `--over`, `--chat` | z-index values of AO2's four layers (`courtroom.cpp:3216-3237`); values between stack between | `layer` |
| `--speaker-x` | the speaker's offset, for `translate` | `respect_offset` |
| `--speaker-flip` | `1`, or `-1` while the speaker is flipped, for `scale` | `respect_flip` |

An effect with no `z-index` sits at `--over`. `stretch`, `scaling` and `cull` become
`object-fit`, `image-rendering` and the ending rule. `max_duration` (it limits each frame's
delay) and `sticky` (picker behaviour; an app setting now) are not carried over. Adding a JSON
key, an element, attribute or CSS property for effects needs the user's approval.

**Ending.** A finite effect removes itself when its last finite animation and its animated
images are done. An infinite animation or `"loop": true` keeps it until the next message, and so does an effect
with no animation and no animated image.
Several effects play at once, up to `maxRunningEffects`.

**In step with the message.** The effects a message names are loaded with the message's other
files, and the message and its effects start together. An effect that cannot be found or read
is left out and reported; the message plays without it.

**Configs** list effects for the sender's picker, in order; receivers play whatever the message
names.

```json
{ "title": "Court", "effects": ["hearts", "rain", "aura"] }
```

The picker uses, in order: the character's own `characters/<char>/effects.json`; the library
config named by `char.ini [Options] effects=` (`effects/<name>.json`); old
`misc/<name>/effects.ini`, its entries in file order; the stock config. A listed effect that
cannot be found is left out and reported.

**Wire.** The MS effects field stays `name|folder|sound`: `name` is the effect folder, `folder`
the character's `char.ini effects=` if any (so AO2 players still find their misc copy), `sound`
as AO2 for old-format effects: the `effects.ini` sound name, or `0` when the message also plays
an emote sound (`courtroom.cpp:2307-2318`); empty for new-format effects (AO2 players hear none).
On receive, an old-format effect plays the field from `sounds/general/` (`0`: silent), as AO2 and
webAO do (`courtroom.cpp:4174-4191`); a new-format effect plays its own `sound`.

**Realization** is the effect named `realization`, looked up like any other (above), so an old
skin's or misc folder's realization image still wins over the stock one. Its sound is
`char.ini [Options] realization=` when set, else the effect's own (`get_effect_property`,
`text_file_functions.cpp:889-892`). As in AO2:
- The realization button picks the `realization` effect and sets the realization field
  (`courtroom.cpp:6178-6188`): the message sends `realization|<folder>|` and `1`.
- On receive, the realization field plays `realization` only when the effects field is empty
  (`courtroom.cpp:4174`, `:4193`). A message plays one effect; effects still running from earlier
  messages keep running.
- `\f` in the message text plays `realization` when the reveal reaches it (`courtroom.cpp:4465-4468`), and
  `_framerealization` at its emote frame.

**Legacy.** Each `effects.ini` entry becomes the same three files in memory (its `effect.html` one
`img`), the file a config; nothing is written to the player's files.

**Penalty bars.** A bar change is the theme's: the bar's markup gets `class.up` / `class.down`
for a moment (`court.defense.rose`, `court.defense.fell`) and the theme's CSS animates it; the
sounds are the theme's `penalty_up` / `penalty_down` (2.13). AO2's `hp_*_effect` keys are not
read.

## Part 3 — Architecture

### 3.1 Packages

| Package | Adds | SDL |
|---|---|---|
| `internal/theme` | markup reader, CSS reader, theme package loader (folder → parsed documents and file bytes), embedded default theme, skin reader, legacy AO2 skin reader, `.aotheme` v2 | no |
| `internal/uikit/style` | value types (length, colour, …), selector compile and match, cascade, computed style, transitions | no |
| `internal/uikit/layout` | box tree, block/flex/grid/absolute layout, text measurement through an interface, scroll and visible-row layout | no |
| `internal/uikit` | the kit moved from `internal/ui` (`Ctx`, widgets, text field, shapes), input model, layer stack, `AsyncResult[T]`, toast, navigation, key capture, frame state; bindings, screen instance (template expansion, bind, style, layout, draw list), painting, Go-drawn element host | yes |
| `internal/render` | `Viewport.Render` drawing `ChatboxBoxes` (viewport rework; `StageView` folded into `Viewport`) | yes |
| `internal/ui` | features register bindings and actions; screens become markup plus Go-drawn elements | yes |
| `cmd/asyncao` | collects every feature's bindings once; picks the theme; `-theme` flag | yes |

`internal/uikit` must not import `internal/ui` or any feature package; features import uikit.

Import direction (must hold; the compiler enforces it once written):
`uikit → uikit/layout → uikit/style → theme`; `render → uikit/layout` (skins only);
`uikit/style` and `uikit/layout` never import `uikit`, `render`, `sdl`, `ttf` or `ui`.

The binding types (`Value`, `Field`, `RowSource`, `Action` and the value bindings) never
mention `sdl` types or `*Ctx`, so features describe their state and actions without the
renderer (a different host, Qt for one, could publish the same registry). `GoElement` is
the one interface tied to the renderer.

### 3.2 Pipeline and threads

| Step | Runs | Thread |
|---|---|---|
| Load | theme apply, reload | theme worker (one goroutine, one `AsyncResult`) |
| Parse | theme apply | theme worker |
| Expand templates, resolve binding names, compile selectors and `if=` | theme apply | theme worker (the binding registry is read-only by then) |
| Style | state or binding change | game thread |
| Layout | window size, list length, text or style change | game thread |
| Paint | every frame | game thread (render thread rules of CLAUDE.md rule 1) |
| Input | every event | game thread, through phase U5's layer stack |

The worker hands the game thread one immutable value (`*theme.Package` plus the compiled
screen templates). Nothing the worker built is changed afterwards; the game thread builds its
own instance state from it.

### 3.3 Core types (sketches)

`internal/theme`:

```go
// Pos is where a node, attribute, rule or declaration came from.
type Pos struct {
	File string
	Line int
	Col  int
}

// Problem is one load error or report entry.
type Problem struct {
	Pos  Pos
	Msg  string
	Kind ProblemKind // error refuses the theme; notice only goes to the report
}

type Node struct {
	Tag   string // "" for a text node
	Text  string
	Attrs []Attr
	Kids  []*Node
	Pos   Pos
}

type Attr struct {
	Name, Value string
	Pos         Pos
}

func ReadMarkup(file string, src []byte) (*Node, []Problem)
func ReadCSS(file string, src []byte) (*Sheet, []Problem) // not ParseStylesheet: that name is the QSS palette reader, deleted in phase 4

type Sheet struct {
	Rules     []Rule
	FontFaces []FontFace
	Keyframes []Keyframes
	Media     []MediaBlock // each with its own Rules
}

type Rule struct {
	Selectors []Selector // parsed; matching lives in uikit/style
	Decls     []Decl
	Pos       Pos
}

type Decl struct {
	Prop  string
	Value []Token // raw tokens; uikit/style turns them into typed values after var()
	Pos   Pos
}

// Package is one loaded theme, read on the worker; never changed after load.
type Package struct {
	Name     string
	Info     Info // layout.html <head>; not Meta, which the old sidecar reader still declares until phase 4
	Layout   *Node
	Sheets   []*Sheet          // in <link> order
	Modules  map[string]*Node  // by relative path
	Files    map[string][]byte // images and fonts by relative path, capped by maxThemeBytes
	Problems []Problem
}

func LoadPackage(dir string) (*Package, error) // safepath only; refuses v1 and AO2 folders
```

`internal/uikit/style`:

```go
type Length struct {
	Value float32
	Unit  Unit // Px, Percent, Em, Rem, Vw, Vh, Cqw, Cqh, Fr, Auto
}

type Color struct{ R, G, B, A uint8 }

// State bits a node can be in; selectors with pseudo-classes test them.
type State uint16

const (
	StateHover State = 1 << iota
	StateActive
	StateFocus
	StateChecked
	StateDisabled
	StateOpen
)

// Computed is one node's resolved style; a flat struct, no maps.
type Computed struct {
	Display              Display
	Position             Position
	Width, Height        Length
	MinW, MinH, MaxW, MaxH Length
	Margin, Padding, Border [4]Length
	BorderColor          Color
	Radius               float32
	Background           Background
	BorderImage          NineSlice
	Opacity              float32
	Color                Color
	Font                 FontKey
	Flex                 FlexStyle
	Grid                 GridStyle
	Inset                [4]Length
	ZIndex               int32
	Overflow             Overflow
	Transitions          TransitionList // index range into a shared table
	// …each field the subset supports; nothing else
}

// Sheet is the compiled form of every rule that can apply in one screen.
type Sheet struct{ /* rules sorted by specificity then order, selectors compiled right to left */ }

func Compile(sheets []*theme.Sheet, scope Scopes) (*Sheet, []theme.Problem)

// Candidates lists the rules whose static parts match a node; computed once at load.
func (s *Sheet) Candidates(n NodeInfo, dst []RuleID) []RuleID

// Resolve runs the cascade for one node in one state.
func (s *Sheet) Resolve(cands []RuleID, n NodeInfo, st State, parent *Computed, vars *Vars, out *Computed)
```

`internal/uikit/layout`:

```go
type Rect struct{ X, Y, W, H float32 } // logical units

// TextMeasurer is the font pipeline layout is handed (implemented in uikit on SDL_ttf).
type TextMeasurer interface {
	Measure(font style.FontKey, text string, wrapW float32) (w, h float32)
	MinContent(font style.FontKey, text string) float32 // widest word
	LineHeight(font style.FontKey) float32
}

type Box struct {
	Style *style.Computed
	Text  string // paragraph content; "" for containers
	Kids  []int32 // indices into the tree's Boxes
	Rows  RowSource // non-nil for a repeat container
	Out   Rect      // result
}

type Tree struct {
	Boxes []Box
}

// Layout lays the whole tree out in the viewport; repeat containers lay out only visible rows.
func Layout(t *Tree, viewport Rect, m TextMeasurer, sc Scroll)
```

`internal/uikit` bindings:

```go
type Field int32

type Value struct { // small tagged value; no interface boxing on the frame path
	Kind ValueKind
	Text string
	Int  int64
	Bool bool
}

// RowSource is a Go list a <repeat> walks; game thread only.
type RowSource interface {
	Len() int
	Version() uint64 // changes whenever rows change; layout reruns only then
	Value(row int, f Field) Value
}

type Binding struct{ /* name, kind, getter, setter, list, action */ }

func TextValue(name string, p *string) Binding
func BoolValue(name string, p *bool) Binding
func IntValue(name string, p *int) Binding
func TextFunc(name string, get func() string) Binding
func List(name string, src RowSource, fields ...string) Binding
func Action(name string, fn func(args []Value), params int) Binding
func Element(spec GoElementSpec) Binding

// Per-tab state binds through getters reading the courtroom being drawn; pointers only for app-wide state.
// Bindings is built once by cmd/asyncao and never changed afterwards.
func NewBindings(lists ...[]Binding) (*Bindings, error) // duplicate names are an error
```

Example feature (character select):

```go
// internal/ui (charselect). Game thread only.
type roster struct{ cs *CharSelect }

const (
	fieldID uikit.Field = iota
	fieldName
	fieldIcon
	fieldTaken
	fieldPassworded
)

func (r roster) Len() int        { return len(r.cs.visible) }
func (r roster) Version() uint64 { return r.cs.listVersion }

func (r roster) Value(row int, f uikit.Field) uikit.Value {
	c := &r.cs.chars[r.cs.visible[row]]
	switch f {
	case fieldName:
		return uikit.Text(c.Name)
	case fieldIcon:
		return uikit.Asset(c.IconURL) // AssetType: CharIcon
	case fieldTaken:
		return uikit.Bool(c.Taken)
	case fieldPassworded:
		return uikit.Bool(c.Passworded)
	}
	return uikit.Int(int64(c.ID))
}

func (cs *CharSelect) Bindings() []uikit.Binding {
	return []uikit.Binding{
		uikit.List("charselect.characters", roster{cs}, "id", "name", "icon", "taken", "passworded"),
		uikit.TextValue("charselect.filter", &cs.filter),
		uikit.BoolValue("charselect.hide_taken", &cs.hideTaken),
		uikit.Action("charselect.pick", cs.pick, 1),
		uikit.Action("charselect.spectate", cs.spectate, 0),
	}
}
```

The field order in `uikit.List(...)` must match the `Field` constants; `NewBindings` checks
the count, and a test per feature checks each field name returns its own value.

Go-drawn elements (definition and rules in Part 2.11):

```go
// GoElement draws and handles the inside of an element the theme placed and styled.
type GoElement interface {
	// Measure returns the intrinsic size, or 0, 0 to take the size the layout gives.
	Measure(attrs ElementAttrs, avail layout.Rect) (w, h float32)
	// Draw draws inside r (device pixels); called every frame the element is visible.
	Draw(c *Ctx, r sdl.FRect, attrs ElementAttrs)
	// Input receives only the events routed to r (pointer inside it, presses, scrolling, keys while focused),
	// never the whole Ctx, so it cannot read past the layers; it returns true when it consumed one.
	Input(in *ElementInput, r sdl.FRect, attrs ElementAttrs) bool
	// NextDue reports when it next needs a frame without input (animation), false when idle.
	NextDue(now time.Time) (time.Time, bool)
}

// ElementAttrs is resolved at load; Props holds the declared custom properties' computed values.
type ElementAttrs struct {
	Values []Value // the element's attributes, in the order the element declares them
	Props  []style.Value
}

// GoElementSpec declares one Go-drawn element: its tag, attributes, custom properties and events.
type GoElementSpec struct {
	Tag    string
	Attrs  []AttrSpec // name, kind, required, allowed values
	Props  []PropSpec // name, kind, default
	Events []string   // event names the theme may bind with on-<event>
	New    func() GoElement
}
```

A feature registers specs with its bindings (`uikit.Element(spec)`); an unknown tag, attribute,
property or event is a load error like any other.

### 3.4 Draw list

```go
type DrawKind uint8

const (
	DrawFill DrawKind = iota
	DrawRoundFill
	DrawBorder
	DrawImage
	DrawNineSlice
	DrawTiled
	DrawText
	DrawWidget
	DrawPushClip
	DrawPopClip
	DrawPushOpacity
	DrawPopOpacity
	DrawPushTransform // translate and scale of one element, about its box centre
	DrawPopTransform
)

// DrawOp is one paint step; a flat value, so the list is one slice reused between builds.
type DrawOp struct {
	Kind  DrawKind
	Node  int32        // the node, for animated values and hit-testing
	Rect  layout.Rect  // logical
	Color style.Color
	Radius float32
	Image int32        // index into the screen's image table
	Slice style.Insets
	Text  int32        // index into the screen's text cache
}
```

The list is rebuilt after style or layout changes, into the same slice (`ops = ops[:0]`). Each
frame walks it, applying animated values from a per-node table indexed by `Node`. Device pixels
come from logical units × (display scale × UI scale), rounding edges, not sizes:
`x0 = round(x*s)`, `x1 = round((x+w)*s)`, so neighbours never leave gaps.

An element with `translate`, `scale` or `transform` (set or animated) pushes a transform around
itself and its children; transforms nest. The 2D functions include translate, scale, rotate,
skew and matrix, with a configurable `transform-origin` (2.7). A negative scale flips image
draws; text keeps its computed-font raster and is transformed at paint time. Hit-testing maps
the pointer through the inverse of the transforms above a node.

### 3.5 Caps (rule 4)

Starting values; each a named constant in the package that enforces it.

| Constant | Value | Where |
|---|---|---|
| `maxThemeFiles` | 1024 | theme |
| `maxThemeFileBytes` (one markup or CSS file) | 1 MiB | theme |
| `maxThemeBytes` (all images and fonts) | 64 MiB | theme |
| `maxNodes` (per screen after expansion) | 20 000 | uikit |
| `maxTemplateDepth` | 16 | uikit |
| `maxRules` | 8192 | theme (the CSS reader bounds parsing; style relies on it) |
| `maxSelectorParts` | 32 | theme (the CSS reader bounds parsing; style relies on it) |
| `maxSelectorNesting` | 32 | theme |
| `maxSelectorWalk` (one `:has()` argument) | 20 000 | uikit/style |
| `maxBackgroundLayers` | 16 (notice) | uikit/style |
| `maxGradientStops` | 32 (notice) | uikit/style |
| `maxBoxShadows` | 64 (notice) | uikit/style |
| `maxAnimationFrames` | 64 (notice; excess frames dropped) | uikit/style |
| `maxProblems` (reported per load) | 200 | theme |
| `maxRepeatRowsLaidOut` | 512 | layout |
| `visibleRowMargin` (rows laid out beyond the view) | 2 | layout |
| `maxRunningAnimations` | 256 (V2 planned; not present in the current engine) | uikit |
| `maxUserCSSBytes` | 64 KiB | uikit |
| `maxSkinNodes` | 256 | theme |
| `maxSkinBytes` | 16 MiB | theme |
| `maxSkinsCached` | 32 | render |
| `maxExprOps` (`if=` program length) | 64 | uikit |
| `maxMarkupDepth` (element nesting in one file) | 64 | theme |
| `maxEffectParts` (elements in one `effect.html`) | 64 | theme |
| `maxConfigEntries` (effects listed in one config) | 256 | theme |
| `maxRunningEffects` (per viewport) | 8 | render |

---

## Part 4 — Phases

### Phase 0 — Format spec, plan amendment, dependency note, acceptance cases

**Goal.** Every later phase has a written format to build and failing acceptance cases to
make pass.

**Needs.** Nothing.

**Work.**
1. Rewrite `docs/THEME-FORMAT.md` as version 2 from Part 2. Keep it a format reference, not a
   design story. Mark the open assumptions (Part 1) as **proposed**.
2. Amend `docs/RESTRUCTURING_PLAN.md`:
   - Step 3b's open item: replace "render.StageView.Draw moving full chatbox skin/showname/egg
     drawing out of ui" with a pointer to this file's phase V1.
   - Steps 4 and 5 in Status: replace their text with "moved to `docs/UI_MARKUP_PLAN.md`
     (phases U and 1; redraw-only-what-changed is phase 6)". Keep Part 3's "uikit — input
     model", "uikit — scaling, layout and text", "uikit export surface" and "AsyncResult[T]"
     sections where they are, with a line saying this plan implements them; delete their
     line "AO themes keep their absolute element rectangles …" (AO2 themes are refused).
   - Part 4's sequence items 4 and 5: the same pointer.
   - Part 4 step 7 already puts the theme runtime in uikit; add a pointer here.
3. `docs/ARCHITECTURE.md`: justify `golang.org/x/net` (the HTML tokenizer only; maintained by
   the Go team; already common in Go programs; writing an HTML tokenizer with entity handling
   ourselves is more code to fuzz). Do not add the module yet; phase 1a adds it with its first
   caller (rule 14).
4. Acceptance cases as **data** (they compile in any state; the test runners come with each
   phase). Write them under `internal/theme/testdata/accept/`,
   `internal/uikit/style/testdata/accept/`, `internal/uikit/layout/testdata/accept/`, one file
   per case, in this layout:

   ```
   -- case --
   name: grid areas reflow below 560px
   window: 540x700
   scale: 1
   -- layout.html --
   …
   -- style.css --
   …
   -- want --
   screen[name=courtroom]          0,0     540x700
   module.viewport                 6,6     528x396
   module.controls                 6,408   528x120
   module.side                     6,534   528x160
   ```

   The reader for this layout is about twenty lines in the test file; do not add a dependency
   for it. Cover at least: strict HTML (unclosed tags, `/>` on non-void tags, mis-nested end
   tags as errors; unquoted attributes, entities); unknown tag, property and binding errors with file and line;
   cascade order and specificity; `var()` with fallback and with user.css overriding; scoped
   template styles; flex grow/shrink/wrap; grid with areas, `fr`, `minmax`, `clamp`,
   `repeat(auto-fill, minmax())`; `@media`; absolute inset; text wrap and ellipsis; the
   three multi-piece chatboxes from 2.8; the old-skin conversion from phase V2; `user.css`
   with one bad line.
5. Ask the maintainer the remaining assumptions. Record
   answers with dates in Part 1.

**Done when.** The three docs are changed; the cases exist; `go test ./...` is unchanged
(cases are data); the maintainer has answered the assumptions.

**Notes from building (2026-12-19).**
- The version 1 spec is a test input (`internal/theme/formatdoc_test.go`, `metatext_test.go`,
  `internal/ui/themefontbind_test.go`) and version 1 themes load until phase 4, so it moved to
  `docs/THEME-FORMAT-v1.md`; version 2 is `docs/THEME-FORMAT.md`. Phase 4 deletes the v1 file with
  the sidecar reader and its tests.
- A fourth case folder, `internal/uikit/testdata/accept/`, holds template, binding and action
  cases (they belong to the bind pass, not to the readers or the cascade). Each folder's
  `README.md` says what its `want` lines mean; the layout cases use a test text measurer defined
  there.
- `golang.org/x/net/html` (checked in a scratch module, v0.65.0): an unquoted value directly
  before `/>` keeps the slash (`src=a.html/` gives `a.html/` and an open tag), and
  `<textarea/>`, `<style/>` and `<title/>` swallow the rest of the file as raw text. Both are
  HTML's own behaviour, and invalid HTML is not repaired (maintainer, 2026-12-19), so the reader
  is strict HTML (Part 1): the slash stays in the value (`markup-unquoted-value-before-slash`),
  and `/>` on a non-void tag, `<textarea/>` included, is a load error with file and line
  (`markup-self-closing-non-void`, `markup-raw-text-self-closing`).
- `html`, `head` and `body` were missing from 2.3's element list; added.

**Stop and ask when.** A case cannot be written without inventing behaviour that Part 2 does
not state.

**Traps.** Do not write Go code in this phase. Do not add `x/net` to `go.mod` yet.

---

### Phase V1 — Viewport rework part 1: one chatbox drawer

**Goal.** The chatbox is drawn in one place, `render.Viewport.Render`, for every caller that
draws a viewport today: the live view, pinned and preview views, replay, GIF export, comic
export (`comicexport.go:97`), the scene maker (`scenemaker.go:361`), viewport zoom
(`vpzoom.go:51`, `:60`) and the effects picker preview (`effectspicker.go:588`, through
`DrawOverlayChat`). Filled from today's skin data. Needs neither
uikit nor markup.

**Needs.** Nothing beyond the current tree. This closes RESTRUCTURING_PLAN step 3b's open
item.

**Today.** `render.Viewport` draws the scene. `internal/ui` draws the chatbox three times:
`drawChatOverlay` (`internal/ui/screenschat.go:26`), `drawThemedChatBox`
(`internal/ui/theme_layout.go:1045`) and `drawGifChatbox` (`internal/ui/gifexport.go:964`),
plus the easter-egg rings around it (`internal/ui/eggs*.go`). The showname placement bug
(name sits low and clips, drifts on resize) lives in this duplication.

**Work.**
1. Before changing code, add a benchmark for today's chatbox frame
   (`BenchmarkViewportChatbox` in `internal/ui`, the live view with a skinned message) and record
   its numbers in the commit message. `BenchmarkRenderFrame` must stay at 0 allocations.
2. Fold `render.StageView` into `render.Viewport`: one type owns the scene and the chatbox
   text caches. Every viewport is already built through `NewStageView`
   (`internal/ui/pane.go:99`, `cmd/asyncao/main.go:257`); `WrapStageView` has no production
   caller. Delete `StageView`, `NewStageView` and `WrapStageView`; callers use `NewViewport`.
   This is a mechanical move commit of its own, before any behaviour change.
3. Add to `internal/render`:

   ```go
   // ChatboxBox is one laid-out part of the chatbox, in the renderer's units, in z order.
   type ChatboxBox struct {
   	Kind   ChatboxPart // Image, NineSlice, Fill, Showname, Message, Arrow, CharIcon, Evidence
   	Rect   sdl.FRect
   	Image  string // TextureStore key (full URL or theme:// key)
   	Slice  Insets
   	Color  sdl.Color
   	Opacity float32
   	Font   FontRef // for text parts
   	Align  TextAlign
   }

   // ChatboxBoxes is the whole chatbox for one viewport size; rebuilt only when skin, size or state changes.
   type ChatboxBoxes struct {
   	Boxes []ChatboxBox
   	key   chatboxKey
   }

   // Render draws scene layers, the effect layers between them, chatbox boxes, text, arrow,
   // then shout bubble and speedlines.
   func (v *Viewport) Render(ren *sdl.Renderer, sc *scene.Scene, cb *ChatboxBoxes, vp sdl.Rect)
   ```

   The existing `Render(ren, sc, vp)` (`viewport.go:780`) and `DrawOverlayChat` (`:990`) become
   this one method; every caller passes its own renderer, as GIF export already does on
   `c.Ren`. No `Target` interface: it would have one implementation (rule 12). Until U7 the
   renderer is scaled by the UI scale, so `ChatboxBox.Rect` is in the renderer's units then
   (code that needs device pixels brackets `SetScale(1, 1)` as `copycache.go:219` does).
4. A function in `internal/ui` (it moves to the skin reader in V2) turns today's skin data
   (the classic layout's rectangles, the themed chatbox element, the misc skin image and
   colours) into `ChatboxBoxes`. One function, used by every caller above.
5. Move showname and message text placement into `Render`: centre the showname in its box
   using the face's ascent and descent, not the line height (that is the drift).
6. Move the easter-egg rings to draw from `Render`'s chatbox rectangle, or into a
   `Viewport` overlay call made by the same function. One place.
7. Delete `drawChatOverlay`, `drawThemedChatBox`, `drawGifChatbox` and everything only they
   used. GIF export draws the skin like the live view (Part 1, "GIF export chatbox"). Run `tools/unusedapi`.

**Tests** (in `internal/render`, behavioural, SDL dummy driver):
- `TestViewportRenderSameForLiveAndExport`: the same scene and boxes drawn to the live target and
  to an export target produce the same pixels (compare a hash of the read-back texture).
- `TestChatboxShownameCentred`: for three fonts with different ascent/descent, the showname
  glyph box is vertically centred within ±1 device pixel at 100%, 150% and 200% scale.
- `TestChatboxBoxesRebuildOnlyOnChange`: drawing the same state twice does not rebuild.
- `TestViewportRenderAllocs`: `testing.AllocsPerRun` of `Render` on a steady state is 0.
- In `internal/ui`: a test that a GIF export frame and the live frame call the same drawer
  (by output, as above; never by scanning source, rule 11).

**Done when.** No chatbox drawing is left in `internal/ui`; the tests above pass;
`BenchmarkRenderFrame` is at 0 allocations; `BenchmarkViewportChatbox` is not slower than the
recorded baseline beyond run-to-run noise (report both in the commit message); `go test -race
./...`, lint and `tools/unusedapi` pass.

**Notes from building (2026-12-19).**
- The chatbox draws in its own call, `Viewport.DrawChatbox(ren, scene, boxes, vp)`, not inside
  `Render`: the stage frame, the easter-egg petals, the record button and the zoom clip draw
  between the scene and the chatbox, and folding them into one call would change that order.
  `DrawChatbox` also draws the chat-layer effect overlay; `DrawOverlayChat` is gone.
- `ChatboxBox` carries the skin as a texture, not a store key: the theme's animated frames and
  its reload-on-eviction stay where they are (`themeFrame`, `themePage`).
- The showname is a raster the viewport owns (`render.LabelRaster` over the same label the old
  code drew), so its pixels are unchanged. Boxes are rebuilt every frame into a reused slice;
  building them is cheap and allocates nothing, so there is no change key.
- Step 5: the showname is centred by its glyph box (ascent to descent), as the maintainer chose
  on 2026-12-19, and the choice is one constant, `chatboxNameVAlign` in `internal/ui/chatbox.go`:
  `render.VAlignTop` gives AO2's placement back (`courtroom.cpp:93` sets `Qt::AlignLeft` only, so
  a non-outlined name sits at its rect's top). The classic name row is the strip above the
  message, inset 4 px above and below, so top alignment there is exactly the old position.
- The easter-egg rings draw after the chatbox, from `drawChatbox`, the one function that builds
  the boxes (step 6's second option).
- Behaviour the old drawers disagreed on, now one rule: reduce motion for text is
  `ReduceMotion` or `DisableEffects` everywhere (the themed chatbox read only the first); the
  flat panel takes the user's opacity everywhere (the themed one was fixed at 215); a raster
  SDL refuses falls back to the per-glyph painter (the plain-label fallback was in `ui`).
- GIF export now lays out like the live view (skin, box size, bold name, chat-layer overlay)
  and keeps its text on the job's own viewport; only its font still shrinks to fit the frame.
  Live frames (classic, classic with a character skin, themed) are pixel-identical to before.

**Stop and ask when.** GIF export needs a drawing difference from the live view that cannot
be expressed as boxes (for example a different text renderer); the old three drawers disagree
on a behaviour and it is unclear which one is right (AO2-Client wins; cite the line).

**Traps.**
- Export targets draw at their own size; compute boxes for the target's size, not the
  window's.
- The typewriter reveal stays where it is (`render.AnimatedText`); only placement moves.
- Theme chatbox text colours apply only while the theme's own skin drew (CLAUDE.md). Keep that.
- Do not change `render.Viewport`'s scene compositing.

---

### Phase U — `internal/uikit`: the kit, the input model, the layer stack

**Goal.** The immediate-mode kit leaves `internal/ui` as its own package with a small exported
API, fixes the input bugs the plan lists, and gives every later phase one place to build on.
This was RESTRUCTURING_PLAN step 4 plus the logical-unit part of step 5; its requirements in
that file's Part 3 ("uikit — input model", "uikit export surface", "AsyncResult[T]") are the
specification.

**Needs.** Nothing from this plan except phase 0. V1 may run alongside.

**Today (measured 2026-12-17).** 16 files in `internal/ui` carry `Ctx` methods (`ui.go` 99,
`uiwidgets.go` 58, `uiwindow.go` 11, `emojilabel.go` 9, `shapes.go` 7, `textarea.go` 6,
`overlayfence.go` 6, `markdown.go` 6, `shapemask.go` 5, `fieldhistory.go` 5, and six files with
one or two). 158 test literals build `&App{…}`. Four hand-kept lists decide drawing and hit
order: `drawFloatingPanels`, `boxFencesPointer`, `closeTopOverlay`, `drawTabContent`. 283
lines assign the toast fields `warnLine`/`warnAt` by hand. `SetScale` and
`beginRenderScaleOverride` scale the renderer.

Each sub-step is one or more commits. A move lands in its final shape in the same step: files
grouped by the type that owns them, names fixed, misplaced code put where it belongs. There are no
"regroup later" commits, and a smaller or easier-to-review diff is never a reason to keep the old
shape (decided 2026-12-19).

#### U1. Kit files lose their `App` methods; `newTestApp`

Work:
- Sort the 16 files: kit (drawing and widgets with no feature knowledge) or feature (for
  example `serverlisttext.go`, `serverhelp.go`, `logselect_wire.go`, `themerowpitch.go` are
  feature code that happens to hang off `Ctx`: their methods move to their feature as plain
  functions taking `*Ctx`). Write the sorted list into this file under U1 before moving anything.
- A kit file may not reference `App`, `sessionState`, `Deps` or a feature type. Where it does,
  pass the value in (constructor or argument), never a back-pointer.
- One `newTestApp(t, opts…)` helper replaces the 158 `&App{…}` literals, so later moves do not
  touch every test. It grows out of the existing `testTabApp` (`tabs_test.go:23`), which it
  replaces: one helper, not two.

Sorted (2026-12-19):
- Kit, moving whole: `ui.go`, `uiwidgets.go`, `uiwindow.go` (now with `notePointerWindow`, from
  `toolwindow.go`), `shapes.go` (now with `drawCheck` and `drawCrossMark`, from `serverhelp.go`),
  `textarea.go`, `overlayfence.go`, `markdown.go`, `fieldhistory.go`, `labelellipsis.go`.
- Kit after a split: `emojilabel.go` and `shapemask.go`. Their `App` methods first moved out to
  `labelfaces.go` and `shapemaskcache.go`; in U2 both came back as kit code (`Ctx` label methods,
  `ShapeCache`) and those two files are gone.
- Feature, now plain functions taking `*Ctx`: `cutText` and `foundSpan` (`serverlisttext.go`),
  `logRowSplit` (`logselect_wire.go`). `ThemeFaceRowPitch` went back to the kit in U2: it reads
  only kit state.
- Test helper: `newTestApp(t, bareTestApp|fullTestApp, fields)` replaced `withSession` and
  `testTabApp`.

Tests: the existing suite, unchanged in behaviour.

Done when: the kit files compile with no reference to `App` or feature types (the move in U2
proves it); the race suite passes.

#### U2. Exported API and the move

Work:
- Give `Ctx` the API from RESTRUCTURING_PLAN Part 3 "uikit export surface": accessors and
  explicit consume methods (`Mouse()`, `Clicked()`, `Wheel()`/`TakeWheel()`,
  `Key()`/`TakeKey()`, `Esc()`/`TakeEsc()`, `Mods()`, `Focused()`/`Blur()`/`FocusNext()`,
  `SuspendModal() ModalToken` + `RestoreModal(t)`, `PushClip`/`PopClip`,
  `PushPanelFont`/`PopPanelFont`, `FontRole`, `Layer`) instead of ~40 exported fields.
  There is no `Hotkey()` accessor: key bindings are the app's key settings (Part 1).
- `git mv` the kit files to `internal/uikit`. Update CLAUDE.md rule 1 (packages that may
  import the SDL binding) and the package map in the same commit.
- Rename jargon in the files you touch (rule 13): "fence" and "latch" become "input blocking"
  or "overlay" wording (RESTRUCTURING_PLAN Part 2c).
- Convert or delete the legacy source-scan tests that break (`srcgate_test.go`, the
  `allocgate_test.go` list, `zerowidthlanes_test.go`) before the commit that breaks them
  (CLAUDE.md rule 11).

Tests: kit tests move with the kit and drive input only through `HandleEvent`/`BeginFrame`
with synthetic SDL events.

Done when: `internal/uikit` builds without importing `internal/ui`; `tools/unusedapi` has no
new baseline entries; checks pass.

Stop and ask when: a kit function needs a feature's state and cannot take it as an argument.

Notes from building (2026-12-19). Split in three: App data off `Ctx`, input accessors, then the
move.
- App data off `Ctx`: the chrome shape arrives as one `ShapeMasks` value; the music marquee is
  the App's; font state is behind `FontGen`, `BigFont`, `TextDevPct`, `DeviceScale`,
  `ShareFontsFrom`, `TakeFontRequests`; texture draws go through `DrawTexture`,
  `DrawTexturePart`, `DrawTextureRotated`; window state through `Window`, `SetWindowID`,
  `SetOrigin`.
- Input accessors: App code reaches no `Ctx` field except `Ren`. The plan's single `Mods()` became
  `Ctrl()`, `Shift()`, `Alt()`, since every caller asks about one modifier. `Hotkey()`/`TakeHotkey()`
  exist for now, because chord handling still lives in App code; they go when key bindings become
  the app's key settings. Suspending input for a view-only pass is `SuspendInput`/`ResumeInput`.
- Bugs found and fixed on the way, each with a test: all text areas shared one scroll offset;
  Esc closing a dropdown never released the pointer.
- Reductions before the move: the shape-mask cache is the kit's `ShapeCache`; icon shapes are
  one `Icon` type; label, markdown and message-raster building is the kit's (`MarkdownBlock`
  with `ParseMarkdown`, `MarkdownHeight` and `DrawMarkdown`; `RasterizeText`; `FontResolver`;
  `DrawnTextWidth`); every texture draw goes through `DrawTexture*`, with `DrawTextureMirrored`
  added; `PushClip` returns one `ClipToken`; text functions take `bold` instead of having a
  `Weight` twin.
- The move: `internal/ui` tests reach the kit only through its exported API, with input
  arriving as SDL events through `HandleEvent`; kit tests moved with the kit. Fonts the app
  bundles (Twemoji, OpenDyslexic) stay in `internal/ui/fonts`, and kit tests read them from
  there. The resize grip the panels share became the kit's `ResizeGrip`. Bug found on the
  way: Esc never cancelled a hotkey capture, since the kit reports Esc apart from other keys.

#### U3. Press and release with capture; act-on-press

Work (fixes #86, #113 first, then #87):
- A click is press and release on the same widget. The widget under the press owns the
  pointer until release; dragging a scrollbar and releasing over a button does nothing.
- Act-on-press as a per-widget opt-in (emote buttons, #87).

```go
// Widget identity for capture: stable across frames, no allocation.
type WidgetID uint64

func (c *Ctx) Pressable(id WidgetID, r Rect, opts PressOpts) PressResult // Hover, Pressed, Clicked
```

Tests: `TestClickNeedsPressAndReleaseOnSameWidget`; `TestCaptureKeepsPointerUntilRelease`;
`TestActOnPressFiresOnPress`.

Issue review (2026-12-19): #86 and #113 are the same-widget press/release tests; #87 is the act-on-press test;
#105 keeps a window drag's original press offset through capture. #103 and #60/#100 belong to U4 scroll routing.
#34 and #32 are already closed and need no U3 change.

#### U4. Scroll routing

Work: scrolling goes to the topmost hovered scrollable or adjustable
widget and is consumed there; it never falls through.

Tests: `TestWheelGoesToTopmostScrollable`; `TestWheelDoesNotFallThroughModal`.

Notes from building (2026-12-19), part 1. Scrolling follows the press model from U3: the first
widget asked that is hovered gets it, and overlays block what lies beneath. `WheelIn(r)` was
already that; about 30 call sites read `Wheel()` and claimed it with `TakeWheel()`/`ClearWheel()`,
some without checking whether an earlier widget had used it, so one tick could move two
things. Every call site now uses `WheelIn`; the kit's dropdown list and `Slider` share its
`takeWheel(hit)`; `Wheel`, `TakeWheel`, `WheelTaken` and `ClearWheel` are deleted. The update
modal reads its scrolling inside `SuspendModal` instead of with a raw hit test.

Part 2 (maintainer's decisions, 2026-12-19). Scrolling over any closed dropdown moves the
shown pick one option per scroll step at once, but the dropdown reports the change only after
scrolling has stopped for `dropdownWheelSettle` (400ms), so pos sends one `/pos`, a theme
applies once and a server setting sends one command per scroll (#60, #100). One pending and
one finished pick are kept; a pick whose dropdown misses a draw pass is dropped, so it never
applies on a later screen; `NextPickDue` wakes the loop to report it. Scrolling over the emote
grid selects the next or previous visible emote (as a click does) and turns whole pages only
when the selection leaves the page (#103). Tests: `TestDropdownWheel*`,
`TestNextPickDueTracksDropdownWheelSettle`, `TestWheelEmote*`,
`TestWheelEventOverEmoteGridSelectsWithoutOverflow`.

The input-model issue list (#86, #113, #87, #34, #32, #103, #60/#100, #105) is
RESTRUCTURING_PLAN's; before U3, read each issue, note in this file which sub-step fixes it,
and skip any already closed (#32 was in the v2.1.1 scope). Each fixed issue gets a test that
fails before the fix.

#### U5. Layer stack

Work: base screen < docked panels < floating panels < popovers < modals. Hit-testing walks
top-down and drawing bottom-up from the same list. Replaces `drawFloatingPanels`,
`boxFencesPointer`, `closeTopOverlay`, `drawTabContent` and the fence/overlay calls; delete
them in the same step.

```go
type Layer uint8

const (
	LayerBase Layer = iota
	LayerDocked
	LayerFloating
	LayerPopover
	LayerModal
)

// Layers holds this frame's open layers; rebuilt each frame into the same slice.
func (c *Ctx) PushLayer(l Layer, r Rect, id WidgetID)
func (c *Ctx) PopLayer()
func (c *Ctx) CloseTop() bool // one Escape step
```

Tests: `TestPointerBlockedBelowModal`; `TestEscapeClosesTopLayerOnly`;
`TestFloatingPanelDrawsAboveDocked`.

Decisions (maintainer, 2026-12-19), from a map of the current code:
- Hit-testing uses the layer rectangles drawn in the previous frame (as Dear ImGui does), so
  no layer publishes ahead of the screen beneath it. A layer opened this frame responds inside
  its own rectangle unless a higher layer drawn last frame covers the point. A press in
  progress stays with its widget (U3 capture).
- The layer list replaces every way of blocking the pointer: modal hold (`SetModal`,
  `SuspendModal`), overlay rectangles (`AddOverlay`, `PushOverlayOwner`), the floating-window
  fence (`boxFencesPointer`, `floatAtCursor`, `mouseOwner`), `HidePointer`, `BlockPointer`, and
  the dropdown's `OverOpenDropdown`.
- Escape closes the visually topmost layer that can close; the fixed list in
  `closeTopOverlay` is deleted. A layer can close when its owner asks for Escape while drawing
  it (`EscFor(id)`), so no flag is passed in. Key-bind captures still take Escape first,
  including the hotkey sheet's (missing from `capturingKey` today). Screen fallbacks (blur,
  back, quit) run only when no layer took Escape.
- The five dialogs that ignore Escape today (hide-sprite confirm, evidence discard, server
  evidence picker, missing-font warning, archive "include your files") cancel on Escape, with
  the safe answer.
- Docked panels never overlap the screen, so they stay part of the base layer; `LayerDocked`
  is not added. Each `Layer` value is added by the sub-step that first uses it (rule 14).
- Three commits, each deleting what it replaces:
  - U5a: the kit's layer list; dropdown lists and floating windows use it
    (`drawFloatingPanels`' fence parts, `boxFencesPointer`, the dropdown modal hold,
    `OverOpenDropdown`); torn tabs and docked tabs share one tab-content dispatcher
    (`drawTabContent` deleted).
  - U5b: dialogs and full-screen modals (`BlockPointer`, `SetModal`, `SuspendModal`).
  - U5c: menus, popovers and the remaining overlay rectangles; Escape by layer
    (`closeTopOverlay`, `TakeEsc` fallbacks, the per-panel Escape reads).

Layer order is base < floating < modal < popover, not the sketch's popover < modal: a
dropdown list or menu opened inside a dialog must stay above it, and nothing beneath a dialog
can open a popover.

Notes from building U5a (2026-12-19). `PushLayer`/`PopLayer` with `LayerFloating` and
`LayerPopover`; the list holds at most `layerCap` layers a pass, past which a layer blocks
nothing. Every window drawn through `drawFloat`, the pinned client and the sprite preview are
floating layers; their drag and resize start only on the top window (`floatHover`). An open
dropdown list is a popover layer, and a press outside it closes it without clicking what is
beneath (the modal hold did that before). The four always-on-top kinds (pieces, palette,
invite, hotkey sheet) still use the old fence: the courtroom pass hides the pointer when one
of them owns the mouse, and `floatHover` keeps a raw hit test for them; U5c deletes both.
Torn and docked tabs share `drawTabBody`. Tests: `TestFloatingPanelBlocksTheScreenBeneath`,
`TestPaletteKeepsTheCourtroomBeneathItDead`, `TestOpenDropdownOutsidePressDoesNotReachFloat`,
`TestLayer*`, `TestSiblingLayersPastCapDoNotAllocate`.

Notes from building U5b (2026-12-19). `LayerModal` covers the window for every dialog,
full-screen modal and layout editor; the menu bar pane, roster, music and SFX-browser menus
are popovers. A layer opened this pass also blocks what draws after it in the same pass.
Beneath a modal, raw pointer reads (`Mouse`, `MouseIn`, buttons, wheel) report no pointer
while a draw pass is open, as `BlockPointer` did inside `App.Frame`; between passes they are
real. `modalOn`, `SetModal`, `SuspendModal`, `BlockPointer` and the menu fences are deleted.
`appModalOpen` still lists the dialog flags (once now, it was twice), and `HidePointer`
remains for the hotkey sheet and the four always-on-top kinds: U5c. Tests:
`TestPointerBlockedBelowModal`, `TestMouseRealBetweenPasses`, `TestDropdownInsideModalIsClickable`,
`TestSecondModalWins`, `TestRosterMenuOutsidePressDoesNotClickThrough`.

Notes from building U5c (2026-12-19). The pieces, hotkey sheet and invite banner are
`LayerFloating`; the palette is `LayerModal` over the window and closes on an outside press
without clicking through. A layer owner calls `EscFor(id)` while drawing; the topmost layer
that called it in the last pass gets Escape, and `EscGoesToLayer` gates the per-screen
fallbacks in `App.Frame`. Key captures (hotkey sheet included, the old bug) take Escape
before any layer. The five button-only dialogs take their safe answer on Escape.
`RetireLayer(id)` stops a closed layer from blocking in the current and next pass; without
it a closed dropdown or menu blocked the frame after it closed. The overlay registry,
`HidePointer`/`RestorePointer`, `closeTopOverlay` and `hkSheetFencesPointer` are deleted.
Still there: the 17 dialog flags that publish `appModalLayerID` before the screens draw,
now inline at the top of `App.Frame` (U5d). Tests: `TestEscapeClosesTopLayerOnly`,
`TestEscapeTakesTheSafeDialogAnswer`, `TestEscapeCancelsHotkeyCaptureAndKeepsSheetOpen`,
`TestPiecesAndInviteLayersBlockTheWindowBeneath`, `TestWardrobeEscClosesOneLayerAtATime`.

#### U5d. Direct pointer reads and paint-order workarounds

Added after U5b's review (2026-12-19): after U5c the layer list should be the one place that
decides what is on top, but two things still go around it.

Work:
- About 36 sites read the pointer directly (`MouseIn`, `PointIn` on `Mouse()`); they bypass
  the layer list, so they still react under floating windows, menus and dropdown lists (under
  a modal they are blocked since U5b). Each becomes `Hovering`/`Pressable`, or a kit read that
  respects layers where an owner needs the raw position (a drag in progress keeps capture).
- `menuBarLatch`, `compactToolboxLatch` and `tabStripPaintLatch` exist because input had to
  be settled before the screen drew. With hit tests on last pass's layers they may be
  unnecessary: delete each one whose test still passes without it, and note why any must stay.
- Not in U5d: the dialog flag list at the top of `App.Frame`. U6b deletes it with retained
  layers (decided 2026-12-19, replacing the earlier move to phase 3).

Tests: one click-through test per converted family (a press on a floating window, menu or
open list over the site does not reach it); the latch tests keep passing or are replaced with
the behaviour they pinned.

Notes from building U5d (2026-12-19). Every pointer decision (hover, press, the start of a drag)
goes through `Hovering`/`Pressable`; `Ctx.MouseIn` is deleted. `Mouse()` stays for coordinates
only: a drag in progress, zoom anchors, menu and ghost placement, each after a layer-aware
start. The three latches stay, renamed `menuBarFrameState`, `compactToolboxFrameState` and
`tabStripPaintDecision`: each chooses which of two paint sites draws this frame when an editor
is armed or dismissed mid-frame, which previous-pass hit tests cannot decide. They go when the
menu bar, toolbox and tab strip become markup (one paint site each). Tests:
`TestMenuPaneClickDoesNotReachTabStrip`, `TestOpenDropdownDoesNotClickServerRow`,
`TestServerDragContinuesAcrossFloatingLayer`.

#### U6. Shared pieces

Cut into three commits (2026-12-19): U6a splits `Ctx` (below, last bullet), first, so the
rest lands in the parts; U6b the kit's behaviour (one draw pass, retained layers with close
options, focus scopes, one drag API, one per-frame decision record); U6c the app-wide pieces
(`AsyncResult[T]` everywhere, toast, navigation, key capture and key settings).

Decided for U6a (2026-12-19): every part is named at the call site, drawing included:
`c.Draw.Fill`, `c.Text.Label`, `c.Input.Hovering`, `c.Layers.Push`. `Ctx` only holds the parts,
the renderer (`Ren`) and `Destroy`; `NewCtx` builds the parts and hands each the parts it uses
(constructor injection; a pointer between two parts that need each other is set once in
`NewCtx` and commented as a cycle break). Parts: `Frame`, `Scale`, `Window`, `Fonts`, `Draw`,
`Text`, `Input`, `Layers`, `Focus`, `Tips`, `Fields` (text editing), `Dropdowns`, `Widgets`.
Call sites are rewritten by a type-checked tool from a method-to-part table (5,688 calls in
264 files), not by hand; names that repeat the part are shortened (`PushLayer` ->
`Layers.Push`, `BeginFrame` -> `Frame.Begin`, `WindowID` -> `Window.ID`, `Dropdown` ->
`Dropdowns.Show`).

Notes from building U6a (2026-12-19). `Ctx` holds `Ren`, the 13 parts and `Destroy`; `NewBareCtx`
wires the parts without loading fonts (tests use it; `NewCtx` calls it). Each part lives in its
own files (`draw.go`, `input.go`, `fields_textarea.go`, `text_markdown.go`, ...); `ui.go` and
`uiwidgets.go` are gone. Names that repeated their part were shortened (`Text.Width`,
`Fonts.Base`, `Focus.ID`, `Draw.Texture`, ...). Seven part pairs point at each other, each set once
in `NewBareCtx` and commented: Scale/Fonts, Scale/Text, Fonts/Text, Input/Window, Input/Layers,
Input/Dropdowns, Focus/Fields. Frame calls each part's begin/finish in the old reset order.

Work, each replacing its hand-written copies in one commit:
- `AsyncResult[T]` exactly as RESTRUCTURING_PLAN Part 3 specifies (one goroutine, recover to
  the crash log, wake on done, `Take` once, `Cancel` supersedes). Use it for the theme worker
  in phase 1f. Every one of the five result patterns it replaces is converted, kit and features
  alike, in U6c; none waits for step 7.
- Toast: one type; the 283 `warnLine`/`warnAt` assignments become calls.
- Navigation (`uikit.Navigation[S]`: current and one previous, same-screen no-op), key capture
  (`KeyCapture`), frame state (`FrameState`: frame clock and redraw flags). App keeps the
  once-per-frame transition observer. `Chord` reads a key plus Ctrl/Shift/Alt with saved names
  unchanged; `Keymap` maps action id to chord, ordered with first win and conflicts reported.
  App dispatches action ids through its gates, buttons and keys share ids, one key capture
  handles Escape before layers and cancels capture only, and contextual keys stay local.
  Quick-connect obeys `HotkeysEnabled`; `Hotkey()`/`TakeHotkey()` go.
- Frame state also takes the draw-pass lifetime: today three rules grew separately (layers
  opened this pass, raw pointer hiding only while a pass is open, dropdown scroll picks
  dropped when their dropdown misses a pass). One draw pass with one start and one end in the
  kit, and the three rules read it.
- `Ctx` (about 190 fields, `ui.go` 2,666 lines after U5b) is split into the parts that own
  their behaviour: input and press, layers, dropdowns, tooltips, text editing, focus. Each
  part is a field of `Ctx` with its own methods; no forwarding methods (rule 12). Do it before
  phase 1 adds the markup kit's state.
- Retained layers (Qt's `Popup.open()`/`close()`/`closePolicy`, decided 2026-12-19): a layer
  exists from `Layers.Open(id, kind, closeOptions)` until `Layers.Close(id)` or a close option
  fires (Escape, outside press); drawing only updates its rect. A surface opened between frames
  (a network event) blocks from its first frame. The kit closes on a close option and reports
  it once. `Push`/`Pop` per pass, `RetireLayer`, the `EscFor` call sites, the pre-published floats
  and the 17-flag dialog list in `App.Frame` go. Markup: `<dialog close="escape outside">`.
  Design (2026-12-19): `Layers.Open(id, kind, CloseOpts)`, `Close(id)`, `IsOpen(id)`,
  `TakeClosed(id) (CloseReason, bool)` (once, after the kit closed it by an option, so the owner
  runs its cancel or safe answer), `Raise(id)` (a floating window pressed comes to the front).
  While drawing, `Begin(id, r) bool` / `End()` scope widgets to an open layer and update its
  rect; `Begin` on a layer that is not open returns false. Order: kind, then open order, then
  `Raise`. A modal covers the window, so it blocks from the moment it opens (its hit rect is the
  window joined with the rect it last drew, so a panel larger than a small window stays usable); a floating window
  keeps its last rect while closed (capped table), so reopening blocks at once too.
  One owner for "open": the layer list. Dialogs, menus, the palette and dropdown lists delete
  their own open flags and ask `IsOpen`; data a dialog carries (the tab to close, the rename
  text) stays with its owner, set by the one function that opens the dialog and cleared when
  it closes. Floating windows: the layer list is the live state; the saved preference is
  written when one opens or closes and read once at startup to reopen them.
  Per-tab scopes (decided 2026-12-19): surfaces that belong to a courtroom tab (evidence panel,
  mod dashboard, CM panel, style box, FX picker, colour wheel, ...) open in that tab's scope
  (`OpenIn(scope, id, kind, opts)`, the scope made once per tab); app-wide surfaces open in the
  global scope (`Open`). `SetLive` names the scopes drawn this frame (the active tab, and the
  pinned tab in the split view); only global and live layers take part in hit tests, Escape,
  outside presses and focus. A background tab's layers stay open, so switching back shows them
  as before; `CloseScope` when a tab closes. Pop-out windows have their own `Ctx`, so their own
  layers. A value saying which or what (ban box kind, split mode) stays with its owner; only
  "is it shown" moves to the layer list.
  Notes from building U6b1 (2026-12-20): about 45 open flags deleted; every surface has one open
  and one close function; floating windows reopen from preferences once at startup
  (`restoreFloatLayers`); `SetWindowRect` gives modals their minimum rect; `HandleInput` applies
  Escape after key capture and outside presses before the screens. Left for U6b2: `floatZ`, a
  second copy of the floating windows' order.
  Split for building: U6b1 retained layers, close options and focus scopes; U6b2 the drag API,
  the per-frame decision record and the one draw pass.
- One drag API on `Input`: position and movement while an id holds capture. Every drag uses
  it; `Mouse()` stays only for placing things (menus, tooltips, zoom anchors).
- One per-frame decision record in `Frame`: a decision made during input and read again at
  paint is recorded once per frame. `menuBarFrameState`, `compactToolboxFrameState` and
  `tabStripPaintDecision` become uses of it and their types go.
- Focus scopes (Qt's `FocusScope`): a modal layer, and later a `<dialog>`, is a focus scope.
  Tab order follows draw order (document order in markup); focus stays inside an open modal
  and returns to the element focused before it opened when it closes.

Tests: `TestAsyncResultTakeOnce`; `TestAsyncResultCancelDropsLateResult`;
`TestAsyncResultPanicIsRecoveredAndReported`; `TestToastReplacesPrevious`;
`TestLayerClosesOnEscapeByOption`; `TestOutsidePressClosesWithoutClickThrough`;
`TestModalKeepsFocusAndReturnsIt`; `TestModalOpenedBetweenFramesBlocksFirstFrame`;
`TestDragContinuesUnderAnotherLayer`; `TestFrameDecisionReadOnceAtPaint`;
`TestNoOldAsyncPatternLeft` (behavioural: each converted feature's result arrives through `Take`).

#### U7. Logical units

Work (old step 5's first bullet; fixes #62, #76, #77, #90, #116, #53, #67, #97 as listed
there): all layout in logical units; uikit converts to device pixels at draw time with
`SDL_GetWindowDisplayScale` × the user's UI scale. Glyphs and nine-slice edges are rasterised
at device size. The renderer is never scaled: delete `SetScale` and
`beginRenderScaleOverride` everywhere, including export, offscreen and partial paths. A
display-scale change re-rasterises fonts.

Decided 2026-12-20: display scale is always applied per window, with Auto adding window fit on
top (D1); geometry scale is float32 and raster caches key by actual font size (D2). SDL window
coordinates are used, pointer coordinates are divided by user scale only, display scale is
applied at paint and each window is queried (D3). Draw and raster caches receive an explicit
target scale and each window has its own `Ctx` (D4); render APIs take scale and share one
projection helper (D5). U7 uses int32 logical rects, moving to float32 with the phase-1 draw
list (D6). Query scale on `DISPLAY_CHANGED` or pixel-size change, and on `MOVED` only after the
display index changes (D7). U7's pre-2.3 internal split is J1 uikit+sdl+host, J2 render+UI
text/export and J3 cmd+config+UI app/settings/windows, with the scale/target API first.

Tests: `TestLabelCrispAtFractionalScale` (glyph raster size equals device size at 125 %, 150 %);
`TestDisplayScaleChangeReRasterises`; `BenchmarkLabelAtFractionalScale` not slower.

**Done when (phase U).** Every U box's tests pass; `internal/ui` has no `Ctx` methods; the four
lists and the scale overrides are gone; `BenchmarkRenderFrame`, `BenchmarkFrameIdle` at 0
allocations and not slower beyond noise; `go test -race ./...`, lint and `tools/unusedapi` pass.

**Stop and ask when.** An input fix changes behaviour players rely on in a way the issue does
not describe (for example a widget that intentionally acts on press today).

**Traps.**
- `Ctx` is used from 133 files; change call sites with mechanical edits (gofmt-clean
  replacements), one concept per commit, never a hand rewrite across the package.
- A behaviour change found while moving code is made in the same step, with a test.
- Pinned and preview passes read their own screen state (RESTRUCTURING_PLAN 3b, D1): the
  layer stack is per pass, not global.

---

### Phase 1 — One screen end to end: About from markup

Built on the side branch `phase-1` (decided 2026-12-20): its exported readers and engine have no
production caller until 1h wires About (rule 14), so phase 1 lands on `ui-markup` as one rebase
once 1h is done.

**Goal.** The About screen is drawn from `about` in the embedded default theme. Phase 1 lands
as one commit: 1a–1g export API whose only production caller is About (1h), so no earlier
commit can pass rule 14.

**Needs.** Phase U (all of it, including U7's logical units). Phase 0's cases. This phase is
also the rest of old step 5: the layout engine, nine-slice, aspect-fit image draw, the scroll
container (culling by measured rows), text layout with tab expansion and coloured spans, and
the font database (1g). Build each once, in uikit, for both markup screens and the hand-placed
screens that remain until their phase; do not write a second copy.

The sub-steps are the order of work inside that commit; finish each one's tests before starting
the next.

#### 1a. Markup reader (`internal/theme/markup.go`)

Work:
- `go get golang.org/x/net@<latest>`; then confirm the `go` line in `go.mod` did not change
  and `golang.org/x/sync` is still `v0.20.0` (CLAUDE.md). If `go get` bumps either, pick an
  older `x/net` that does not.
- Tree builder over `html.NewTokenizer`:

  ```go
  func ReadMarkup(file string, src []byte) (*Node, []Problem) {
  	z := html.NewTokenizer(bytes.NewReader(src))
  	root := &Node{Tag: "#root", Pos: Pos{File: file, Line: 1}}
  	stack := []*Node{root}
  	line := 1
  	var probs []Problem
  	for {
  		tt := z.Next()
  		raw := z.Raw()
  		pos := Pos{File: file, Line: line}
  		line += bytes.Count(raw, newline) // the tokenizer has no line numbers
  		switch tt {
  		case html.ErrorToken:
  			if z.Err() == io.EOF {
  				return root, unclosed(stack, probs) // every element still open is an error
  			}
  			return root, append(probs, Problem{Pos: pos, Msg: z.Err().Error()})
  		case html.StartTagToken, html.SelfClosingTagToken:
  			n := startNode(z, pos)
  			top := stack[len(stack)-1]
  			top.Kids = append(top.Kids, n)
  			if tt == html.SelfClosingTagToken && !isVoid(n.Tag) {
  				probs = append(probs, selfClosedProblem(n, raw)) // invalid HTML, never repaired
  			}
  			if tt == html.StartTagToken && !isVoid(n.Tag) {
  				stack = append(stack, n)
  			}
  		case html.EndTagToken:
  			stack, probs = closeInnermost(stack, tagName(z), pos, probs)
  		case html.TextToken:
  			appendText(stack[len(stack)-1], z.Text(), pos)
  		}
  		if len(stack) > maxMarkupDepth { /* problem and stop */ }
  	}
  }
  ```

  Tags HTML lets you omit are implied by HTML's rules (in our vocabulary: the `html`, `head`
  and `body` start and end tags, and `</option>` before another `option` or the end of its
  `select`); the builder inserts the implied elements, so the tree is the same either way.
  Only `layout.html` is a document (`<!doctype html>`) and gets implied `html`, `head` and
  `body`; modules, templates, skins and effects are fragments.
  `closeInnermost` closes the innermost open element when the end tag names it. Otherwise it
  is an error: an end tag with no open element of that name is reported where it stands; one
  that names an outer element reports each element it would skip as not closed (at that
  element's start), then closes up to it, so the rest of the file still reads. At the end of the
  file every open element is reported as not closed. A self-closing token for a non-void tag is
  an error (`selfClosedProblem`; for `textarea`, `style` and `title` the tokenizer has already
  swallowed the rest of the file as text). Void tags: `img`, `input`, `link`, `meta`, `br`, `col`,
  `area`, `hr`, `source`, `wbr`. Comments and the doctype are dropped. Whitespace-only text
  between elements is dropped; other text keeps single spaces (collapse runs).
- Vocabulary check is a separate pass over the tree (`checkVocabulary`), so the builder stays
  small and the errors carry positions.

Tests: the phase 0 markup cases, plus `FuzzReadMarkup` joining the package's fuzz tests (no
panic, positions within the file, depth cap holds).

Traps:
- The tokenizer lowercases tag and attribute names. `class.taken` keeps its dot. Template
  tag names (`shout-button`) are fine.
- `<style>`, `<textarea>` and `<title>` switch the tokenizer into raw text, also when written
  `<textarea/>`, which swallows the rest of the file: a load error, never rewritten (Phase 0
  notes).
- `<script>` is a load error, also inside a template.
- `z.Text()` unescapes entities; `z.TagAttr()` returns raw bytes that are reused on the next
  call: copy them into strings.

#### 1b. CSS reader (`internal/theme/css.go`)

Work:
- A tokenizer for the CSS subset (idents, strings, numbers with units, `#hash`, functions,
  delimiters, comments, `@` rules) and a rule reader: style rules with nested `&` rules,
  `@media`, `@supports`, `@font-face`, `@keyframes`. Each rule and declaration keeps its `Pos`.
- Selectors are parsed here into `[]Selector` (compound parts and combinators), including
  functional pseudo-classes and `::before`/`::after`; matching is uikit/style's job.
- Unknown properties and at-rules are errors (themes) or skipped-and-reported (user.css); the
  caller decides via a flag. Unsupported pseudo-elements and unsupported values of supported
  properties are notices as specified in `THEME-FORMAT.md` section 7.2.

Tests: phase 0 CSS cases; `FuzzReadCSS`.

Traps: keep `ParseStylesheet` (QSS palette) untouched until phase 4 deletes it; do not reuse
its code. A `;` missing before `}` is valid CSS.

#### 1c. Values, selectors and cascade (`internal/uikit/style`)

Work:
- Value parsing after `var()` substitution: lengths and all current units, colours (`#rgb`,
  `#rrggbb`, `#rrggbbaa`, `rgb()`, `rgba()`, named colours from a table), gradients, shadows,
  outlines, `clamp/min/max`, and nested mixed-unit `calc()` with parentheses and all four
  operators. Shared number parsing goes through `internal/helper/parse` (rule 12).
- Selector compile, right to left, including attribute operators/flags, functional and nth
  selectors, relative `:has()` invalidation and generated pseudo-elements. Per node, at load,
  compute the candidate rule list (rules whose parts that never change already match: tag, id,
  static classes, static attributes, structure). Dynamic parts (pseudo-classes, `class.x`
  bindings, `[server]`, `[area]`) are tested in `Resolve`.
- Cascade: specificity (ids, classes/attributes/pseudo-classes, tags), then source order;
  `:where()` has zero specificity and functional selectors use their argument specificity.
  Sheets in `<link>` order, scoped `<style>` blocks after the sheet that loaded their template
  or module, `user.css` last. Inherited: `color`, `font-*`, `text-align`, `white-space`, and
  every custom property.
- `var(--x, fallback)`: resolved per node at computed-value time; a cycle is an error.
  `@media` and `@supports` conditions are compiled and invalidated with their inputs.

Code hint (resolving with no allocation once warmed up):

```go
func (s *Sheet) Resolve(cands []RuleID, n NodeInfo, st State, parent *Computed, vars *Vars, out *Computed) {
	*out = initialFor(n.Tag)
	inherit(out, parent)
	for _, id := range cands { // already in cascade order
		r := &s.rules[id]
		if !r.dynamicMatch(n, st) {
			continue
		}
		for i := r.declFrom; i < r.declTo; i++ {
			s.apply(&s.decls[i], vars, out)
		}
	}
}
```

Tests: phase 0 cascade cases; `TestResolveAllocs` (0 after the first call);
`TestVarCycleIsAnError`; `TestUserCSSOverridesThemeVariable`.

Traps: `class.taken="{char.taken}"` adds or removes the class `taken`; it is not an attribute
selector. Template-scoped rules must not match nodes outside their instances, including
`<slot></slot>` content passed in from the module (that content belongs to the module's scope).

#### 1d. Layout (`internal/uikit/layout`)

Work, in this order: `block` (column stacking), absolute (`inset` against the
padding box of the nearest positioned ancestor, or the screen), `flex`, paragraphs (text
through `TextMeasurer`), scroll containers. Grid waits for phase 2 unless the About markup
needs it (overlapping children use one grid cell; there is no separate stacking mode).

Flex algorithm (single line; wrap repeats it per line):
1. For each item: base size = `flex-basis`, else its `width`/`height` in the main axis, else
   its max-content size; clamp by min/max.
2. Free space = container main size − sum of base sizes − gaps.
3. Free > 0: grow items in proportion to `flex-grow`. Free < 0: shrink in proportion to
   `flex-shrink × base size`. An item that hits its min or max is frozen at it; repeat with
   the rest (at most as many rounds as items).
4. Cross size: `stretch` gives the line's cross size (unless the item has a fixed cross
   size); otherwise the item's own size.
5. Position by `justify-content` and `align-items`/`align-self`; `gap` between items.

Paragraphs: an element whose children are only text and `span`s is measured as one run of
styled text: max-content = unwrapped width, min-content = widest word, height from wrapping
to the given width. `white-space: nowrap` and `text-overflow: ellipsis` are honoured.

Units: `%` against the containing block's content box (heights: only when that height is
definite); `em` against the element's font size; `rem` against the screen root's; `vw`/`vh`
against the window; `cqw`/`cqh` against the viewport in skins and against the screen in themes.

Tests: phase 0 layout cases (`TestAcceptLayout` reads them all); `TestLayoutAllocsSteady`
(re-layout with no change allocates nothing); `TestFlexFreezesAtMin`; `TestPercentOfAutoHeightIsAuto`.

Traps:
- Layout works in float32 logical units; never round inside layout. Rounding happens once,
  at paint.
- Measuring text is the expensive part: cache measurements per (font, text, width) on the
  node, cleared when either changes.

#### 1e. Draw list and painting (`internal/uikit`)

Work:
- Build `[]DrawOp` from the laid-out tree in paint order: background, border or border-image,
  content (image, text, Go-drawn element), children by `z-index` then order. `overflow: hidden|scroll`
  pushes a clip; `opacity < 1` pushes an opacity that multiplies each draw's alpha (no
  offscreen copy).
- Paint walks the list. Text uses the kit's label cache (glyphs at device size; the renderer
  is never scaled). Images come from the TextureStore: theme files under
  `theme://<theme-name>/<relative path>` keys, decoded on the theme worker by the existing decoder
  with today's downscale (Part 1, "Theme images") and uploaded by the texture uploader; bound images (`{char.icon}`) through `media.Get` with an
  `// AssetType:` comment.
- Hit-testing for input walks the same list top-down inside the phase U5 layer the screen sits
  in.

Tests: `TestPaintAllocs` (`AllocsPerRun` of one paint of the About screen is 0);
`TestOpacityMultipliesChildren`; `TestClipHidesScrolledHit` (a button scrolled out of view
does not receive a click).

Traps: rounding edges, not sizes (Part 3.4). An image that is not ready yet draws nothing and
asks for a redraw when it arrives; never block.

#### 1f. Theme package loader and embedded default theme

Work:
- `theme.LoadPackage(dir)`: refuses a folder with `asyncao_theme.ini` and no `layout.html`
  (old AsyncAO theme) only from phase 4; until then it is simply not a v2 theme and the old
  loader handles it. Refuses AO2 folders as today. Reads files through `internal/safepath`,
  applying the caps in Part 3.5. Runs on the theme worker.
- The embedded default theme: `internal/theme/default/` with `//go:embed`, loaded through
  the same reader as a folder (`fs.FS`). It holds `layout.html`, `tokens.css`, `base.css`,
  `style.css`, `modules/about.html` and the images About uses. It grows with each phase.
- `cmd/asyncao`: `-theme=<name>` flag; `-theme=default` uses the embedded default for this
  run without changing the saved setting.
- A selected v2 theme that fails to load at startup is refused (Part 1): `cmd/asyncao` shows its
  problems in a message box with the `-theme=default` hint. Test: `TestBrokenThemeRefusedAtStartup`.
- The transition rule (assumption 5): screens already moved draw from the selected theme
  when it is v2, otherwise from the embedded default.

Tests: `TestLoadPackageRefusesEscapingPaths` (`..`, absolute, symlink out);
`TestLoadPackageCaps`; `TestEmbeddedDefaultLoadsClean` (zero problems);
`TestThemeFlagDoesNotSaveSetting`.

#### 1g. Font database (was in old step 5)

Work: one off-thread index of family, style and coverage (Qt's QFontDatabase as the model);
fonts opened only when used; `AddFolder` for system, user, theme and pack folders, with
`platform.Fonts` supplying the starting folders. `@font-face` registers a theme file with it.
Replaces the curated lists, `fontCensus` and file-stem matching (rename what is touched:
"census" is not a plain word).

Tests: `TestFontDatabaseFindsFamilyAndStyle`; `TestFontFaceFromThemeFolderOnly`;
`TestFontDatabaseIndexesOffThread` (adding a folder does not block the caller).

Traps: the SDL_ttf 3.2.2 fallback-baseline bug (RESTRUCTURING_PLAN Part 3): labels keep
composing runs on the primary face's baseline until a fixed SDL_ttf ships.

#### 1h. About wired

Work:
- Compile on the theme worker with `uikit.CompileScreen`; create the instance on the game thread
  with `NewScreenInstance`. Each frame runs `BeginFrame` → events (`HandleEvent`) → paint,
  hit-testing the current tree with no relayout per event.
- `modules/about.html` in the default theme reproduces today's About: title, paragraphs,
  bullets, the Mayo portrait (markup with a CSS `rotate()` wiggle and bound caption), the link
  cards, and the Back button (`on-click="screen(back)"`). The 1h CSS work includes all 2D
  transform functions and `transform-origin`; the roamers are the Go-drawn `mascot`.
- About links are six `RowSource` lists (`about.links.*`); wheel-only scrolling remains as today.
- The About feature registers its bindings (`about.version`, link actions).
- Delete `drawAbout` and `buildAboutFlat`. Move/rename `aboutMaxColW` and `aboutFlatLine` for
  sharing with Help/Changelog, and delete only code that has no remaining caller. Keep
  `mayoPNG`/`decodeMayoRGBA` for the window icon.

Tests: an About test driving input through `HandleEvent`/`BeginFrame`: wheel scrolls, Back
returns to the previous screen, a link card click calls the open-URL action with the right
URL.

**Done when (phase 1).**
- About draws from markup; its old code is gone; `tools/unusedapi` passes with no new
  baseline entries.
- Every phase 0 case for 1a–1e passes.
- `AllocsPerRun` paint of About = 0; `BenchmarkRenderFrame` and `BenchmarkFrameIdle` at 0
  allocations and not slower than before beyond noise (numbers in the commit message).
- Style + layout of About from scratch < 1 ms on the dev box (benchmark
  `BenchmarkAboutRestyleRelayout`).
- `go test -race ./...`, `golangci-lint`, `tools/unusedapi`, fuzz seeds pass.

**Stop and ask when.**
- A hand-placed screen still needs a layout helper the engine does not offer: add it to the
  engine (one implementation), never a second helper in `internal/ui`.
- The font database cannot index a theme's `@font-face` fonts without blocking: ask before
  loading fonts any other way.
- About's look cannot be reproduced without a property outside the subset.

**Traps.** Do not make the About screen depend on bindings that only the courtroom has. Do
not leave the old About behind a flag "for now" (rule 14).

---

### Phase V2 — Viewport rework part 2: skin documents

**Goal.** Chatbox skins are documents. New-format skins and old AO2 skins both become a skin
document, laid out by `uikit/layout` into `render.ChatboxBoxes`. The drawer from V1 does not
change.

**Needs.** V1 and phase 1 (reader, style, layout).

**Work.**
0. Transitions and keyframes (`internal/uikit/style`), first, because skins and effects
   animate: on a computed-value change of an animatable property with a `transition`, start a
   tween from the current animated value. The current engine interpolates lengths (with
   relayout), colours, opacity, transforms and shadows under the CSS timing functions;
   `animation-delay`, `-direction`, `-fill-mode`, `-iteration-count` and `-play-state` follow
   CSS. Unsupported interpolation is a load notice. An infinite animation pauses while its node
   is hidden or the window is hidden. The frame loop asks for the next due time (like
   `render.NextAnimDue`), and `render.Viewport`'s due time must include its running skin and
   effect animations; with nothing running, the loop waits for events again. Add the named
   `maxRunningAnimations` cap and the viewport integration, which are still open in the survey.
   Tests: `TestTransitionReachesTarget`; `TestNoAnimationNoWake` (an idle screen asks for no
   wake-up); `TestInfiniteAnimationPausesWhenHidden`; `TestAnimationDelayAndFillMode`.
1. `internal/theme/skin.go`: `ReadSkin(files fs.FS) (*Skin, []Problem)`. Accepts
   `chatbox.html`, `chatbox.css` or both. With only CSS, the document is
   `<chatbox><showname></showname><message></message><arrow></arrow></chatbox>`. Checks the skin vocabulary (2.8).
   Collects `<shout>` and `<speedlines>` into `Skin.Shouts` / `Skin.Speedlines`.
2. `internal/theme/legacyskin.go`: `ReadLegacySkin(files fs.FS) (*Skin, []Problem)` for
   `misc/<name>/`: reads `courtroom_design.ini`, `courtroom_fonts.ini`, `chat_config.ini`,
   the chat image (candidates `chat` → `chatbox` → `chatblank`, `courtroom.cpp:3328`), shout
   bubbles and speedlines (`courtroom.cpp:2729`, `:3496`). Converts AO2's pixel boxes to
   percentages of its 256×192 viewport. Fills what the skin leaves out with AO2's stock values
   (a named data table, with the AO2-Client source line for each value). Fonts follow
   `<id>`, `<id>_color`, `_font`, `_bold` (`courtroom.cpp:1220-1236`); colours `c0`…
   (`courtroom.cpp:6345`). Most of this is new work: today `internal/ui/charmeta.go` reads only
   the skin image, `chat_config.ini`'s default colour and `courtroom_fonts.ini` colours; the
   `courtroom_design.ini` geometry (`courtroom.cpp:3310-3349`) and the `c0`–`c9` colour table
   are not read anywhere yet. The per-skin colour table is the skin's, not the app palette
   (phase 3).
3. Lookup in `internal/courtroom`: for `char.ini chat=<name>`, ask media for
   `chatboxes/<name>/chatbox.html` and `chatboxes/<name>/chatbox.css`, then
   `misc/<name>/…`; the player's folders first, then the server. One request per file;
   misses remembered by the media manager (no re-probe of a cached 404, rule 6). Speakers
   with the same skin share it. Every `media.Get` carries `// AssetType:`; add an asset type
   for skin documents if none fits.
4. Reading runs off the game thread (rule 2) with a fixed bound (rule 4): one `AsyncResult` per
   skin being read, at most `maxSkinsCached` at once; the game thread receives a finished
   `*Skin`. `ReadSkin` takes an `fs.FS`; a small adapter in `internal/courtroom` builds one
   from the finished `media.Get` results for the skin's files (`media.Get` is async, and mounts
   answer single files only). Fonts in a local skin are handed to SDL_ttf from memory. The
   precedent for the bound is `charmeta.go:105` (`charMetaResCap`).
5. Layout: `uikit/layout` lays the skin in the viewport rectangle with the viewport's classes and
   attributes (`typing`, `done`, `idle`, `no-showname`, `side`, `pair`) into a flat list of
   boxes in device pixels, z order. Cached per (skin, viewport size, class set); at most
   `maxSkinsCached`.
6. The theme's default chatbox: `chatbox/` in the theme package, read with `ReadSkin` (new
   format only; an old skin is never a theme's default). The default theme's `chatbox/`
   reproduces today's flat panel, reading the chatbox opacity, tint and size settings as
   variables from the settings stylesheet (phase 4; until then cmd/asyncao sets the same
   variables on the viewport).
7. Character chatboxes setting off, or no skin found: the theme's default chatbox; none in
   the theme: no chatbox drawn (text still shows; report it).
8. Delete V1's interim function that converted today's skin data, and today's skin image and
   colour lookup.

**Tests.**
- Golden layout cases from phase 0: the butterfly skin, the three multi-piece chatboxes, a
  CSS-only skin, a one-file skin with `<style>`, `side=pro` swapping the plate image, missing
  arrow (not drawn), long name widening the plate, long message growing the body to
  `max-height`.
- `TestLegacySkinMatchesAO2Stock`: an empty `misc/x/` produces AO2's stock positions.
- `TestLegacySkinConvertsDesignRects`: `ao2_chatbox = 0, 114, 256, 78` →
  `inset: 59.375% 0 0 0`.
- `TestServerSkinFontNotLoaded`: `@font-face` in a server skin is a notice; a local skin's loads.
- `TestSkinURLStaysInFolder`: `url("../x.png")` and `url("/x.png")` are errors.
- `TestSkinLookupOrder`: new format beats `misc/` in the same root; player folder beats
  server.
- `TestBrokenSkinDrawsNoSkin`: a skin with an error gives the speaker no skin, reported once.
- `Viewport.Render` still allocates nothing.

**Done when.** Skins come only from documents; old skins look as in AO2 (compare against
three real skins from a server's `misc/`, by screenshot, in the commit message); tests pass;
checks pass.

**Stop and ask when.** An AO2 skin key affects something outside the chatbox (for example
layout of window widgets): that part is not read; list it and ask whether it matters.

**Traps.** The new format has no fallbacks: never fill a new skin's gaps with stock values.
The legacy reader does fill them. Keep the two paths apart.

---

### Phase E — Effects

**Goal.** Effects are a first-class feature (2.14): self-contained effect folders and configs
read into one model, drawn by `render.Viewport` on AO2's four layers, several at once.

**Needs.** V2 (skin documents use the same readers and viewport boxes).

**Work.**
1. `internal/theme/effects.go`: `ReadEffect(fs.FS) (*Effect, []Problem)` reads all three
   files: `effect.json` into a typed struct, `effect.html` (parts only) and `effect.css` with
   the theme readers; a missing file is a problem; `ReadEffectConfig` for `effects.json` (caps: `maxEffectParts`, `maxConfigEntries`).
2. Legacy reader: today's `overlayfx.go` parsing becomes `ReadLegacyEffects`, producing
   `Effect` values and a config; it never writes files. Delete the old merge and lookup code
   (`FindOverlay*`, `OverlayFXPaths`, theme effect tiers) and its tests in the same step, and
   with it `internal/courtroom/overlayfx.go`, `internal/scene/overlayfx.go` (`SceneOverlay` in
   `Scene`), `Viewport.syncOverlay`/`drawOverlay`/`overlayAnimating` and their hook in
   `NextAnimDue`, `OverlayEffectMisc*` in `courtroom/urlbuilder.go`, and the tests that use
   them (`icarms_test`, `poststickyreset_test`). `internal/ui/effectspicker.go` stays for phase
   4; its markup replacement is not E work (2.3 D4). Frame-triggered realization
   (`courtroom/frametriggers.go`, char.ini `_framerealization`) starts the `realization` effect
   at its frame; screenshake is unchanged.
3. Stock effects and the stock config embedded in AsyncAO, with `realization`.
4. Lookup in `internal/courtroom` through media (`// AssetType: Effect`), names lowercased, in
   2.14's order: `effects/<name>/`, then `themes/default/effects/`, then `misc/<folder>/` (each
   in player folders, then server), then stock; misses remembered; effects read off the game thread
   through the same `fs.FS` adapter and bound as skins (V2 step 4).
5. `render.Viewport`: a running-effects list per viewport (cap `maxRunningEffects`); each
   effect laid out by `uikit/layout` into boxes at its z-index, re-laid out on viewport size,
   offset or flip (which change the variables); ends as 2.14 says; a new message stops looping
   effects only.
6. Picker: deliberately not in E (2.3 D4). Keep `internal/ui/effectspicker.go` and its current
   behaviour until phase 4. Phase 4 replaces it with markup, including bindings `effects.config`
   (the list, with titles and icons) and `ic.effect`, lazy `effect.json`/icon loading through
   `media.Later` only for rows in view, and `sticky` as an app setting.
7. MS: send `name|folder|sound` per 2.14 (old format: the ini sound or `0`; new format: empty); the realization button
   picks the `realization` effect and sets the field. On receive, load the effect with the
   message's files and start both together (2.14); the realization field plays `realization`
   only when the effects field is empty; `\f` plays it at its place in the reveal. Delete
   `RealizationSFX`, `CustomRealizationFor` and the theme's realization sound in the same step.

Penalty bar changes are not effects (2.14); their bindings and the deletion of today's
penalty sound path land in phase 4 with the markup penalty bars.

**Tests.** Golden layouts of the sample effects per layer variable, offset and flip;
`TestEffectJSONTyped` (unknown key and wrong type reported); `TestEffectNeedsAllThreeFiles`;
`TestLegacyEffectsConvert` (each effects.ini key, including `TRUE` staying false as AO2 reads
it); `TestLegacyReaderNeverWrites`; `TestConfigOrder` (character, char.ini, misc, stock);
`TestMissingConfigEntryReported`; `TestLookupOrder` (new format, `themes/default/effects/`,
misc, stock; lowercase names); `TestLegacyKeyFromFirstIniThatSetsIt`; `TestEffectWithoutTitleLeftOut`;
`TestLegacyTitleIsIniName`; `TestRealizationFieldOnlyWithoutEffect`;
`TestRealizationSoundFromCharIni`; `TestRealizationFromChatSkinFolder`; `TestBackslashFPlaysRealization`; `TestFrameRealizationStartsEffect`;
`TestEffectsStack`; `TestNewMessageStopsLoopingOnly`; `TestStaticEffectStaysUntilNextMessage`;
`TestEffectSoundPlaysEachRepeat`; `TestMessageStartsWithItsEffects`; `TestMissingEffectMessagePlays`;
`TestNewEffectSentSoundEmpty`; `TestLegacyEffectSendsIniSoundOrZero`;
`TestLegacyEffectPlaysWireSound`; `TestRunningEffectsCap`;
`Viewport.Render` with three running effects allocates nothing.

**Stop and ask when.** A real effect cannot be expressed without a JSON key, element, attribute
or property outside 2.14 (record which, with the effect).

---

### Phase 2 — Character select

**Goal.** Character select, which is the Wardrobe window (`wardrobewin.go`, `wardrobedraw.go`,
`internal/ui/wardrobe`), is markup: templates, `repeat`, grid with `auto-fill`, variants,
`:hover`, `class.x`, scrolling that lays out only visible rows. Its dialogs are phase 3.

**Needs.** Phase 1.

Decided 2026-12-20: split Wardrobe drawing into the main roster and its dialogs; phase 3 deletes
the dialogs. Pull minimal text-input `bind` and the reorderable-list control forward for this
screen, and use hover/leave actions plus a shared overlay for hover previews. Flattened rows have
identity `{source,group,slot,char}`. Asset-valued `img` bindings call `media.Get` with
initials/loading fallback. Search scroll resets on every filter change. Wardrobe state remains
app-wide, char-select state remains per tab, and Wardrobe settings become CSS custom properties
and classes. The work split is A engine, B roster model, C screen/theme/input.

**Work.**
1. First commit: `BenchmarkCharSelectRoster` on **today's** Wardrobe grid (1000 characters, scroll by
   one row per frame, hover moving). Record the numbers; this is the target.
2. Templates (`<template>`, params with defaults, `<slot></slot>`, scoped `<style>`), expanded
   on the worker with `maxTemplateDepth`.
3. `repeat`: the container gets a `RowSource`; the body is instantiated once as a row
   template; per visible row, bind values (`{char.name}`) into that row's instance
   (reuse instances: a pool sized to visible rows + `visibleRowMargin`, never one per
   character).
4. Grid: tracks `px`, `%`, `fr`, `auto`, `min-content`, `max-content`, `minmax()`,
   `repeat(n | auto-fill | auto-fit, …)`; `grid-template-areas`; `grid-area` by name or lines
   with `span`; auto-placement row by row; `grid-auto-rows`. Items placed in the same cell
   overlap, in `z-index` then document order.
   Track sizing (simplified, documented as such in THEME-FORMAT):
   1. Fixed tracks take their size.
   2. `auto` and the minimum of `minmax` take the largest min-content of items spanning only
      that track.
   3. Leftover space is split among `fr` tracks by their factor; an `fr` track never goes
      below its min-content.
   4. Rows the same way, once column widths are known.
5. Visible rows only: when the repeat body has a fixed size, compute columns from the grid,
   row height from the body, total height = rows × (row height + gap), and lay out rows from
   `scrollTop` to `scrollTop + view height`, plus `visibleRowMargin` rows each side.
6. Variants in the default theme's `base.css`: `primary`, `danger`, `quiet`, `selected`,
   `small`, `icon`. Map today's `ButtonCol` calls to them (four kinds).
7. The character select feature registers `charselect.*` bindings (3.3 example); icons
   through asset-valued `img` bindings calling `media.Get` (`// AssetType: CharIcon`), with
   initials/loading fallback. Reset search scroll on every filter change.
8. Delete the Wardrobe window's hand-placed **main-roster** drawing (`wardrobedraw.go` and what
   only it used); its add/folders/iniswaps dialogs remain for phase 3. The AO2-canvas select
   (`charselectlayout.go`, `charselectgrid.go`) goes in phase 4.

**Tests.** Phase 0 grid cases; `TestRepeatLaysOutVisibleRowsOnly` (layout count ≤ visible +
2×margin rows for 1000 rows); `TestRepeatRowReuse` (scrolling does not allocate new row
instances once warm); `TestRosterFieldsMatchNames`; `TestTakenCharacterGetsClass`;
input tests: click picks the right id after scrolling; hover follows the pointer; the filter
input narrows the list and resets scroll.

**Done when.** Character select draws from markup with the merged Wardrobe and character
select behaviour it has today; `BenchmarkCharSelectRoster` is no slower
than the recorded baseline and allocates nothing per frame once warm; old files deleted;
checks pass.

**Stop and ask when.** The merged Wardrobe/character select needs behaviour that markup
cannot express without a new element; propose the element, do not add it silently.

**Traps.** `Version()` must change whenever the filtered list changes, or layout keeps old
rows. Never call `RowSource` from a goroutine other than the game thread.

---

### Phase 3 — Inputs and menus: server list, settings, Wardrobe

Also: the dialogs become markup `<dialog>` nodes on the retained layers from U6b.

**Goal.** Forms and lists as markup.

**Needs.** Phase 2.

**Work.**
1. `bind` for `input` (`type=text`, the kit's text field with IME; `checkbox`; `range`;
   `color`), `textarea`, `select` (popover on the layer stack).
2. Focus order: document order; Tab and Shift+Tab; Enter submits (`on-submit`); Space or
   Enter presses a focused button; Escape closes the top popover (layer stack).
3. `tabs`/`tab`; `dialog` elements as floating panels on the layer stack. Markup screens in
   tool windows draw through a main-renderer texture, as popups do (`popupwindow.go`).
4. Shared widgets, built once in uikit and used by markup and by the remaining hand-placed
   code (old step 5): combobox with autocomplete and row icons (#71, #79, #96, #104),
   reorderable list (#18, #16), menu (#85), slider styled from the theme (#94, #107).
5. The text-colour palette (old step 5): one table in the engine (data only), read by render,
   the logs and the colour pickers (#89, #91, #93, #68). Theme tokens style the window; the
   palette is the AO message colours, which are not the theme's.
6. Move the server list, settings and the Wardrobe's dialogs (add, folders, iniswaps,
   `wardrobeadd.go`, `settingswardrobe.go`). Delete their hand-placed layouts.

**Tests.** `TestTabOrder`; `TestIMECompositionInBoundInput`;
`TestSelectPopoverClosesOnEscape`; per screen, input tests for each action.

**Done when.** The three screens draw from markup; `BenchmarkFrameIdle` unchanged; old code
deleted; checks pass.

**Traps.** Length transitions, including `width`, relayout as they run; transform and shadow
transitions repaint without relayout. An interpolation the engine cannot represent is a load
notice, not a silent no-op. Text keeps its computed-font raster and is transformed at paint time.

---

### Phase 4 — Courtroom, module by module

**Goal.** The courtroom is markup plus Go-drawn elements; players resize it; old AsyncAO themes
are refused.

**Needs.** Phase 3, V2 and E (the effect picker moves here by 2.3 D4).

**Work.**
1. Go-drawn elements (Part 2.11): `viewport` (`render.Viewport`) and `chat-log` for IC and OOC. Emote
   buttons, the evidence list and detail, timers and penalty bars are markup over bindings
   (`court.emotes`, `court.evidence`, `court.timers`, `court.defense`, `court.prosecution`).
2. Markup modules in the default theme: viewport, IC controls (shout buttons as a template, the
   joined toggle bar), side panel tabs (logs, music, areas), penalty bars over
   `court.*.value` and `court.*.segments` (assumption 4). Bar changes: `court.defense.rose` /
   `fell` (and prosecution) bindings, true for one `penaltyFlashDuration`, so the bar's
   `class.up` / `class.down` animate it (2.14); delete today's penalty sound path in the same step (`themePenaltyKeys`,
   `apptypes.go:545`; its `playThemeSFX` use at `app_connect.go:751-757`). AsyncAO never read
   AO2's `hp_*_effect` keys.
3. `[server]` (name) and `[area]` (ID) attributes on the courtroom `screen` root, set from the
   session (Part 1, "Per server"); `area` follows our own `PU` area, not the last area clicked.
   Subthemes (Part 2.10): the loader reads `<link rel="subtheme">` entries and overlays CSS,
   images and fonts by relative path, with `subtheme.css` after the theme's sheets (a markup
   file in a subtheme is a load error); `subtheme` attribute on screen roots; the `ST` packet (aolib
   already parses it, `ParseST`; the work is a handler in `internal/courtroom/session.go`;
   AO2: `packet_distribution.cpp:617`, argument 0 is the name) kept per tab; the picker's list read from `<link rel="subtheme">`; switching restyles and
   relayouts without a new binding pass. Tests: `TestSubthemeOverlaysLooksOnly`,
   `TestSubthemeMarkupOverlayRefused`, `TestSubthemeOverlayReplacesFile`, `TestPlayerSubthemeBeatsST`,
   `TestSTAppliesWhenPlayerSubthemeUnset`, `TestNoSubthemeWhenNeitherSet`,
   `TestSTIsPerTab`, `TestUndeclaredSubthemeMeansNone`.
   Sounds per 2.13: `<link rel="sound">`, the background's `misc=` banners and sounds, alerts
   as app settings (`themeSoundKeys` and `themePenaltyKeys` and their theme lookups deleted). Tests:
   `TestShoutSoundOrder`, `TestTestimonySoundFromBackgroundMisc`, `TestAlertsAreAppSettings`,
   `TestUnknownThemeSoundRefused`.
4. Resizing: `-ao-resize-edge: left --side-width` makes that edge draggable. Dragging changes
   the variable in memory and relayouts (no restyle, no parse). On release, the debounced
   saver (`internal/saver`) writes `user.css`, re-reading it first so hand edits survive.
   Values are written as `%` of the parent or logical units, inside the theme's `clamp()`.
5. Settings stylesheet: player appearance settings become custom properties in a generated
   sheet after `user.css` (Part 1); delete the `Col*` globals and `applyThemePalette`; the
   hand-drawn UI that stays reads the screen root's computed values. Tests:
   `TestSettingsSheetBeatsUserCSS`, `TestDyslexiaFontSettingApplies`.
6. Edit mode (a toggle in the courtroom menu): dropping a module on another area swaps the two
   `--*-area` variables; Hide writes `#id { display: none; }`. Settings lists hidden modules
   with a Show button. Reset layout deletes `user.css`.
7. Refuse old AsyncAO themes: `LoadPackage` returns `ErrOldAsyncAOTheme`; the theme picker
   shows them as refused with a one-line reason. A saved pick that is an old theme is reset
   once to the built-in `default` with a toast (`TestOldThemePickResetOnce`); a `themes/default`
   folder on disk is listed as its own theme. Delete `themeBound` and the server's saved theme
   (`ServerWarmInfo.Theme`) with their picker code (`TestNoPerServerTheme`). Delete the `asyncao_theme.ini` reader
   (`sidecar*.go`), `ParseStylesheet`, and: `themeslots.go`, `theme_layout.go`,
   `classiclayout.go`, `layoutedit.go`, `layoutnudge.go`, `layoutpresets.go`,
   `ao2defaultrects.go`, the config keys only they used, and their tests. Also everything
   reachable only from the old theme model (`theme.Load` and the sidecar), which today is:
   in `internal/ui` `gentex.go`, `themeclock.go`, `themeelements.go`, `themeelementbake.go`,
   `themeoverrides.go`, `themeink.go`, `themechips.go`, `themeerrchip.go`, `themefonts.go`,
   `thememedia.go`, `classicalign.go`, `classicanchor.go`, `edittarget.go`, `charselectlayout.go`
   and `charselectgrid.go` (the AO2-canvas character select), the palette's "Edit Layout" and
   "Hide UI pieces" actions (`palette.go`, `paletteExtraActions`) and the `[overrides]` and
   layout-override config keys; the `theme://m/` and `theme://g/` key scheme in `internal/render/thememedia.go` (its budget carries over to the new keys);
   in `internal/theme` the `Theme` type and `Load` (design, fonts, sounds and penalty INIs),
   `ini.go`, `inidoc.go`, `qtmetrics.go`, `metatext.go`, `generator.go`; in `internal/themepack`
   the sidecar reading (`inspect.go`, `provenance.go`). `themereport.go` is replaced by phase
   5's report; `themecatalog.go` and `themeimport.go` are rewritten in phase 5. First move what
   `internal/courtroom` still imports from `internal/theme` (`RGB`, and `OverlayFX`/`OverlayLayer`
   until phase E deletes them).
8. Effect picker (2.3 D4): replace `internal/ui/effectspicker.go` with markup over `effects.config`
   (titles and icons) and `ic.effect`. Load each entry's `effect.json` and icon lazily through
   `media.Later`, only for rows in view, never the whole config at once; `sticky` becomes an app
   setting. Add picker input and lazy-row tests.

**Tests.** Input tests for every courtroom action through markup; `TestResizeWritesOnlyAfterRelease`
(no file write while dragging; one write after release, through the saver);
`TestUserCSSKeepsHandEdits`; `TestUserCSSBadLineSkipped`; `TestServerSelectorApplies`;
`TestOldThemeRefused`; `BenchmarkRenderFrame` 0 allocations; `BenchmarkFrameBusyBackgroundTabs`
within the 10 % bound of RESTRUCTURING_PLAN step 3b.

**Done when.** No hand-placed courtroom layout is left; old themes are refused; the files
above are deleted; `.unusedapi-baseline.txt` only shrank; checks pass.

**Stop and ask when.** A courtroom feature has state that markup bindings would need to copy
(one owner per piece of state: no second tables, snapshots or replicas). Bind to the owner instead; if that
is impossible, ask.

**Traps.** Background tabs own no rendered UI (RESTRUCTURING_PLAN 3b): a screen instance
belongs to a pane, not to a tab's session. Switching tabs rebinds, it does not rebuild the
theme.

---

### Phase 5 — Theme authoring

**Goal.** Authors see changes without restarting and find their mistakes quickly.

**Work.**
1. Reload on change: when the "Watch theme files" setting is on, a worker checks file
   modification times every `themeWatchInterval` (no new dependency for file events). A
   change re-runs load and parse on the worker; the game thread swaps the tree at the next
   frame. A broken file keeps the last good tree and shows the report.
2. Theme report window: problems with file and line, items the theme leaves out (screens,
   Go-drawn elements, default chatbox), custom properties in `user.css` the theme no longer
   reads, slow repeats (no fixed body size), and repeated one-offs.
3. `.aotheme` (`internal/themepack`): pack and import the v2 layout; refuse v1 packs with the
   same message as folders. Callers: `themeimport.go`, `dropclaim.go` (dropped files), the
   theme picker (`settingsthemepicker.go`, `themecatalog.go`).

**Tests.** `TestReloadKeepsLastGoodTree`; `TestWatchOffNoPolling`; `TestReportListsMissingScreens`;
`TestAOThemeV2RoundTrip`; `TestAOThemeV1Refused`.

---

### Phase 6 — Redraw only what changed

**Goal** (requested 2026-11-14, from a CPU-renderer profile): stop repainting the whole window
every drawn frame. On SDL's software renderer, panels' fills and text were about a third of a
65 ms frame at 2560×1334.

**Work.** The draw list makes this possible: each screen region (module) keeps its own
texture; a module repaints into it only when one of its nodes was restyled, relaid out,
animated or had a binding change; the frame copies module textures 1:1 and draws Go-drawn elements
that changed (the viewport every frame while it animates).

**Tests.** `TestUnchangedModuleNotRepainted`; `TestBindingChangeRepaintsOnlyItsModule`;
`BenchmarkFrameIdle` and a software-renderer frame benchmark faster than before (numbers in
the commit message).

**Stop and ask when.** Module textures cost more memory than the budget the texture store
allows; propose a cap.

## Part 5 — Testing rules for this plan

- Behaviour through public API only (rule 11). Golden cases compare **outputs** (rectangles,
  draw lists, pixels), never source.
- Golden files: a `-update` flag may rewrite them, but a commit that changes a golden file
  says why in its message, and a failing case is never fixed by updating it without reading
  the difference.
- SDL tests use the dummy video driver and skip without SDL; uikit/style and uikit/layout
  tests run with `CGO_ENABLED=0`.
- Every allocation claim is an `AllocsPerRun` test; every speed claim is a benchmark run with
  `-count=6` before and after, both in the commit message.
- New fuzz targets: `FuzzReadMarkup`, `FuzzReadCSS`, `FuzzReadSkin`, `FuzzReadLegacySkin`, `FuzzReadEffect`,
  `FuzzReadEffectConfig`, `FuzzReadLegacyEffects`.

## Part 6 — Commands

Set the environment from CLAUDE.md first (ucrt64 **prepended** to PATH, `CGO_ENABLED=1`, `CC`,
`CGO_CFLAGS`, `CGO_LDFLAGS`, `PKG_CONFIG_PATH`).

```bash
go test -race -count=1 ./...
CGO_ENABLED=0 go test ./internal/uikit/style/ ./internal/uikit/layout/ ./internal/theme/
go test -run=NONE "-bench=." -benchmem -count=6 ./internal/render/ ./internal/ui/ ./internal/uikit/...
go test -run=NONE -fuzz=FuzzReadMarkup -fuzztime=60s ./internal/theme/
gofmt -w . && go vet ./...
golangci-lint run ./...
go -C tools run ./unusedapi -baseline ../.unusedapi-baseline.txt ..
```

Before calling lint clean, run all four lint steps as CI does (staticcheck under CI's Go
version).

## Part 7 — Failure states that apply to every phase

Stop, write down what happened in this file under the phase (dated), and ask the maintainer
when:

- a check fails and the fix would need a decision from Part 1 to change;
- a hard rule from CLAUDE.md would have to be bent (SDL thread rules, no disk I/O on the
  render path, caps, race-clean, no magic numbers, behaviour tests, one implementation, plain
  names, wired in);
- a benchmark gets slower beyond run-to-run noise, or a 0-allocation path allocates;
- the phase would leave old and new code side by side after its last commit, except where this
  plan keeps them on purpose: the `asyncao_theme.ini` loader and `ParseStylesheet` (removed in
  phase 4), hand-placed screens not yet moved (removed in their own phase), and the legacy skin,
  effect and misc readers (kept for old content, 2.12);
- the step needs a new dependency other than `golang.org/x/net`.

Do not work around these by flags, build tags, "temporary" adapters or disabled tests.

## Part 8 — Hints

- Profile before tuning. The costly parts are text measurement and selector matching; both
  are cached per node and invalidated by exact causes (text, font, width; state bits,
  bindings).
- Change tracking: each frame, compare only the binding values used by visible nodes with
  their last values (strings by pointer and length first; ints and bools directly). A change
  marks the node for restyle (if a selector reads it) or re-measure (if text reads it).
- Formatting ints for `{server.players}` uses `strconv.AppendInt` into a buffer the node owns,
  only when the value changed.
- Keep `uikit/style.Computed` small and flat; a pointer to the parent's computed style is
  enough for inheritance.
- AO2-Client wins every protocol and courtroom conflict; cite its file and line in the
  comment when a behaviour comes from it.
- When the explainer page and the code disagree about what exists today, the code wins; fix
  this file in the same commit.

## Part 9 — Open questions (2026-12-18; all answered 2026-12-19)

From the code review of this plan. Each needs the maintainer's answer before the phase named
starts; record the answer, dated, in Part 1.

1. *(Answered 2026-12-19: Part 1.)* **Character select (phases 2 and 3).**
2. *(Answered 2026-12-19: Part 1.)* **Bindings and per-pass state (3.3, phase 2).**
3. *(Answered 2026-12-19: Part 1.)* **Player appearance settings (phase 4).**
4. *(Answered 2026-12-19: Part 1.)* **Pop-out windows (U5, phase 3).**
5. *(Answered 2026-12-19: Part 1.)* **Theme images (1e, 1f, 3.5).**
6. *(Answered 2026-12-19: Part 1.)* **Per-server bound theme (phase 4).**
7. *(Answered 2026-12-19: Part 1.)* **Upgrade path (phase 4).**
8. *(Answered 2026-12-19: Part 1.)* **GIF export chatbox (V1).**
9. *(Answered 2026-12-19: Part 1.)* **Default chatbox (V2).**
10. *(Answered 2026-12-19: Part 1.)* **About's mascot (1h).**
11. *(Answered 2026-12-19: Part 1.)* **Frame-triggered realization (phase E).**
12. *(Answered 2026-12-19: Part 1, "Effect sound on the wire".)*

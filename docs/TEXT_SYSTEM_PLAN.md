# One text system for the whole client

Approved by the maintainer on 2026-12-21. This plan replaces the separate font,
label, message and markup text caches with `internal/text`. It refactors the
current tree; it does not reorder or tick any phase in `docs/UI_MARKUP_PLAN.md`.
Land step 1 before further text work in UI markup phases 1, V2, E, 2, 3 or 4.

Read `CLAUDE.md`, `docs/RESTRUCTURING_PLAN.md` (especially "Who may tick a box")
and `docs/UI_MARKUP_PLAN.md` Part 3.4 before starting a step. Acceptance tests
are committed before the work they accept. The worker leaves the boxes below
unchecked; the maintainer or a separate review pass ticks them.

## Status

- [ ] 1. Text lifetime and measurement; render metrics move to `internal/text`
- [ ] 2. Glyph runs, atlas and effects; render chat and `GlyphCache` move
- [ ] 3. Font database, fallback loading and missing-rune discovery move
- [ ] 4. Kit labels, fields, ellipsis, markdown and emoji move
- [ ] 5. Markup text and its raster workers move (parallel with step 6)
- [ ] 6. Theme, panel and remaining legacy UI text move (parallel with step 5)
- [ ] 7. Chatbox drawing and chatbox skin fonts move
- [ ] 8. Delete the last old caches; make `internal/text` the only TTF importer
- [ ] 9. Full performance, shutdown and race acceptance; independent review

## Decisions

1. `internal/text` owns font bytes, every `TTF_Font`, fallback chains, shaping,
   glyph rasterisation, atlas pages, worker threads and shutdown. Its `Close`
   stops workers, closes faces on their opening threads, releases font bytes and
   only then calls `TTF_Quit`.
2. A face belongs to the OS thread that opened it. Each shaping or rasterising
   thread has its own face set opened from shared immutable bytes. Requests and
   results carry font-data IDs and generations, never face pointers. No face or
   `internal/ttf` type appears in another package's API. Opening and closing
   faces goes through one lock, because all faces share one FreeType library.
   The main thread shapes, measures and rasterises first-seen text itself on its
   own face set, in the same frame, with no round trip; only other threads send
   requests to the worker thread. `Close` runs on the main thread and closes its
   faces before `TTF_Quit`.
3. `Measure` and `Shape` return metrics and glyph runs: glyph IDs, positions,
   line breaks, fallback face ID per glyph and line metrics. The shape cache key
   is the text plus the complete style, including font generation, size, weight,
   style, direction, script, language, device scale, wrap width and subpixel
   bucket. Colour and effects are paint inputs, not shape-key inputs.
4. A small custom `TTF_TextEngine` receives SDL_ttf's shaped
   `TTF_CopyOperation` values after `TTF_UpdateText`. The opening thread copies
   them into a Go-owned run and destroys the `TTF_Text`; no text object crosses
   threads. `internal/text` rasterises each glyph once with
   `TTF_GetGlyphImageForIndex` on the face's opening thread and packs alpha and
   colour emoji images into a few large pages. Pages have an LRU and named entry
   and byte caps. Runs refer to glyph keys, not page pointers, so eviction heals
   by rasterising a missing glyph again.
5. Drawing emits indexed quads and calls `RenderGeometry` once per atlas page per
   run. Alpha glyphs take vertex colour; colour emoji keep their own colours.
   Shadow, gradient fill and outline reuse the same run and quads. No path
   rasterises a whole label or message to its own texture.
6. `internal/text` imports `internal/sdl` and `internal/ttf`, not `render`,
   `uikit`, `ui` or `uikit/style`. Those packages convert their styles to
   `text.Style`. This keeps the package graph acyclic. The composition root
   constructs one system and injects it; there is no package-global system.

### Engine choice and measurements

**Choose the custom engine and atlas, subject to the optimized step-2 benchmark
check below.** SDL_ttf's renderer engine was faster at drawing in the naïve
spike, but it does not expose its renderer atlas pages or geometry. The GPU
engine's `TTF_GetGPUTextDrawData` does expose atlas sequences, but this client
uses `SDL_Renderer`; SDL_GPU was removed in RESTRUCTURING step 2f. Reintroducing
it only for text would contradict that decision. The renderer engine also keeps
page eviction, memory caps and glyph-level effects inside SDL_ttf rather than
under this client's control.

The custom engine is not automatically faster. Step 2 must first optimize the
spike's per-draw maps and allocations into reusable run/page geometry. If its
median About or CharSelect result regresses against the baselines below, stop
and bring the numbers back to the maintainer; do not start the remaining
migrations and do not keep both engines as a bridge.

Measurements on the Windows dev box, AMD Ryzen 7 5800X3D, SDL_ttf 3.2.2,
software renderer, six runs, medians:

| Measurement | Median | Notes |
|---|---:|---|
| `internal/ui.BenchmarkAboutAppColdOpen` | 63.27 ms first frame | Existing frozen About app fixture; `-count=6` |
| `internal/ui.BenchmarkScreenSwitch/char_select` | 10.581 ms/op | Existing fresh-process CharSelect fixture; `-count=6` |
| `internal/uikit.BenchmarkAboutColdOpen` | 3.756 ms first frame | Text raster 7.659 ms; upload 2.001 ms; each run had `b.N=1` |
| Custom engine, cold shape | 1.062 ms | 77 static text nodes from the frozen About module, Segoe UI at 135% |
| SDL renderer engine, cold create/layout | 2.563 ms | Same labels, faces and scale |
| Custom warm shape-cache lookup | 0.001839 ms | 1,000 lookups of all 77 labels per sample |
| SDL renderer warm text lookup | 0.002008 ms | Same lookup count; neither lookup shapes again |
| Custom cold create + raster + draw | 7.011 ms | Naïve atlas; two slow outlier rounds were 29.908 and 68.408 ms |
| SDL renderer cold create + draw | 3.322 ms | Same workload |
| Custom warm draw | 1.099 ms | Average of five draws; rebuilds maps and vertices every draw |
| SDL renderer warm draw | 0.844 ms | Average of five draws |

The custom spike packed 3,584 copy operations into 239 unique glyphs on one
1024×1024 page. It made 240 uploads: one page clear and one subregion upload per
glyph. This proves the packing shape, not the final upload schedule. The final
implementation must batch page writes within the named per-frame byte cap and
must not replace label textures with one texture per glyph. The spike's warm
draw is deliberately not presented as an optimized result.

`BenchmarkAboutAppScrollStep -count=6` did not finish within 600 seconds and was
stopped. No warm App baseline is claimed from that command. Step 9 must record a
completed warm run before comparing warm numbers.

#### SDL_ttf 3.2.2 fallback placement

The existing restriction in `docs/RESTRUCTURING_PLAN.md` remains: SDL_ttf 3.2.2
places a fallback glyph by that face's ascent instead of the line's primary
ascent. The fix is on SDL_ttf main but is not in this release.

A second spike used Go Regular at 12 px as primary and the bundled
`internal/ui/fonts/Twemoji.ttf` at 12 px as fallback for `H ⭐ H`. Primary ascent
was 12 and fallback ascent 11. SDL_ttf returned these copy operations:

| Glyph | SDL_ttf `dst.y` | Primary-baseline `y` | Corrected `y` |
|---|---:|---:|---:|
| `H` | 3 | 3 | 3 |
| `⭐` | 1 | 2 | 2 |

For a copy operation, `correctedY = dst.y + primaryAscent - glyphFaceAscent`.
The custom engine applies that correction using the operation's text offset and
glyph face metrics. The renderer and GPU engine options must avoid the same bug
by shaping one single-face run at a time and positioning every run on the
primary baseline; passing one mixed-fallback `TTF_Text` through unchanged is not
accepted. `TestFallbackGlyphBaseline` pins the bundled-font behaviour, not a
source pattern.

## Public contract and limits

The API is introduced only with a production caller in the same step (rule 14).
The names below are the intended contract, not permission to add unused methods.

```go
type Style struct {
	Font      FontStyle // font-data ID, generation, family diagnostics, face index
	Size      float32   // device pixels
	Weight    int
	Italic    bool
	Direction Direction
	Script    uint32
	Language  string
	WrapWidth float32
	Subpixel  uint8
}

type Metrics struct {
	Width, Height float32
	Ascent        float32
	LineSpacing   float32
	Lines         []LineMetrics
}

type Paint struct {
	Color                 sdl.Color
	Shadow, Outline       Effect
	Gradient              Gradient
	Alpha                 float32
}

// Run is opaque. It owns no face and exposes no TTF pointer.
type Run struct{ /* glyph and line tables, cache generation */ }

func (s *System) Measure(text string, style Style) Metrics
func (s *System) Shape(text string, style Style) *Run
func (s *System) Draw(ren *sdl.Renderer, run *Run, x, y float32, paint Paint)
func (s *System) Close()
```

`Draw` may append to the caller's draw list instead of calling SDL directly when
that avoids a second drawing API; the caller still supplies only a run, position
and paint. There is one implementation of quad emission. A page generation is
checked before drawing, and destroyed pages wait until the end of the frame.

Every queue and cache has a named constant and an overflow test. Step 1 records
the starting values from the current caches and the spike in its commit message;
later steps may change a value only with before/after numbers. At minimum:

| Bounded item | Required bound |
|---|---|
| Font bytes and face sets | total bytes, files per generation, faces per thread |
| Shape cache | entries and estimated bytes, by text and complete style |
| Glyph cache | entries and bytes, by face data/size/style/subpixel/glyph/image type |
| Atlas | pages, bytes per page, total bytes, uploads and upload bytes per frame |
| Workers | worker count, request queue, result queue, pending shaping jobs |
| Missing-rune discovery | queued runes, loaded faces and results, as today |
| Draw scratch | vertices and indices reused per run/page; no unbounded growth |

No synchronous font-file read runs on render, shape or resolver threads. The
font database keeps its asynchronous index and file loads. Preferences and
theme parsing remain outside `internal/text`; resolved font bytes and style
values are injected.

## Delivery waves

| Wave | Steps | Parallel rule |
|---|---|---|
| 1 | 1 | One worker; constructs and injects the system |
| 2 | 2 | One worker; owns `internal/text` and all render chat files |
| 3 | 3 | One worker; owns font database and discovery files |
| 4 | 4 | One worker; owns synchronous kit text files |
| 5 | 5 and 6 | Two workers only if their file lists remain disjoint; step 5 owns markup/raster files, step 6 owns legacy UI/theme files; neither edits `internal/text` in this wave |
| 6 | 7 | One worker, after both wave-5 steps |
| 7 | 8 | One worker; final deletion and import enforcement |
| 8 | 9 | Independent acceptance and review |

If a wave-5 worker needs an API change in `internal/text` or a file owned by the
other worker, stop and serialize that change before continuing. Shared default
theme files and shared test harnesses have one named owner in each wave.

## Checks for every step

Every step runs its named behavioural tests plus `go test -race -count=1 ./...`,
`golangci-lint run ./...` and
`go -C tools run ./unusedapi -baseline ../.unusedapi-baseline.txt ..`. Every step
also records six-run medians for the cold About and CharSelect commands in step
9 and compares them with the same-fixture baseline; a regression stops the
migration. From step 1 onward,
`go test -race -count=6 -run="^TestTextSystemShutdown$" ./internal/text/` must
finish without a crash, open-face warning or skipped quit.

Steps 1–4 cannot make markup About first-frame complete before its text path has
migrated, so they require the existing cold-open behaviour and upload count not
to regress. Step 5 adds `TestAboutFirstFrameComplete`; steps 5–9 must pass it.
Step 7 adds the equivalent chatbox check. This is the order of the acceptance
tests, not a reason to skip the race, benchmark or shutdown checks in any step.

## Steps

### 1. Text lifetime and measurement

**Files**

- Add `internal/text/system.go`, `fontdata.go`, `faces.go`, `measure.go`,
  `worker.go` and their behavioural tests.
- Extend `internal/ttf` only with the binding calls needed for metrics and
  thread-owned faces.
- Wire `cmd/asyncao/main.go`, `internal/platform/host/host.go`,
  `internal/ui/app.go`, `internal/ui/app_construction.go`,
  `internal/render/viewport.go`, `internal/render/text.go`,
  `internal/render/animtext.go`, `internal/render/emoji.go` and
  `internal/ui/themerowpitch.go`.
- Update `CLAUDE.md` rule 1 and the package map to allow `internal/text` to
  import the bindings. The final “only TTF importer” wording lands in step 8.

**Work**

- Construct one system after the renderer exists and inject it through `Deps`
  and the render constructors. `New` calls `TTF_Init`; `Close` is deferred after
  all UI and render users have closed.
- Move shared font bytes, generation counts, main/worker face sets and
  `Measure` into `internal/text`. Open each face on its owning locked thread.
- Convert `FontLineSpacing` callers to the returned metrics, including Qt row
  pitch behaviour. Update test constructors in the same step.
- Add no shape, atlas or draw export yet; step 2 adds each with its caller.

**Delete**

- `TTF_Init`/`TTF_Quit` and the `internal/ttf` import from `platform/host`.
- `internal/render/linespacing.go` and its face-based implementation. Replace
  its tests with public `text.Measure` behaviour tests; do not keep a forwarding
  helper.
- The unused face-based `fontLineH` helper in `internal/ui/musicheader.go`.

**Acceptance**

- `TestMeasureUsesOpeningThread`: an injected fake binding fails any measure or
  close called off the opening thread; the public `Measure` and `Close` calls
  must succeed.
- `TestFontDataGenerationInvalidatesMeasure`: old generations cannot answer a
  new style, and bytes stay alive until every face using them closes.
- `TestTextSystemShutdown`: repeated open/measure/close cycles leave zero open
  faces and exit cleanly.
- Existing line-spacing, row-pitch, animated-text and theme-metric behaviour is
  unchanged.

### 2. Glyph runs, atlas, effects and render chat

**Files**

- Add `internal/text/shape.go`, `run.go`, `atlas.go`, `draw.go`, `effects.go`,
  `emoji.go` and tests; extend `internal/ttf` with the custom text-engine
  binding and `TTF_GetGlyphImageForIndex`.
- Migrate `internal/render/text.go`, `glyphcache.go`, `animtext.go`, `emoji.go`,
  `chatbox.go`, `rowpitch.go`, `viewport.go`, `viewportchat.go` and their tests.
- Update render constructors and callers in `cmd/asyncao` and `internal/ui` in
  the same step.

**Work**

- Implement the custom engine, baseline correction, shape cache, thread-bound
  glyph rasterisation, page packing/LRU and reusable quad scratch.
- Move message wrapping, per-rune advances, typewriter reveal, colour spans,
  animated effects and emoji routing to glyph runs. Add shadow, gradient and
  outline paint here because render chat is their first production caller.
- Optimize the spike before migrating call sites: cached run/page geometry and
  reusable scratch replace its per-draw maps and allocations. Record cold and
  warm shape, raster/upload and draw medians with the same fixture and flags.
- Uploads go only to atlas pages. A cold message may request work, but a settled
  frame performs no glyph rasterisation and allocates nothing on the draw path.

**Delete**

- `internal/render/glyphcache.go`, whole-label/message textures in
  `render/text.go`, the glyph-by-glyph texture path in `animtext.go`, and the
  separate render emoji raster cache.
- `RasterizeAnimated`'s face-based layout and `Warm`/`Draw` face and
  `GlyphCache` parameters. No compatibility wrapper retains the old API.

**Acceptance**

- `TestShapeCachesByTextAndStyle`, `TestFallbackGlyphBaseline`,
  `TestAtlasPageCapsAndLRU`, `TestAtlasEvictionHealsRun`,
  `TestColourEmojiAtlasGlyph`, and `TestTextEffectsUseGlyphRuns`.
- Existing `TestRasterizeAnimatedLayout`, `TestRasterizeAnimatedColors`,
  `TestRasterizeAnimatedPerRuneFonts`,
  `TestRasterizeAnimatedNonUniformAdvance`,
  `TestRasterizeAnimatedBaseline`, chat wrapping, selection and reveal tests
  pass through the public run API.
- `TestMessageWarmDrawAllocs` remains at zero; page and queue overflow tests
  prove every new cap.
- The optimized spike and the About/CharSelect medians below show no regression.
  Otherwise stop for a maintainer decision.

### 3. Font database and fallback discovery

**Files**

- Move `internal/uikit/fontdb.go` and the coverage/script parts of
  `internal/uikit/fonts_script.go` into `internal/text`.
- Migrate `internal/ui/fontdatabase.go`, `fontfallback.go`,
  `app_construction.go`, `app.go`, `fontpicker.go`, `fontwarndialog.go`,
  `dyslexia_font.go` and their tests.

**Work**

- Move the asynchronous family/style index, coverage cache, file loading and
  missing-rune discovery into `internal/text`. Inject OS folders, theme folders,
  preferred families and preference changes from the composition root/UI.
- Deliver immutable font bytes and generations to the face sets. Broad fallback,
  CJK, emoji and discovered faces retain their current order and one-shot wake
  behaviour. Disk reads and coverage waits stay off the render thread.

**Delete**

- `uikit.FontDatabase`, its duplicate coverage caches, the UI discovery
  goroutine/channels and the old fallback result caches. Update all types and
  tests to `text.FontDatabase`; no alias or forwarding wrapper remains.
- Duplicate script/coverage helpers whose callers have moved. Leave only helpers
  still used by an unmigrated path, and delete those in their own step.

**Acceptance**

- Existing font database order, collection, nested-folder, theme-folder,
  dyslexia, CJK and missing-font warning tests pass unchanged in behaviour.
- `TestMissingRuneLoadsOneFace`, `TestFontDiscoveryCaps`,
  `TestFallbackOrderUnchanged`, and `TestFontLoadWakesIdleScreen` pass.
- Race runs show no file, coverage map or generation accessed without its owner.

### 4. Kit labels, fields, ellipsis, markdown and emoji

**Files**

- Migrate `internal/uikit/fonts.go`, `fonts_ellipsis.go`, `fonts_emoji.go`,
  `text.go`, `text_measure.go`, `text_draw.go`, `text_ellipsis.go`,
  `text_emoji.go`, `text_markdown.go`, `fields_text.go`, `paint_draw.go`,
  `scale.go`, `uiwindow.go` and their tests.
- Convert kit callers to `text.Style`/`text.Run`; update `internal/ui` call sites
  that directly call the changed kit API.

**Work**

- Replace face-returning `Fonts` accessors with style resolution and shared
  measurement/shaping. Keep panel scope, logical versus device sizes, caret
  prefix widths, ellipsis, clipping, alpha, markdown and colour emoji behaviour.
- `Ctx` references the injected system but does not own or close it. Headless
  tests use the same public style/measure contract with a fake binding.
- Leave the asynchronous markup requests and their pending tables for step 5;
  do not build a second synchronous label cache beside them.

**Delete**

- `Fonts`' open-face sets, pointer-keyed pick/width maps, raster-byte map and
  emoji face map; `Text`'s synchronous label, width, row-label, emoji and
  markdown texture caches and their purge methods.
- Face-based label/field APIs and the old font-lifetime brackets. `Ctx.Destroy`
  no longer closes any font.

**Acceptance**

- Existing chrome fallback, baseline, ellipsis, field caret/selection, scale,
  markdown, emoji, invisible-rune and zero-allocation tests pass.
- `TestKitLabelMatchesGlyphRun`, `TestFieldCaretAndEllipsis`,
  `TestKitWarmDrawAllocs`, and `TestPanelScopeUsesStyle` pass.
- About paint behaviour and allocation gates remain green.

### 5. Markup text and raster workers (parallel with step 6)

**Files**

- Migrate `internal/ui/markup.go`, markup font/measure tests and About/CharSelect
  markup call sites; `internal/uikit/text_raster.go`, the text parts of
  `raster.go`, `paint_draw.go`, preparation code and their tests/benchmarks.
- Do not edit step 6's legacy UI/theme files or `internal/text` in this wave.

**Work**

- Send style and font-data IDs to the shared shaping workers. Workers return
  glyph runs or glyph pixels, not opened faces or label-sized textures.
- Land completed runs by generation on the render thread. Atlas upload is
  bounded per frame; layout uses shared metrics immediately and invalidates only
  affected text when a font generation arrives.
- Keep image decoding, screen compilation, reload and non-text effect work in
  `MarkupServices`; remove only its text work.

**Delete**

- `uikit.TextRasterizer`, `TextRequest`/`TextResult`, markup text channels,
  `markupRasterKind`'s text case, markup logical/device `*ttf.Font` pairs,
  `openMarkupFont`/`closeFont`, pending text rasters, deferred label uploads and
  the label atlas in `uikit.Text`.
- `MarkupServices.Face` and other face-returning font-source methods. The paint
  path consumes styles/runs directly; no adapter returns a face to the old API.

**Acceptance**

- `TestAboutFirstFrameComplete`: on the first cold About draw, every visible
  text operation has a run (fallback is allowed while a font loads), no text
  raster remains pending, and new uploads are atlas pages only.
- `TestMarkupRasterWorkersClosed`, `TestMarkupFontGenerationDropsOldRuns`,
  `TestMarkupMeasureMatchesRun`, and existing markup/font-arrival tests pass.
- About open is first-frame complete; repeated open/close does not strand a
  worker or a face.

### 6. Theme, panel and remaining legacy UI text (parallel with step 5)

**Files**

- Migrate `internal/ui/themefonts.go`, `themerowpitch.go`, `theme_layout.go`,
  `panelfonts.go`, `fontpicker.go`, `fontwarndialog.go`, `dyslexia_font.go`,
  `serverlist.go`, `screensooc.go`, `screensemote.go`, `qol.go`,
  `musicheader.go`, `logselect_wire.go`, `logsearch.go`, `logcolor.go`,
  `wardrobewin.go`, `fontpickdebug.go` and their tests.
- Do not edit step 5's markup/raster files, chatbox files or `internal/text` in
  this wave. Move any overlapping file to one worker before starting.

**Work**

- Resolve AO2 theme elements, user panel overrides and Qt row pitch into
  `text.Style` values off the render thread. Land generations and invalidate the
  affected runs.
- Convert theme canvas text, music marquee, server list, IC/OOC logs, emote and
  QoL panels, Wardrobe and the font debug readout to shared measure/shape/draw.
  Preserve per-element sizes, user zoom, ink colours and baseline rules.

**Delete**

- `themeElemSets`, logical/device face pairs, panel face pointers, per-screen
  font/width/raster caches, `elemFontFor`/`elemFontAtPct` face returns and the
  font debug API's dependence on face identity.
- Duplicate marquee, log-row, ellipsis and line-height raster helpers. Keep
  theme parsing and colour tables; they are not text raster caches.

**Acceptance**

- Existing theme-font binding, element order, point/pixel conversion, Qt row
  pitch, panel override, dyslexia, log wrap/selection, server-list and Wardrobe
  tests pass.
- `TestThemeFontMetricsAndRowPitch`, `TestPanelFontOverride`,
  `TestLogSelectionPrefixWidth`, `TestServerListEllipsis`, and
  `TestWardrobeRowText` pass through public style/run APIs.
- The themed courtroom zero-allocation draw tests remain at zero.

### 7. Chatbox drawing and chatbox skin fonts

**Files**

- Migrate `internal/ui/chatbox.go`, `chatbox_fonts.go`, `chatboxfit.go`,
  remaining chatbox calls in `theme_layout.go`, GIF/export call sites and their
  tests/benchmarks.

**Work**

- Replace `chatboxFontSource.faces` and `MarkupServices` font pairs with skin
  font-data IDs and `text.Style`. Share the markup worker and atlas from steps 2
  and 5; do not create a chatbox-specific worker or atlas.
- Keep canvas folding, maximum font size, wrap, pairing, showname/message ink,
  typewriter reveal and export scale behaviour.

**Delete**

- `chatboxFontSource.faces`, `customFace`'s open-font cache, its `close` face
  loop, chatbox-specific label/message rasters and any remaining chat font set
  in `uikit.Fonts`.

**Acceptance**

- Existing local skin font, canonical size, canvas fold, chatbox fit, pairing,
  GIF/export and emoji tests pass.
- `TestChatboxFontFallbackAndScale`, `TestChatboxFirstFrameComplete`, and
  `TestChatboxWarmDrawAllocs` pass.
- CharSelect and About medians show no regression; chatbox benchmarks use the
  same fixture and flags before and after.

### 8. Final deletion and import enforcement

**Files**

- Any remaining importer found by depguard, `CLAUDE.md`, `.golangci.yml`,
  `docs/ARCHITECTURE.md`, the package map, `.unusedapi-baseline.txt` and all
  remaining test harnesses.

**Work**

- Change rule 1 so only `internal/text` imports `internal/ttf`; other packages
  keep their existing SDL/mixer permissions. Add a depguard rule denying
  `github.com/SyntaxNyah/AsyncAO/internal/ttf` everywhere except
  `internal/text`, with **no test-file exclusion**.
- Move remaining test font opening and shutdown through the public text API or
  the internal text fake binding. Delete the old helpers rather than leaving a
  second test font system.
- Remove every old cache and compatibility method identified in steps 1–7.
  Update the unused-API baseline only by removing old entries; every new export
  already has a production caller.

**Delete**

- The last `internal/ttf` imports outside `internal/text` and the binding's own
  package, all depguard exceptions, and any empty files left by the migrations.

**Acceptance**

- `golangci-lint run ./...` proves the import boundary, including tests.
- `go -C tools run ./unusedapi -baseline ../.unusedapi-baseline.txt ..` passes
  and the baseline has shrunk.
- Full behavioural tests pass without source-scanning tests. The only permitted
  source gate remains the existing HDID exception, which this plan does not
  touch.

### 9. Full acceptance and independent review

Run on the same fixtures and flags for before and after, six counts, and report
medians rather than a single best run:

```bash
go test -race -count=1 ./...
go test -run=NONE "-bench=^BenchmarkAboutColdOpen$" -benchmem -count=6 ./internal/uikit/
go test -run=NONE "-bench=^BenchmarkAboutAppColdOpen$" -benchmem -count=6 ./internal/ui/
go test -run=NONE "-bench=^BenchmarkScreenSwitch$/^char_select$" -benchmem -count=6 ./internal/ui/
go test -run=NONE "-bench=^BenchmarkAboutAppScrollStep$" -benchmem -count=6 ./internal/ui/
go test -race -count=6 -run="^(TestTextSystemShutdown|TestAboutFirstFrameComplete|TestChatboxFirstFrameComplete)$" ./internal/text ./internal/ui/
gofmt -w . && go vet ./...
golangci-lint run ./...
go -C tools run ./unusedapi -baseline ../.unusedapi-baseline.txt ..
```

Required results:

- Every behavioural and allocation test passes; the race detector is clean.
- About cold open is first-frame complete and uploads only atlas pages. About
  and CharSelect medians do not regress against step 1's recorded baselines.
  The warm About command must complete; if it still times out, report that as a
  failed acceptance check rather than substituting a different benchmark.
- Six repeated shutdown runs close all workers and faces before `TTF_Quit`, with
  no heap corruption, skipped quit or open-face warning.
- The independent reviewer compares each step's diff with its requirements and
  only then ticks its Status box. The implementing worker does not tick boxes or
  write “done”, “verified” or “no slower” in this document.

## Current inventory to remove

The current tree has 35 production files containing `*ttf.Font`, plus font
index/discovery and lifecycle files. The step file lists above are the deletion
inventory; tests are migrated with their path. In particular, the old face
holders are:

- `internal/uikit`: `fonts.go`, `fonts_ellipsis.go`, `fonts_emoji.go`, `text.go`,
  `text_measure.go`, `text_draw.go`, `text_ellipsis.go`, `text_emoji.go`,
  `text_raster.go`, `fields_text.go`, `paint_draw.go`.
- `internal/render`: `text.go`, `glyphcache.go`, `animtext.go`, `emoji.go`,
  `linespacing.go`, `viewport.go`, `viewportchat.go`.
- `internal/ui`: `markup.go`, `chatbox.go`, `chatbox_fonts.go`, `chatboxfit.go`,
  `themefonts.go`, `themerowpitch.go`, `theme_layout.go`, `panelfonts.go`,
  `serverlist.go`, `screensooc.go`, `screensemote.go`, `qol.go`, `musicheader.go`,
  `logselect_wire.go`, `logsearch.go`, `logcolor.go`, `wardrobewin.go`,
  `fontpickdebug.go`.

Step 8 requires the actual importer list to be empty outside `internal/text`;
this inventory is a starting point, not a reason to leave an unlisted path.

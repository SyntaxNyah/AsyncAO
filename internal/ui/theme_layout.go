package ui

// The courtroom adopts a theme's courtroom_design.ini geometry when it has "courtroom" and "viewport" rects.
// Elements it omits fall back per widget; themes without those rects keep the classic layout.

import (
	"math"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// AO2 themes hide elements by placing them past the design bounds (11037 by convention, on either axis).
// Qt clipped overhanging children at the window edge, so scaled rects clamp into the courtroom area.
const (
	// minThemedElementPx rejects degenerate scaled rects: sloppy theme data, not a widget.
	minThemedElementPx = 6
	// logMergeOverlapFrac: IC and OOC log rects overlapping this much are one toggled widget (AO2's ooc_toggle), drawn
	// tabbed.
	logMergeOverlapFrac = 0.6
	// ao2MusicNameMarginPx is ScrollText's left/right inset, reserved on both sides. `leftMargin = height() / 3` runs
	// in the constructor at Qt's default 100x30 geometry and is never recomputed (scrolltext.cpp:10), so it is a hard
	// 10 px.
	ao2MusicNameMarginPx = 10
)

// clampRectInto shifts r inside bounds, shrinking only when r is larger; ok=false when r never intersected (hidden).
func clampRectInto(r, bounds sdl.Rect) (sdl.Rect, bool) {
	if _, hits := r.Intersect(&bounds); !hits {
		return sdl.Rect{}, false
	}
	if r.W > bounds.W {
		r.W = bounds.W
	}
	if r.H > bounds.H {
		r.H = bounds.H
	}
	if r.X < bounds.X {
		r.X = bounds.X
	}
	if r.Y < bounds.Y {
		r.Y = bounds.Y
	}
	if r.X+r.W > bounds.X+bounds.W {
		r.X = bounds.X + bounds.W - r.W
	}
	if r.Y+r.H > bounds.Y+bounds.H {
		r.Y = bounds.Y + bounds.H - r.H
	}
	return r, true
}

// rectOverlapFrac reports how much of the smaller rect lies inside the other (0..1).
func rectOverlapFrac(a, b sdl.Rect) float64 {
	sect, hits := a.Intersect(&b)
	if !hits {
		return 0
	}
	areaA := int64(a.W) * int64(a.H)
	areaB := int64(b.W) * int64(b.H)
	small := areaA
	if areaB < small {
		small = areaB
	}
	if small <= 0 {
		return 0
	}
	return float64(int64(sect.W)*int64(sect.H)) / float64(small)
}

// themeLayoutCache holds the window-scaled design rects, recomputed only when the window size or theme changes.
type themeLayoutCache struct {
	valid          bool
	winW, winH     int32
	designW        int32
	scaleX, scaleY float64 // per-axis: equal for Native/Letterbox/Crop/Custom, independent for Stretch
	// textPct is the chatbox text's canvas scale in integer percent, baked so a font size cannot wobble between frames.
	// 0 means no canvas, and textScalePct reads that as 100.
	textPct int
	// shownameExtra is `showname_extra_width` in window pixels, baked like textPct. AO2 does not scale it, but AO2's
	// scale factor is 1; ours is not, and an unscaled extra would widen the box by a different fraction of the art at
	// each size.
	shownameExtra int32
	offX, offY    int32
	// topOff is the app-chrome band above the canvas; in the key because live and export frames share this cache.
	topOff int32
	// tabStripW is the strip's intrinsic width at build time; in the key because the strip is sized by its chips, so a
	// tab change resizes it with no window, band, fit or theme change, and the themed editor's box must stay on the
	// widget.
	tabStripW int32
	// tabStripParked is tabStripThemeParked() at build time; in the key because it selects the strip's placement
	// (docked band or theme canvas) and can flip with no other key change, as when a zero-delta drag is discarded at
	// release.
	tabStripParked bool
	// area is the canvas: the scaled "courtroom" design rect at (offX, offY). Stored because the bars are not
	// symmetric.
	area sdl.Rect
	fit  int                 // ThemeFit mode it was built for (rebuild on change)
	r    map[string]sdl.Rect // scaled; absolute except showname/message (chatbox-relative)
	// ang holds each rotatable key's rotation angle byte, baked so the draw path never reads prefs; absent means angle
	// 0.
	ang map[string]uint8
	// toggleLabel holds each AO2 toggle's label shortened to its own rect (AO2's truncate_label_text). Baked because
	// truncation allocates and themes do declare rects too narrow; an absent key means the label fits.
	toggleLabel map[string]string
	// el is the baked, z-resolved, anchor-resolved free element array. Fixed and inline so the draw loop reads only
	// values, with no allocation per rebuild; a stock AO2 theme leaves elN 0 and pays nothing.
	el  [theme.ElementCap]bakedElement
	elN int
	// band[b] is the half-open index range into el for one theme.ElementBand, in ascending z, ties in declaration
	// order.
	band [theme.ElementBandCount]elemBandRange
	// condVal holds the distinct visible_when values, interned so visibility is an integer compare in the band loops.
	condVal [theme.ElementCap]string
	condN   int
	// condGen stamps this intern table: App's memo of live condition values must not survive a rebuild that re-interned
	// them.
	condGen uint64
}

// themeLayout builds the cache for a canvas in the full (w, h) box with no client chrome, for offscreen export frames.
func (a *App) themeLayout(w, h int32) *themeLayoutCache {
	return a.themeLayoutIn(w, h, 0)
}

// themeWindowLayout fits the canvas under the app-chrome band.
// Crop and Custom art may run behind the band, but in all modes no theme widget is laid out above it.
func (a *App) themeWindowLayout(w, h int32) *themeLayoutCache {
	return a.themeLayoutIn(w, h, a.topChromeH())
}

// invalidateThemeCanvases drops both scaled-geometry caches, the courtroom's and character select's.
// ThemeZoom and ThemePan are in neither key, so sites moving them must clear both; a rebuild is lazy, so this is free.
func (a *App) invalidateThemeCanvases() {
	a.themeLay.valid = false
	a.charSelLay.valid = false
}

// themeLayoutIn returns the cache for a (w, h) box with `top` px reserved, rebuilding when its key or the theme
// changes.
func (a *App) themeLayoutIn(w, h, top int32) *themeLayoutCache {
	lay := &a.themeLay
	fit := a.d.Prefs.Load().ThemeFit
	// Measured before the validity test because they are part of the key; neither can recurse into this rebuild.
	stripW := a.tabStripIntrinsicW()
	stripParked := a.tabStripThemeParked()
	if lay.valid && lay.winW == w && lay.winH == h && lay.topOff == top && lay.fit == fit &&
		lay.tabStripW == stripW && lay.tabStripParked == stripParked {
		return lay
	}
	*lay = themeLayoutCache{winW: w, winH: h, topOff: top, fit: fit, tabStripW: stripW, tabStripParked: stripParked}
	court, okCourt := a.themeRects["courtroom"]
	_, okVP := a.themeRects["viewport"]
	if !okCourt || !okVP || court.W <= 0 || court.H <= 0 {
		return lay
	}
	lay.designW = int32(court.W)
	// Shared with char select's canvas, which honours the same ThemeFit and must never round differently.
	f := a.fitDesignCanvas(int32(court.W), int32(court.H), w, h, top, fit)
	lay.scaleX, lay.scaleY = f.scaleX, f.scaleY
	// Rounded here so the chatbox's font resolution is integer arithmetic on every later frame.
	lay.textPct = canvasTextScalePct(f.scaleX, f.scaleY)
	// Scaled by scaleX because it is added to a width scaled by scaleX.
	// Floored at one pixel: rounding to zero would drop the skin swap and revert to the narrow art mid-message.
	if a.themeShownameExtra > 0 {
		lay.shownameExtra = int32(float64(a.themeShownameExtra) * f.scaleX)
		if lay.shownameExtra < 1 {
			lay.shownameExtra = 1
		}
	}
	lay.offX, lay.offY = f.area.X, f.area.Y
	lay.area = f.area
	// Widget bounds are the canvas minus any part above the band: Crop and Custom can raise the canvas past it, and a
	// widget clamped there is painted over and unclickable. Clamping offY instead would forbid Custom's upward pan.
	bounds := lay.area
	if bounds.Y < top {
		bounds.H -= top - bounds.Y
		bounds.Y = top
	}
	lay.r = make(map[string]sdl.Rect, len(a.themeRects))
	for key, r := range a.themeRects {
		if r.X > court.W || r.Y > court.H {
			continue // off-design = hidden (the 11037 convention, both axes)
		}
		sr := sdl.Rect{
			X: int32(float64(r.X) * lay.scaleX),
			Y: int32(float64(r.Y) * lay.scaleY),
			W: int32(float64(r.W) * lay.scaleX),
			H: int32(float64(r.H) * lay.scaleY),
		}
		// AO2 declares four coordinate systems in courtroom_design.ini. Only courtroom-relative rects become
		// window-absolute and clamp here; chatbox-, viewport- and music_display-relative rects are re-based by the
		// widget owning their parent.
		if themeSlotRel(key) == relCourtroom {
			sr.X += lay.offX
			sr.Y += lay.offY
			clamped, ok := clampRectInto(sr, bounds)
			if !ok {
				continue // never touched the stage: hidden
			}
			sr = clamped
			if sr.W < minThemedElementPx || sr.H < minThemedElementPx {
				continue // sloppy theme data, not a usable widget
			}
		}
		lay.r[key] = sr
	}
	// The tab strip is client chrome sized by its chips, so tabStripCacheRect overwrites the transform with the painted
	// rect, which the themed editor's drag, stacking, grip and reset all read. A degenerate strip drops the key:
	// nothing paints there.
	if _, present := a.themeRects[themeTabBarKey]; present {
		if strip, ok := a.tabStripCacheRect(lay, w, h, stripW, stripParked); ok {
			lay.r[themeTabBarKey] = strip
		} else {
			delete(lay.r, themeTabBarKey)
		}
	}
	// Read once on the cold rebuild; the R key invalidates, so rotation reaches the draw path without a per-frame prefs
	// read.
	if themeName, _ := a.d.Prefs.Load().Theme(); themeName != "" {
		lay.ang = a.d.Prefs.Load().ThemeRectRotationSnapshot(themeName)
	}
	a.bakeToggleLabels(lay)
	// Last in the rebuild: it reads the finished lay.r and rewrites it for every pane host.
	a.bakeThemeElements(lay)
	lay.valid = true
	return lay
}

// sessHasCCCC reports cccc_ic_support; AO2 shows or hides the pair, immediate and showname controls on it
// (courtroom.cpp:747-759), since a toggle for a field the wire drops does nothing.
func (a *App) sessHasCCCC() bool {
	return a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureCCCCIC)
}

// themedSwatchW is the swatch's bite off AO2's text_color rect; AO2 tints its combo box, but our hex wheel anchors on
// one.
const themedSwatchW = int32(14)

// themedToggles are AO2 checkbox rects whose labels may not fit. alt is the key's second spelling (AO2 probes
// "immediate" then "pre_no_interrupt", courtroom.cpp:1072); override is the asyncao_* rect, which wins when declared.
var themedToggles = [...]struct{ key, alt, override, label string }{
	{key: "pre", override: "asyncao_ic_pre", label: "Pre"},
	{key: "immediate", alt: "pre_no_interrupt", override: "asyncao_ic_immediate", label: "Immediate"},
	{key: "flip", label: "Flip"},
	{key: "additive", label: "Additive"},
	{key: "slide_enable", label: "Slide"},
	{key: "showname_enable", label: "Shownames"},
	{key: "guard", label: "Guard"},
}

// bakeToggleLabels shortens each toggle's label to its rect, once per cold rebuild.
func (a *App) bakeToggleLabels(lay *themeLayoutCache) {
	lay.toggleLabel = nil
	for _, t := range themedToggles {
		r, ok := themedToggleRect(lay, t.key, t.alt, t.override)
		if !ok {
			continue
		}
		short := uikit.TruncateLabelTo(t.label, a.ctx.Widgets.CheckboxLabelAvail(r), a.ctx.Text.Width)
		if short == t.label {
			continue // fits: leave the key absent so the draw site uses the constant
		}
		if lay.toggleLabel == nil {
			lay.toggleLabel = make(map[string]string, len(themedToggles))
		}
		lay.toggleLabel[t.key] = short
	}
}

// themedToggleRect resolves a toggle's rect: the asyncao_* override, then the AO2 key, then AO2's second spelling.
func themedToggleRect(lay *themeLayoutCache, key, alt, override string) (sdl.Rect, bool) {
	if override != "" {
		if r, ok := lay.rect(override); ok {
			return r, true
		}
	}
	if r, ok := lay.rect(key); ok {
		return r, true
	}
	if alt != "" {
		if r, ok := lay.rect(alt); ok {
			return r, true
		}
	}
	return sdl.Rect{}, false
}

// themedToggleLabel is the baked label for key, or the constant when it fits.
func (lay *themeLayoutCache) themedToggleLabel(key, full string) string {
	if s, ok := lay.toggleLabel[key]; ok {
		return s
	}
	return full
}

// themeCanvasFit is where one design canvas lands in a window box: per-axis scale and the scaled, centred rect.
type themeCanvasFit struct {
	scaleX, scaleY float64
	area           sdl.Rect
}

// fitDesignCanvas places a design canvas in the (w, h) box with `top` px reserved, under ThemeFit mode `fit`.
// Shared by the courtroom and char select (setFixedSize(f_charselect.width, f_charselect.height), charselect.cpp:83).
func (a *App) fitDesignCanvas(designW, designH, w, h, top int32, fit int) themeCanvasFit {
	// A band taller than the window would invert the box, so floor the height; minThemedElementPx then hides the
	// widgets.
	availH := h - top
	if availH < 1 {
		availH = 1
	}
	var f themeCanvasFit
	// Native only shrinks; Stretch fills each axis; Crop scales up and overflows; Letterbox scales down with bars.
	sx, sy := float64(w)/float64(designW), float64(availH)/float64(designH)
	switch fit {
	case config.ThemeFitNative:
		// Stock AO2 never scales: setFixedSize makes the window the canvas (charselect.cpp:83, set_courtroom_size()).
		// Our window is resizable, so scale is 1.0 and only shrinks, because MinWindowW/H is below several themes'
		// design sizes.
		s := math.Min(1, math.Min(sx, sy))
		f.scaleX, f.scaleY = s, s
	case config.ThemeFitStretch:
		f.scaleX, f.scaleY = sx, sy
	case config.ThemeFitCrop:
		s := math.Max(sx, sy)
		f.scaleX, f.scaleY = s, s
	case config.ThemeFitCustom:
		s := math.Min(sx, sy) * float64(a.d.Prefs.Load().ThemeZoom()) / 100 // manual zoom over the fit
		f.scaleX, f.scaleY = s, s
	default: // ThemeFitLetterbox
		s := math.Min(sx, sy)
		f.scaleX, f.scaleY = s, s
	}
	f.area.W = int32(float64(designW) * f.scaleX)
	f.area.H = int32(float64(designH) * f.scaleY)
	f.area.X = (w - f.area.W) / 2
	// Centred under the band. Crop and Custom overflow on purpose; each caller's clamp keeps its widgets out of the
	// band.
	f.area.Y = top + (availH-f.area.H)/2
	if fit == config.ThemeFitCustom { // pan to crop where you like
		px, py := a.d.Prefs.Load().ThemePan()
		f.area.X += int32(px) * w / 100
		f.area.Y += int32(py) * availH / 100
	}
	return f
}

// angle returns a key's baked rotation angle in degrees (0 = unrotated, the plain Copy path).
func (l *themeLayoutCache) angle(key string) float64 {
	if l.ang == nil {
		return 0
	}
	b, ok := l.ang[key]
	if !ok || b == 0 {
		return 0
	}
	return config.RotationByteToDeg(b)
}

// textScalePct is the chatbox text's canvas scale in percent, or DefaultScalePct for a cache that never carried a
// canvas.
func (l *themeLayoutCache) textScalePct() int {
	if l.textPct <= 0 {
		return uikit.DefaultScalePct
	}
	return l.textPct
}

// shownameExtraPx is `showname_extra_width` in window pixels; zero means the theme declared none, or no canvas.
func (l *themeLayoutCache) shownameExtraPx() int32 { return l.shownameExtra }

// rect fetches a usable scaled rect; absent when the theme hides or omits it.
func (l *themeLayoutCache) rect(key string) (sdl.Rect, bool) {
	r, ok := l.r[key]
	if !ok || r.W <= 0 || r.H <= 0 {
		return sdl.Rect{}, false
	}
	return r, true
}

// drawScreenBackdrop paints a theme screen background stretched to the window, or the flat client color.
func (a *App) drawScreenBackdrop(w, h int32, stem string) {
	c := a.ctx
	dst := sdl.Rect{X: 0, Y: 0, W: w, H: h}
	// A busy AO2 lobbybackground often makes our server list unreadable, so the plain backdrop is the default.
	if stem == "lobbybackground" && a.d.Prefs.Load().PlainLobby {
		c.Draw.Fill(dst, uikit.ColBackground)
		return
	}
	if page, ok := a.themePage(stem); ok {
		c.Draw.TextureRotated(a.themeFrame(page), dst, a.themedRotationDeg(stem))
		return
	}
	c.Draw.Fill(dst, uikit.ColBackground)
}

// drawThemeButton draws the theme's art when resident (hover = accent border), else the kit's chip button; reports
// clicks.
func (a *App) drawThemeButton(id uikit.WidgetID, key, label string, r sdl.Rect) bool {
	c := a.ctx
	if page, ok := a.themePage(themeBtnStem(key)); ok {
		// Only the art rotates: the hover border and hit test stay the un-rotated rect.
		c.Draw.TextureRotated(a.themeFrame(page), r, a.themedRotationDeg(key))
		press := c.Input.Pressable(id.With(key), r, uikit.PressOpts{})
		if press.Hover {
			c.Draw.Border(r, uikit.ColAccent)
		}
		return press.Clicked
	}
	return c.Widgets.Button(id.With(key), r, label)
}

// drawThemedSFXPicker draws the per-message SFX dropdown, shared by the themed IC row's crammed and theme-placed paths.
func (a *App) drawThemedSFXPicker(rect sdl.Rect) {
	c := a.ctx
	if next, changed := c.Dropdowns.Show(uikit.ID("sfxdd"), rect, a.activeScreen().sfxChoices, a.draftRef().SFXChoice); changed {
		a.applySFXPick(next) // pick + audition + focus bounce (icsfx.go; courtroom.cpp:5498-5502)
	}
	a.sfxRowRightClickPreview()
	c.Tips.TooltipAfter(uikit.ID("sfxdd-tip"), rect, "Sound for your NEXT message — 'auto' uses the emote's own sound, or pick one to override. Right-click a row to hear it without picking it. Extras → SFX Browser for favourites & any sound by name.")
}

// Themed panel body metrics. A theme's rect is the whole widget, but the shared draw helpers start content at list.X/Y
// because the classic path insets first, so the themed path insets itself and reserves room for its chip strip.
const (
	// themedLogInsetPx is Qt's QTextDocument::documentMargin, the only inset left on AO2's frameless chatlogs
	// (courtroom.cpp:828, courtroom.cpp:835); the list bodies share it so logs and lists match.
	themedLogInsetPx = int32(4)
	// themedChipH is the chip strip's height; AO2 has no toggle rects for our extra tabs (Notes, Players), so chips sit
	// inside.
	themedChipH = int32(22)
	// themedChipGap separates two chips in the strip, and the strip from the body.
	themedChipGap = int32(4)
	// themedStripH is the chips plus one gap, measured from insetThemedBody(rect): insetting after offsetting would
	// double it.
	themedStripH = themedChipH + themedChipGap
	// themedLogTabW fits the short "IC" / "OOC" chip labels.
	themedLogTabW = int32(44)
	// themedNotesTabW fits the longer "Notes" label in the same strip.
	themedNotesTabW = int32(56)
	// themedListTabW fits "Music" / "Areas".
	themedListTabW = int32(60)
	// themedPlayersTabW fits the longest label in the list strip, "Player List".
	themedPlayersTabW = int32(96)
)

// insetThemedBody applies themedLogInsetPx to a themed panel body before a shared draw helper.
// The right edge stays put: Qt keeps a scrollbar flush at the widget's right edge, and wrapW already reserves a margin.
// A rect too small for the margin is returned untouched, because an inverted rect draws worse than a flush one.
func insetThemedBody(r sdl.Rect) sdl.Rect {
	if r.W <= themedLogInsetPx || r.H <= 2*themedLogInsetPx {
		return r
	}
	r.X += themedLogInsetPx
	r.W -= themedLogInsetPx
	r.Y += themedLogInsetPx
	r.H -= 2 * themedLogInsetPx
	return r
}

// drawCourtroomThemed is the design-driven courtroom; behavior is shared with the classic path.
func (a *App) drawCourtroomThemed(w, h int32, lay *themeLayoutCache) {
	c := a.ctx
	scr := a.activeScreen()
	// Layout edit mode keeps every widget below inert; the editor overlay paints and interacts at the very end.
	a.layoutEditFence(w, h)
	// A theme's optional "asyncao_toolbox" rect anchors the compact toolbox for the whole pass.
	// The toolbox draws post-court, so the flag must outlive this function and is cleared in app.go.
	if tr, ok := lay.rect("asyncao_toolbox"); ok {
		a.toolboxThemeRect, a.toolboxThemeRectOn = tr, true
	} else {
		a.toolboxThemeRectOn = false
	}
	// Occlude what the toolbox strip covers before any themed widget draws, because occlusion is read at hit-test time.
	// drawCompactToolboxInPass replays this frame's decision rather than re-deriving it, so occlusion and pixels agree.
	a.fenceCompactToolbox(w, h)
	a.themedExtrasHint() // one-time-per-session: point players at the Extras box

	// Letterbox fill, then the theme's window art over the design area.
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, uikit.ColBackground)
	court := lay.area
	if page, ok := a.themePage("courtroombackground"); ok {
		c.Draw.TextureRotated(a.themeFrame(page), court, a.themedRotationDeg("courtroombackground"))
	} else {
		c.Draw.Fill(court, uikit.ColPanel)
	}
	// Resolved once for the whole pass: a mid-pass change would make one band's decoration disagree with another's.
	a.refreshElementConditions(lay)

	// Band 1 of 3: above the courtroom backdrop, below every widget.
	a.drawElementBands(lay, theme.BandBackdrop)

	vp, _ := lay.rect("viewport")
	c.Draw.Fill(vp, sdl.Color{R: 0, G: 0, B: 0, A: 255})
	a.renderViewportZoomed(uikit.ID("App.drawCourtroomThemed/renderViewportZoomed"), vp)
	inChat := false
	if box, ok := lay.rect("ao2_chatbox"); ok {
		inChat = c.Input.Hovering(box)
	}
	a.handleViewportZoom(vp, inChat)
	if a.activeScreen().vpZoom <= 1 {
		a.handleSpriteDrag(vp)
		a.handleSpriteHide(vp) // right-click → hide-sprite confirm (default ON)
	}
	a.handleHotkeys()

	// Chatbox at its design rect; the overlay when the theme has none.
	sc := a.renderScene()
	if box, ok := lay.rect("ao2_chatbox"); ok {
		a.drawChatbox(sc, chatboxSpec{vp: vp, lay: lay, box: box})
	} else {
		a.drawChatbox(sc, chatboxSpec{vp: vp})
	}
	a.drawCourtOverlays(vp, lay)

	// Band 2 of 3: over the viewport and chatbox, behind the logs and panels.
	// Before the modal return because it dresses the stage, which stays on screen under a modal.
	a.drawElementBands(lay, theme.BandMid)

	// Same modal list and editor guard as the classic path: with an editor armed, returning here would leave it undrawn
	// while its input blocking had already killed the modal's buttons.
	if !a.modalReturnSkippedWhileEditing() && a.drawCourtroomModals(w, h) {
		return
	}

	// Themes that stack the IC and OOC logs on one rect meant one toggled widget (AO2's ooc_toggle), so draw them
	// tabbed. ms_chatlog is not a server_chatlog alias: AO2 places the debug log there (courtroom.cpp:831), and a theme
	// declaring only it gets no server chatlog, because set_size_and_pos hides a widget whose rect is missing
	// (courtroom.cpp:1334-1338).
	icRect, okIC := lay.rect("ic_chatlog")
	oocRect, okOOC := lay.rect("server_chatlog")
	merged := okIC && okOOC && rectOverlapFrac(icRect, oocRect) >= logMergeOverlapFrac
	if merged && !a.panelHidden(panelLog) {
		// One inset for the whole panel, so chips and list share the theme's margin and the gap is exactly
		// themedChipGap.
		panelBody := insetThemedBody(icRect)
		// fitThemedChips owns the strip's geometry: a theme's narrow log rect would overflow a straight line of chip
		// constants.
		chips, n := fitThemedChips(panelBody, themedLogViews[:], themedLogViews[:], scr.logTab)
		for i := int32(0); i < n; i++ {
			if c.Widgets.Button(uikit.ID("App.drawCourtroomThemed").With(chips[i].label).At(int(i)), chips[i].r, chips[i].label) {
				scr.logTab = chips[i].tab
			}
		}
		inner := themedStripBody(panelBody, n)
		switch scr.logTab {
		case logTabOOC:
			a.drawOOCLogList(inner, true)
		case logTabNotes:
			a.drawNotesTab(uikit.ID("App.drawCourtroomThemed/drawNotesTab"), inner)
		default:
			a.drawICLogList(inner, true)
		}
	} else if okIC && !a.panelHidden(panelLog) {
		a.drawICLogList(insetThemedBody(icRect), true)
	}
	// ooc_toggle swaps server chat for the debug log (on_ooc_toggle_clicked, courtroom.cpp:5197), which draws at
	// ms_chatlog. A theme declaring only one of the two rects gets only that panel.
	dbgRect, okDbg := lay.rect("ms_chatlog")
	showDebug := scr.debugOOC && okDbg
	if okOOC && !merged && !showDebug && !a.panelHidden(panelOOC) {
		a.drawOOCLogList(insetThemedBody(oocRect), true)
	}
	if showDebug && !a.panelHidden(panelOOC) {
		a.drawThemedDebugLog(insetThemedBody(dbgRect))
	}
	if tr, ok := lay.rect("ooc_toggle"); ok && !a.panelHidden(panelOOC) {
		// The label names the panel on screen, not what the click does (AO2 writes "Server" under server chat,
		// courtroom.cpp:1014). Inert without an ms_chatlog rect: toggling would just blank the panel.
		if c.Widgets.Button(uikit.ID("App.drawCourtroomThemed/#579"), tr, scr.oocToggleLabel()) && okDbg {
			scr.debugOOC = !scr.debugOOC
			scr.debugOOCScroll = 0
		}
	}
	// OOC inputs draw wherever the theme put them: merged tabs still need a send box.
	if !a.panelHidden(panelOOC) {
		if in, ok := lay.rect("ooc_chat_message"); ok {
			var send bool
			a.draftRef().OOC, send = c.Fields.TextField(oocFieldID, in, a.draftRef().OOC, "OOC chat...")
			if send {
				a.submitOOC()
			}
			a.recallOOC() // Up/Down recall recently-sent OOC lines when the themed field is focused
			a.noteOOCField(oocFieldID, in)
		}
		if nameR, ok := lay.rect("ooc_chat_name"); ok {
			a.ensureNameOpts()
			dd := int32(0)
			if len(a.nameOpts) > 1 && nameR.W > 60 { // tiny ▾ picker, fitted inside the theme's box
				dd = 20
				nameR.W -= dd + 2
			}
			// Tab-local like the classic OOC box: the saved default is only the Settings field, so a name here can't
			// follow to other tabs.
			onP, onE := a.ctx.Fonts.ICFields(a.draftRef().OOCName) // CJK-safe OOC name (ASCII stays fast path)
			a.draftRef().OOCName, _ = c.Fields.TextFieldEmoji(oocNameFieldID, nameR, a.draftRef().OOCName, "OOC name", onP, onE)
			if name := a.pickNameDropdown(uikit.ID("oocpick"), sdl.Rect{X: nameR.X + nameR.W + 2, Y: nameR.Y, W: dd, H: nameR.H}); name != "" {
				a.draftRef().OOCName = name
			}
		}
	}

	// music_search is its own rect in AO2, a frameless QLineEdit outside the track list (courtroom.cpp:219-222).
	searchExternal := false
	if r, ok := lay.rect("music_search"); ok && !a.panelHidden(panelLog) {
		searchExternal = true
		scr.musicSearch, _ = c.Fields.TextField(uikit.ID("musicsearch"), r, scr.musicSearch, "Search")
	}
	// Drawn before the panel so it can drop its own row, which depends on whether the name drew, not the plate art.
	nameDrew := false
	if !a.panelHidden(panelLog) {
		nameDrew = a.drawThemedMusicPlate(lay)
	}
	// switch_area_music is AO2's "A/M" button (courtroom.cpp:1060-1061); ui_area_list shares the music_list rect
	// (:864). When placed, the chip strip drops its Music and Areas chips as duplicates (themedListStrip); the roster
	// chip stays unless the theme declares player_list, because it is otherwise the only way to reach the roster.
	if r, ok := lay.rect("switch_area_music"); ok && !a.panelHidden(panelLog) {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/switch_area_music"), "switch_area_music", "A/M", r) {
			scr.logTab = themedSwitchAreaMusic(scr.logTab)
		}
	}

	// The roster draws at `player_list` when declared, AO2's own key (courtroom.cpp:879), separate from the music_list
	// rect that ui_music_list (:867) and ui_area_list (:864) share; otherwise it shares music_list, as AO2's area list
	// does.
	rosterOwnRect := false
	if r, ok := lay.rect("player_list"); ok && !a.panelHidden(panelLog) {
		a.drawPlayerList(uikit.ID("App.drawCourtroomThemed/drawPlayerList"), insetThemedBody(r))
		rosterOwnRect = true
	}

	// Music / Areas (and the roster, unless it drew at its own rect) share music_list: AO2 toggles them; we chip.
	if r, ok := lay.rect("music_list"); ok && !a.panelHidden(panelLog) {
		// One inset for chips and body, as in the log panel above, so logs and lists match.
		panelBody := insetThemedBody(r)
		// The strip carries only what AO2's buttons cannot reach: the roster alone when switch_area_music drew, else
		// all three.
		chips, n := fitThemedChips(panelBody, themedListStrip(lay), themedListViews[:], scr.logTab)
		for i := int32(0); i < n; i++ {
			if c.Widgets.Button(uikit.ID("App.drawCourtroomThemed").With(chips[i].label).At(int(i)), chips[i].r, chips[i].label) {
				scr.logTab = chips[i].tab
			}
		}
		inner := themedStripBody(panelBody, n)
		switch {
		case scr.logTab == logTabAreas:
			a.drawAreaList(uikit.ID("App.drawCourtroomThemed/drawAreaList"), inner, true)
		case scr.logTab == logTabPlayers && !rosterOwnRect:
			a.drawPlayerList(uikit.ID("App.drawCourtroomThemed/drawPlayerList"), inner)
		default:
			// rosterOwnRect lands here on purpose: a second drawPlayerList would fight the first over the shared scroll
			// and drag ids.
			a.drawMusicList(uikit.ID("App.drawCourtroomThemed/drawMusicList"), inner, true, searchExternal, nameDrew)
		}
	}
	// AO2 declares these six volume rects outside music_list, and each resolves on its own.
	a.drawThemedVolumeSliders(lay)

	// ao2_ic_chat_message is a bar of its own in every AO2 theme, with each IC control at its own rect on the rows
	// below. Each resolves through themedToggleRect; a theme declaring none draws nothing, as AO2 does
	// (courtroom.cpp:1334).
	if in, ok := lay.rect("ao2_ic_chat_message"); ok {
		var send bool
		icPrimary, icEmoji := a.ctx.Fonts.ICFields(a.draftRef().IC) // #M5: show typed emoji/unicode, not tofu
		// AO2's own placeholder (courtroom.cpp ui_ic_chat_message). The counter band is declared before the field so
		// text clips short of it.
		counterOn := a.d.Prefs.Load().MessageCounter
		c.Fields.ReserveTail(icFieldID, a.icFieldTailReserve(counterOn))
		a.draftRef().IC, send = c.Fields.TextFieldEmoji(icFieldID, in, a.draftRef().IC, "Message in-character", icPrimary, icEmoji)
		a.recallIC() // #8: Up/Down recall recently-sent lines when the IC field is focused
		a.drawMsgCounter(in, counterOn)
		// Mirrors the classic send site: layers block the mouse, so this separately keeps Enter out of a removed room.
		if send && !a.serverNoticeDlg.open {
			a.sendIC()
		}
	}

	// text_color (AO2 ui_text_color, courtroom.cpp:1138): swatch + dropdown.
	if r, ok := themedToggleRect(lay, "text_color", "", "asyncao_ic_color"); ok {
		icSel, sw := a.icColorSelected()
		swatch := sdl.Rect{X: r.X, Y: r.Y, W: themedSwatchW, H: r.H}
		c.Draw.Fill(swatch, sw)
		c.Draw.Border(swatch, uikit.ColPanelHi)
		a.activeScreen().icSwatchRect = swatch // the free-hex wheel anchors here (v1.52.0)
		if a.draftRef().ICCustomOn && c.Input.Pressable(uikit.ID("App.drawCourtroomThemed/swatch"), swatch, uikit.PressOpts{}).Clicked {
			a.activeScreen().showICColorWheel = !a.activeScreen().showICColorWheel // re-open to adjust (same as the classic row)
		}
		// Freeze the IC field's selection so a picked colour can wrap it (AO2's on_text_color_changed).
		a.captureICColorSel()
		dd := sdl.Rect{X: r.X + themedSwatchW, Y: r.Y, W: r.W - themedSwatchW, H: r.H}
		if next, changed := c.Dropdowns.Show(icColorDDID, dd, icColorChoices, icSel); changed {
			a.applyICColorPick(next)
		}
	}

	// pre (AO2 ui_pre, courtroom.cpp:1065) follows each emote pick; unchecked forces idle at the send site, skipping
	// the intro.
	if r, ok := themedToggleRect(lay, "pre", "", "asyncao_ic_pre"); ok && !a.panelHidden(slotICPre) {
		// ui_pre focuses the IC input (courtroom.cpp:502), the same wiring as the classic row.
		a.draftRef().ICPreanim = a.bounceOnToggle(c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#710"), r, lay.themedToggleLabel("pre", "Pre"), a.draftRef().ICPreanim), a.draftRef().ICPreanim)
		c.Tips.Tooltip(r, "Pre: play this emote's pre-animation before the line. Follows each emote you pick; uncheck to skip an emote's intro.")
	}

	// immediate (AO2 ui_immediate, courtroom.cpp:1072-1084) reads "immediate", then "pre_no_interrupt"; aceattorney2x
	// declares only the latter. AO2 hides it when the server lacks cccc_ic_support, since the field only exists there
	// (courtroom.cpp:747-759).
	if r, ok := themedToggleRect(lay, "immediate", "pre_no_interrupt", "asyncao_ic_immediate"); ok && a.sessHasCCCC() {
		a.draftRef().ICImmediate = c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#718"), r, lay.themedToggleLabel("immediate", "Immediate"), a.draftRef().ICImmediate)
		c.Tips.Tooltip(r, "Immediate: the preanim plays without holding back the text")
	}

	// flip (AO2 ui_flip, courtroom.cpp:1629-1636) shows only when the server advertises FLIPPING. It mirrors
	// the draft's Flip, and is left alone when hidden because flip is real pair state that parks per tab.
	if r, ok := themedToggleRect(lay, "flip", "", ""); ok &&
		!a.panelHidden(slotICFlip) && a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureFlipping) {
		a.draftRef().Flip = a.bounceOnToggle(c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#726"), r, lay.themedToggleLabel("flip", "Flip"), a.draftRef().Flip), a.draftRef().Flip) // ui_flip → focus_ic_input (courtroom.cpp:503)
		c.Tips.Tooltip(r, "Flip: mirror your character's emotes. Same setting as the Pair panel's flip toggle.")
	}

	// additive (AO2 ui_additive, courtroom.cpp:1089): the next message appends to your last. Forced off whenever
	// hidden, so a stale check cannot ride a message; applyAO2DefaultRects always supplies the rect, so the feature and
	// pref tests decide.
	if r, ok := themedToggleRect(lay, "additive", "", ""); ok &&
		a.activeState().sess != nil && a.activeState().sess.Features.Has(protocol.FeatureAdditive) && a.d.Prefs.Load().AdditiveText {
		a.draftRef().ICAdditive = a.bounceOnToggle(c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#735"), r, lay.themedToggleLabel("additive", "Additive"), a.draftRef().ICAdditive), a.draftRef().ICAdditive) // :504 → :6572
		c.Tips.Tooltip(r, "Additive: this message adds to your last one instead of replacing it (2.8 narration-style RP).")
	} else {
		a.draftRef().ICAdditive = false
	}

	// slide_enable (AO2 ui_slide, courtroom.cpp:1096): the send site clears it, since "Slides can't be sticky for
	// nausea reasons" (courtroom.cpp:2362).
	if r, ok := themedToggleRect(lay, "slide_enable", "", ""); ok {
		a.draftRef().ICSlide = a.bounceOnToggle(c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#744"), r, lay.themedToggleLabel("slide_enable", "Slide"), a.draftRef().ICSlide), a.draftRef().ICSlide) // ui_slide_enable → focus_ic_input (courtroom.cpp:506)
		c.Tips.Tooltip(r, "Slide: the character slides into position for this message instead of cutting.")
	}

	// showname_enable: AsyncAO stores the inverse (ForceCharNames), so the checkbox reads and writes the negation.
	if r, ok := themedToggleRect(lay, "showname_enable", "", ""); ok {
		show := !a.d.Prefs.Load().ForceCharNames
		if next := c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#751"), r, lay.themedToggleLabel("showname_enable", "Shownames"), show); next != show {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					ForceCharNames =

					!next

			})

			// Push the live room too: nothing re-reads the pref until an unrelated applyPrefsToRoom.
			if a.activeState().room != nil {
				a.activeState().room.ForceCharNames = !next
			}
		}
		c.Tips.Tooltip(r, "Shownames: show players' custom shownames. Off falls back to character names, which makes impersonation obvious.")
	}

	// guard (AO2 ui_guard, courtroom.cpp:1092) silences modcall alerts for this session; mod-only, as in AO2.
	if r, ok := themedToggleRect(lay, "guard", "", ""); ok && a.amIMod() {
		a.activeState().modcallGuard = c.Widgets.CheckboxIn(uikit.ID("App.drawCourtroomThemed/#773"), r, lay.themedToggleLabel("guard", "Guard"), a.activeState().modcallGuard)
		c.Tips.Tooltip(r, "Guard: silence the modcall sound and window flash. The OOC line and the auto-clip still arrive.")
	}

	// realization (AO2 ui_realization, courtroom.cpp:1108) and screenshake (:1113) are toggles because AO2 arms them
	// for the next message; the send site clears them (courtroom.cpp:2328). AO2 uses the theme's art (setImage,
	// courtroom.cpp:1109) and falls back to text like AOButton.
	if r, ok := themedToggleRect(lay, "realization", "", ""); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/realization"), "realization", "Flash", r) {
			a.toggleRealization() // arms the WIRE FLAG *and* the effects row — icarms.go
		}
		a.drawArmedOverlay(r, a.draftRef().ICRealize)
		c.Tips.Tooltip(r, "Realization: a white flash + sound on your next message. Clears after it sends.")
	}
	if r, ok := themedToggleRect(lay, "screenshake", "", ""); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/screenshake"), "screenshake", "Shake", r) {
			a.toggleScreenshake()
		}
		a.drawArmedOverlay(r, a.draftRef().ICShake)
		c.Tips.Tooltip(r, "Screenshake: shake the courtroom on your next message. Clears after it sends.")
	}

	// sfx_dropdown (AO2 ui_sfx_dropdown, courtroom.cpp:952): a sound for the next message, overriding the emote's until
	// "auto".
	if r, ok := themedToggleRect(lay, "sfx_dropdown", "", "asyncao_ic_sfx"); ok {
		a.ensureSFXChoices()
		a.drawThemedSFXPicker(r)
	}

	// effects_dropdown (AO2 ui_effects_dropdown, courtroom.cpp:968): AO2 hides it while spectating or when the roster
	// is empty (:5586-5598).
	if r, ok := themedToggleRect(lay, "effects_dropdown", "", "asyncao_ic_effects"); ok {
		a.drawEffectsPicker(r)
	}

	// Text FX has no AO2 design key, so it lives in Extras unless a theme declares the asyncao_ic_fx rect.
	if r, ok := lay.rect("asyncao_ic_fx"); ok {
		a.fxButton(uikit.ID("App.drawCourtroomThemed/fxButton"), r)
	}
	if nameR, ok := lay.rect("ao2_ic_chat_name"); ok {
		// Session override box, as in the classic layout: blank shows and falls back to the persisted showname.
		namePlaceholder := a.d.Prefs.Load().Showname
		if namePlaceholder == "" {
			namePlaceholder = "Showname"
		}
		a.ensureNameOpts()
		dd := int32(0)
		if len(a.nameOpts) > 1 && nameR.W > 60 { // tiny ▾ saved-name picker, fitted inside the theme's box
			dd = 20
			nameR.W -= dd + 2
		}
		// CJK showname renders as real glyphs while typed; plain ASCII keeps the single-font fast path.
		snPrimary, snEmoji := a.ctx.Fonts.ICFields(a.draftRef().Showname)
		if a.draftRef().Showname == "" {
			snPrimary, snEmoji = a.ctx.Fonts.ICFields(namePlaceholder) // route a CJK placeholder too
		}
		a.draftRef().Showname, _ = c.Fields.TextFieldEmoji(shownameFieldID, nameR, a.draftRef().Showname, namePlaceholder, snPrimary, snEmoji)
		if name := a.pickNameDropdown(uikit.ID("snpick"), sdl.Rect{X: nameR.X + nameR.W + 2, Y: nameR.Y, W: dd, H: nameR.H}); name != "" {
			a.draftRef().Showname = name
		}
	}

	// Shouts at their design rects, themed art when shipped.
	if !a.panelHidden(panelShouts) {
		shouts := []struct {
			key, label string
			mod        int
		}{
			{"hold_it", "Hold It!", protocol.ShoutHoldIt},
			{"objection", "Objection!", protocol.ShoutObjection},
			{"take_that", "Take That!", protocol.ShoutTakeThat},
		}
		// Arm, never send: the interjection rides the next message (courtroom.cpp:6048-6127, built at :2136-2147).
		// drawArmedOverlay stands in for canon's "*_selected" sprite swap, which a streaming client has no stem tier
		// for.
		for _, s := range shouts {
			if r, ok := lay.rect(s.key); ok {
				if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton").With(s.key), s.key, s.label, r) {
					a.toggleShout(s.mod)
				}
				a.drawArmedOverlay(r, a.draftRef().ICShout == s.mod)
			}
		}
		if a.activeState().sess.Features.Has(protocol.FeatureCustomObjections) && a.hasCustomShout() {
			if r, ok := lay.rect("custom_objection"); ok {
				if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/custom_objection"), "custom_objection", a.customShoutLabel(), r) {
					a.toggleShout(protocol.ShoutCustom)
				}
				a.drawArmedOverlay(r, a.draftRef().ICShout == protocol.ShoutCustom)
				if len(a.activeScreen().customShouts) > 0 {
					cyc := sdl.Rect{X: r.X + r.W + 2, Y: r.Y, W: 18, H: r.H}
					if c.Widgets.Button(uikit.ID("App.drawCourtroomThemed/▾"), cyc, "▾") {
						a.activeScreen().customIdx++
						if a.activeScreen().customIdx >= len(a.activeScreen().customShouts) {
							a.activeScreen().customIdx = -1
						}
					}
				}
			}
		}
	}

	// Judge strip (grant- or pos-gated exactly like classic).
	if a.judgeVisible() {
		judge := []struct {
			key, label string
			run        func()
		}{
			{"witness_testimony", "WT", func() { a.activeState().sess.SendWTCE("testimony1", 0) }},
			{"cross_examination", "CE", func() { a.activeState().sess.SendWTCE("testimony2", 0) }},
			{"not_guilty", "NG", func() { a.activeState().sess.SendWTCE("judgeruling", 0) }},
			{"guilty", "G", func() { a.activeState().sess.SendWTCE("judgeruling", 1) }},
			{"defense_minus", "D-", func() { a.activeState().sess.SendHP(1, a.activeState().sess.HPDef-1) }},
			{"defense_plus", "D+", func() { a.activeState().sess.SendHP(1, a.activeState().sess.HPDef+1) }},
			{"prosecution_minus", "P-", func() { a.activeState().sess.SendHP(2, a.activeState().sess.HPPro-1) }},
			{"prosecution_plus", "P+", func() { a.activeState().sess.SendHP(2, a.activeState().sess.HPPro+1) }},
		}
		for _, j := range judge {
			if r, ok := lay.rect(j.key); ok {
				if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton").With(j.key), j.key, j.label, r) {
					j.run()
				}
			}
		}
	}

	// Pos / pair / modcall / evidence at their design homes.
	if r, ok := lay.rect("pos_dropdown"); ok {
		// Dropdown at the theme's pos_dropdown rect.
		choices := a.posChoices()
		cur := 0
		for i, p := range choices {
			if p == a.mySide() {
				cur = i
				break
			}
		}
		if next, changed := c.Dropdowns.Show(uikit.ID("posdd"), r, choices, cur); changed {
			a.applySide(choices[next]) // also /pos the server so the move is instant, not next-message
		}
		// pos_remove reverts to the character's own side, offered only while the side differs
		// (courtroom.cpp:5285-5292). defaultSide() reads "wit" while a char.ini is in flight (get_char_side's
		// fallback), which keeps this hidden.
		if rr, ok := lay.rect("pos_remove"); ok && posRemoveVisible(a.mySide(), a.defaultSide()) {
			if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/pos_remove"), "pos_remove", "X", rr) {
				a.applySide(a.defaultSide())
			}
		}
	}
	// emote_dropdown: the emote list as a dropdown (courtroom.cpp:925-926; emotes.cpp:314-317). AO2 wires `activated`,
	// not `currentIndexChanged` (emotes.cpp:30): a user pick only, which is what `changed` reports.
	if r, ok := lay.rect("emote_dropdown"); ok {
		a.ensureEmoteChoices()
		if next, changed := c.Dropdowns.Show(uikit.ID("emotedd"), r, a.activeScreen().emoteChoices, a.draftRef().EmoteIdx); changed {
			a.selectEmote(next)
		}
	}
	// iniswap_dropdown + iniswap_remove (courtroom.cpp:937-939, :945-950). Index 0 is always the player's own folder,
	// so "remove" is offered only while something else is worn; AO2 resets the box to 0 on remove (:5436-5452).
	if r, ok := lay.rect("iniswap_dropdown"); ok {
		a.ensureIniswapChoices()
		cur := iniswapCurrentIndex(a.activeScreen().iniswapChoices, a.activeCharName())
		if next, changed := c.Dropdowns.Show(uikit.ID("inidd"), r, a.activeScreen().iniswapChoices, cur); changed {
			if next == 0 {
				a.setIniswap("") // back to the player's own character
			} else if next < len(a.activeScreen().iniswapChoices) {
				a.setIniswap(a.activeScreen().iniswapChoices[next])
			}
			// AO2 refocuses IC on every iniswap change, not only on remove (courtroom.cpp:5361-5363).
			c.Focus.Request(icFieldID)
		}
		if rr, ok := lay.rect("iniswap_remove"); ok && cur != 0 && cur < len(a.activeScreen().iniswapChoices) {
			if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/iniswap_remove"), "iniswap_remove", "X", rr) {
				a.setIniswap("")
				c.Focus.Request(icFieldID)
			}
		}
	}
	if r, ok := lay.rect("pair_button"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/pair_button"), "pair_button", "Pair", r) {
			a.activeScreen().showPair = !a.activeScreen().showPair
		}
	}
	if r, ok := lay.rect("call_mod"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/call_mod"), "call_mod", "Call Mod", r) {
			a.activeScreen().showModcall = true
		}
	}
	// AO2's three utility buttons beside Call Mod; labels match AO2's setText (courtroom.cpp:1036-1056).
	if r, ok := lay.rect("change_character"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/change_character"), "change_character", "Change character", r) {
			a.openCharSelect() // hotkeyCharMenu (qol.go)
		}
	}
	if r, ok := lay.rect("reload_theme"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/reload_theme"), "reload_theme", "Reload theme", r) {
			// pollThemeApply refreshes the rects and invalidates the canvases, so re-deriving anything here would race
			// its result.
			a.applyThemeAsync()
		}
	}
	if r, ok := lay.rect("settings"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/settings"), "settings", "Settings", r) {
			a.prevScreen = ScreenCourtroom // hotkeySettings, so Back returns to the room
			a.screen = ScreenSettings
		}
	}
	evLabel := "Evidence"
	if a.draftRef().EvidencePresent {
		evLabel = "Evidence ●"
	}
	if r, ok := lay.rect("evidence_button"); ok {
		if a.drawThemeButton(uikit.ID("App.drawCourtroomThemed/drawThemeButton/evidence_button"), "evidence_button", evLabel, r) {
			a.toggleEvidence()
		}
	}

	// Emote grid at the theme's metrics, with page arrows.
	if r, ok := lay.rect("emotes"); ok && !a.panelHidden(panelEmotes) {
		a.drawEmoteGridThemed(r, lay, vp)
	}
	// A themed layout with no reachable emote grid never hits the grid's preview site, and effects-row previews still
	// need it.
	a.drawSpritePreviewFallback(true)

	// Band 3 of 3: above every AO2 widget, below client chrome, so an element can never bury the controls that exit the
	// canvas.
	a.drawElementBands(lay, theme.BandOverlay)

	// Nothing of AsyncAO's own draws inside the design canvas: it would paint and click through theme rects like
	// music_list.

	// Compact hover toolbox, skipped while the themed editor is armed. The pinned panel needs real input this pass
	// can't give, so it draws post-courtroom in app.go.
	a.drawCompactToolboxInPass()

	if a.warnActive() {
		c.Text.LabelClipped(pad, h-44, w-2*pad, a.warnLine, uikit.ColDanger)
	}

	// Layout editor overlay: last, above everything it edits. The tab strip paints here while an editor is armed,
	// before the overlay so the editor's chips sit on top. It replays the frame's one paint-site decision (not the
	// layoutEdit flag), so a mid-pass arm or disarm cannot make both sites paint, or neither.
	a.drawTabBarInPass(w, h)
	if a.layoutEdit {
		a.drawLayoutEditor(w, h, lay)
	}
}

// minEmoteCellPx rejects degenerate emote_button_size data; below it the grid falls back to AO2's stock emoteBtnCell
// square.
const minEmoteCellPx int32 = 8

// minEmoteGapPx floors emote_button_spacing at zero: AO2 applies no positivity test (text_file_functions.cpp:193-216)
// and themes declare "0, 0". Not negative: AO2 divides by (spacing + size) unguarded (emotes.cpp:70-71,
// charselect.cpp:160-161; only evidence.cpp:211 uses qMax), so with minEmoteCellPx this keeps (cell + gap) > 0 and the
// divisions cannot trap.
const minEmoteGapPx int32 = 0

// emoteCellScale is the one factor the themed emote cell and gap scale by. AO2 multiplies both axes by one factor
// (text_file_functions.cpp:212-213) and stretches the art (aobutton.cpp), keeping the designed aspect; min rather than
// max because a cell grown by the looser axis would overflow the emotes rect and drop a row or column. Only Stretch
// differs.
func emoteCellScale(scaleX, scaleY float64) float64 { return math.Min(scaleX, scaleY) }

// emoteGridMetrics is one themed emote page's geometry.
type emoteGridMetrics struct {
	cellW, cellH int32 // emote_button_size × emoteCellScale (designed aspect kept)
	gapX, gapY   int32 // emote_button_spacing, same uniform factor
	cols, rows   int32 // whole cells that fit in the rect, each ≥ 1
}

// emoteGridLayout is the pure geometry behind drawEmoteGridThemed, free of App and SDL state.
func emoteGridLayout(r sdl.Rect, cellPx, gapPx [2]int, scale float64) emoteGridMetrics {
	m := emoteGridMetrics{
		cellW: int32(float64(cellPx[0]) * scale),
		cellH: int32(float64(cellPx[1]) * scale),
		gapX:  int32(float64(gapPx[0]) * scale),
		gapY:  int32(float64(gapPx[1]) * scale),
	}
	if m.cellW < minEmoteCellPx || m.cellH < minEmoteCellPx {
		m.cellW, m.cellH = emoteBtnCell, emoteBtnCell // degenerate metrics: AO2 stock 40×40
	}
	if m.gapX < minEmoteGapPx {
		m.gapX = minEmoteGapPx
	}
	if m.gapY < minEmoteGapPx {
		m.gapY = minEmoteGapPx
	}
	m.cols = (r.W + m.gapX) / (m.cellW + m.gapX)
	m.rows = (r.H + m.gapY) / (m.cellH + m.gapY)
	if m.cols < 1 {
		m.cols = 1
	}
	if m.rows < 1 {
		m.rows = 1
	}
	return m
}

// perPage is how many emote buttons one page of this grid holds.
func (m emoteGridMetrics) perPage() int { return int(m.cols) * int(m.rows) }

// cellRect is the n-th cell's rect (0-based, row-major); draw and hit test share it, so a click can't miss a drawn
// rect.
func (m emoteGridMetrics) cellRect(r sdl.Rect, n int32) sdl.Rect {
	return sdl.Rect{
		X: r.X + (n%m.cols)*(m.cellW+m.gapX),
		Y: r.Y + (n/m.cols)*(m.cellH+m.gapY),
		W: m.cellW, H: m.cellH,
	}
}

// drawEmoteGridThemed lays the emote buttons out on the theme's grid, paging with emote_left/right.
func (a *App) drawEmoteGridThemed(r sdl.Rect, lay *themeLayoutCache, vp sdl.Rect) {
	c := a.ctx
	if a.activeScreen().charINIBusy {
		c.Text.Label(r.X, r.Y, "Loading emotes...", uikit.ColTextDim)
		return
	}
	a.refreshEmoteView() // favourite set + visible-index list (#77)
	vis := a.activeScreen().emoteVisible
	// r stays per-axis scaled because the grid reflows into it; only the cell scales uniformly.
	grid := emoteGridLayout(r, a.themeEmoteCell, a.themeEmoteGap, emoteCellScale(lay.scaleX, lay.scaleY))
	a.setEmoteGridMetrics(int(grid.cols), int(grid.rows), len(vis))
	perPage := a.activeScreen().emotePerPage
	if d := c.Input.WheelIn(r); d != 0 {
		a.wheelEmote(d)
	}
	start := a.emoteFirstSlot()

	me := a.activeCharName()
	useImages := a.d.Prefs.Load().EmoteButtonImages
	// Read once, to keep the RLock off the per-cell loop.
	hoverNamesOn := a.d.Prefs.Load().EmoteHoverNamesOn
	hoverNamesDelay := a.d.Prefs.EmoteHoverNamesDelay()
	for slot := start; slot < len(vis) && slot < start+perPage; slot++ {
		i := vis[slot] // real index into a.activeScreen().emotes (favs-only filters which show)
		e := &a.activeScreen().emotes[i]
		btn := grid.cellRect(r, int32(slot-start))
		selected := i == a.draftRef().EmoteIdx
		if selected {
			c.Draw.Fill(sdl.Rect{X: btn.X - 2, Y: btn.Y - 2, W: btn.W + 4, H: btn.H + 4}, uikit.ColAccent)
		}
		label := e.Comment
		if label == "" {
			label = e.Anim
		}
		favID := uikit.ID("App.drawEmoteGridThemed/drawEmoteFavStar").At(slot)
		star, hasStar := a.emoteFavStarRect(btn)
		if hasStar && c.Input.Pressed() && c.Input.Hovering(star) {
			c.Input.Capture(favID.With("sr"))
		}
		var picked bool
		if useImages {
			picked = a.drawEmoteImageButton(uikit.ID("App.drawEmoteGridThemed/drawEmoteImageButton").At(slot), btn, me, i, selected, label)
		} else {
			picked = c.Widgets.Button(uikit.ID("App.drawEmoteGridThemed").With(label).At(slot), btn, label, uikit.PressOpts{OnPress: true})
		}
		// The favourite star wins the press over selecting the emote.
		starPicked := hasStar && a.drawEmoteFavStar(favID, btn, star, i)
		if !starPicked && picked {
			a.draftRef().SelectEmote(i, emoteHasPreanim(e))
			a.speculateEmote(me, e)
			a.followPinnedPreview(me, e) // a pinned box follows the pick; a closed one stays closed
			c.Focus.Request(icFieldID)   // AO2 focus_ic_input: pick emote, keep typing
		}
		// Right-click pins the preview, as the classic emote row does; it sets previewPinned only, never the
		// preference.
		if c.Input.RightClicked() && c.Input.Hovering(btn) {
			a.pinPreview()
		}
		// Hover preview: the scrubbed preanim when the emote has one, else the talking sprite.
		if c.Tips.HoverPreview(uikit.ID("emote:").With(e.Anim), btn) {
			a.previewHoveredEmote(me, e)
		}
		// Gated on hovering(btn) so the id concat runs only for the hovered cell.
		if hoverNamesOn && c.Input.Hovering(btn) {
			c.Tips.TooltipAfterDelay(uikit.ID("emotename:").With(e.Anim), btn, label, hoverNamesDelay)
		}
	}
	// Favs-only with nothing starred: tell the user how to recover.
	if len(vis) == 0 && a.d.Prefs.Load().EmoteFavOnly {
		c.Text.Label(r.X, r.Y+4, "No favourite emotes — turn off \"favourites only\" in Settings, then click an emote's ★.", uikit.ColTextDim)
	}

	// AO2's emote_left / emote_right step pages (courtroom.cpp on_emote_left_clicked) and are hidden where they can't
	// (emotes.cpp:110-147).
	if a.emoteGridScrolls() {
		if lr, ok := lay.rect("emote_left"); ok && a.emoteCanScrollUp() {
			if a.drawThemeButton(uikit.ID("App.drawEmoteGridThemed/drawThemeButton/emote_left"), "emote_left", "<", lr) {
				a.scrollEmotePages(-1)
			}
		}
		if rr, ok := lay.rect("emote_right"); ok && a.emoteCanScrollDown() {
			if a.drawThemeButton(uikit.ID("App.drawEmoteGridThemed/drawThemeButton/emote_right"), "emote_right", ">", rr) {
				a.scrollEmotePages(1)
			}
		}
	}
	if a.previewBase != "" {
		// Clamp to the window, not the stage: the box is draggable anywhere.
		a.drawSpritePreview(a.winW, a.winH, a.previewedEmoteName())
		// closeSpritePreview disarms the trigger's dwell id; a raw previewBase="" would re-open the box next frame.
		a.dismissPreviewOnPress()
		a.emoteGridDrewPreview = true // tell drawSpritePreviewFallback to stand down
	}
}

// themedExtrasHint toasts once per session where AsyncAO's features live, since an AO2 theme has no element key for
// them.
func (a *App) themedExtrasHint() {
	if a.themedHintShown {
		return
	}
	a.themedHintShown = true
	a.warnLine = clampLine("AO2 theme — the Jukebox & all AsyncAO extras are in the Extras menu (or press [" +
		a.hotkeyFor(hotkeyExtras) + "])")
	a.warnAt = time.Now()
}

// AO2 declares music_slider / sfx_slider / blip_slider with a label beside each (courtroom.cpp:1163-1175). Inside a
// theme's canvas these are the volume surface; master volume and blip rate have no AO2 rect and stay in Settings.
const (
	// Stable widget ids: concatenating as the classic strips do would allocate three strings per slider per frame.

	// themedVolumeMax is the slider range: AO2's sliders are 0..100 (courtroom.cpp:1165 setMaximum), as are our prefs.
	themedVolumeMax = 100
)

var themedBlipSliderID = uikit.ID("themed:blip_slider")

var themedMusicSliderID = uikit.ID("themed:music_slider")

var themedSFXSliderID = uikit.ID("themed:sfx_slider")

// drawThemedVolumeSliders paints the declared sliders and labels; each rect resolves independently.
func (a *App) drawThemedVolumeSliders(lay *themeLayoutCache) {
	c := a.ctx
	master, music, sfx, blip := a.effectiveVolumes()
	changed := false

	// Clipped because AO2 runs truncate_label_text on all three (courtroom.cpp:1173-1175) and a label can bleed across
	// its track.
	for _, l := range [...]struct{ key, text string }{
		{"music_label", "Music"},
		{"sfx_label", "Sfx"},
		{"blip_label", "Blip"},
	} {
		if r, ok := lay.rect(l.key); ok {
			c.Text.LabelClipped(r.X, r.Y, r.W, l.text, uikit.ColText)
		}
	}

	// AO2's SFX handler also drives ambience and the objection player, but we have no separate ambience stream.
	// Do not route sfx into music.
	if r, ok := lay.rect("music_slider"); ok {
		if v := int(c.Widgets.Slider(themedMusicSliderID, r, int32(music), themedVolumeMax)); v != music {
			music, changed = v, true
		}
	}
	if r, ok := lay.rect("sfx_slider"); ok {
		if v := int(c.Widgets.Slider(themedSFXSliderID, r, int32(sfx), themedVolumeMax)); v != sfx {
			sfx, changed = v, true
		}
	}
	if r, ok := lay.rect("blip_slider"); ok {
		if v := int(c.Widgets.Slider(themedBlipSliderID, r, int32(blip), themedVolumeMax)); v != blip {
			blip, changed = v, true
		}
	}
	if changed {
		a.setEffectiveVolumes(master, music, sfx, blip)
		a.applyAudioVolumes()
	}
}

// drawThemedMusicPlate draws ui_music_display and its child ui_music_name (courtroom.cpp:166-173, :885), reporting
// whether the name drew, not the art: on false the panel's "Now playing" row takes the name back.
func (a *App) drawThemedMusicPlate(lay *themeLayoutCache) bool {
	c := a.ctx
	md, ok := lay.rect("music_display")
	if !ok {
		return false // rule (e): no rect, no plate — and no rebase target for music_name
	}
	page, resident := a.themePage("music_display")
	if !resident {
		return false // art still streaming, or the theme ships none
	}
	c.Draw.Texture(a.themeFrame(page), md)

	// music_name is a child rect, offset by the plate's origin.
	mn, ok := lay.rect("music_name")
	if !ok {
		// The plate alone is a legitimate theme choice, but the panel's "Now playing" row must then show the name.
		return false
	}
	// music_name_color is the ink for the plate underneath. "Nothing playing" is our own placeholder (AO2 leaves the
	// label blank), so it keeps ColTextDim.
	label, col := musicNothingPlaying, uikit.ColTextDim
	if now := a.nowPlayingName(); now != "" {
		label, col = now, a.elemInkOr(uikit.ElemMusicName, true, uikit.ColAccent)
	}
	// The face folds the canvas scale in, as the themed chatbox does: music_name's rect is scaled, so a fixed size
	// clips early.
	font := a.elemLabelFontAtPct(uikit.ElemMusicName, a.themedChatPct(uikit.ElemMusicName, uikit.DefaultScalePct, lay), label)
	dst := sdl.Rect{X: md.X + mn.X, Y: md.Y + mn.Y, W: mn.W, H: mn.H}
	// ScrollText insets by leftMargin on both sides and reserves both in its fit test (scrolltext.cpp:47): see
	// ao2MusicNameMarginPx.
	inset := int32(float64(ao2MusicNameMarginPx) * lay.scaleX)
	avail := dst.W - 2*inset
	if avail <= 0 {
		// Narrower than its own two margins: nothing legible fits, so report false and let the panel's row show the
		// name.
		return false
	}
	// Vertically centred in music_name's own height, like ScrollText (:78/:100).
	ty := dst.Y + (dst.H-fontLineH(font))/2
	// Qt clips ui_music_name to its parent ui_music_display.
	clipPrev := c.Draw.PushClip(md)
	bold := a.elemBold(uikit.ElemMusicName)
	// An overlong title marquees, as in ScrollText; a title that fits, or ReduceMotion, takes the ellipsized draw.
	// Measured at the drawn weight: AO2's fit test uses the widget's font (scrolltext.cpp:45-47), and a title that fits
	// only plain would otherwise get neither remedy and be cut mid-glyph.
	w, measured := c.Text.FontWidth(font, label, bold)
	if measured && marqueeScrolls(w, avail) && !a.d.Prefs.Load().ReduceMotionOn {
		a.drawMusicMarquee(font, dst, inset, ty, label, col, bold)
	} else {
		shown := label
		if measured && w > avail {
			// TruncateLabelTo ellipsizes so the cut reads as "there is more"; it measures at the drawn weight too.
			shown = c.Text.FitLabelToFont(font, label, avail, bold)
		}
		// music_name_bold rides the raster: a 1 px-offset second pass scales with the UI and smears into a double
		// image.
		c.Text.LabelClippedFont(font, dst.X+inset, ty, avail, shown, col, bold)
	}
	c.Draw.PopClip(clipPrev)
	return true
}

// drawMusicMarquee paints the scrolling title: ScrollText::paintEvent (scrolltext.cpp:64-98) tiled from marqueeFirstX.
// NoteAnimating is called from this draw site so the pacer doesn't idle, and stops when the title no longer reaches
// here. AO2's 15-px edge alpha ramp (scrolltext.cpp:81-92) is not reproduced: the glyph atlas allows one alpha per
// copy.
func (a *App) drawMusicMarquee(font *ttf.Font, dst sdl.Rect, inset, ty int32, label string, col sdl.Color, bold bool) {
	c := a.ctx
	// AO2 tiles `m_text + separator` and steps by that width (scrolltext.cpp:52, :61). The cached string saves one heap
	// allocation per scrolling frame; both values are invalidated by the title changing.
	tiled, elapsed := a.musicMarquee.frame(label, a.d.Viewport.AnimClock())
	// Measured at the drawn weight: AO2's tile width uses the widget's font (scrolltext.cpp:62). A plain width would
	// cut each tile's separator at the blit and under-step the repeat (scrolltext.cpp:79).
	wholeW, ok := c.Text.FontWidth(font, tiled, bold)
	if !ok || wholeW <= 0 {
		return
	}
	// Qt confines ScrollText's painting to its own widget, so copies are cut at the widget inside the caller's plate
	// clip.
	clipPrev := c.Draw.PushClip(dst)
	defer c.Draw.PopClip(clipPrev)

	x := dst.X + marqueeFirstX(marqueeScrollPos(elapsed, wholeW), inset)
	right := dst.X + dst.W
	for tile := 0; tile < marqueeMaxTiles && x < right; tile++ {
		// wholeW as the bound: a shrinking one would truncate the last copy's texture instead of letting the scissor
		// clip it.
		c.Text.LabelClippedFont(font, x, ty, wholeW, tiled, col, bold)
		x += wholeW
	}
	a.NoteAnimating()
}

// nowPlayingName is the current track's short display name, or "", the same name the list and IC line use.
func (a *App) nowPlayingName() string {
	if a.activeState().room == nil {
		return ""
	}
	now := a.activeState().room.Scene.MusicTrack
	if now == "" {
		return ""
	}
	return courtroom.MusicDisplayName(now)
}

package ui

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestTabWalksTheChatChainInEveryLayout: Tab from the IC input must reach that layout's OOC field (whichever id it
// uses), Shift+Tab must reverse, and the walk follows AO2's chain, not draw order.
func TestTabWalksTheChatChainInEveryLayout(t *testing.T) {
	c := drawnCtx(t, ChatTabRank)
	// Each seq is a layout's draw order (drawCourtroom / drawCourtroomThemed / drawFloatingPanels).
	modes := []struct {
		name   string
		seq    []string // draw order
		want   []string // the Tab chain
		fromIC string   // Tab from "ic"
		backIC string   // Shift+Tab from "ic"
	}{
		{"default classic, IC log tab",
			[]string{"logsearch", "oocmsg", "oocname2", "icshownameov", "ic"},
			[]string{"logsearch", "icshownameov", "ic", "oocmsg", "oocname2"},
			"oocmsg", "icshownameov"},
		{"default classic, music tab",
			[]string{"musicsearch", "oocmsg", "oocname2", "icshownameov", "ic"},
			[]string{"musicsearch", "icshownameov", "ic", "oocmsg", "oocname2"},
			"oocmsg", "icshownameov"},
		{"default classic, players tab (no search field)",
			[]string{"oocmsg", "oocname2", "icshownameov", "ic"},
			[]string{"icshownameov", "ic", "oocmsg", "oocname2"},
			"oocmsg", "icshownameov"},
		{"legacy / OOC-in-log-tab bottom bar",
			[]string{"logsearch", "icshownameov", "ic", "ooc"},
			[]string{"logsearch", "icshownameov", "ic", "ooc"},
			"ooc", "icshownameov"},
		{"legacy hybrid, OOC tab + bottom bar (two OOC inputs)",
			[]string{"oocmsg", "oocname2", "icshownameov", "ic", "ooc"},
			[]string{"icshownameov", "ic", "oocmsg", "ooc", "oocname2"},
			"oocmsg", "icshownameov"},
		{"themed layout (the reported bug)",
			[]string{"ooc", "oocname", "ic", "icshownameov"},
			[]string{"icshownameov", "ic", "ooc", "oocname"},
			"ooc", "icshownameov"},
		{"themed merged log, notes tab + music list interleaved",
			[]string{"noteadd", "ooc", "oocname", "musicsearch", "ic", "icshownameov"},
			[]string{"noteadd", "icshownameov", "ic", "ooc", "oocname", "musicsearch"},
			"ooc", "icshownameov"},
		{"floating panels appended after the courtroom",
			[]string{"logsearch", "oocmsg", "oocname2", "icshownameov", "ic", "pairsearch", "evname"},
			[]string{"logsearch", "icshownameov", "ic", "oocmsg", "oocname2", "pairsearch", "evname"},
			"oocmsg", "icshownameov"},
		{"pinned split pane: ic-split stays out of the chain",
			[]string{"oocmsg", "oocname2", "icshownameov", "ic", "ic-split"},
			[]string{"icshownameov", "ic", "oocmsg", "oocname2", "ic-split"},
			"oocmsg", "icshownameov"},
		{"no OOC on screen (log panel hidden): Tab stays inside what drew",
			[]string{"icshownameov", "ic"},
			[]string{"icshownameov", "ic"},
			"icshownameov", "icshownameov"},
	}
	for _, m := range modes {
		at := slices.Index(m.want, "ic")
		from := icFieldID
		for step := range m.want {
			next := tabFrom(c, m.seq, from, false)
			if want := uikit.ID(m.want[(at+step+1)%len(m.want)]); next != want {
				t.Fatalf("%s: Tab from %d = %d, want %d (chain %v)", m.name, from, next, want, m.want)
			}
			if back := tabFrom(c, m.seq, next, true); back != from {
				t.Errorf("%s: Shift+Tab from %d = %d, want %d", m.name, next, back, from)
			}
			from = next
		}
		if fwd := tabFrom(c, m.seq, icFieldID, false); fwd != uikit.ID(m.fromIC) {
			t.Errorf("%s: Tab from ic = %d, want %q", m.name, fwd, m.fromIC)
		}
		if back := tabFrom(c, m.seq, icFieldID, true); back != uikit.ID(m.backIC) {
			t.Errorf("%s: Shift+Tab from ic = %d, want %q", m.name, back, m.backIC)
		}
	}
}

// TestTabRankCoversEveryChatFieldID guards against a renamed/added field id
// silently dropping out of the AO2 chain: every chat id in every layout must
// carry a role, and nothing else may.
func TestTabRankCoversEveryChatFieldID(t *testing.T) {
	chat := map[uikit.WidgetID]int{
		uikit.ID("icshownameov"): tabRankShowname,
		icFieldID:                tabRankIC,
		uikit.ID("oocmsg"):       tabRankOOC,
		uikit.ID("ooc"):          tabRankOOC,
		uikit.ID("oocname2"):     tabRankOOCName,
		uikit.ID("oocname"):      tabRankOOCName,
	}
	for id, want := range chat {
		if got := ChatTabRank(id); got != want {
			t.Errorf("ChatTabRank(%d) = %d, want %d", id, got, want)
		}
	}
	for _, id := range []uikit.WidgetID{uikit.ID("logsearch"), uikit.ID("musicsearch"), uikit.ID("areasearch"), uikit.ID("noteadd"), uikit.ID("pmmsg"), uikit.ID("ic-split"), uikit.ID("palette_q"), uikit.ID("pairsearch"), uikit.NoWidget} {
		if got := ChatTabRank(id); got != uikit.TabRankNone {
			t.Errorf("ChatTabRank(%d) = %d, want TabRankNone", id, got)
		}
	}
}

// TestInkReadabilityGuard pins the theme ink-vs-skin contrast math: dark
// ink on a dark skin falls below the floor (dropped), white ink clears it.
func TestInkReadabilityGuard(t *testing.T) {
	skin := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for i := 0; i < len(skin.Pix); i += 4 {
		skin.Pix[i+0] = 24 // a dark chatbox
		skin.Pix[i+1] = 24
		skin.Pix[i+2] = 30
		skin.Pix[i+3] = 255
	}
	lum := avgSkinLuma(skin, lumaSampleStep)
	if lum < 18 || lum > 32 {
		t.Fatalf("avgSkinLuma = %d, want ≈24 for the flat dark skin", lum)
	}
	black := uikit.Luma(sdl.Color{R: 16, G: 16, B: 16, A: 255})
	white := uikit.Luma(sdl.Color{R: 235, G: 235, B: 235, A: 255})
	if value.Abs(black-lum) >= uikit.MinInkContrast {
		t.Error("near-black ink on a dark skin must fall below the contrast floor")
	}
	if value.Abs(white-lum) < uikit.MinInkContrast {
		t.Error("white ink on a dark skin must clear the contrast floor")
	}

	// Fully transparent skins read as the dark backdrop, never as black=0.
	clear := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if got := avgSkinLuma(clear, 1); got != transparentSkinLuma {
		t.Errorf("transparent skin luma = %d, want %d", got, transparentSkinLuma)
	}
}

// TestApplyThemePaletteReadabilityFloor pins the kit-wide ink guard: a
// stylesheet whose text has no contrast against its own panels (playtest:
// GrayGarden = black on black settings) gets readable ink re-derived from
// the panel's lightness; switching back restores the stock palette.
func TestApplyThemePaletteReadabilityFloor(t *testing.T) {
	defer uikit.ApplyThemePalette(theme.Palette{}) // restore stock for other tests
	rgb := func(r, g, b uint8) *theme.RGB { return &theme.RGB{R: r, G: g, B: b} }

	// Black-on-black sheet → light ink wins.
	uikit.ApplyThemePalette(theme.Palette{Text: rgb(10, 10, 10), Panel: rgb(18, 18, 20)})
	if value.Abs(uikit.Luma(uikit.ColText)-uikit.Luma(uikit.ColPanel)) < uikit.MinInkContrast {
		t.Errorf("dark-on-dark sheet kept unreadable ink: text %v panel %v", uikit.ColText, uikit.ColPanel)
	}

	// White-on-white sheet → dark ink wins.
	uikit.ApplyThemePalette(theme.Palette{Text: rgb(245, 245, 245), Panel: rgb(230, 230, 235)})
	if value.Abs(uikit.Luma(uikit.ColText)-uikit.Luma(uikit.ColPanel)) < uikit.MinInkContrast {
		t.Errorf("light-on-light sheet kept unreadable ink: text %v panel %v", uikit.ColText, uikit.ColPanel)
	}
	if uikit.Luma(uikit.ColText) >= uikit.PaletteLightPanelLuma {
		t.Error("light panels must take dark ink, not light")
	}

	// A readable sheet passes through untouched.
	uikit.ApplyThemePalette(theme.Palette{Text: rgb(220, 230, 240), Panel: rgb(27, 39, 53)})
	if (uikit.ColText != sdl.Color{R: 220, G: 230, B: 240, A: 255}) {
		t.Errorf("readable sheet text must apply verbatim, got %v", uikit.ColText)
	}

	// Empty palette restores stock exactly.
	uikit.ApplyThemePalette(theme.Palette{})
	if uikit.ColText != uikit.DefaultColors[4] || uikit.ColPanel != uikit.DefaultColors[1] {
		t.Error("empty palette must restore the stock kit colors")
	}
}

// TestICWrapped pins the IC log wrap cache: rows split to width, inherit
// their entry index (color source), and the cache returns the same backing
// until log/width/query move.
func TestICWrapped(t *testing.T) {
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	a.logPct = uikit.DefaultScalePct // share the (nil) chrome font: 8 px/char path
	a.logs().AppendIC(tab.ICLine{Text: strings.Repeat("word ", 40), Color: 2})
	a.logs().AppendIC(tab.ICLine{Text: "short", Color: 0})

	rows := a.icWrapped(160, false) // 20 chars per row at the 8 px fallback
	if len(rows) < 3 {
		t.Fatalf("long entry must wrap to multiple rows, got %d", len(rows))
	}
	last := rows[len(rows)-1]
	if last.text != "short" || last.entry != 1 {
		t.Fatalf("tail row = %+v, want the second entry verbatim", last)
	}
	for _, r := range rows[:len(rows)-1] {
		if r.entry != 0 {
			t.Fatalf("wrapped row %+v must keep its source entry index", r)
		}
	}

	again := a.icWrapped(160, false)
	if &again[0] != &rows[0] || len(again) != len(rows) {
		t.Error("unchanged log/width/query must hit the cache (same backing)")
	}
	if narrower := a.icWrapped(80, false); len(narrower) <= len(rows) {
		t.Error("narrower width must produce more wrapped rows")
	}
}

// TestICWrappedTimestamps pins the local-time prefix: with showStamps on, the
// first wrapped row of an entry carries its stamp; toggling rewraps (the stamp
// is part of the memo key). The stamp is formatted once on append, never here.
func TestICWrappedTimestamps(t *testing.T) {
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	a.logPct = uikit.DefaultScalePct
	a.logs().AppendIC(tab.ICLine{Text: "Phoenix: hold it", Color: 2, Stamp: "14:32"})

	off := a.icWrapped(800, false)
	if len(off) != 1 || off[0].text != "Phoenix: hold it" {
		t.Fatalf("stamps off: want the bare line, got %+v", off)
	}
	on := a.icWrapped(800, true)
	if len(on) != 1 || !strings.HasPrefix(on[0].text, "14:32") {
		t.Fatalf("stamps on: first row must start with the time, got %+v", on)
	}
}

// TestNextRandomEmote pins auto-random emote selection: with >1 emote it always
// returns a DIFFERENT, in-range index than the current one (so the sprite
// visibly changes every send); with 0 or 1 it can't vary and returns cur.
func TestNextRandomEmote(t *testing.T) {
	// Degenerate counts can't vary — return cur, never panic.
	for _, n := range []int{0, 1} {
		if got := nextRandomEmote(n, 0); got != 0 {
			t.Errorf("nextRandomEmote(%d, 0) = %d, want 0 (no variation possible)", n, got)
		}
	}
	// With many emotes, every roll differs from cur and stays in [0, n).
	const n = 10
	for cur := 0; cur < n; cur++ {
		for trial := 0; trial < 200; trial++ {
			got := nextRandomEmote(n, cur)
			if got == cur {
				t.Fatalf("nextRandomEmote(%d, %d) returned the same index", n, cur)
			}
			if got < 0 || got >= n {
				t.Fatalf("nextRandomEmote(%d, %d) = %d, out of range", n, cur, got)
			}
		}
	}
	// An out-of-range current selection (-1 = nothing picked) still yields a
	// valid index without panicking.
	for trial := 0; trial < 200; trial++ {
		if got := nextRandomEmote(n, -1); got < 0 || got >= n {
			t.Fatalf("nextRandomEmote(%d, -1) = %d, out of range", n, got)
		}
	}
}

// TestEmotePageCounterMemoized pins the per-frame emote-grid counter: correct
// text, ZERO allocations while the page is stable (the gate), and a rebuild the
// moment any input changes (the invalidation correctness check).
func TestEmotePageCounterMemoized(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	got := a.emotePageCounter(1, 3, 24)
	if got != "page 1/3 · 24 emotes" {
		t.Fatalf("label = %q, want %q", got, "page 1/3 · 24 emotes")
	}
	// The always-on draw path re-asks with the same inputs every frame: no alloc.
	if n := testing.AllocsPerRun(100, func() { a.emotePageCounter(1, 3, 24) }); n != 0 {
		t.Errorf("steady-state allocs = %v, want 0", n)
	}
	// Paging changes an input → the label must rebuild (else we'd show a stale
	// counter).
	if g := a.emotePageCounter(2, 3, 24); g != "page 2/3 · 24 emotes" {
		t.Errorf("changed page label = %q, want rebuilt", g)
	}
	if g := a.emotePageCounter(2, 3, 25); g != "page 2/3 · 25 emotes" {
		t.Errorf("changed total label = %q, want rebuilt", g)
	}
}

// TestHPBarStemNoAlloc pins the per-frame HP-bar key lookup: correct stems and
// ZERO allocations (the precomputed table replaced a string concat that ran up
// to 4×/frame in the default courtroom view).
func TestHPBarStemNoAlloc(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	if s := a.hpBarStem(true, 5); s != "defensebar5" {
		t.Fatalf("defense stem = %q, want defensebar5", s)
	}
	if s := a.hpBarStem(false, 0); s != "prosecutionbar0" {
		t.Fatalf("prosecution stem = %q, want prosecutionbar0", s)
	}
	if s := a.hpBarStem(true, courtroom.HPBarMax); s != "defensebar10" {
		t.Fatalf("max stem = %q, want defensebar10", s)
	}
	for _, def := range []bool{true, false} {
		d := def
		if n := testing.AllocsPerRun(100, func() { _ = a.hpBarStem(d, 7) }); n != 0 {
			t.Errorf("hpBarStem(def=%v) allocs = %v, want 0", d, n)
		}
	}
}

// TestTabChipLabelMemoized pins the always-on tab-strip label: correct text per
// state, ZERO allocations while a tab is stable (the strip asks ~3×/tab/frame),
// and a rebuild when unread changes.
func TestTabChipLabelMemoized(t *testing.T) {
	active := &sessionState{serverName: "ActiveServer"}
	a := newTestApp(t, bareTestApp, &App{
		appState:  active,
		activeTab: 0,
		tabs: []*courtTab{
			{state: active}, // 0: active
			{state: &sessionState{serverName: "Other"}, unread: 3}, // 1: backgrounded, unread
			{state: &sessionState{serverName: "Gone"}, dead: true}, // 2: backgrounded, dead
		},
	})
	if got := a.tabChipLabel(0); got != "ActiveServer" {
		t.Fatalf("active label = %q, want ActiveServer", got)
	}
	if got := a.tabChipLabel(1); got != "Other (3)" {
		t.Fatalf("unread label = %q, want Other (3)", got)
	}
	if got := a.tabChipLabel(2); got != "Gone ✕" {
		t.Fatalf("dead label = %q, want Gone ✕", got)
	}
	// The per-frame asks (sizing + draw) must allocate nothing once stable.
	if n := testing.AllocsPerRun(100, func() { _ = a.tabChipLabel(1) }); n != 0 {
		t.Errorf("steady-state allocs = %v, want 0", n)
	}
	// A new background message bumps unread → the label must rebuild.
	a.tabs[1].unread = 4
	if got := a.tabChipLabel(1); got != "Other (4)" {
		t.Errorf("rebuilt label = %q, want Other (4)", got)
	}
}

// TestDebugDiagLine pins the debug overlay's diagnostics readout: it reports the
// live structural counts (tabs, area, queue, log sizes, goroutines) so a leak or
// stuck queue is visible at a glance.
func TestDebugDiagLine(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.tabs = []*courtTab{{state: a.activeState()}, {state: &sessionState{}}}
	for i := 0; i < 3; i++ {
		a.logs().AppendIC(tab.ICLine{})
	}
	a.logs().AppendOOC(tab.OOCLine{})
	got := a.debugDiagLine()
	for _, want := range []string{"tabs 2", "area —", "queue 0", "ic 3", "ooc 1", "goroutines "} {
		if !strings.Contains(got, want) {
			t.Errorf("diag line %q missing %q", got, want)
		}
	}
	a.activeState().curArea = "Courtroom 1"
	if got := a.debugDiagLine(); !strings.Contains(got, "area Courtroom 1") {
		t.Errorf("area not shown in %q", got)
	}
}

// TestTimerChipLabelsMemoized pins the server-clock overlay: correct "Tn mm:ss"
// labels and ZERO allocations for a stable (paused) clock — the always-on draw
// asks every frame, so only a ticking second should rebuild.
func TestTimerChipLabelsMemoized(t *testing.T) {
	a := newTestApp(t, bareTestApp, &App{appState: &sessionState{sess: &courtroom.Session{}}})
	a.activeState().sess.Timers[0] = courtroom.TimerState{Visible: true, Left: 90 * time.Second} // paused 01:30
	a.activeState().sess.Timers[2] = courtroom.TimerState{Visible: true, Left: 5 * time.Second}  // paused 00:05

	now := time.Now()
	chips := a.timerChipLabels(now)
	if len(chips) != 2 || chips[0] != "T1 01:30" || chips[1] != "T3 00:05" {
		t.Fatalf("labels = %v, want [T1 01:30 T3 00:05]", chips)
	}
	// Paused clocks are stable → the per-frame ask allocates nothing.
	if n := testing.AllocsPerRun(100, func() { _ = a.timerChipLabels(now) }); n != 0 {
		t.Errorf("steady-state allocs = %v, want 0", n)
	}
	// A changed second rebuilds that timer's label.
	a.activeState().sess.Timers[0] = courtroom.TimerState{Visible: true, Left: 91 * time.Second}
	if got := a.timerChipLabels(now); got[0] != "T1 01:31" {
		t.Errorf("rebuilt label = %q, want T1 01:31", got[0])
	}
}

package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

// TestParseAutoindexDirs pins the background-listing parser: trailing-slash
// hrefs only (folders), parent/self/absolute/external/sort links skipped,
// files skipped, percent-decoded, case-insensitively de-duplicated, sorted.
func TestParseAutoindexDirs(t *testing.T) {
	// nginx autoindex (the shape miku.pizza actually serves) plus a few
	// Apache/Caddy quirks mixed in.
	page := []byte(`<html><head><title>Index of /base/background/</title></head><body>
<h1>Index of /base/background/</h1><hr><pre><a href="../">../</a>
<a href="09-houses/">09-houses/</a>                 05-Apr-2026 12:59    -
<a href="999apartment/">999apartment/</a>           10-Mar-2026 09:38    -
<a href="my%20court/">my court/</a>                  10-Mar-2026 09:38    -
<a href="readme.txt">readme.txt</a>                  10-Mar-2026 09:38  194
<a href="999apartment/">999apartment/</a>
<a href="?C=N;O=D">Name</a>
<a href="/base/">absolute</a>
<a href="https://evil.example/x/">external</a>
<a href="nested/sub/">nested</a>
</pre><hr></body></html>`)
	got := parseAutoindexDirs(page)
	want := []string{"09-houses", "999apartment", "my court"}
	if len(got) != len(want) {
		t.Fatalf("parsed %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parsed %v, want %v", got, want)
		}
	}

	// A non-autoindex response (custom error page) yields no names, never
	// garbage.
	if got := parseAutoindexDirs([]byte(`<html><body><h1>403 Forbidden</h1></body></html>`)); len(got) != 0 {
		t.Fatalf("non-listing parsed to %v, want empty", got)
	}

	// Cap holds against a hostile listing.
	huge := []byte(`<a href="../">../</a>`)
	for i := 0; i < bgListCap+500; i++ {
		huge = append(huge, []byte(fmt.Sprintf(`<a href="bg%06d/">x</a>`+"\n", i))...)
	}
	if got := parseAutoindexDirs(huge); len(got) != bgListCap {
		t.Fatalf("cap = %d entries, want %d", len(got), bgListCap)
	}
}

// TestNameColorStable pins per-speaker name colours: deterministic per name
// (same name → same colour every call/launch — it's a fixed hash, not a seeded
// one), distinct for distinct names here, and always full-alpha.
func TestNameColorStable(t *testing.T) {
	// Two calls with the same name must agree (the hash is fixed, not seeded).
	first := nameColor("Phoenix", 0.6, 0.9)
	if again := nameColor("Phoenix", 0.6, 0.9); again != first {
		t.Errorf("nameColor not stable: %v vs %v", first, again)
	}
	if nameColor("Phoenix", 0.6, 0.9) == nameColor("Edgeworth", 0.6, 0.9) {
		t.Error("distinct names should get distinct colours")
	}
	if c := nameColor("Maya", 0.6, 0.9); c.A != 255 {
		t.Errorf("alpha = %d, want 255", c.A)
	}
}

// TestNameColorNoAlloc pins the per-speaker name colour as allocation-free. It
// runs INLINE per visible name in the IC/OOC log whenever name colours are on
// (there's deliberately no cache), so a stray alloc here would land straight on
// the always-on draw path. Guards the inline FNV-1a + hsvToRGB math against a
// future regression (e.g. a []byte(name) conversion or an fmt call sneaking in).
func TestNameColorNoAlloc(t *testing.T) {
	for _, nm := range []string{"Phoenix", "Edgeworth"} {
		name := nm
		if n := testing.AllocsPerRun(100, func() { _ = nameColor(name, 0.6, 0.9) }); n != 0 {
			t.Errorf("nameColor(%q) allocs = %v, want 0", name, n)
		}
	}
}

// TestNormalizeThemeRoot pins the three path shapes users actually paste:
// the root, the themes folder itself, and a single theme inside it (which
// also auto-picks that theme).
func TestNormalizeThemeRoot(t *testing.T) {
	root := t.TempDir()
	themes := filepath.Join(root, "themes")
	one := filepath.Join(themes, "themeexample1")
	if err := os.MkdirAll(one, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(one, "courtroom_design.ini"), []byte("[a]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(one, theme.SidecarFileName), []byte("[theme]\nformat = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, pick := normalizeThemeRoot(root); got != root || pick != "" {
		t.Errorf("root form → %q/%q", got, pick)
	}
	if got, pick := normalizeThemeRoot(themes); got != root || pick != "" {
		t.Errorf("themes form → %q/%q, want %q", got, pick, root)
	}
	if got, pick := normalizeThemeRoot(one); got != root || pick != "themeexample1" {
		t.Errorf("single-theme form → %q/%q, want %q/themeexample1", got, pick, root)
	}
	// Explorer "Copy as path" pastes the path quoted — must still resolve.
	if got, pick := normalizeThemeRoot(`"` + themes + `"`); got != root || pick != "" {
		t.Errorf("quoted themes form → %q/%q, want %q", got, pick, root)
	}
	if names := scanThemeDirs([]string{root}, ""); len(names) != 2 || names[1] != "themeexample1" {
		t.Errorf("scan = %v, want [default themeexample1]", names)
	}
}

// TestNormalizeThemeRootBareFolder pins the shape issue #21 was filed from: a
// theme downloaded as a zip unpacks to a bare folder with NO themes/ parent, and
// the user drops that folder on the window. Going two up invented a root whose
// themes/<name> has never existed, so the theme silently resolved to nothing.
// The root is the folder's own parent, and scanThemeDirs must still list the
// pick — it can't be found by walking themes/.
func TestNormalizeThemeRootBareFolder(t *testing.T) {
	downloads := t.TempDir()
	bare := filepath.Join(downloads, "aceattorney2x")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bare, "courtroom_design.ini"), []byte("courtroom = 0, 0, 944, 600\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bare, theme.SidecarFileName), []byte("[theme]\nformat = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, pick := normalizeThemeRoot(bare)
	if got != downloads || pick != "aceattorney2x" {
		t.Errorf("bare form → %q/%q, want %q/aceattorney2x", got, pick, downloads)
	}
	// theme.Load's flat tier is what makes that root resolve. Without it the
	// pick names a theme no dir in t.dirs can reach, and every key misses.
	th, err := theme.Load(pick, "", []string{got})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := th.DesignValue("courtroom"); !ok || v != "0, 0, 944, 600" {
		t.Errorf("flat tier did not resolve courtroom_design.ini: got %q/%v", v, ok)
	}
	// A bare-folder pick has no themes/ parent, so only the explicit pick puts
	// it in the dropdown; without it the theme applies once and then vanishes.
	if names := scanThemeDirs([]string{downloads}, pick); len(names) != 2 || names[1] != "aceattorney2x" {
		t.Errorf("scan = %v, want [default aceattorney2x]", names)
	}
	if names := scanThemeDirs([]string{downloads}, ""); len(names) != 1 {
		t.Errorf("scan without a pick = %v, want [default] only", names)
	}
}

// TestClampRectInto pins the Qt-edge emulation: overhanging widgets shift
// inside the stage, oversized ones shrink, and fully-off ones are hidden.
func TestClampRectInto(t *testing.T) {
	bounds := sdl.Rect{X: 10, Y: 10, W: 100, H: 100}

	// Hanging off the right edge: shifted left, size preserved.
	r, ok := clampRectInto(sdl.Rect{X: 90, Y: 20, W: 40, H: 20}, bounds)
	if !ok || r.X != 70 || r.Y != 20 || r.W != 40 {
		t.Errorf("right overhang → %+v ok=%v", r, ok)
	}
	// Bigger than the stage: shrunk to fit.
	r, ok = clampRectInto(sdl.Rect{X: 0, Y: 0, W: 300, H: 50}, bounds)
	if !ok || r.W != 100 || r.X != 10 {
		t.Errorf("oversized → %+v ok=%v", r, ok)
	}
	// Fully outside: hidden.
	if _, ok = clampRectInto(sdl.Rect{X: 500, Y: 500, W: 40, H: 20}, bounds); ok {
		t.Error("fully-off rect not hidden")
	}
	// Fully inside: untouched.
	in := sdl.Rect{X: 20, Y: 20, W: 30, H: 30}
	if r, ok = clampRectInto(in, bounds); !ok || r != in {
		t.Errorf("inside rect changed: %+v", r)
	}
}

// TestRectOverlapFrac pins the log-merge detector.
func TestRectOverlapFrac(t *testing.T) {
	a := sdl.Rect{X: 0, Y: 0, W: 100, H: 100}
	if f := rectOverlapFrac(a, a); f != 1 {
		t.Errorf("identical rects → %v, want 1", f)
	}
	if f := rectOverlapFrac(a, sdl.Rect{X: 200, Y: 0, W: 50, H: 50}); f != 0 {
		t.Errorf("disjoint rects → %v, want 0", f)
	}
	// Half of the smaller rect inside the bigger one.
	if f := rectOverlapFrac(a, sdl.Rect{X: 75, Y: 0, W: 50, H: 100}); f != 0.5 {
		t.Errorf("half overlap → %v, want 0.5", f)
	}
}

// TestWrapToWidthMOTD pins the OOC wrapper that replaced the 120-char
// truncation: words stay whole and in order, nothing exceeds the column,
// oversized words hard-split, and the per-entry line cap holds. The nil
// font measures at 8 px/char (deterministic headless metric).
func TestWrapToWidthMOTD(t *testing.T) {
	const colW = 80 // 10 chars at the fallback metric
	// All words fit the column, so join-equality holds (hard-split words
	// rejoin with an inserted space and are asserted separately below).
	motd := "welcome to the courtroom enjoy your stay in here"
	lines := wrapToWidth(constFont(nil), motd, colW, 24)
	if len(lines) < 4 {
		t.Fatalf("MOTD wrapped to %d lines: %v", len(lines), lines)
	}
	if got := strings.Join(lines, " "); got != motd {
		t.Errorf("wrap lost/reordered text:\n got %q\nwant %q", got, motd)
	}
	for i, l := range lines {
		if len(l)*8 > colW {
			t.Errorf("line %d (%q) wider than the column", i, l)
		}
	}
	// A 40-char "URL" must hard-split, not overflow.
	long := strings.Repeat("x", 40)
	for i, l := range wrapToWidth(constFont(nil), long, colW, 24) {
		if len(l)*8 > colW {
			t.Errorf("hard-split line %d (%q) wider than the column", i, l)
		}
	}
	// Hostile entry: the per-entry cap holds.
	if got := wrapToWidth(constFont(nil), strings.Repeat("word ", 500), colW, 24); len(got) > 24 {
		t.Errorf("line cap breached: %d lines", len(got))
	}
	if got := wrapToWidth(constFont(nil), "   ", colW, 24); got != nil {
		t.Errorf("blank text → %v, want nil", got)
	}
}

// TestOOCWrapURLFullLink pins the fix for links the OOC wrapper hard-splits:
// a long Discord CDN URL (a '&'-laden query string) is captured WHOLE from the
// source entry, so every wrapped row of it opens the full link — not the
// truncated fragment a per-display-line scan used to grab at the first '&'.
// Post-#38 the pieces are spans that share ONE link id, so the hover tint still
// covers the whole link across the rows it was split into.
func TestOOCWrapURLFullLink(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const url = "https://cdn.discordapp.com/attachments/151/151/asyncao-windows-x86_64.zip?ex=6a31e0a4&is=6a308f24&hm=335a54ec&"
	a.pushOOC("Nyah: "+url, "Nyah", false)

	// A narrow column (15 chars at the 8 px/char headless metric) forces the
	// URL to hard-split across several display rows.
	lines := a.oocWrapped(120)
	if len(a.drawingPane().oocWrapLinkAt) != len(lines)+1 {
		t.Fatalf("link index (%d) not row-parallel to wrapped lines (%d)+1", len(a.drawingPane().oocWrapLinkAt), len(lines))
	}
	if len(lines) < 2 {
		t.Fatalf("expected the URL to wrap across rows, got %d line(s): %v", len(lines), lines)
	}
	// Setup guard: no single display row holds the whole URL, so a per-row
	// scan really would truncate — that's the bug this fix removes.
	for _, ln := range lines {
		if strings.Contains(ln, url) {
			t.Fatal("URL did not hard-split; the test no longer exercises the bug")
		}
	}
	// Every piece opens the FULL link, and all of them belong to ONE link id
	// (that is what makes the highlight contiguous).
	if len(a.drawingPane().oocWrapLink) < 2 {
		t.Fatalf("a hard-split link must leave one span per row, got %d", len(a.drawingPane().oocWrapLink))
	}
	rows := 0
	for _, s := range a.drawingPane().oocWrapLink {
		if s.url != url {
			t.Errorf("span on row %d opens %q, want the full %q", s.row, s.url, url)
		}
		if s.link != a.drawingPane().oocWrapLink[0].link {
			t.Errorf("span on row %d has link id %d, want %d — the pieces must tint as ONE link",
				s.row, s.link, a.drawingPane().oocWrapLink[0].link)
		}
		rows++
	}
	if rows < 2 {
		t.Fatal("the split link must span at least two rows")
	}
}

// TestOOCWrapURLPerParagraph pins that a multi-line OOC entry with a URL on each
// line (a server's fork/upstream description) makes each line open its OWN link
// — not the entry's first one for every line (the "hovering only one of two
// links" bug).
func TestOOCWrapURLPerParagraph(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	const u1 = "https://github.com/SyntaxNyah/Nyathena"
	const u2 = "https://github.com/MangosArentLiterature/Athena"
	a.pushOOC("Server: Fork:\n"+u1+"\nUpstream:\n"+u2, "Server", false)

	lines := a.oocWrapped(800) // wide enough that each URL fits one row
	if len(a.drawingPane().oocWrapLinkAt) != len(lines)+1 {
		t.Fatalf("link index (%d) not row-parallel to lines (%d)+1", len(a.drawingPane().oocWrapLinkAt), len(lines))
	}
	var sawU1, sawU2 bool
	for li, ln := range lines {
		spans := a.oocRowLinks(li)
		if ln == u1 {
			sawU1 = true
			if len(spans) != 1 || spans[0].url != u1 {
				t.Errorf("u1 line carries %v, want exactly u1", spans)
			}
		}
		if ln == u2 {
			sawU2 = true
			// The bug: this row used to carry u1 (the entry's first link).
			if len(spans) != 1 || spans[0].url != u2 {
				t.Errorf("u2 line carries %v, want exactly u2 (its OWN link, not the first)", spans)
			}
		}
	}
	if !sawU1 || !sawU2 {
		t.Fatalf("both URL lines must be present (u1=%v u2=%v)", sawU1, sawU2)
	}
}

// TestExtractURLs pins link detection for the lobby descriptions, OOC/IC
// scrollback and the desc-link cap that all feed off it: scheme-prefixed and
// bare "www." links are recognised, trailing punctuation and wrapper chars are
// trimmed, and the token-boundary rule rejects "www." mid-word / no-dot cases
// (no false positives in a server description).
func TestExtractURLs(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"https", "see https://example.com now", []string{"https://example.com"}},
		{"http", "see http://example.com", []string{"http://example.com"}},
		{"bare www hit", "visit www.example.com today", []string{"www.example.com"}},
		{"www trailing punct trimmed", "(www.example.com).", []string{"www.example.com"}},
		{"https trailing punct trimmed", "at https://example.com,", []string{"https://example.com"}},
		{"www mid-word non-hit", "the foo.www.bar host", nil},
		{"wwwill non-hit (no dot)", "wwwill never match", nil},
		{"bare www. alone non-hit", "just www. here", nil},
		{"plain text non-hit", "no links in this line", nil},
		{"cap respected", "www.a.com www.b.com www.c.com", []string{"www.a.com", "www.b.com"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			max := 4
			if tc.name == "cap respected" {
				max = 2
			}
			got := extractURLs(tc.in, max)
			if len(got) != len(tc.want) {
				t.Fatalf("extractURLs(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("extractURLs(%q)[%d] = %q, want %q", tc.in, i, got[i], tc.want[i])
				}
			}
		})
	}
}

// TestSchemeForOpen pins the open-time scheme promotion: a bare "www." link
// (kept bare for display/highlight by extractURLs) becomes https:// when handed
// to the browser, while an already-schemed link passes through untouched.
func TestSchemeForOpen(t *testing.T) {
	cases := map[string]string{
		"www.example.com":              "https://www.example.com",
		"https://example.com":          "https://example.com",
		"http://example.com":           "http://example.com",
		"ws://server.example:2095/ws":  "ws://server.example:2095/ws",
		"www.example.com/path?a=b&c=d": "https://www.example.com/path?a=b&c=d",
	}
	for in, want := range cases {
		if got := schemeForOpen(in); got != want {
			t.Errorf("schemeForOpen(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCapLogLine pins the IC-entry guard that replaced the 120-char truncation
// ("text cuts off if it's too long"): a real max-length IC message (256 on the
// wire) survives whole to be word-wrapped at draw time, and only a hostile huge
// line is bounded (with an ellipsis).
func TestCapLogLine(t *testing.T) {
	if s := "Phoenix: Objection!"; capLogLine(s, "Phoenix") != s {
		t.Error("a short line must pass through unchanged")
	}
	long := "Phoenix: " + strings.Repeat("a", 256) // the old clampLine cut these at 120
	if got := capLogLine(long, "Phoenix"); got != long {
		t.Errorf("a 256-char IC message must survive whole, got %d runes", len([]rune(got)))
	}
	huge := strings.Repeat("x", icLineCap+50) // system line: no speaker head to protect
	if r := []rune(capLogLine(huge, "")); len(r) != icLineCap+1 || r[len(r)-1] != '…' {
		t.Errorf("a hostile huge line must cap at %d runes + …, got %d", icLineCap, len(r))
	}
}

// TestICLogStoresLongLine pins that pushIC keeps a long message intact (it now
// wraps at draw time) instead of truncating at 120 chars.
func TestICLogStoresLongLine(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	msg := "Phoenix: " + strings.Repeat("b", 200) // 209 chars, over the old cap
	a.pushIC(a.activeState(), msg, 0, "Phoenix")
	if got := a.logs().IC()[0].Text; got != msg {
		t.Errorf("IC log cut a %d-rune line to %d (must wrap, not truncate)",
			len([]rune(msg)), len([]rune(got)))
	}
}

// TestICLogFilterCache pins the per-frame filter cache: stable while
// nothing changed, invalidated by pushes and query edits.
func TestICLogFilterCache(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.pushIC(a.activeState(), "Phoenix: hello court", 0, "Phoenix")
	a.pushIC(a.activeState(), "Edgeworth: OBJECTION", 2, "Edgeworth")

	first := a.icLogFiltered()
	if len(first) != 2 {
		t.Fatalf("filtered = %d, want 2", len(first))
	}
	if again := a.icLogFiltered(); &again[0] != &first[0] {
		t.Error("cache not reused on unchanged input")
	}
	a.activeScreen().logSearch = "objection"
	if got := a.icLogFiltered(); len(got) != 1 || got[0] != 1 {
		t.Errorf("query filter = %v, want [1]", got)
	}
	a.pushIC(a.activeState(), "Maya: objection noted", 0, "Maya")
	if got := a.icLogFiltered(); len(got) != 2 {
		t.Errorf("post-push filter = %v, want 2 matches", got)
	}
}

// TestICLogFilterShownamePos pins the advanced filter sub-panel predicates (#129):
// a showname filter keeps only that speaker and a pos filter keeps only that
// position, both inclusive and stackable on top of the text search.
func TestICLogFilterShownamePos(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.logs().AppendIC(tab.ICLine{Text: "Phoenix: hello court", Speaker: "Phoenix", Pos: "def"})
	a.logs().AppendIC(tab.ICLine{Text: "Edgeworth: OBJECTION", Color: 2, Speaker: "Edgeworth", Pos: "pro"})
	a.logs().AppendIC(tab.ICLine{Text: "Judge: order in the court", Color: 3, Speaker: "Judge", Pos: "jud"})

	// No filter: all three.
	if got := a.icLogFiltered(); len(got) != 3 {
		t.Fatalf("unfiltered = %d, want 3", len(got))
	}
	// Showname only: Edgeworth.
	a.activeScreen().logFilterShowname = "edgeworth"
	if got := a.icLogFiltered(); len(got) != 1 || got[0] != 1 {
		t.Errorf("showname filter = %v, want [1]", got)
	}
	// Pos only: the judge.
	a.activeScreen().logFilterShowname = ""
	a.activeScreen().logFilterPos = "jud"
	if got := a.icLogFiltered(); len(got) != 1 || got[0] != 2 {
		t.Errorf("pos filter = %v, want [2]", got)
	}
	// Showname + pos + text stack: Edgeworth's OBJECTION from the pro position.
	a.activeScreen().logFilterShowname = "edgeworth"
	a.activeScreen().logFilterPos = "pro"
	a.activeScreen().logSearch = "objection"
	if got := a.icLogFiltered(); len(got) != 1 || got[0] != 1 {
		t.Errorf("stacked filter = %v, want [1]", got)
	}
}

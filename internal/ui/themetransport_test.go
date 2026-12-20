package ui

// THE TRANSPORT'S UI GATES (v1.90.0 W8).
//
// internal/themepack's own suite proves the archive is safe. These prove the
// CLIENT drives it: that a dropped bundle is described before it is written, that
// the second drop is what writes, that the import applies live, and that the
// pieces cannot be deleted while the suite stays green.

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/themepack"
)

// bundleGateWait bounds every await in this file. Generous rather than tight: the
// work behind it is a real zip read on a real temp directory, and a timeout flake
// in a suite about extraction safety reads as a security regression.
const bundleGateWait = 10 * time.Second

// dropRig is an App a drop can be delivered to, plus a themes root that is a
// temp directory rather than the developer's real AppData.
//
// THE ROOT IS A PARAMETER, which is the whole reason bundleDrop is split out of
// handleThemeBundleDrop: a gate that had to go through config.UserThemesDir()
// would either write into the developer's own AppData or re-implement the
// portability policy it is not testing.
func dropRig(t *testing.T) (*App, string) {
	t.Helper()
	return newTestApp(t, bareTestApp, nil), filepath.Join(t.TempDir(), "themes")
}

// newTestPrefs is a preferences value the gates may write to. A bare struct, as
// internal/config's own tests use: nothing here needs the debounced saver, and a
// gate that started one would be writing files nobody asked for.
func newTestPrefs(t *testing.T) *config.AssetPreferences {
	t.Helper()
	return &config.AssetPreferences{}
}

// bundleGateSource reads one of this package's files as text.
func bundleGateSource(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// fixtureBundle writes a small, legal .aotheme and returns its path.
func fixtureBundle(t *testing.T, folder string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), folder+themepack.PackExt)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("creating the bundle: %v", err)
	}
	zw := zip.NewWriter(f)
	write := func(name, body string) {
		w, err := zw.Create(folder + "/" + name)
		if err != nil {
			t.Fatalf("adding %s: %v", name, err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	write(theme.SidecarFileName, "[theme]\nformat = 1\nname = Paper\nauthor = Nyah\n")
	write(theme.DesignFileName, "courtroom = 0, 0, 256, 192\nviewport = 0, 0, 256, 192\n")
	write("fonts/Court.ttf", "not really a font")
	if err := zw.Close(); err != nil {
		t.Fatalf("closing the bundle: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("closing the file: %v", err)
	}
	return path
}

// awaitBundle drains the in-flight stage THROUGH landThemeBundle, so the gate
// asserts on state the shipped landing produced rather than on a goroutine having
// been started.
func awaitBundle(t *testing.T, a *App) {
	t.Helper()
	if a.themeImp.job == nil {
		t.Fatal("no bundle job is in flight — the drop started nothing")
	}
	select {
	case res := <-a.themeImp.job.done:
		a.landThemeBundle(res)
	case <-time.After(bundleGateWait):
		t.Fatal("the bundle job never finished")
	}
}

// drainThemeApply waits for the apply goroutine stamped gen to publish its result, so no off-thread load is still
// running when the harness tears the renderer down. It does not land the result.
func drainThemeApply(t *testing.T, a *App, gen uint64) {
	t.Helper()
	deadline := time.Now().Add(bundleGateWait)
	for time.Now().Before(deadline) {
		if res := a.themeRes.Load(); res != nil && res.gen >= gen {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("the theme apply at gen %d never published", gen)
}

// TestABundleIsDescribedBeforeAnythingIsWritten is the consent contract. The
// design specifies a sheet rendered before extraction; the client's answer is a
// two-drop confirmation on the warn line, and the property that matters is the
// same either way: the FIRST drop writes nothing and says what is inside.
func TestABundleIsDescribedBeforeAnythingIsWritten(t *testing.T) {
	a, root := dropRig(t)
	pack := fixtureBundle(t, "paper")

	a.bundleDrop(pack, root)
	awaitBundle(t, a)

	if _, err := os.Stat(root); err == nil {
		if entries, _ := os.ReadDir(root); len(entries) > 0 {
			t.Fatalf("the FIRST drop wrote %d things into the themes folder — consent means "+
				"nothing lands until the user agrees", len(entries))
		}
	}
	line := a.toast.Line(time.Now())
	for _, want := range []string{"Paper", "3 files", "font"} {
		if !strings.Contains(line, want) {
			t.Errorf("the consent line does not mention %q:\n  %s", want, line)
		}
	}
	// THE CALL TO ACTION SURVIVES THE CLAMP. The toast is one line and clampLine
	// truncates it, so a consent prompt that puts "drop it again" last loses it on
	// any bundle with two fonts — a prompt that never says how to consent.
	if !strings.Contains(line, "Drop it again") {
		t.Errorf("the consent line does not say how to confirm:\n  %s", line)
	}
	if !strings.Contains(line, "Court.ttf") {
		t.Errorf("a bundled font with no licence file beside it was not named:\n  %s\n"+
			"OFL requires the licence to travel with the face, so the person re-sharing this "+
			"bundle is the one breaking the terms", line)
	}
	if strings.Contains(line, "0.0 MB") {
		t.Errorf("a small bundle reads as empty:\n  %s\n"+
			"\"0.0 MB packed / 0.0 MB on disk\" reads as a broken import rather than a small one", line)
	}
}

// TestTheSecondDropImports is the other half: consent given, the theme lands.
func TestTheSecondDropImports(t *testing.T) {
	a, root := dropRig(t)
	a.d.Prefs = newTestPrefs(t)
	pack := fixtureBundle(t, "paper")

	a.bundleDrop(pack, root) // inspect
	awaitBundle(t, a)
	a.bundleDrop(pack, root) // confirm
	awaitBundle(t, a)

	dir := filepath.Join(root, "paper")
	if _, err := os.Stat(filepath.Join(dir, theme.SidecarFileName)); err != nil {
		t.Fatalf("the theme did not land at %s: %v", dir, err)
	}
	name, _ := a.d.Prefs.Load().Theme()
	if name != "paper" {
		t.Errorf("the imported theme was not selected: pref says %q", name)
	}
	if !strings.Contains(a.toast.Line(time.Now()), "Imported") {
		t.Errorf("no receipt after the import:\n  %s", a.toast.Line(time.Now()))
	}
	// LIVE, NOT NEXT LAUNCH: the import kicks an apply itself, which
	// is the whole "two drops later you are looking at it" experience.
	if a.themeGen.Load() == 0 {
		t.Error("the import applied no theme — this is deliberately not ImportSettings' " +
			"freeze-and-apply-next-launch semantics")
	}
	drainThemeApply(t, a, a.themeGen.Load())
	// AND THE CONSENT IS SPENT. A third drop must describe again rather than
	// import again — otherwise "drop it twice" quietly becomes "every drop from
	// now on imports".
	a.bundleDrop(pack, root)
	if a.themeImp.job == nil || a.themeImp.job.stage != themeImportInspect {
		t.Error("a third drop went straight to extraction — consent must be spent by the act it authorises")
	}
}

// TestAnotherBundleDoesNotInheritTheFirstsConsent — the confirmation means "this
// thing", not "the last thing you dropped".
func TestAnotherBundleDoesNotInheritTheFirstsConsent(t *testing.T) {
	a, root := dropRig(t)
	first := fixtureBundle(t, "paper")
	second := fixtureBundle(t, "ink")

	a.bundleDrop(first, root)
	awaitBundle(t, a)
	a.bundleDrop(second, root)
	if a.themeImp.job == nil || a.themeImp.job.stage != themeImportInspect {
		t.Fatal("dropping a DIFFERENT bundle imported it on the strength of the previous one's consent")
	}
	awaitBundle(t, a)
	if entries, _ := os.ReadDir(root); len(entries) > 0 {
		t.Errorf("something was written after two first-drops: %d entries", len(entries))
	}
}

// TestAnExpiredConsentDoesNotImport — a bundle inspected and forgotten must not be
// imported by an unrelated drop ten minutes later.
func TestAnExpiredConsentDoesNotImport(t *testing.T) {
	a, root := dropRig(t)
	pack := fixtureBundle(t, "paper")
	a.bundleDrop(pack, root)
	awaitBundle(t, a)
	a.themeImp.armedAt = time.Now().Add(-themeImportConsentWindow - time.Second)
	a.bundleDrop(pack, root)
	if a.themeImp.job == nil || a.themeImp.job.stage != themeImportInspect {
		t.Fatal("an expired consent still authorised an import")
	}
}

// TestARefusedBundleSaysWhyAndWritesNothing. The user's next question after a
// refusal is always "what do I do about it?", and "failed" answers nothing.
func TestARefusedBundleSaysWhyAndWritesNothing(t *testing.T) {
	a, root := dropRig(t)
	bad := filepath.Join(t.TempDir(), "screenshot"+themepack.PackExt)
	if err := os.WriteFile(bad, []byte("\x89PNG\r\n\x1a\nnope"), 0o644); err != nil {
		t.Fatalf("writing the fixture: %v", err)
	}
	a.bundleDrop(bad, root)
	awaitBundle(t, a)
	if !strings.Contains(a.toast.Line(time.Now()), "screenshot") {
		t.Errorf("the refusal does not name the file:\n  %s", a.toast.Line(time.Now()))
	}
	if !strings.Contains(strings.ToLower(a.toast.Line(time.Now())), "zip") {
		t.Errorf("the refusal does not say what was wrong with it:\n  %s", a.toast.Line(time.Now()))
	}
	if _, err := os.Stat(root); err == nil {
		if entries, _ := os.ReadDir(root); len(entries) > 0 {
			t.Error("a refused bundle created something in the themes folder")
		}
	}
}

// TestOnlyOneBundleJobRunsAtATime — hard rule 4 applied to the transport: the job
// Pointer IS the flag, and a second drop while one runs is refused politely.
func TestOnlyOneBundleJobRunsAtATime(t *testing.T) {
	a, root := dropRig(t)
	pack := fixtureBundle(t, "paper")
	a.bundleDrop(pack, root)
	first := a.themeImp.job
	if first == nil {
		t.Fatal("the drop started nothing")
	}
	a.bundleDrop(fixtureBundle(t, "ink"), root)
	if a.themeImp.job != first {
		t.Fatal("a second drop replaced the job in flight — the first goroutine's result would land " +
			"on a job nobody is holding")
	}
	if !strings.Contains(a.toast.Line(time.Now()), "already") {
		t.Errorf("the refusal was silent:\n  %s", a.toast.Line(time.Now()))
	}
	awaitBundle(t, a)
}

// TestAnImportNeverRepointsTheThemeRoot is the W2 defect, gated at the LANDING
// rather than at the claim.
//
// dropclaim_test.go already pins that a bundle never reaches the Settings screen's
// theme-folder arm. This is the other door: the import itself must not "helpfully"
// point the custom root at wherever the theme landed, which would make every
// unrelated theme in that folder appear and the user's own choice disappear.
func TestAnImportNeverRepointsTheThemeRoot(t *testing.T) {
	a, root := dropRig(t)
	a.d.Prefs = newTestPrefs(t)
	a.d.Prefs.SetTheme("default", `C:\somewhere\the\user\chose`)
	pack := fixtureBundle(t, "paper")
	a.bundleDrop(pack, root)
	awaitBundle(t, a)
	a.bundleDrop(pack, root)
	awaitBundle(t, a)
	if _, customRoot := a.d.Prefs.Load().Theme(); customRoot != `C:\somewhere\the\user\chose` {
		t.Errorf("the import repointed the theme root to %q — that is the W2 bug arriving by the front door", customRoot)
	}
	drainThemeApply(t, a, a.themeGen.Load())
}

// ---------------------------------------------------------------------------
// The import report
// ---------------------------------------------------------------------------

// TestEveryDegradeReachesASurface is the gate that had to exist before the
// metadata ruling could.
//
// Sidecar.Notes() had collected degrade reports since W1 and a census across the
// tree found its only readers were TESTS — the format promised "degrade with a
// note" and the note reached nobody. W8's metadata truncation would have inherited
// exactly that, so the truncation would have been silent in practice however
// loudly the format described it.
//
// It drives buildThemeReport and noteThemeReport, which is the shipped pair, and
// then asserts on the toast — the surface a human actually reads.
func TestEveryDegradeReachesASurface(t *testing.T) {
	// A sidecar carrying one of each input class: a metadata degrade (W8), and an
	// element the reader skipped (the forward-compat path, W1).
	long := strings.Repeat("é", theme.NameRuneCap+30)
	sc, err := theme.ParseSidecar([]byte("[theme]\nformat = 1\nname = Paper\ncredit = " + long +
		"\n\n[element.mystery]\nkind = something_from_2029\n"))
	if err != nil {
		t.Fatalf("the fixture refused to load: %v", err)
	}
	if len(sc.Notes()) < 2 {
		t.Fatalf("the fixture produced %d notes, want at least the degrade and the skip — "+
			"this gate would be measuring nothing", len(sc.Notes()))
	}

	report := buildThemeReport(sc, []string{"Court Serif"}, "unbound: ic_chatlog_left")
	if len(report) < 4 {
		t.Fatalf("the report holds %d entries, want the notes plus the fonts plus the unbound keys: %v",
			len(report), report)
	}
	if !reportMentions(report, "credit") {
		t.Errorf("the metadata degrade is missing from the report: %v\n"+
			"A ruling that shortens somebody's attribution line and says nothing is a silent "+
			"truncation with extra steps", report)
	}
	if !reportMentions(report, "Court Serif") || !reportMentions(report, "ic_chatlog_left") {
		t.Errorf("an input this report claims to carry is missing: %v", report)
	}

	a := newTestApp(t, bareTestApp, nil)
	a.noteThemeReport("paper", report)
	if a.toast.Line(time.Now()) == "" {
		t.Fatal("the report reached no surface — this is the defect the file exists to close")
	}
	if !strings.Contains(a.toast.Line(time.Now()), "paper") || !strings.Contains(a.toast.Line(time.Now()), "note") {
		t.Errorf("the line does not say which theme or how many notes:\n  %s", a.toast.Line(time.Now()))
	}
	if len(a.themeReport) != len(report) {
		t.Errorf("the app kept %d of %d notes", len(a.themeReport), len(report))
	}

	// AND IT DOES NOT NAG. An apply is not a user action — healTheme re-kicks one
	// on any T1 eviction of a theme texture — so the SAME report arriving again
	// must not re-post the line.
	a.toast.Clear()
	a.noteThemeReport("paper", report)
	if a.toast.Line(time.Now()) != "" {
		t.Errorf("an eviction heal re-posted the same report: %q", a.toast.Line(time.Now()))
	}

	// A CLEAN THEME SAYS NOTHING. A report that fires on every install is one
	// everybody learns to ignore, which is the same as not having one.
	b := newTestApp(t, bareTestApp, nil)
	b.noteThemeReport("clean", nil)
	if b.toast.Line(time.Now()) != "" {
		t.Errorf("a theme with nothing to report still posted %q", b.toast.Line(time.Now()))
	}
}

// TestImportReportNamesEveryDeclaredGap states the requirement as a gate:
// an AO2 feature this client INHERITS rather than imports must be named,
// with its reason, on the theme that ships one.
//
// WHY IT IS A CENSUS OVER themeReportGaps AND NOT THREE HAND-WRITTEN CASES. The
// gaps are a table precisely so a third one is a row; a gate that listed the two
// that exist today would go green the day somebody added the third and reported
// nothing. So it walks the table, builds a sidecar that trips exactly that row, and
// demands a line — which is a claim about the mechanism rather than about its
// current contents.
//
// The two gaps are `[import] lobby_design` and `per_misc`. `_sharp` is the one
// declared gap deliberately absent, for the reason themereport.go states: it is not
// on the sidecar and there is no census to ask.
func TestImportReportNamesEveryDeclaredGap(t *testing.T) {
	if len(themeReportGaps) == 0 {
		t.Fatal("the declared-gap table is empty — two inherited gaps are expected that the reader " +
			"records and nothing applies, and this gate would be measuring nothing")
	}
	for i, g := range themeReportGaps {
		sc := theme.NewSidecar()
		if g.on(sc) {
			t.Fatalf("gap %d fires on a theme that declares nothing — every install would carry the "+
				"line, and a report that always fires is one nobody reads", i)
		}
		if got := buildThemeReport(sc, nil, ""); reportMentions(got, g.line) {
			t.Fatalf("gap %d is reported before anything declares it: %v", i, got)
		}
		// Trip exactly this row, through the FORMAT's own parser rather than by
		// assigning the field: the flag has to survive the round trip a real import
		// makes, and a gate that set s.Import.PerMisc directly would stay green with
		// the reader's own [import] parse deleted.
		tripped := tripGapViaTheReader(t, i)
		if !g.on(tripped) {
			t.Fatalf("gap %d did not survive a parse — the flag the report reads is not the flag the "+
				"reader writes", i)
		}
		got := buildThemeReport(tripped, nil, "")
		if !reportMentions(got, g.line) {
			t.Errorf("a theme declaring gap %d gets no line about it: %v\n"+
				"Five declared gaps, by name, with the reason — a client that silently drops "+
				"half a theme teaches its author nothing", i, got)
		}
	}

	// AND THE PRESERVED ENTRIES, the other half of "nothing is silent any more":
	// an `[x.*]` vendor section is carried through byte-for-byte, which is correct
	// and — without this line — indistinguishable from having been eaten.
	withVendor, err := theme.ParseSidecar([]byte("[theme]\nformat = 1\n\n[x.someeditor]\nlayer = 3\n"))
	if err != nil {
		t.Fatalf("the vendor-section fixture refused to load: %v", err)
	}
	if len(withVendor.Unknown()) == 0 {
		t.Fatal("the fixture's [x.*] section was not preserved — the gate below would measure nothing")
	}
	if got := buildThemeReport(withVendor, nil, ""); !reportMentions(got, "preserved unchanged") {
		t.Errorf("a carried-through vendor section is not reported: %v", got)
	}
}

// tripGapViaTheReader parses a sidecar whose [import] section turns on exactly the
// i-th declared gap, by finding the one flag that does it. Brute force over a tiny
// fixed set, so a new gap needs no change here — only its key added to the list.
func tripGapViaTheReader(t *testing.T, i int) *theme.Sidecar {
	t.Helper()
	for _, key := range [...]string{"lobby_design", "per_misc"} {
		sc, err := theme.ParseSidecar([]byte("[theme]\nformat = 1\n\n[import]\n" + key + " = 1\n"))
		if err != nil {
			t.Fatalf("[import] %s = 1 will not parse: %v", key, err)
		}
		if themeReportGaps[i].on(sc) {
			return sc
		}
	}
	t.Fatalf("no [import] key in this helper turns on gap %d — add it here, so the gate keeps "+
		"driving the reader rather than the struct field", i)
	return nil
}

func reportMentions(report []string, needle string) bool {
	for _, r := range report {
		if strings.Contains(r, needle) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// The seams
// ---------------------------------------------------------------------------

// TestTheDropRouterAndTheExtractorAgreeOnWhatABundleIs. The routing constant used
// to be a literal declared beside a comment promising it would become an alias
// when the extractor landed. It did.
func TestTheDropRouterAndTheExtractorAgreeOnWhatABundleIs(t *testing.T) {
	if themePackExt != themepack.PackExt {
		t.Fatalf("the drop router claims %q and the extractor writes %q", themePackExt, themepack.PackExt)
	}
	src := bundleGateSource(t, "dropclaim.go")
	if strings.Contains(src, `themePackExt = ".aotheme"`) {
		t.Error("themePackExt is a literal again — the router and the extractor can now drift, which " +
			"is precisely what the alias exists to prevent")
	}
}

// ---------------------------------------------------------------------------
// The Settings row — the browse half
// ---------------------------------------------------------------------------

// TestTheImportRowSaysWhatWillHappenNext drives the row's wording through its own
// pure builder: idle, in flight, and armed. The armed line is the one that matters
// — it is the client's consent sentence, and it must say that nothing has been
// written yet, because that is the fact that makes pressing the button safe.
func TestTheImportRowSaysWhatWillHappenNext(t *testing.T) {
	idle := buildThemeImportRow("", false)
	if idle.button != "Browse…" || !strings.Contains(idle.note, "drag") {
		t.Errorf("the resting row is %+v — it must offer both ways in", idle)
	}
	busy := buildThemeImportRow("", true)
	if busy.note == idle.note {
		t.Error("the row says nothing different while a bundle is being read")
	}
	armed := buildThemeImportRow(filepath.Join("C:", "dl", "umineko.aotheme"), false)
	if armed.button != "Import" {
		t.Errorf("the armed button reads %q, want the act it performs", armed.button)
	}
	if !strings.Contains(armed.note, "umineko.aotheme") {
		t.Errorf("the armed row is %q — it must name the bundle it would import", armed.note)
	}
	if !strings.Contains(armed.note, "nothing has been written") {
		t.Errorf("the armed row is %q — the whole consent rests on saying nothing has happened yet", armed.note)
	}
}

// TestAnExpiredConsentTakesTheImportButtonAway. The row is memoized, and the
// consent expires on a CLOCK rather than on an event — so a memo keyed on the
// stored path would leave an Import button offering something the funnel would
// refuse.
func TestAnExpiredConsentTakesTheImportButtonAway(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	pack := fixtureBundle(t, "paper")
	a.themeImp.armedPath, a.themeImp.armedAt = pack, time.Now()
	if got := a.themeImportRow(); got.button != "Import" {
		t.Fatalf("a live consent shows %q", got.button)
	}
	a.themeImp.armedAt = time.Now().Add(-2 * themeImportConsentWindow)
	if got := a.themeImportRow(); got.button != "Browse…" {
		t.Errorf("an EXPIRED consent still offers %q — the memo is keyed on the stored path "+
			"rather than the live one", got.button)
	}
}

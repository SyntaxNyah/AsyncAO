package uikit

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// Fonts owns font faces, fallback chains and font caches.
type Fonts struct {
	font    *ttf.Font
	fontBig *ttf.Font
	// Device-scaled chrome faces, rasterized at final device size and drawn 1:1 to avoid SetScale blur. c.Fonts.font stays
	// the logical layout reference; only textTexture uses these. At textDevPct==100 they share font/fontBig.
	fontDev, fontBigDev *ttf.Font
	// panelFont is the chrome face for the panel being drawn, nil for the client's own; widgets read it via
	// Fonts.ChromeFace(). An override, never a swap of c.Fonts.font: every font-lifetime guard compares against c.Fonts.font, so
	// assigning over it would Close a face still in use. Frame.Begin also zeroes it, so a panic can't leave the client
	// in one panel's font.
	panelFont *ttf.Font
	// User-scaled font sets (chat box, log/OOC lists): the user's chain plus the embedded last resort.
	chatSet fontSet
	logSet  fontSet
	// Device-scaled siblings of chatSet/logSet; the logical sets stay the wrap/measure baseline.
	chatSetDev fontSet
	logSetDev  fontSet
	// listSet and its device sibling are the larger text of the server list.
	listSet    fontSet
	listSetDev fontSet
	// The chrome set: the same chain headed by the chrome face, so plain labels can fall back to a covering face
	// instead of drawing tofu. Built on the first non-ASCII chrome label.
	chromeSet    fontSet
	chromeSetDev fontSet
	// fontChain holds the override TTF/TTC bytes in chain order (≤ FontChainCap); they must outlive their fonts,
	// because RWFromMem points straight at them.
	fontChain    [][]byte
	fontNames    []string // diagnostics (settings status line)
	fontChainGen int      // bumped per Fonts.SetChain; sets rebuild lazily
	// chromeData holds the whole-UI override bytes; nil = embedded. Fonts.SetChrome compares by slice identity.
	chromeData []byte
	// pickMemo caches per-line font picks and whether the pick fully covers the line; a coverage scan per rune per row
	// every frame would be too slow. Cleared on any font rebuild.
	pickMemo map[pickKey]pickResult
	// coverHint is the last pick, so the covers() call right after *FontFor is a compare. Fonts.CoversFace is correct on a
	// miss.
	coverHintFont *ttf.Font
	coverHintText string
	coverHintOK   bool
	// Colour-emoji face, kept apart from the chain so the single-font fast path is unchanged. emojiData is the file
	// bytes (nil = not loaded) and must outlive the faces, which alias it through RWFromMem.
	emojiData  []byte
	emojiFonts map[int]*ttf.Font
	// emojiCover is emojiData's cmap, for buildSet. emojiAsked stops the byte scan for emoji after the first request.
	emojiCover *sfnt.Font
	emojiAsked bool
	// Broad-Unicode text fallback faces, loaded off-thread after the first non-ASCII rune; they join the per-size set.
	// The bytes must outlive the faces (RWFromMem). Bumping fontChainGen on install rebuilds every set.
	fallbackData [][]byte
	// sfnt coverage faces in the same order as a set's entries (chain, embedded, fallback). sfntBuf is the reused
	// GlyphIndex scratch. wantFallback is raised by the non-ASCII scan; the App drains it to start the load.
	chainCover    []*sfnt.Font
	fallbackCover []*sfnt.Font
	embeddedCover *sfnt.Font
	sfntBuf       sfnt.Buffer
	wantFallback  bool
	// Each request is raised once: on a machine without the faces, raising it on every draw would keep the loop busy.
	fallbackAsked bool
	cjkAsked      bool
	// CJK tier: big faces (13-35 MB each), loaded only when a CJK letter is drawn; apart so the tiers load
	// independently.
	cjkData  [][]byte
	cjkCover []*sfnt.Font
	wantCJK  bool
	// Faces the font database supplied for runes nothing in the preferred chains covered. Appended last, so they never
	// outrank a preferred pick.
	discoveredData  [][]byte
	discoveredCover []*sfnt.Font
	// missingRunes records runes nothing could draw, drained once a frame by the App. A fixed array because Fonts.CoverRunes
	// must not allocate; once full it stops recording, and the next frame picks up what is still missing.
	missingRunes [DiscoveredQueueCap]rune
	missingN     int
	// Per-element theme faces from courtroom_fonts.ini, read off-thread (≤ ThemeFaceCap). The bytes must outlive the
	// faces, so Fonts.SetThemeFaces closes the element sets first. themeFaceCover holds the index-aligned sfnt cmap face.
	themeFaceData  [][]byte
	themeFaceCover []*sfnt.Font
	// themeFaceQt is each face's Qt row pitch: OS/2 usWinAscent/usWinDescent, which AO2's Qt stacks chatbox rows by and
	// SDL_ttf does not expose. Parsed once per apply.
	themeFaceQt []theme.QtRowPitch
	// One logical and one device set per element, not per face: each pins its own size, or two elements at different
	// sizes would make buildSet rebuild and purge on every draw. Built on first use.
	themeElemSets    [ThemeFontElemCount]fontSet
	themeElemSetsDev [ThemeFontElemCount]fontSet
	// emojiLoad starts the one-shot colour-emoji read; the App owns it, but a widget can be the first to show an emoji.
	// nil in tests.
	emojiLoad func()
	// sharedFontGen is one more than the Fonts.Generation of the Ctx whose faces Fonts.ShareFrom last took; 0 is none.
	sharedFontGen int
	// deviceFaces maps markup fonts to the device-sized faces their labels rasterize with.
	deviceFaces map[*ttf.Font]*ttf.Font
	// faceFonts names the registered font and size of each open face, so measuring and the raster workers can reopen it.
	faceFonts map[*ttf.Font]faceFont
	// sys holds the font bytes and measures; NewCtx sets it, and it stays nil on a headless Ctx, whose faces then measure nothing.
	sys   *text.System
	scale *Scale
	text  *Text
}

func newFonts(sc *Scale) *Fonts { return &Fonts{scale: sc} }

func (fo *Fonts) beginFrame() {
	// Brackets restore this by defer; zeroed anyway so a panic can't leave the client in one panel's font.
	fo.panelFont = nil
}

// UIFontSize is the default chrome size, small because the renderer never scales down (downscaled text is blurry).
const UIFontSize = 12

// UIFontSizeBig is for headings.
const UIFontSizeBig = 18

// pickMemoInit and emojiFontsInit are first-allocation sizes; the caps are textCacheMax and the size count.
const pickMemoInit = 256

const emojiFontsInit = 4

// maxFontRasterData bounds the faces recorded in faceFonts and the raster styles the text keeps.
const maxFontRasterData = 512

type faceFont struct {
	ref  text.FontRef
	size int
}

func loadEmbeddedFont(size int) (*ttf.Font, error) {
	rw, err := sdl.RWFromMem(goregular.TTF)
	if err != nil {
		return nil, err
	}
	return ttf.OpenFontRW(rw, 1, size)
}

// OpenFont opens a face and registers its immutable bytes with the text system for measuring and worker-thread raster faces.
func (fo *Fonts) OpenFont(data []byte, size int) (*ttf.Font, error) {
	face, err := memFont(data, size)
	if err != nil {
		return nil, err
	}
	fo.registerFace(face, data, size)
	return face, nil
}

func (fo *Fonts) openEmbeddedFont(size int) (*ttf.Font, error) {
	return fo.OpenFont(goregular.TTF, size)
}

func (fo *Fonts) registerEmbeddedFace(face *ttf.Font, size int) {
	fo.registerFace(face, goregular.TTF, size)
}

func (fo *Fonts) registerFace(face *ttf.Font, data []byte, size int) {
	if face == nil || len(fo.faceFonts) >= maxFontRasterData {
		return
	}
	ref := fo.sys.AddFont(data)
	if ref == (text.FontRef{}) {
		return
	}
	if fo.faceFonts == nil {
		fo.faceFonts = make(map[*ttf.Font]faceFont, maxFontRasterData)
	}
	fo.faceFonts[face] = faceFont{ref: ref, size: size}
}

// ForgetFace gives the text system back the font bytes of a face about to close.
func (fo *Fonts) ForgetFace(face *ttf.Font) {
	ff, ok := fo.faceFonts[face]
	if !ok {
		return
	}
	delete(fo.faceFonts, face)
	fo.sys.ReleaseFont(ff.ref)
}

func (fo *Fonts) closeFont(face *ttf.Font) {
	if face == nil {
		return
	}
	fo.ForgetFace(face)
	face.Close()
}

// fontOf is the bytes and size a worker thread reopens face from.
func (fo *Fonts) fontOf(face *ttf.Font) (data []byte, size int, ok bool) {
	ff, ok := fo.faceFonts[face]
	if !ok {
		return nil, 0, false
	}
	data = fo.sys.FontData(ff.ref)
	return data, ff.size, data != nil
}

// FaceHeight is face's glyph box height in device pixels, without the leading; 0 for a face OpenFont did not open.
func (fo *Fonts) FaceHeight(face *ttf.Font) int32 {
	ff, ok := fo.faceFonts[face]
	if !ok {
		return 0
	}
	return int32(fo.sys.Measure("", text.Style{Font: ff.ref, Size: ff.size}).Height)
}

// LineSpacing is face's row advance in device pixels, which every message raster steps by; 0 when the face was not
// opened through OpenFont.
func (fo *Fonts) LineSpacing(face *ttf.Font) int32 {
	ff, ok := fo.faceFonts[face]
	if !ok {
		return 0
	}
	return int32(fo.sys.Measure("", text.Style{Font: ff.ref, Size: ff.size}).LineSpacing)
}

// Base returns the chrome font regardless of which panel is mid-draw.
func (fo *Fonts) Base() *ttf.Font { return fo.font }

// panelWidthKey carries the face too, or two panels at different sizes would read each other's widths.
type panelWidthKey struct {
	font *ttf.Font
	text string
	// bold: synthetic emboldening widens advances, and the log places the message at name-start + name-width, so
	// measuring plain and drawing bold would slide the message onto the name's last glyph.
	bold bool
}

// Fonts.ChromeFace is the panel's face when one is set, else c.Fonts.font, which keeps the same cache key and atlas position.
func (fo *Fonts) ChromeFace() *ttf.Font {
	if fo.panelFont != nil {
		return fo.panelFont
	}
	return fo.font
}

// Fonts.ChromeFaceFor is Fonts.ChromeFace for a known string: for non-ASCII, the chrome set's first face, which carries the
// fallback chain. A panel face is returned as is, being the first face of its element's set.
func (fo *Fonts) ChromeFaceFor(text string) *ttf.Font {
	face := fo.ChromeFace()
	if !hasNonASCII(text) {
		return face
	}
	fo.NoteScript(text) // start the off-thread fallback load, exactly as Fonts.ChatFor does
	if fo.panelFont != nil {
		return face
	}
	fonts := fo.buildSet(&fo.chromeSet, fo.fontChain, fo.chainCover, DefaultScalePct, DefaultScalePct, fo.font, false)
	if len(fonts) <= 1 {
		return face // nothing loaded yet; the text re-draws when a face lands
	}
	return fo.pickIn(&fo.chromeSet, fonts, DefaultScalePct, text)
}

// hasNonASCII is the one-byte-pass check in front of every chrome fallback decision.
func hasNonASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= asciiLimit {
			return true
		}
	}
	return false
}

// PushPanel sets f as the chrome face and returns the previous one: defer c.Fonts.PopPanel(c.Fonts.PushPanel(face)). By
// value because a restore closure allocates per call on per-frame draws. A nil face or the chrome face writes nothing.
func (fo *Fonts) PushPanel(f *ttf.Font) *ttf.Font {
	prev := fo.panelFont
	if f != nil && f != fo.font {
		fo.panelFont = f
	}
	return prev
}

// PopPanel restores what Fonts.PushPanel returned, always via defer so an early return can't leak the face.
func (fo *Fonts) PopPanel(prev *ttf.Font) { fo.panelFont = prev }

// fontSet is one scaled chain: overrides, embedded, then fallbacks. cover holds each entry's sfnt face, because
// SDL_ttf's GlyphMetrics returns .notdef metrics without error and can't report coverage.
type fontSet struct {
	fonts []*ttf.Font
	cover []*sfnt.Font
	pct   int
	gen   int
	// devPct is the device scale a device set was built at (logical sets: 0); a UI-scale change rebuilds on it.
	devPct int
	// srcChain/srcCover are the chain this set was built from, so the device sibling can rebuild from the same source.
	srcChain []([]byte)
	srcCover []*sfnt.Font
	// emoji is the set's colour-emoji face, the last entry of fonts, nil while not loaded.
	emoji *ttf.Font
}

// FontChainCap bounds the override chain (a primary plus a few CJK fallbacks).
const FontChainCap = 4

// Chat returns the IC box primary font at pct percent of the chrome size; Fonts.ChatFor picks per text.
func (fo *Fonts) Chat(pct int) *ttf.Font {
	return fo.fontsFor(&fo.chatSet, pct)[0]
}

// ChatFor returns the chat set's first face and records whether it covers text; non-ASCII requests the fallback
// load.
func (fo *Fonts) ChatFor(pct int, text string) *ttf.Font {
	fo.NoteScript(text)
	return fo.pickSet(&fo.chatSet, pct, text)
}

// List returns the server list's primary font at pct percent.
func (fo *Fonts) List(pct int) *ttf.Font {
	return fo.fontsFor(&fo.listSet, pct)[0]
}

// Log returns the log/OOC list primary font at pct percent.
func (fo *Fonts) Log(pct int) *ttf.Font {
	return fo.fontsFor(&fo.logSet, pct)[0]
}

// LogFor picks the covering font for one log line (see Fonts.ChatFor).
func (fo *Fonts) LogFor(pct int, text string) *ttf.Font {
	fo.NoteScript(text)
	return fo.pickSet(&fo.logSet, pct, text)
}

// Theme returns element el's primary face at pct, from el's own fontSet: the theme's family when face indexes one,
// else the user's chain.
func (fo *Fonts) Theme(el ThemeFontElem, face, pct int) *ttf.Font {
	return fo.themeFontsFor(el, face, pct)[0]
}

// ThemeFor is Fonts.Theme with the per-line coverage pick (see Fonts.ChatFor).
func (fo *Fonts) ThemeFor(el ThemeFontElem, face, pct int, text string) *ttf.Font {
	fo.NoteScript(text)
	s := &fo.themeElemSets[el]
	return fo.pickIn(s, fo.themeFontsFor(el, face, pct), pct, text)
}

// Fonts.SetThemeFaces installs theme face bytes (nil clears). The element sets alias the outgoing bytes (RWFromMem), so they
// are closed here before the bytes lose their last reference. Render thread.
func (fo *Fonts) SetThemeFaces(data [][]byte) {
	if len(data) > ThemeFaceCap {
		data = data[:ThemeFaceCap]
	}
	if len(data) == 0 && fo.themeFaceData == nil {
		return // already clear — the overwhelmingly common no-theme-font case
	}
	fo.dropThemeElemSets()
	fo.themeFaceData = data
	fo.themeFaceCover = fo.themeFaceCover[:0]
	fo.themeFaceQt = fo.themeFaceQt[:0]
	for _, d := range data {
		fo.themeFaceCover = append(fo.themeFaceCover, parseCover(d))
		// Same index, same bytes: the Qt row pitch can't belong to a different face than its cover.
		fo.themeFaceQt = append(fo.themeFaceQt, theme.ReadQtRowPitch(d))
	}
	fo.fontChainGen++ // every fontSet (global AND per-element) rebuilds; wrap caches invalidate
	// Labels, emoji rasters and line picks key on the old face pointers; a theme apply is a user action.
	fo.text.PurgeCache()
	fo.pickMemo = nil
	fo.coverHintFont = nil
}

// dropThemeElemSets closes every per-element set; a set may share the chrome face as its last resort, which it must not
// close.
func (fo *Fonts) dropThemeElemSets() {
	for i := range fo.themeElemSets {
		s := &fo.themeElemSets[i]
		for _, f := range s.fonts {
			if f != nil && f != fo.font {
				fo.closeFont(f)
			}
		}
		s.fonts, s.cover, s.srcChain, s.srcCover = nil, nil, nil, nil
		s.pct, s.devPct, s.gen = 0, 0, 0
	}
	for i := range fo.themeElemSetsDev {
		s := &fo.themeElemSetsDev[i]
		for _, f := range s.fonts {
			if f != nil && f != fo.fontDev {
				fo.closeFont(f)
			}
		}
		s.fonts, s.cover, s.srcChain, s.srcCover = nil, nil, nil, nil
		s.pct, s.devPct, s.gen = 0, 0, 0
	}
}

// Fonts.NoteScript raises the load requests the first time a script is seen: broad fallback on any non-ASCII rune, CJK on a
// CJK rune, kept separate so the first European accent can't swallow a later CJK request. Settled, it skips the byte
// scan.
func (fo *Fonts) NoteScript(text string) {
	needBroad := fo.fallbackData == nil && !fo.fallbackAsked
	needCJK := fo.cjkData == nil && !fo.cjkAsked
	needEmoji := fo.emojiData == nil && !fo.emojiAsked && fo.emojiLoad != nil
	if !needBroad && !needCJK && !needEmoji {
		return
	}
	nonASCII, cjkMaybe := scanScriptBytes(text)
	if !nonASCII {
		return
	}
	if needBroad {
		fo.wantFallback, fo.fallbackAsked = true, true
		PushWake() // the App starts the load next frame; an idle screen would never run one
	}
	if needCJK && cjkMaybe && hasCJKRune(text) {
		fo.wantCJK, fo.cjkAsked = true, true
		PushWake()
	}
	if needEmoji && render.NeedsEmojiFallback(text) {
		fo.requestEmoji()
	}
}

// requestEmoji asks the App once per session to load the colour-emoji face; Fonts.SetEmoji then rebuilds every set with
// it last.
func (fo *Fonts) requestEmoji() {
	if fo.emojiData != nil || fo.emojiAsked || fo.emojiLoad == nil {
		return
	}
	fo.emojiAsked = true
	fo.emojiLoad()
}

// Fonts.TakeWantsFallback / Fonts.TakeWantsCJK report and clear whether their script was seen since the last drain.
func (fo *Fonts) TakeWantsFallback() bool {
	if fo.wantFallback {
		fo.wantFallback = false
		return true
	}
	return false
}

func (fo *Fonts) TakeWantsCJK() bool {
	if fo.wantCJK {
		fo.wantCJK = false
		return true
	}
	return false
}

// pickResult is the face chosen for a line's visible runes and whether it covers every rune, invisible ones included:
// SDL_ttf draws .notdef for any rune the face lacks. covered==false sends Fonts.CoversFace's reader to the per-glyph raster.
type pickResult struct {
	font    *ttf.Font
	covered bool
}

// pickKey scopes a memoized pick to set and scale; text alone would hand back another surface's face.
type pickKey struct {
	text string
	set  *fontSet
	pct  int32
}

// pickSet memoizes the per-line coverage pick; the single-font set (len==1) skips it.
func (fo *Fonts) pickSet(s *fontSet, pct int, text string) *ttf.Font {
	return fo.pickIn(s, fo.fontsFor(s, pct), pct, text)
}

// pickIn is pickSet's body with the faces already built, so a per-element set shares the memo.
func (fo *Fonts) pickIn(s *fontSet, fonts []*ttf.Font, pct int, text string) *ttf.Font {
	if len(fonts) == 1 {
		fo.noteCoverHint(fonts[0], text, true)
		return fonts[0]
	}
	key := pickKey{text: text, set: s, pct: int32(pct)}
	if r, ok := fo.pickMemo[key]; ok {
		fo.noteCoverHint(r.font, text, r.covered)
		return r.font
	}
	f, covered := pickFont(fonts, s.cover, &fo.sfntBuf, text)
	if !covered {
		// The first face lacks a rune; offer runes no other face has to the system-font search. In the memo-miss branch
		// so this runs once per string, not per frame. Without it, chrome labels could never ask for a missing script.
		fo.noteUncoveredIn(s, text)
	}
	if fo.pickMemo == nil {
		fo.pickMemo = make(map[pickKey]pickResult, pickMemoInit)
	} else if len(fo.pickMemo) >= textCacheMax {
		clear(fo.pickMemo) // bounded: wholesale reset, repopulates hot lines
	}
	fo.pickMemo[key] = pickResult{font: f, covered: covered}
	fo.noteCoverHint(f, text, covered)
	return f
}

// noteUncoveredIn queues every rune no face in s covers; called only from pickIn's memo-miss branch.
func (fo *Fonts) noteUncoveredIn(s *fontSet, text string) {
	for _, r := range text {
		if r < 0x80 || isInvisibleRune(r) {
			continue
		}
		if !anyCoversRune(s.cover, &fo.sfntBuf, r) {
			fo.noteUncovered(r)
		}
	}
}

// noteCoverHint records the pick so the covers() check right after it is a pointer and string compare.
func (fo *Fonts) noteCoverHint(f *ttf.Font, text string, covered bool) {
	fo.coverHintFont, fo.coverHintText, fo.coverHintOK = f, text, covered
}

// Fonts.CoversFace reports whether the pick that returned primary covered text. No memo entry means the single-font fast
// path, which counts as covered. Read after the matching *FontFor in the same frame; primary identifies the set.
func (fo *Fonts) CoversFace(primary *ttf.Font, text string) bool {
	if primary != nil && primary == fo.coverHintFont && text == fo.coverHintText {
		return fo.coverHintOK
	}
	s := fo.setOf(primary)
	if s == nil {
		return true // chrome-only / headless: no pick was memoized for it
	}
	r, ok := fo.pickMemo[pickKey{text: text, set: s, pct: int32(s.pct)}]
	return !ok || r.covered
}

// setPairCount is every (logical, device) pair: chat, log, chrome, list, plus one per theme-dressable element.
const setPairCount = 4 + int(ThemeFontElemCount)

// setPairs returns every pair in one place, so setOf, setIndexOf, Destroy and Fonts.SetChrome can't miss a set.
// A fixed array, walked only on raster-build paths and font swaps.
func (fo *Fonts) setPairs() [setPairCount][2]*fontSet {
	var out [setPairCount][2]*fontSet
	out[0] = [2]*fontSet{&fo.chatSet, &fo.chatSetDev}
	out[1] = [2]*fontSet{&fo.logSet, &fo.logSetDev}
	out[2] = [2]*fontSet{&fo.chromeSet, &fo.chromeSetDev}
	out[3] = [2]*fontSet{&fo.listSet, &fo.listSetDev}
	for i := 0; i < int(ThemeFontElemCount); i++ {
		out[4+i] = [2]*fontSet{&fo.themeElemSets[i], &fo.themeElemSetsDev[i]}
	}
	return out
}

// setOf finds the set a picked face belongs to, by pointer; font instances are unique per size, so no pct is needed.
func (fo *Fonts) setOf(primary *ttf.Font) *fontSet {
	pairs := fo.setPairs()
	for _, p := range pairs {
		for _, f := range p[0].fonts {
			if f == primary {
				return p[0]
			}
		}
	}
	return nil
}

// Fonts.CoverRunes returns each rune's face: the first in primary's set whose cmap has it, else primary. Once per raster
// build.
func (fo *Fonts) CoverRunes(primary *ttf.Font, runes []rune) []*ttf.Font {
	out := make([]*ttf.Font, len(runes))
	s := fo.setOf(primary)
	if s == nil {
		for i := range out {
			out[i] = primary
		}
		return out
	}
	for i, r := range runes {
		out[i] = primary
		found := false
		for j, cov := range s.cover {
			if coverHasRune(cov, &fo.sfntBuf, r) {
				out[i] = s.fonts[j]
				found = true
				break
			}
		}
		// About to draw as .notdef: queue it so the search can find an installed font and this text re-rasters a frame
		// or two later. Zero-width runes are skipped; no font is expected to cover them and they would waste the queue.
		if !found && !isInvisibleRune(r) {
			fo.noteUncovered(r)
		}
	}
	return out
}

// uncoveredPictograph reports a BMP pictograph (♥ ✨ ⭐ ⌛) no face in primary's chain covers. Without VS16,
// render.NeedsEmojiFallback routes nothing to the colour face, so it would draw as a box. Called only after the pick
// failed.
func (fo *Fonts) uncoveredPictograph(primary *ttf.Font, text string) bool {
	s := fo.setOf(primary)
	if s == nil {
		return false // chrome-only / headless: no chain to be uncovered by
	}
	for _, r := range text {
		if render.BMPPictograph(r) && !fo.setCovers(s, r) {
			return true
		}
	}
	return false
}

// uncoveredPictographMask is true per rune where the colour face must take over; nil when none, allocating nothing.
func (fo *Fonts) uncoveredPictographMask(primary *ttf.Font, runes []rune) []bool {
	s := fo.setOf(primary)
	if s == nil {
		return nil
	}
	var mask []bool
	for i, r := range runes {
		if !render.BMPPictograph(r) || fo.setCovers(s, r) {
			continue
		}
		if mask == nil {
			mask = make([]bool, len(runes))
		}
		mask[i] = true
	}
	return mask
}

// setCovers reports whether any face in s has r, so the pictograph check and face resolution agree on "covered".
func (fo *Fonts) setCovers(s *fontSet, r rune) bool {
	return anyCoversRune(s.cover, &fo.sfntBuf, r)
}

// isInvisibleRune reports formatting characters meant to render as nothing (joiners, variation selectors, directional
// marks, the BOM). They rarely appear in a cmap, so a miss is not a missing font.
func isInvisibleRune(r rune) bool {
	for _, span := range invisibleRunes {
		if r >= span.lo && r <= span.hi {
			return true
		}
	}
	return false
}

// invisibleRunes are the ranges isInvisibleRune reports, inclusive.
//
//nolint:mnd // a named range table (rule 9)
var invisibleRunes = [...]struct{ lo, hi rune }{
	{0x00AD, 0x00AD},   // soft hyphen
	{0x200B, 0x200D},   // ZWSP / ZWNJ / ZWJ
	{0x200E, 0x200F},   // LRM / RLM
	{0x202A, 0x202E},   // bidi embedding / override
	{0x2060, 0x2064},   // word joiner and invisible operators
	{0x2066, 0x2069},   // bidi isolates
	{0xFEFF, 0xFEFF},   // BOM / zero-width no-break space
	{0xFE00, 0xFE0F},   // variation selectors
	{0xE0000, 0xE007F}, // tag characters (emoji tag sequences)
	{0xE0100, 0xE01EF}, // variation selectors supplement
}

// setIndexOf resolves a logical face to its set, device sibling and index; (nil, nil, -1) when not in a scaled set.
func (fo *Fonts) setIndexOf(primary *ttf.Font) (logical, device *fontSet, idx int) {
	pairs := fo.setPairs()
	for _, p := range pairs {
		for i, f := range p[0].fonts {
			if f == primary {
				return p[0], p[1], i
			}
		}
	}
	return nil, nil, -1
}

// FontSetKind is the face set Fonts.SetOf found a face in.
type FontSetKind uint8

const (
	FontSetNone FontSetKind = iota
	FontSetChat
	FontSetLog
	FontSetChrome
	FontSetList
	FontSetTheme // elem says which theme element
	fontSetUnknown
)

// SetOf reports the set a logical face belongs to, its index there and the set's size, for the Fonts debug tab.
// shared is true for the base face, which every 100% set without a custom chrome font aliases.
func (fo *Fonts) SetOf(font *ttf.Font) (kind FontSetKind, elem, slot, slotOf int, shared bool) {
	shared = font != nil && (font == fo.font || font == fo.fontDev)
	s, _, idx := fo.setIndexOf(font)
	if s == nil {
		return FontSetNone, -1, -1, 0, shared
	}
	switch s {
	case &fo.chatSet:
		return FontSetChat, -1, idx, len(s.fonts), shared
	case &fo.logSet:
		return FontSetLog, -1, idx, len(s.fonts), shared
	case &fo.chromeSet:
		return FontSetChrome, -1, idx, len(s.fonts), shared
	case &fo.listSet:
		return FontSetList, -1, idx, len(s.fonts), shared
	}
	for i := range fo.themeElemSets {
		if s == &fo.themeElemSets[i] {
			return FontSetTheme, i, idx, len(s.fonts), shared
		}
	}
	return fontSetUnknown, -1, idx, len(s.fonts), shared
}

// Fonts.ThemeFaceRowPitch is the Qt baseline-to-baseline step of theme face index face at emPx pixels; 0 when face names no
// theme face or it carried no usable OS/2 metrics.
func (fo *Fonts) ThemeFaceRowPitch(face int, emPx int32) int32 {
	if face < 0 || face >= len(fo.themeFaceQt) {
		return 0
	}
	return fo.themeFaceQt[face].Pitch(emPx)
}

// Fonts.DiscoveredFaceCount is how many faces the font database has added to the chain.
func (fo *Fonts) DiscoveredFaceCount() int { return len(fo.discoveredData) }

// deviceCoverRunes is Fonts.CoverRunes over the device set; once per raster build.
func (fo *Fonts) deviceCoverRunes(logicalPrimary *ttf.Font, runes []rune) []*ttf.Font {
	out := make([]*ttf.Font, len(runes))
	log, dev, _ := fo.setIndexOf(logicalPrimary)
	if log == nil || fo.scale.textDevPct == DefaultScalePct || fo.scale.textDevPct == 0 {
		// 1:1 or unresolved: device faces are the logical faces.
		return fo.CoverRunes(logicalPrimary, runes)
	}
	df := fo.fontsForDev(log, dev, log.pct)
	devPrimary := logicalPrimary
	if _, _, idx := fo.setIndexOf(logicalPrimary); idx >= 0 && idx < len(df) {
		devPrimary = df[idx]
	}
	for i, r := range runes {
		out[i] = devPrimary
		found := false
		for j, cov := range log.cover { // cover is size-independent → shared with the device set
			if j < len(df) && coverHasRune(cov, &fo.sfntBuf, r) {
				out[i] = df[j]
				found = true
				break
			}
		}
		// Queued here too: this branch runs at every scale except 1:1, and auto-scale is on by default, so the IC
		// chatbox would otherwise never ask for a missing font.
		if !found && !isInvisibleRune(r) {
			fo.noteUncovered(r)
		}
	}
	return out
}

// allSameFont reports whether every entry is f, so the line is single-face after all.
func allSameFont(fonts []*ttf.Font, f *ttf.Font) bool {
	for _, x := range fonts {
		if x != f {
			return false
		}
	}
	return true
}

// SetChain installs override bytes (chain order; nil clears). They must stay referenced (RWFromMem). Render thread.
func (fo *Fonts) SetChain(names []string, data [][]byte) {
	if len(data) > FontChainCap {
		names, data = names[:FontChainCap], data[:FontChainCap]
	}
	fo.fontNames, fo.fontChain = names, data
	fo.chainCover = fo.chainCover[:0]
	for _, d := range data {
		fo.chainCover = append(fo.chainCover, parseCover(d)) // cmap face for the PICK
	}
	fo.fontChainGen++
}

// ChainNames reports the loaded override names.
func (fo *Fonts) ChainNames() []string { return fo.fontNames }

// Generation changes whenever the faces do; text measured under another value is stale.
func (fo *Fonts) Generation() int { return fo.fontChainGen }

// FaceChanged marks text measured before an external font source installed a face as stale.
func (fo *Fonts) FaceChanged() { fo.fontChainGen++ }

// Big is the heading face.
func (fo *Fonts) Big() *ttf.Font { return fo.fontBig }

// ShareFrom gives c the faces of from, a Ctx drawing another window, when they changed since the last call, and
// from's emoji loader.
func (fo *Fonts) ShareFrom(from *Ctx) {
	fo.emojiLoad = from.Fonts.emojiLoad
	if fo.sharedFontGen == from.Fonts.fontChainGen+1 {
		return
	}
	fo.sharedFontGen = from.Fonts.fontChainGen + 1
	fo.SetChain(from.Fonts.fontNames, from.Fonts.fontChain)
	fo.SetChrome(from.Fonts.chromeData)
	fo.SetFallbacks(from.Fonts.fallbackData)
	fo.SetCJK(from.Fonts.cjkData)
	fo.SetEmoji(from.Fonts.emojiData)
}

// TakeRequests asks c for the fallback faces a window's Ctx found missing; Fonts.ShareFrom carries them back.
func (fo *Fonts) TakeRequests(from *Ctx) {
	if from.Fonts.wantFallback && !fo.fallbackAsked {
		fo.wantFallback, fo.fallbackAsked = true, true
	}
	if from.Fonts.wantCJK && !fo.cjkAsked {
		fo.wantCJK, fo.cjkAsked = true, true
	}
}

// WorkPending reports a face load or a glyph scan the next frame has to start.
func (fo *Fonts) WorkPending() bool { return fo.wantFallback || fo.wantCJK || fo.missingN > 0 }

// Fonts.SetEmojiLoader sets what starts the one-shot colour-emoji read; set once, after the App that owns it is built.
func (fo *Fonts) SetEmojiLoader(load func()) { fo.emojiLoad = load }

// SetChrome swaps the chrome fonts to a face built from data (nil = embedded); the bytes must stay referenced
// (RWFromMem). Idempotent on the same slice. Returns false, leaving chrome untouched, if they don't open. Render
// thread.
func (fo *Fonts) SetChrome(data []byte) bool {
	if len(data) == 0 {
		data = nil // normalize: "no override" is always the nil slice
	}
	if data == nil && fo.chromeData == nil {
		return true // already on the embedded font — the common no-op
	}
	if data != nil && len(fo.chromeData) == len(data) && &fo.chromeData[0] == &data[0] {
		return true // same bytes installed — applyFontConfig re-ran on an unrelated change
	}
	// Build the replacements first: a bad file must never tear down the UI font.
	var nf, nfBig *ttf.Font
	var err, errBig error
	if data != nil {
		nf, err = fo.OpenFont(data, UIFontSize)
		nfBig, errBig = fo.OpenFont(data, UIFontSizeBig)
	} else {
		nf, err = fo.openEmbeddedFont(UIFontSize)
		nfBig, errBig = fo.openEmbeddedFont(UIFontSizeBig)
	}
	if err != nil || errBig != nil {
		if nf != nil {
			fo.closeFont(nf)
		}
		if nfBig != nil {
			fo.closeFont(nfBig)
		}
		return false
	}
	// Drop the sets before swapping: they may share c.Fonts.font (the pct==100 path in fontsFor), and the close guards
	// compare against the current c.Fonts.font, so swapping first would close the shared face twice. Device sets share
	// c.Fonts.fontDev likewise.
	for _, s := range []*fontSet{&fo.chatSet, &fo.logSet, &fo.listSet} {
		for _, f := range s.fonts {
			if f != fo.font && f != nil {
				fo.closeFont(f)
			}
		}
		s.fonts, s.cover = nil, nil
	}
	for _, s := range []*fontSet{&fo.chatSetDev, &fo.logSetDev, &fo.listSetDev} {
		for _, f := range s.fonts {
			if f != fo.fontDev && f != nil {
				fo.closeFont(f)
			}
		}
		s.fonts, s.cover = nil, nil
	}
	fo.dropThemeElemSets() // the per-element sets (#39) share c.Fonts.font/c.Fonts.fontDev on the same rule
	// The device chrome faces share or derive from the old pair; rebuildDeviceChrome rebuilds them below.
	if fo.fontDev != nil && fo.fontDev != fo.font {
		fo.closeFont(fo.fontDev)
	}
	if fo.fontBigDev != nil && fo.fontBigDev != fo.fontBig {
		fo.closeFont(fo.fontBigDev)
	}
	fo.fontDev, fo.fontBigDev = nil, nil
	old, oldBig := fo.font, fo.fontBig
	fo.font, fo.fontBig = nf, nfBig
	fo.chromeData = data
	if old != nil {
		fo.closeFont(old)
	}
	if oldBig != nil {
		fo.closeFont(oldBig)
	}
	// At 100% this just re-shares the new logical faces.
	fo.rebuildDeviceChrome()
	// Labels, widths and line picks key on the old face pointers; a chrome swap is a settings action.
	fo.text.PurgeCache()
	clear(fo.text.widthCache)
	clear(fo.text.devWidthCache) // device-face field memo carries the OLD chrome metrics
	fo.pickMemo = nil
	fo.coverHintFont = nil
	return true
}

// fontsFor returns the logical set's fonts, rebuilding when the scale or chain moved.
func (fo *Fonts) fontsFor(s *fontSet, pct int) []*ttf.Font {
	return fo.buildSet(s, fo.fontChain, fo.chainCover, pct, DefaultScalePct, fo.font, false)
}

// themeFontsFor builds el's own logical set from the theme's face (face indexes themeFaceData), else the user's chain;
// still a dedicated set, so an element the theme only sized pins its point size.
func (fo *Fonts) themeFontsFor(el ThemeFontElem, face, pct int) []*ttf.Font {
	chain, cover := fo.fontChain, fo.chainCover
	if face >= 0 && face < len(fo.themeFaceData) && face < len(fo.themeFaceCover) {
		chain, cover = fo.themeFaceData[face:face+1], fo.themeFaceCover[face:face+1]
	}
	return fo.buildSet(&fo.themeElemSets[el], chain, cover, pct, DefaultScalePct, fo.font, false)
}

// fontsForDev returns the device sibling opened at pct×(textDevPct/100), keyed on s.devPct, rebuilt from the logical
// set's srcChain so a per-element sibling uses the theme face. The device chrome face is its embedded last resort.
func (fo *Fonts) fontsForDev(logical, dev *fontSet, pct int) []*ttf.Font {
	return fo.buildSet(dev, logical.srcChain, logical.srcCover, pct, int(fo.scale.textDevPct), fo.fontDev, true)
}

// buildSet opens the chain at UIFontSize×pct×devPct/100², sharing chromeShare (c.Fonts.font, or c.Fonts.fontDev for a device set)
// as last resort at 1:1; close guards key off it too. A device rebuild must not purge the label and pick caches, which
// key on logical faces: mid-frame that could clear a pick just made and mis-route a mixed-script message for one frame.
func (fo *Fonts) buildSet(s *fontSet, chain [][]byte, chainCover []*sfnt.Font, pct, devPct int, chromeShare *ttf.Font, isDevice bool) []*ttf.Font {
	if devPct <= 0 {
		devPct = DefaultScalePct
	}
	if len(s.fonts) > 0 && s.pct == pct && s.devPct == devPct && s.gen == fo.fontChainGen {
		return s.fonts
	}
	if len(s.fonts) > 1 && s.fonts[0] != nil && s.fonts[0] != chromeShare {
		s.fonts[0].ClearFallbackFonts() // detach before the faces it points at close
	}
	for _, f := range s.fonts {
		if f != chromeShare {
			fo.closeFont(f)
		}
	}
	if !isDevice {
		// Keys carry the old font pointers, and rebuilds are user actions. A device rebuild skips this.
		fo.text.PurgeCache()
		fo.pickMemo = nil
		fo.coverHintFont = nil
	}
	s.fonts = s.fonts[:0]
	s.cover = s.cover[:0]
	s.emoji = nil
	s.pct, s.devPct, s.gen = pct, devPct, fo.fontChainGen
	s.srcChain, s.srcCover = chain, chainCover
	// pct and the device scale both multiply UIFontSize; devPct==100 reproduces the logical size exactly.
	size := UIFontSize * pct * devPct / (DefaultScalePct * DefaultScalePct)
	if size < 1 {
		size = 1
	}
	// The rendering font (per size) and the sfnt cover (size-independent) append in lockstep, so a skipped face can't
	// desync them.
	for i, data := range chain {
		if f, err := fo.OpenFont(data, size); err == nil {
			s.fonts = append(s.fonts, f)
			s.cover = append(s.cover, coverAt(chainCover, i))
		}
	}
	// Embedded last resort, sharing the chrome face only at 1:1 (pct and devPct both 100) and only while chrome is the
	// embedded face: a custom font's coverage isn't goregular's. Not with fallback faces either, because the first face
	// carries them, and a shared chrome face would keep pointers to faces another set's rebuild closes.
	hasFallbacks := len(chain) > 0 || len(fo.fallbackData) > 0 || len(fo.cjkData) > 0 || len(fo.discoveredData) > 0 || len(fo.emojiData) > 0
	if chromeShare == nil || (!hasFallbacks && pct == DefaultScalePct && devPct == DefaultScalePct && fo.chromeData == nil) {
		s.fonts = append(s.fonts, chromeShare)
	} else if f, err := fo.openEmbeddedFont(size); err == nil {
		s.fonts = append(s.fonts, f)
	} else {
		s.fonts = append(s.fonts, chromeShare)
	}
	if fo.embeddedCover == nil {
		fo.embeddedCover = parseCover(goregular.TTF) // goregular's cmap; parsed once
	}
	s.cover = append(s.cover, fo.embeddedCover)
	// Fallbacks after the embedded font, so Latin keeps its look. Nil for pure-ASCII sessions; a bad face is skipped.
	for i, data := range fo.fallbackData {
		if f, err := fo.OpenFont(data, size); err == nil {
			s.fonts = append(s.fonts, f)
			s.cover = append(s.cover, coverAt(fo.fallbackCover, i))
		}
	}
	// CJK tier: reached only for runes nothing above covers.
	for i, data := range fo.cjkData {
		if f, err := fo.OpenFont(data, size); err == nil {
			s.fonts = append(s.fonts, f)
			s.cover = append(s.cover, coverAt(fo.cjkCover, i))
		}
	}
	// Database-discovered faces after that, so they never win a rune a preferred face could have drawn better.
	for i, data := range fo.discoveredData {
		if f, err := fo.OpenFont(data, size); err == nil {
			s.fonts = append(s.fonts, f)
			s.cover = append(s.cover, coverAt(fo.discoveredCover, i))
		}
	}
	// Colour-emoji last: a text face that has a symbol draws it in the text's style rather than as a picture.
	if len(fo.emojiData) > 0 {
		if f, err := fo.OpenFont(fo.emojiData, size); err == nil {
			s.fonts = append(s.fonts, f)
			s.cover = append(s.cover, fo.emojiCover)
			s.emoji = f
		}
	}
	// Per-glyph fallback, the way Qt resolves fonts. Measuring goes through this chain; drawing mixed text does not, as
	// SDL_ttf 3.2.2 misplaces fallback glyphs vertically: labels compose runs (renderLabel), messages use the per-run
	// raster.
	if primary := s.fonts[0]; primary != nil && primary != chromeShare {
		for _, f := range s.fonts[1:] {
			if f != nil && f != chromeShare {
				_ = primary.AddFallbackFont(f) // a refused face leaves its glyphs as boxes, as before
			}
		}
	}
	return s.fonts
}

// noteUncovered records a rune no face could draw, for the system-font search. Raster build path only; allocation-free,
// the queue is a fixed array that stops accepting once full.
func (fo *Fonts) noteUncovered(r rune) {
	if render.BMPPictograph(r) {
		fo.requestEmoji() // no text face has this pictograph; the colour face may
	}
	if fo.missingN >= len(fo.missingRunes) {
		return
	}
	for i := 0; i < fo.missingN; i++ {
		if fo.missingRunes[i] == r {
			return // already queued this frame
		}
	}
	fo.missingRunes[fo.missingN] = r
	fo.missingN++
	PushWake() // the App hands queued runes to the font database next frame, idle screen or not
}

// Fonts.TakeMissingRunes copies out and clears the runes nothing could draw; the result aliases dst. Render thread.
func (fo *Fonts) TakeMissingRunes(dst []rune) []rune {
	dst = dst[:0]
	for i := 0; i < fo.missingN; i++ {
		dst = append(dst, fo.missingRunes[i])
	}
	fo.missingN = 0
	return dst
}

// Fonts.AddDiscoveredFace installs a face found for an undrawable rune. As Fonts.SetFallbacks: the bytes must outlive the faces
// (RWFromMem), every set rebuilds, and caches purge. A no-op past DiscoveredFaceCap. Render thread.
func (fo *Fonts) AddDiscoveredFace(data []byte) {
	if len(data) == 0 || len(fo.discoveredData) >= DiscoveredFaceCap {
		return
	}
	cover := parseCover(data)
	if cover == nil {
		return // unparseable: adding it could only displace a face that works
	}
	fo.discoveredData = append(fo.discoveredData, data)
	fo.discoveredCover = append(fo.discoveredCover, cover)
	fo.fontChainGen++
	fo.text.purgeEmojiCache()
}

// memFont opens a TTF/TTC from bytes the caller keeps alive.
func memFont(data []byte, size int) (*ttf.Font, error) {
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		return nil, err
	}
	return ttf.OpenFontRW(rw, 1, size)
}

// SetEmoji installs the colour-emoji bytes (nil clears); they must stay referenced (RWFromMem). Render thread.
func (fo *Fonts) SetEmoji(data []byte) {
	for _, f := range fo.emojiFonts {
		if f != nil {
			fo.closeFont(f)
		}
	}
	fo.emojiFonts = nil
	fo.emojiData = data
	fo.emojiCover = nil
	if len(data) > 0 {
		fo.emojiCover = parseCover(data)
	}
	fo.fontChainGen++            // every set rebuilds with the face last; labels drawn as boxes redraw
	fo.text.purgeEmojiCache()    // cached rasters used the OLD emoji face — rebuild on next draw
	fo.text.purgeMarkdownCache() // and markdown blocks with emoji, so their boxes become the glyphs
}

// SetFallbacks installs the broad-Unicode text faces (nil clears); they must stay referenced (RWFromMem). Bumps
// fontChainGen so every set rebuilds with them after the embedded font. Render thread.
func (fo *Fonts) SetFallbacks(data [][]byte) {
	if len(data) == 0 && fo.fallbackData == nil {
		return
	}
	fo.fallbackData = data
	fo.fallbackCover = fo.fallbackCover[:0]
	for _, d := range data {
		fo.fallbackCover = append(fo.fallbackCover, parseCover(d)) // cmap face for the PICK
	}
	fo.fontChainGen++ // force every fontSet to rebuild with the fallbacks included
	// Emoji rasters bake per-rune picks from the old chain, including cached "nothing to add" answers: purge, or a
	// label stays tofu until restart. Markdown blocks bake the same picks.
	fo.text.purgeEmojiCache()
	fo.text.purgeMarkdownCache()
}

// SetCJK installs the CJK tier; mirrors Fonts.SetFallbacks, appended after the broad set. Render thread.
func (fo *Fonts) SetCJK(data [][]byte) {
	if len(data) == 0 && fo.cjkData == nil {
		return
	}
	fo.cjkData = data
	fo.cjkCover = fo.cjkCover[:0]
	for _, d := range data {
		fo.cjkCover = append(fo.cjkCover, parseCover(d))
	}
	fo.fontChainGen++
	fo.text.purgeEmojiCache() // same as Fonts.SetFallbacks: baked Fonts.CoverRunes picks are chain-stale
}

// Emoji returns the colour-emoji face at pct, built on first use and cached per size, nil when no face is loaded.
// Sized to match the text font so baselines line up. A failed build caches nil, so it isn't retried every message.
func (fo *Fonts) Emoji(pct int) *ttf.Font {
	if fo.emojiData == nil {
		return nil
	}
	size := UIFontSize * pct / DefaultScalePct
	if size < 1 {
		size = 1
	}
	if f, ok := fo.emojiFonts[size]; ok {
		return f
	}
	if fo.emojiFonts == nil {
		fo.emojiFonts = make(map[int]*ttf.Font, emojiFontsInit)
	}
	f, err := fo.OpenFont(fo.emojiData, size)
	if err != nil {
		fo.emojiFonts[size] = nil // remember the failure; don't retry per message
		return nil
	}
	fo.emojiFonts[size] = f
	return f
}

// emojiDeviceFont is Fonts.Emoji at the device scale, sharing the per-size emojiFonts map. Render thread.
func (fo *Fonts) emojiDeviceFont(pct int) *ttf.Font {
	if fo.scale.textDevPct == DefaultScalePct || fo.scale.textDevPct == 0 {
		return fo.Emoji(pct)
	}
	if fo.emojiData == nil {
		return nil
	}
	size := UIFontSize * pct * int(fo.scale.textDevPct) / (DefaultScalePct * DefaultScalePct)
	if size < 1 {
		size = 1
	}
	if f, ok := fo.emojiFonts[size]; ok {
		return f
	}
	if fo.emojiFonts == nil {
		fo.emojiFonts = make(map[int]*ttf.Font, emojiFontsInit)
	}
	f, err := fo.OpenFont(fo.emojiData, size)
	if err != nil {
		fo.emojiFonts[size] = nil
		return nil
	}
	fo.emojiFonts[size] = f
	return f
}

// pickFont returns the set's first face, which draws every line, with the rest attached as SDL_ttf fallbacks, as Qt
// does. The second result is whether that face alone has every rune, invisible runes included. When false, the caller
// takes the per-run raster, because SDL_ttf 3.2.2 places fallback glyphs by their own font's ascent (renderLabel).
func pickFont(fonts []*ttf.Font, cover []*sfnt.Font, buf *sfnt.Buffer, text string) (*ttf.Font, bool) {
	if len(fonts) == 1 {
		return fonts[0], true
	}
	return fonts[0], faceCovers(coverAt(cover, 0), buf, text)
}

// faceCovers reports whether f has a glyph for every rune of text; allocation-free with the reused buffer.
func faceCovers(f *sfnt.Font, buf *sfnt.Buffer, text string) bool {
	for _, r := range text {
		if !coverHasRune(f, buf, r) {
			return false
		}
	}
	return true
}

func anyCoversRune(cover []*sfnt.Font, buf *sfnt.Buffer, r rune) bool {
	for _, f := range cover {
		if coverHasRune(f, buf, r) {
			return true
		}
	}
	return false
}

// coverHasRune reports whether f has a glyph (cmap index != 0) for r; a nil face covers nothing.
func coverHasRune(f *sfnt.Font, buf *sfnt.Buffer, r rune) bool {
	if f == nil {
		return false
	}
	idx, err := f.GlyphIndex(buf, r)
	return err == nil && idx != 0
}

// coverAt returns the cover face at i or nil, keeping fonts/cover aligned if a face failed to build or parse.
func coverAt(s []*sfnt.Font, i int) *sfnt.Font {
	if i < len(s) {
		return s[i]
	}
	return nil
}

// rebuildDeviceChrome reopens the device chrome pair at UIFontSize×(textDevPct/100); at 100%, or if a face can't open,
// it shares the logical faces. Render thread, on a scale change only.
func (fo *Fonts) rebuildDeviceChrome() {
	if fo.fontDev != nil && fo.fontDev != fo.font {
		fo.closeFont(fo.fontDev)
	}
	if fo.fontBigDev != nil && fo.fontBigDev != fo.fontBig {
		fo.closeFont(fo.fontBigDev)
	}
	fo.fontDev, fo.fontBigDev = fo.font, fo.fontBig
	if fo.scale.textDevPct == DefaultScalePct || fo.scale.textDevPct == 0 {
		return // 1:1 — share the logical faces
	}
	size := UIFontSize * int(fo.scale.textDevPct) / DefaultScalePct
	bigSize := UIFontSizeBig * int(fo.scale.textDevPct) / DefaultScalePct
	// From the same source as the logical faces: the custom bytes if set, else the embedded face.
	if fo.chromeData != nil {
		if f, err := fo.OpenFont(fo.chromeData, size); err == nil {
			fo.fontDev = f
		}
		if f, err := fo.OpenFont(fo.chromeData, bigSize); err == nil {
			fo.fontBigDev = f
		}
		return
	}
	if f, err := fo.openEmbeddedFont(size); err == nil {
		fo.fontDev = f
	}
	if f, err := fo.openEmbeddedFont(bigSize); err == nil {
		fo.fontBigDev = f
	}
}

// deviceEmojiFace is the colour-emoji face of font's device set, or nil.
func (fo *Fonts) deviceEmojiFace(font *ttf.Font) *ttf.Font {
	log, dev, _ := fo.setIndexOf(font)
	if log == nil {
		return nil
	}
	if fo.scale.textDevPct == DefaultScalePct || fo.scale.textDevPct == 0 {
		return log.emoji // 1:1: the device set is the logical one
	}
	fo.fontsForDev(log, dev, log.pct)
	return dev.emoji
}

// SetDeviceFace maps a markup logical face to its device-sized sibling. Render thread.
func (fo *Fonts) SetDeviceFace(logical, device *ttf.Font) {
	if logical == nil || device == nil || logical == device {
		return
	}
	if fo.deviceFaces == nil {
		fo.deviceFaces = make(map[*ttf.Font]*ttf.Font)
	}
	fo.deviceFaces[logical] = device
}

// ClearDeviceFace removes a markup logical face's device mapping. Render thread.
func (fo *Fonts) ClearDeviceFace(logical *ttf.Font) {
	delete(fo.deviceFaces, logical)
}

// deviceTextFont maps a logical face to its device sibling; at textDevPct==100 every mapping is the identity. Render
// thread.
func (fo *Fonts) deviceTextFont(font *ttf.Font) *ttf.Font {
	if fo.scale.textDevPct == DefaultScalePct || fo.scale.textDevPct == 0 {
		return font
	}
	if device, ok := fo.deviceFaces[font]; ok {
		return device
	}
	switch font {
	case fo.font:
		return fo.fontDev
	case fo.fontBig:
		return fo.fontBigDev
	}
	// A picked set face; returned unchanged when the set can't be resolved.
	return fo.deviceFontForAnyPct(font)
}

// deviceFontForAnyPct resolves a set face's device sibling; the face's set knows its pct.
func (fo *Fonts) deviceFontForAnyPct(font *ttf.Font) *ttf.Font {
	log, dev, idx := fo.setIndexOf(font)
	if log == nil || idx < 0 {
		return font
	}
	df := fo.fontsForDev(log, dev, log.pct)
	if idx < len(df) {
		return df[idx]
	}
	return font
}

// System is the text system faces measure and draw through.
func (fo *Fonts) System() *text.System { return fo.sys }

// StyleOf is the text-system style of face: the font bytes and pixel size it was opened with. A face OpenFont did not
// open, and nil, give the zero style, which shapes nothing.
func (fo *Fonts) StyleOf(face *ttf.Font) text.Style {
	ff, ok := fo.faceFonts[face]
	if !ok {
		return text.Style{}
	}
	return text.Style{Font: ff.ref, Size: ff.size}
}

// StylesOf is StyleOf for each face.
func (fo *Fonts) StylesOf(faces []*ttf.Font) []text.Style {
	out := make([]text.Style, len(faces))
	for i, f := range faces {
		out[i] = fo.StyleOf(f)
	}
	return out
}

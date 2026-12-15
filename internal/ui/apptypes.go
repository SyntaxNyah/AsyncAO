package ui

import (
	"image"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

// activeState returns the state of the pass in progress: an explicit pass override (pinned/editor draw), else the
// active tab's state, else the tab-less fallback state.
func (a *App) activeState() *sessionState {
	if a.passState != nil {
		return a.passState
	}
	if uint(a.activeTab) < uint(len(a.tabs)) {
		if t := a.tabs[a.activeTab]; t != nil && t.state != nil {
			return t.state
		}
	}
	return a.activeStateFallback()
}

// activeStateFallback is the tab-less session used before a tab exists (lobby/tests); kept out of line so the common
// path above stays small enough to inline into the per-frame helpers.
func (a *App) activeStateFallback() *sessionState {
	if a.appState == nil {
		a.appState = &sessionState{}
	}
	return a.appState
}

// logsRef returns the session's tab logs, creating a private log for a session not yet attached to a tab.
func (s *sessionState) logsRef() *tab.Logs {
	if s.logs == nil {
		s.logs = new(tab.Logs)
	}
	return s.logs
}

// logs returns the active session's logs.
func (a *App) logs() *tab.Logs { return a.activeState().logsRef() }

// draftRef, promptsRef and noteOwnICEcho forward the promoted sessionState methods to the active state.
func (a *App) draftRef() *tab.Draft     { return a.activeState().draftRef() }
func (a *App) promptsRef() *tab.Prompts { return a.activeState().promptsRef() }
func (a *App) noteOwnICEcho()           { a.activeState().noteOwnICEcho() }

// promptsRef returns the session's login dialog state, creating a private one for a session not yet attached to a tab.
func (s *sessionState) promptsRef() *tab.Prompts {
	if s.prompts == nil {
		s.prompts = new(tab.Prompts)
	}
	return s.prompts
}

// prompts returns the active session's login dialog state.
func (a *App) prompts() *tab.Prompts { return a.activeState().promptsRef() }

// draftRef returns the session's draft state, creating a private one for a session not yet attached to a tab.
func (s *sessionState) draftRef() *tab.Draft {
	if s.draft == nil {
		s.draft = new(tab.Draft)
	}
	return s.draft
}

type sessionState struct {
	// --- connection / session ---
	conn *connection.Connection
	// playerID is this tab's player on conn; the zero value is the connection's first player.
	playerID connection.PlayerID
	sess     *courtroom.Session
	room     *courtroom.Courtroom
	urls     courtroom.URLBuilder
	// CM/mod dashboard: per-server software override (SoftwareUnknown = auto-detect from the ID packet).
	cmSoftwareOverride courtroom.ServerSoftware
	// autoLoginTried makes the auto-login fire once per session; some servers re-send DONE mid-session.
	autoLoginTried bool
	// isAddedPlayer marks a further player on the connection of another tab (addplayer.go).
	isAddedPlayer bool
	// reconnectPending marks a session replaced after a connection reconnect; its handshake-ready event restores
	// the draft character/position and writes the reconnected line. reconnect* snapshot the draft across the fresh
	// Session.
	reconnectPending bool
	reconnectChar    string
	reconnectSide    string
	reconnectIni     string
	// sceneWarmLastDemand throttles keepSceneAssetsWarm's heal to one pool job per sceneWarmRedemandEvery.
	sceneWarmLastDemand time.Time
	// Warm-keeper heal history per base (warmMaxHealChurns/warmMaxHealAsks), reset when its warm set changes or a
	// new ceremony begins. Bounded by the sets; lazily allocated.
	sceneWarmDemands map[string]sceneHealState
	sceneWarmSet     [6]string // the warm set sceneWarmDemands counts against
	// sceneWarmPhase is the room's message phase; an idle to ceremony transition resets the heal budget.
	sceneWarmPhase    courtroom.MessagePhase
	activeWarmDemands map[string]int
	activeWarmChar    string // active-warm identity: character folder…
	activeWarmIdx     int    // …and selected emote index
	// activeWarmLastDemand throttles keepActiveAssetsWarm's re-demands to the scene keeper's cadence.
	activeWarmLastDemand time.Time
	amICMNow             bool // cached amICM() — refreshed on ARUP/PU events, read per-frame by the
	// corner badge; the CM column lives in AreaInfo (ARUP), so a roster-stamp memo would miss a /cm.
	serverName string
	serverKey  string // ws URL: keys the per-server warm state in prefs
	// logSession is this tab's transcript identity, a process-unique ordinal minted by resetSessionState, so two tabs
	// on one server log to separate files. It lives here so it follows the tab through park/activate.
	logSession   int
	connAt       time.Time // session start (Rich Presence elapsed timer)
	curArea      string    // last area WE clicked (Rich Presence, best-effort)
	presenceInit bool      // false until the first lobby presence push (so "Playing AsyncAO" shows on launch, not only in-court)
	lastICSend   time.Time // chat_ratelimit window
	// loginAt is when this tab's login flow last fired; the per-tab callword grace window follows it.
	loginAt time.Time
	// manifestSeeded holds origins whose extensions.json was already fetched and seeded this session, so each is
	// seeded once. Bounded by the distinct asset origins visited.
	manifestSeeded map[string]struct{}
	// manifestStatus records per asset host how the extensions.json probe ended; Settings → Assets reads it.
	// Render thread only, same bound as manifestSeeded.
	manifestStatus map[string]seedStatus
	// assetHosts are the connected server's extra asset hosts as last handed to the media system;
	// hostListsLogged is the format-list state each last wrote to the debug log, as of hostListsSeen. Render thread only.
	assetHosts      []string
	hostListsLogged map[string]media.ManifestState
	hostListsSeen   uint64
	// themeBound is this server's bound theme ("" = the global pick); it wins in applyThemeAsync.
	themeBound string

	// --- courtroom chrome ---
	// draft is this tab's composer state, the model's Draft pointer shared with its courtTab.
	draft *tab.Draft
	// lastSentStyle is the sprite style we last transmitted. The style marker is appended only when the current style
	// differs (EncodeChangeMarker); the zero value means nothing sent yet.
	lastSentStyle scene.SpriteStyle
	// modcallGuard is AO2's ui_guard: silences the modcall alert for this session (courtroom.cpp:316-319). It is a
	// per-session mute, not a preference. The OOC line and the auto-clip still land.
	modcallGuard bool
	// logs is this tab's chat history, the model's Logs pointer shared with its courtTab.
	logs *tab.Logs
	// restoreAddedPlayers is how many added players the server should be asked for again once this restored tab's
	// handshake is ready.
	restoreAddedPlayers int
	// pendingWTCE and pendingEvShowImg hold background-only lasting effects until the tab returns.
	pendingWTCE      string
	pendingEvShowImg string

	// --- case notebook (per-server pins) ---
	notebook *config.Notebook

	// --- OOC automation (login flows + macros share the send pipeline) ---
	oocQueue []oocSend // paced OOC sends (≤ macroQueueCap)
	// lastAutoOOC stamps the previous automated OOC send so processOOCQueue spaces the next by oocSendMinGap. The
	// pacing must live at the drain: a queue built up during a stall comes due at once, and that burst trips server
	// OOC flood guards.
	lastAutoOOC time.Time
	// prompts is this tab's login dialog state, the model's Prompts pointer shared with its courtTab.
	prompts *tab.Prompts

	// sfxMuted is the Mute SFX hotkey. masterMuted/musicMuted/blipMuted are the per-channel mutes; all four persist
	// and zero the channel in applyAudioVolumes without touching the stored slider level. resetSessionState reseeds
	// them from prefs.
	sfxMuted    bool
	masterMuted bool
	musicMuted  bool
	blipMuted   bool
}

type lobbyFetch struct {
	entries []network.ServerEntry
	err     error
}

type charINIFetch struct {
	key string // serverKey the fetch was made for (tab-switch guard)
	// char is the folder fetched: an iniswap made while the slot's own char.ini is in flight must not lose to it.
	char string
	ini  *courtroom.CharINI
	err  error
}

// previewEmoteFetch is one previewed character's emote list for the char-select portrait; char guards against a newer
// hover landing first.
type previewEmoteFetch struct {
	key   string
	char  string
	anims []string // per-emote animation name (sprite stem)
}

// manifestFetch is one extensions.json autodetect result. status carries the raw outcome (applied / absent /
// failed) because err is overwritten for the non-applied cases; Settings → Formats needs to tell "no manifest
// published" from "could not reach it".
type manifestFetch struct {
	host   string
	seeded int
	status seedStatus
	err    error
}

// themeApply is one off-thread theme load: resident theme textures, courtroom/penalty sound names, message and
// showname font colours, and the diagnostics for the status line and debug overlay.
type themeApply struct {
	gen     uint64                     // themeGen stamp; older never overwrites newer
	name    string                     // theme that was loaded
	images  map[string]*assets.Decoded // stem → decoded (themeImageStems keys)
	sounds  map[string]string          // sound key → streamed sfx name
	msgCol  sdl.Color
	hasMsg  bool
	nameCol sdl.Color
	hasName bool

	// layout is the courtroom_design.ini geometry (themeLayoutKeys the theme defines, in design-space pixels);
	// showname/message stay chatbox-relative as in AO2.
	layout map[string]theme.Rect
	// tabBarSeeded records that seedTabBarDesignRect synthesized "asyncao_tabbar" because the theme is silent about
	// it. Resolved on the apply goroutine with the seed, before the [overrides] fold.
	tabBarSeeded bool
	emoteCell    [2]int // emote_button_size (w, h)
	emoteGap     [2]int // emote_button_spacing (x, y)
	// effectsIcon is courtroom_design.ini's `effects_icon_size` (courtroom.cpp:979), the per-row icon size in the
	// effects dropdown. A pair, so it cannot ride `layout`. 0,0 = the theme is silent.
	effectsIcon [2]int
	// themeObj is the loaded theme, carried so the effects-overlay roster resolve can walk its ladder off-thread
	// without re-running theme.Load. Safe to share: *theme.Theme is read-only after Load. nil when the load failed.
	themeObj *theme.Theme
	// sidecar is the theme's asyncao_theme.ini, parsed on this goroutine (hard rule 2). nil for a stock AO2 theme.
	sidecar *theme.Sidecar
	// sidecarErr / sidecarTip are a refused sidecar rendered into the two strings the chip needs (themeerrchip.go).
	// Both empty normally. A theme with no sidecar reports nothing; only an existing but unreadable one is an error.
	sidecarErr string
	sidecarTip string
	// mediaPlan is the theme's declared art, planned against the media budget before any byte is read
	// (thememedia.go). media holds what the plan admitted, keyed by the final theme:// key.
	mediaPlan themeMediaPlan
	media     map[string]*assets.Decoded
	// themeID is the folder name sanitized into the cache-key namespace (docs/THEME-FORMAT.md); resolved here so
	// the render thread cannot derive it differently.
	themeID string
	// shownameAlign is courtroom_design.ini's `showname_align`, not a rect so it cannot ride `layout`. Parsed off the
	// render thread because parseShownameAlign lowercases the raw value (hard rule 2).
	shownameAlign shownameAlign
	// shownameExtra is courtroom_design.ini's `showname_extra_width` in design pixels: how much wider the showname
	// box becomes at each rung of AO2's widen-and-swap ladder (courtroom.cpp:3357). Zero or absent disables it.
	shownameExtra int
	// charSel is char select's own geometry, from the same courtroom_design.ini but kept apart from `layout` (see
	// charselectlayout.go). Every key is already resolved here (theme value, else the embedded default-theme table),
	// because AO2's per-key fallback needs a base/themes/ tree.
	charSel charSelectDesign
	// palette is the courtroom_stylesheets.css colour scheme, applied over the kit colours and restored on theme
	// switch.
	palette theme.Palette

	// Diagnostics: where the skin came from and the dirs probed.
	chatboxFile string
	chatboxDir  string
	// chatboxStem is the base skin's file stem without extension ("chat", "chatbox" or "chatblank"). The med/big
	// ladder art is named after it (see chatboxMedSuffix), so it is load-time state, not diagnostics.
	chatboxStem string
	iniKeys     int
	// unbound reports rect-shaped design keys this theme declares that reach no widget; "" when fully covered.
	// Built on the apply goroutine and pushed to the debug log on land.
	unbound  string
	probed   []string
	inkGuard string // readability guard verdict ("" = colors kept)
	fontPath string // the active theme's bundled font file (.ttf/.otf), "" = none (#6)

	// Per-element courtroom_fonts.ini: the resolved size/face/bold table plus the distinct face files it points at
	// (at most themeFaceCap), read off-thread. facePaths is the dedupe key; faceNames feeds the settings status line.
	fontTable themeFontTable
	faceData  [][]byte
	facePaths []string
	faceNames []string
	// Per-panel user font overrides: how many were applied, and those whose family resolved to no file. The second is
	// reported on the Settings screen so a font name that does nothing is visible where it was typed.
	panelFontsAsked   int
	panelFontsMissing []string
	// themeFontsMissing are families the theme declared that resolved to no file here; themeFontWarn is the sentence
	// about them. Built off-thread because the wording needs a disk probe (theme.HasAnyFontFile).
	themeFontsMissing []string
	themeFontWarn     string
	// report is the import report (themereport.go): sidecar degrades, missing families and unbound design keys.
	// Bounded by themeReportCap, read once at the landing.
	report []string
	// userFontsDir is AsyncAO's font drop folder, created on this pass so the warning names a path that exists.
	userFontsDir string
	// panelFace / panelPct are the resolved per-panel overrides: a 1-based index into faceData and a percent, both 0
	// for "no override". Kept apart from fontTable so the precedence ladder lives in landThemeFonts.
	panelFace [themeFontElemCount]int
	panelPct  [themeFontElemCount]int
	// backdropLuma is the average luma of the theme's art behind each font element's rect; backdropSampled says
	// whether there was any art. Filled here because res.images is only reachable on the apply goroutine (hard
	// rule 2); used by the render-thread ink guard. Two arrays so the zero value means unknown: an int sentinel
	// would read an unfilled themeApply as a black backdrop, which silently keeps black ink. Unsampled falls back
	// to ColPanel (theme_layout.go's stage else-branch).
	backdropLuma    [themeFontElemCount]int
	backdropSampled [themeFontElemCount]bool
}

// themeStemChatbox is the chatbox skin's stem in themeTex / T1.
const themeStemChatbox = "chatbox"

// themeStemChatboxMed / themeStemChatboxBig are the two wider chatbox skins of AO2's showname widen-and-swap
// ladder. They are T1 keys, not file names: the files are named after whichever base candidate resolved, which
// is only known after the theme is walked.
const (
	themeStemChatboxMed = "chatboxmed"
	themeStemChatboxBig = "chatboxbig"
)

// chatboxMedSuffix / chatboxBigSuffix are appended to the resolved base skin's path to name the wider variants
// (courtroom.cpp:3358 and :3362).
const (
	chatboxMedSuffix = "med"
	chatboxBigSuffix = "big"
)

// themeStemCharSelectBG is the char-select backdrop's stem in themeTex / T1; the loader and charselectlayout.go
// share it.
const themeStemCharSelectBG = "charselect_bg"

// Readability guard for theme ink. Real themes ship mismatched pairs (dark ink on a dark skin) that render
// invisible. At load the ink's luma is compared with the skin's average luma, and the theme colour is dropped
// when the gap is below the floor. AO2 renders the pair as authored; readable text wins here.
const (
	// lumaSampleStep samples every Nth pixel on both axes, once per theme apply, off-thread.
	lumaSampleStep = 8
	// minInkSkinContrast is the minimum |ink - skin| luma gap (0..255); below it text is declared unreadable.
	minInkSkinContrast = 48
	// transparentSkinLuma stands in for see-through skin pixels: the chatbox overlays a dark viewport or panel.
	transparentSkinLuma = 20
)

// colLuma is Rec. 601 perceptual luma on the 0..255 scale.
func colLuma(c sdl.Color) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

// avgSkinLuma samples a skin frame's average luma, compositing alpha against the dark backdrop.
func avgSkinLuma(img *image.RGBA, step int) int {
	return avgSkinLumaRect(img, img.Bounds(), step)
}

// avgSkinLumaRect is the same average over one sub-rectangle, for the per-element ink guard. It takes the rect
// rather than a SubImage, which allocates a header per call.
func avgSkinLumaRect(img *image.RGBA, r image.Rectangle, step int) int {
	b := r.Intersect(img.Bounds())
	if b.Empty() {
		return transparentSkinLuma
	}
	sum, n := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		row := img.PixOffset(b.Min.X, y)
		for x := b.Min.X; x < b.Max.X; x += step {
			i := row + (x-b.Min.X)*4
			pix := (299*int(img.Pix[i]) + 587*int(img.Pix[i+1]) + 114*int(img.Pix[i+2])) / 1000
			a := int(img.Pix[i+3])
			sum += (pix*a + transparentSkinLuma*(255-a)) / 255
			n++
		}
	}
	if n == 0 {
		return transparentSkinLuma
	}
	return sum / n
}

// absInt is the integer |x|.
func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// themeImageExts is the per-stem probe order, matching AO2-Client get_image_suffix (webp, apng, gif, png).
var themeImageExts = []string{".webp", ".apng", ".gif", ".png"}

// themeImageStems maps each resident theme texture stem to the candidate file stems probed in order. Chatbox
// candidates mirror courtroom.cpp:3328 ("chat", "chatbox", then "chatblank"); splash stems mirror handle_wtce's
// filenames with the bare legacy spelling second.
// The per-character misc chatbox is deliberately not wired here. AO2 reads `p_misc` from the speaking character's
// char.ini on every message (courtroom.cpp:3299, :4243) and inserts `misc/<p_misc>/` before the theme rungs
// (path_functions.cpp:181-189); theme.FindAssetMisc implements those rungs. This table is pinned, resolved once
// per theme apply and counted against the theme media budget, while a per-speaker chatbox needs its own cap and
// lifetime so a large roster cannot pin that many skins.
func themeImageStems() map[string][]string {
	m := map[string][]string{
		themeStemChatbox:   {"chat", "chatbox", "chatblank"},
		"witnesstestimony": {"witnesstestimony_bubble", "witnesstestimony"},
		"crossexamination": {"crossexamination_bubble", "crossexamination"},
		"notguilty":        {"notguilty_bubble", "notguilty"},
		"guilty":           {"guilty_bubble", "guilty"},
		"testimony":        {"testimony"},
		// Screen backdrops.
		"courtroombackground": {"courtroombackground"},
		// The music plate (label 2) is an animation layer in AO2 (courtroom.cpp:166) that themes often ship as .gif,
		// so it rides themeImageStems (webp, apng, gif, png) rather than the PNG-first themeButtonStems.
		"music_display":       {"music_display"},
		"lobbybackground":     {"lobbybackground", "loadingbackground"},
		themeStemCharSelectBG: {"charselect_background"},
		// The two char-select cell overlays AOCharButton ships as theme art: char_taken covers a taken button,
		// char_selector is the 62x62 hover halo (aocharbutton.cpp). Both optional and tiny.
		themeStemCharTaken:    {"char_taken"},
		themeStemCharSelector: {"char_selector"},
	}
	for i := 0; i <= courtroom.HPBarMax; i++ {
		d := "defensebar" + strconv.Itoa(i)
		p := "prosecutionbar" + strconv.Itoa(i)
		m[d], m[p] = []string{d}, []string{p}
	}
	return m
}

// themeBtnPrefix namespaces themed widget art ("theme://btn/<design key>").
const themeBtnPrefix = "btn/"

// themeButtonStems maps courtroom_design.ini element keys to their AOButton art stems (courtroom.cpp set_widgets
// setImage calls), derived from the themeSlots registry (themeslots.go). Loaded PNG-first: bare splash names
// ("crossexamination.gif") collide by stem with button files ("crossexamination.png"), and the button is the png.
func themeButtonStems() map[string][]string {
	m := make(map[string][]string, len(themeSlots))
	for i := range themeSlots {
		if s := &themeSlots[i]; len(s.art) > 0 {
			m[s.key] = s.art
		}
	}
	return m
}

// themeButtonExts: png first, see themeButtonStems.
var themeButtonExts = []string{".png", ".webp", ".apng", ".gif"}

// themeLayoutKeys are the courtroom_design.ini rects the themed courtroom ingests, named as AO2-Client
// set_size_and_pos reads them, derived from the themeSlots registry (themeslots.go). "courtroom" and "viewport"
// are mandatory for the layout to activate; a key the theme omits has no widget (courtroom.cpp:1334-1338).
// The asyncao_* opt-ins are author overrides, not the layout mechanism. Sorted for stable test output.
var themeLayoutKeys = func() []string {
	keys := make([]string, 0, 2*len(themeSlots))
	for i := range themeSlots {
		s := &themeSlots[i]
		keys = append(keys, s.key)
		if s.alt != "" {
			keys = append(keys, s.alt)
		}
	}
	sort.Strings(keys)
	return keys
}()

// themeBtnStems is the precomputed theme:// stem ("btn/<design key>") for every key the themed courtroom can draw
// as a button. drawThemeButton runs a dozen times per themed frame and a runtime concat would allocate each time.
// Built once from a fixed table, so it is bounded (hard rule 4).
var themeBtnStems = func() map[string]string {
	m := make(map[string]string, len(themeLayoutKeys))
	for _, k := range themeLayoutKeys {
		m[k] = themeBtnPrefix + k
	}
	return m
}()

// themeBtnStem is themeBtnPrefix+key without the per-frame allocation; a key outside themeLayoutKeys falls
// back to the concat.
func themeBtnStem(key string) string {
	if s, ok := themeBtnStems[key]; ok {
		return s
	}
	return themeBtnPrefix + key
}

// themeTexKey is the T1 key for a theme texture stem; the scheme prefix never collides with asset URLs.
func themeTexKey(stem string) string { return "theme://" + stem }

const (
	// defaultEmoteCellPx / defaultEmoteGapPx are AO2's stock emote-grid metrics, used when the design INI omits the
	// tuples. They come from AO2-Client/bin/base/themes/default/courtroom_design.ini:63-64 (spacing 9, 9; size 40,
	// 40):
	// get_button_spacing falls through to the bundled default theme before giving up with 0,0, and a streaming client
	// has no such tree (see designPair).
	defaultEmoteCellPx = 40
	defaultEmoteGapPx  = 9
)

// designPairComponents is how many numbers a "x, y" design tuple carries. AO2's get_button_spacing returns its
// pre-set 0,0 (text_file_functions.cpp:198-199) when the split is short (text_file_functions.cpp:208-211). That
// 0,0 is its give-up value after the key resolved nowhere, not a declaration of flush buttons, so we use the
// caller's stock constant instead, as designPair does for a missing key.
const designPairComponents = 2

// designPair parses a "x, y" design tuple (emote_button_size and similar).
// Zero is a legitimate value: AO2's get_button_spacing converts with QString::toInt() and applies no positivity
// test (text_file_functions.cpp:193-216), and twelve shipped themes declare "0, 0" for flush buttons.
// A missing key falls back to the caller's default, which is AO2's stock default-theme value (see
// defaultEmoteGapPx / defaultEmoteCellPx), not its give-up 0,0.
// An unparseable component also gets the default; Qt would read it as 0 (HDF-Standard's "8, 8SS" is 8, 0).
// Negative components pass through as in AO2; the consumer floors them (see minEmoteGapPx) because AO2 divides by
// (spacing + button size) unguarded (emotes.cpp:70, charselect.cpp:160; evidence.cpp:211 guards it), so -60 crashes it.
func designPair(t *theme.Theme, key string, defX, defY int) [2]int {
	raw, ok := t.DesignValue(key)
	if !ok {
		return [2]int{defX, defY}
	}
	parts := strings.Split(raw, ",")
	if len(parts) < designPairComponents {
		return [2]int{defX, defY}
	}
	x, errX := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, errY := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errX != nil {
		x = defX
	}
	if errY != nil {
		y = defY
	}
	return [2]int{x, y}
}

// themeSoundKeys lists the courtroom_sounds.ini entries the UI plays, with the aliases handle_wtce probes and
// the stock AO2 default-theme values as fallbacks.
var themeSoundKeys = []struct {
	key      string
	aliases  []string
	fallback string
}{
	{"witness_testimony", []string{"witness_testimony", "witnesstestimony"}, "sfx-testimony2"},
	{"cross_examination", []string{"cross_examination", "crossexamination"}, "sfx-testimony"},
	{"not_guilty", []string{"not_guilty", "notguilty"}, "sfx-notguilty"},
	{"guilty", []string{"guilty"}, "sfx-guilty"},
	{"mod_call", []string{"mod_call"}, "sfx-gallery"},
	{"case_call", []string{"case_call"}, "sfx-evidenceadd"},
	{"realization", []string{"realization"}, "sfx-realization"},
	{"word_call", []string{"word_call"}, "call"},
}

// themePenaltyKeys are the penalty/penalty.ini sfx entries (no stock fallback: AO2 ships none).
var themePenaltyKeys = []string{"hp_increased_sfx", "hp_decreased_sfx"}

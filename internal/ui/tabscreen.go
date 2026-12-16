package ui

import (
	"fmt"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// tabScreen is per-tab view state: plain data that survives tab switches and is never copied into another tab.
type tabScreen struct {
	// --- emote / SFX / iniswap pickers and memos ---
	emoteRow              int
	emoteCols             int
	emoteRowsPerPage      int
	emoteTotalRows        int
	emotePerPage          int
	sfxChoices            []string
	sfxChoicesForName     string
	sfxChoicesForCount    int
	charDefaultSide       string
	emoteChoices          []string
	emoteChoicesForName   string
	emoteChoicesForCount  int
	iniswapChoices        []string
	iniswapChoicesForChar string
	iniswapChoicesWorn    string
	showSfxBrowser        bool
	sfxBrowserQuery       string
	sfxBrowserScroll      int32
	emotePageLabel        string
	emotePageLabelKey     [3]int
	musicNowLabel         nowPlayingMemo
	emoteFavSet           map[int]struct{}
	emoteVisible          []int
	favBoxList            []int
	emoteFavRev           int
	emoteViewChar         string
	emoteViewFavOnly      bool
	emoteViewLen          int
	emoteViewRev          int

	// --- remaining view, modal and asset-heal view state ---
	icColorSel          icColorSel
	lastSpeakerDiagBase string
	evidServerRes       chan []string
	disconnectDlg       disconnectDialog
	musicDucked         bool
	bgAskBase           string
	bgAskAt             time.Time
	deskAskBase         string
	deskAskAt           time.Time
	spkAskBase          string
	spkAskAt            time.Time
	pairAskBase         string
	pairAskAt           time.Time

	// --- roster, area and player-list view state ---
	areaUIDs              map[string]string
	areaPlayers           []areaPlayer
	areaLastUID           string
	areaCurName           string
	areaListAt            time.Time
	livePlayersOn         bool
	liveRoster            []areaPlayer
	liveRosterAt          time.Time
	joinFlash             map[string]time.Time
	joinFlashInit         bool
	pairPartners          map[string]string
	liveDetailsArea       string
	suppressAreaEchoUntil time.Time
	followUID             string
	lastFollowJump        time.Time
	shownameFor           map[string]string
	ghostWarm             map[string]string

	// --- courtroom extras, camera, drag and timer view state ---
	wtceName            string
	wtceAt              time.Time
	hpPrev              [2]int
	evidAsk             []time.Time
	evShowImg           string
	evShowAt            time.Time
	bgPick              bgPicker
	hidePrompt          string
	hiddenSprites       map[string]struct{}
	vpZoom              float64
	vpPanX              float64
	vpPanY              float64
	zoomDrag            bool
	zoomPrev            bool
	dragVpDivider       bool
	dividerPrevDwn      bool
	zoomStart           [2]int32
	zoomBase            [2]float64
	spriteOv            map[string][2]int
	dragName            string
	dragStart           [2]int32
	dragBase            [2]int
	prevDown            bool
	areaJumpFollow      string
	areaJumpFollowUntil time.Time
	lastSFXName         string
	lastBlipChar        string
	icCountN            int
	icCountStr          string
	followShow          bool
	pairStatusShow      bool
	shownameAdd         string
	charBlips           string
	customShouts        []courtroom.CustomShout
	customIdx           int
	customName          string
	charINIBusy         bool
	emotes              []courtroom.Emote
	frameDtMs           float32
	areaInfoSeq         uint64
	eggMsg              string
	eggKind             uint8

	// --- debug / settings / helper panels ---
	srvSettings     serverSettings
	cmdLookup       commandLookup
	cmdQuick        commandQuick
	showDebugPanel  bool
	debugSection    int
	debugPktScroll  int32
	debugLogScroll  int32
	debugPktBuf     []packetRec
	debugFontScroll int32
	debugFontBuf    []fontPickRow
	oocRecalling    bool
	oocRecallDraft  string
	cmdHints        commandHints
	charQ           loweredCache
	pairQ           loweredCache
	charLower       []string
	charHoverIDs    []string
	charSelTitle    string
	charSelTitleFor string
	noteInput       string
	noteScroll      int32
	noteCache       []string
	noteCacheRev    int64
	pairOffXText    string
	pairOffYText    string
	pairBgKey       string
	posBgKey        string
	posThumbFn      func(idx int, r sdl.Rect)
	iniWarmed       string

	// pairLockX and pairLockY lock the Offset X and the Offset Y of the Pair menu. A locked offset does not change
	// through the stage drag, the arrow keys, the - and + buttons, the wheel, typing or /offset. Reset Position still
	// sets it to 0 and leaves the lock on.
	pairLockX, pairLockY bool

	// --- Group Chat / DMs panel and compose state (per tab) ---
	showMessages   bool
	msgSel         string
	msgSelGroup    uint32 // selected group id (0 = a DM is selected via msgSel)
	msgGroupManage bool   // group view is showing the members / invite panel
	msgInput       string
	msgListScroll  int32
	msgGroups      map[uint32]*msgGroup // client-side group chats (keyed by group id)
	pendingInvites []groupInvite        // group invites awaiting Accept / Decline

	// --- modal / panel / menu view state ---
	showAreaWheel     bool
	confirmDisconnect bool
	pairPopupOpen     bool
	pairPopupChar     string
	pairPopupUID      string
	pairAreaReset     bool
	rosterMenuOpen    bool
	rosterMenuFenceOn bool
	rosterMenuMe      bool
	rosterMenuAt      sdl.Point
	rosterMenuTab     int
	rosterMenuP       areaPlayer
	rosterMenuItems   []rosterMenuItem
	musicMenuOpen     bool
	musicMenuFenceOn  bool
	musicMenuAt       sdl.Point
	musicMenuTab      int
	musicMenuThemed   bool
	musicMenuFrom     musicMenuSource
	pairSearch        string
	pairScroll        int32
	pairWith          int
	pairOrder         int
	showPair          bool

	// --- character select ---
	charSearch     string
	charScroll     int32
	charShowTaken  bool
	charListSel    int
	charListScroll int32

	// --- log / chat column ---
	logTab int
	// icScrollVis is the eased on-screen offset; icScroll is the target the wheel/stick/bar writes.
	icScroll    int32
	icScrollVis float64
	oocScroll   int32
	icStick     bool
	oocStick    bool
	// jumpUnread makes the next IC log draw land on the first unread line with the divider visible.
	jumpUnread        bool
	logSearch         string
	logFilterShowname string
	logFilterPos      string
	logFilterColor    int  // colour filter (0 = "Any color"); index into logColorFilterChoices
	logFilterOpen     bool // the filter sub-panel is expanded
	// debugOOC swaps the themed server_chatlog panel for the debug log (AO2's ooc_toggle). Stored inverted from
	// AO2's server_ooc so the zero value is server chat.
	debugOOC       bool
	debugOOCScroll int32
	volStripOn     bool // the log panel's toggleable on-screen volume strip
	musicVolMode   bool // Music tab shows the volume sliders instead of the track list

	// --- music / area / player lists ---
	musicScroll     int32
	musicSearch     string
	musicFiltered   []int
	musicFilterMemo musicFilterKey
	// musicCollapsed is keyed by the category header's index into a.activeState().sess.Music; absent = expanded.
	musicCollapsed   map[int]bool
	musicCollapseGen uint64
	musicRows        []musicRow
	musicGroupMemo   musicGroupKey
	musicCount       shownTotalMemo
	areaCount        shownTotalMemo
	areaSearch       string
	// areaFiltered / areaFilterMemo are indexed by query source (areaQuerySlots); the original index into
	// a.activeState().sess.Areas also indexes a.activeState().sess.AreaInfo.
	areaFiltered   [areaQuerySlots][]int
	areaFilterMemo [areaQuerySlots]areaFilterKey
	areaScroll     int32
	// areaHistory is the most recently visited areas (index 0 = current), bounded by areaHistoryCap.
	areaHistory        []string
	playerScroll       int32
	pairListScroll     int32
	playerSort         int // roster sort (players): 0=UID, 1=name, 2=speakers-first
	playerAreaSort     int // /gas area-group order: 0=/gas, 1=A→Z, 2=most-populated
	playerOrder        []int
	playerOrderSort    int
	playerOrderLen     int
	playerOrderSpk     string
	playerOrderAt      time.Time
	playerRows         []rosterRow
	playerRowsSort     int
	playerRowsAreaSort int
	playerRowsLen      int
	playerRowsSpk      string
	playerRowsAt       time.Time
	playerRowsAreaAt   time.Time
	rosterLegacy       bool

	// --- mod / CM panels ---
	showModDash      bool // the mod (ban/kick) dashboard panel is open
	showCMPanel      bool // the separate CM (area control) panel is open
	modDashTargetUID string
	// Ban/Kick box: a frozen snapshot of the target taken when the box opens, so a roster rebuild can't repoint a
	// destructive command. Only the IPID may fill in later (re-resolved by the frozen UID).
	banBoxKind      int                   // 0 = closed, 1 = ban, 2 = kick, 3 = bulk ban, 4 = bulk kick
	banBoxUID       string                // snapshot: target UID (the identity anchor)
	banBoxIPID      string                // snapshot: target IPID (mod-only; "" until a /getarea enrich)
	banBoxName      string                // snapshot: display name for the box header
	banBoxDur       courtroom.BanDuration // chosen duration (ban only)
	banBoxCustomDur string                // a saved CUSTOM duration chip's canonical token ("45m"); "" = the enum preset banBoxDur applies
	banBoxReason    string                // typed reason
	modDashScroll   int32                 // mod dashboard roster scroll offset
	cmRosterScroll  int32                 // CM panel roster scroll offset
	// Mod dashboard audit log, bulk targeting and left-column view switch; all per tab.
	modDashShowAudit bool            // left column shows the session audit log instead of the roster
	modAudit         []modAuditEntry // bounded, session-scoped record of commands sent from the dash
	modAuditScroll   int32           // audit list scroll offset
	modDashSelected  map[string]bool // UIDs ticked for a bulk ban / kick (lazily inited; ≤ modBulkCap)
	bulkBoxUIDs      []string        // frozen snapshot of the ticked UIDs when a bulk box opens
	modTemplatesEdit bool            // the ban box's reason-template editor is open (× removes a chip)
	modDurEdit       bool            // the ban box's custom-duration editor is open (× removes a chip)
	modDurInput      string          // the "add custom duration" field's draft ("45m", "2 days", …)
	showModcall      bool            // modcall reason dialog
	modReason        string

	// --- evidence panel ---
	showEvid          bool // evidence panel
	evidIdx           int  // selected evidence (-1 = none)
	evidEditing       bool // editor open (add when evidIdx == -1)
	evidName          string
	evidDesc          string
	evidImage         string
	evidScroll        int32
	evidDescScroll    int32 // scrolls the inspector's description
	evidDescScrollIdx int   // the item evidDescScroll belongs to, so changing the selection resets the scroll
	// evidCtxMenu opens the right-click menu over the evidence list at evidCtxX/evidCtxY.
	evidCtxMenu bool
	evidCtxX    int32
	evidCtxY    int32
	// evidInspectorDetached pops the inspector out into its own floating window; evidInspectorWin is its geometry.
	evidInspectorDetached bool
	evidInspectorWin      floatWin
	// evidGridView toggles the evidence browser between the DRO-style icon list and the AO2 thumbnail grid. Not
	// persisted.
	evidGridView bool
	// evidIconSize scales the evidence list icons and grid cells (32-96 px, default 40). Not persisted.
	evidIconSize int32
	// evidStream selects the evidence image source: off reads local mounts (local://), on streams from the server.
	// evidLocalOrigin caches the local:// origin (rebuilt on mount change); "" with no mounts, which falls back to
	// streaming.
	evidStream      bool
	evidLocalOrigin string
	// Server evidence image picker: with streaming on, the editor's "Browse…" opens a modal grid of the server's
	// evidence/ autoindex instead of the local folder browser.
	evidServerPickerOpen bool
	evidServerNames      []string
	evidServerLower      []string
	evidServerBusy       bool
	evidServerSearch     string
	evidServerScroll     int32
	// evidDiscardConfirm is the "Stop editing?" modal shown when the selection changes while the editor is open.
	// evidDiscardTarget is the index the swap would land on (-1 = Add new).
	evidDiscardConfirm bool
	evidDiscardTarget  int
	// evidConflict is the incoming-edit compare view: an EE for the item being edited arrived mid-edit.
	// evidIncoming snapshots the server's new {name,desc,image} for Keep mine / Accept theirs.
	evidConflict bool
	evidIncoming courtroom.EvidenceItem

	// --- floating boxes and pickers ---
	// Floating favourite-emotes box: movable geometry (session) and the drag grab offset. Open state is the
	// FavEmoteBox pref.
	favBoxX, favBoxY int32
	favBoxPlaced     bool
	favBoxDragging   bool
	favBoxGrabDX     int32
	favBoxGrabDY     int32
	// Floating Sprite Style box: non-modal, draggable picker for the transmitted sprite style; session-only.
	showStyleBox     bool
	styleBoxX        int32
	styleBoxY        int32
	styleBoxPlaced   bool
	styleBoxDragging bool
	styleBoxResizing bool  // the right-edge width grip is being dragged
	styleBoxUserW    int32 // user-set width (0 = the default styleBoxW); height stays content-driven
	styleBoxScroll   int32 // vertical scroll of the box body (the box clamps to the window; the body scrolls inside — #C); clamped to [0, maxScroll] every frame
	styleBoxGrabDX   int32
	styleBoxGrabDY   int32
	// Style-box live preview: collapse state, the background cache key (full URL) and the sprite prefetch dedupe
	// (one warm per emote base); the page itself lives on the drawing pane.
	stylePrevOff   bool
	stylePrevBgKey string
	stylePrevWarm  string
	// The FX button opens a floating effect list.
	showFxPicker bool
	// icSwatchRect is where the IC colour swatch drew this frame; the colour wheel anchors to it.
	showICColorWheel bool
	icSwatchRect     sdl.Rect
	icColorHexBuf    string
	fxBtnRect        sdl.Rect // last-drawn FX button rect (the picker anchors above it + the fence finds it)
	// Emoji picker: emojiBtnRect anchors the overlay; emojiFenceOn tracks that we set the modal fence, so it is
	// released on close (modalOn persists across frames).
	showEmojiPicker bool
	emojiFenceOn    bool
	emojiBtnRect    sdl.Rect
}

func newTabScreen(a *App) *tabScreen {
	return resetScreen(&tabScreen{}, a)
}

// resetScreen sets scr back to a fresh tab's view state in place; it allocates no screen struct (only the one
// lazy-free map), so resetting the lobby screen on every tab switch is cheap.
func resetScreen(scr *tabScreen, a *App) *tabScreen {
	*scr = tabScreen{
		charShowTaken: true, // AO2 seeds char_taken checked on every join (charselect.cpp:99)
		charListSel:   -1,   // no name-column selection yet
		evidIdx:       -1,   // no evidence selected
		// Logs follow the tail until the user scrolls up.
		icStick:  true,
		oocStick: true,
		// Pair placement is per-session and deliberately not persisted; a fresh session starts centered and unflipped.
		pairWith: protocol.UnpairedCharID,
		spriteOv: map[string][2]int{},
		// Full bars so the first HP packets don't fire penalty sfx.
		hpPrev: [2]int{courtroom.HPBarMax, courtroom.HPBarMax},
	}
	if a != nil && a.d.Prefs != nil {
		p := a.d.Prefs.Load()
		scr.playerSort = clampMode(p.PlayerListSort, playerSortModes) // remembered Players-tab sorts
		scr.playerAreaSort = clampMode(p.PlayerListAreaSort, areaSortModes)
		scr.volStripOn = p.VolStripOn
		scr.musicVolMode = p.MusicVolMode
	}
	return scr
}

// tabScreenCap bounds the screen map: one per tab the tab limit allows, so every tab up to tabs.MaxTabs gets its own
// view state (the tab-less screen lives outside the map, on App.noTabScreen). Past it a shared fallback answers so the
// map cannot grow.
const tabScreenCap = tabs.MaxTabs

// screenFor returns the tab's screen, creating it on first use. The map is bounded by tabScreenCap; past it a
// shared fallback screen answers so a caller can never grow the map without bound.
func (a *App) screenFor(id tab.ID) *tabScreen {
	if id == 0 {
		// The tab-less screen (lobby, tests). Kept out of the map: the pass with no tabs must not hash a key on the
		// per-frame paths, and tab IDs start at 1 so 0 can never be a tab's screen.
		if a.noTabScreen == nil {
			a.noTabScreen = newTabScreen(a)
		}
		return a.noTabScreen
	}
	if a.screens == nil {
		a.screens = make(map[tab.ID]*tabScreen)
	}
	if scr := a.screens[id]; scr != nil {
		return scr
	}
	if len(a.screens) >= tabScreenCap {
		if a.screenFallback == nil {
			a.screenFallback = newTabScreen(a)
		}
		return a.screenFallback
	}
	scr := newTabScreen(a)
	a.screens[id] = scr
	return scr
}

// activeScreen is the view state of the pass in progress: an explicit pass over a tab's state finds that tab's
// screen, a pass over a session with no tab (editor preview) uses passScreen, and otherwise it is the active tab's.
// It resolves the same way activeState does, so a pinned or preview pass never reads or writes another tab's view
// state.
func (a *App) activeScreen() *tabScreen {
	if a.passState != nil {
		t := a.courtTabForState(a.passState)
		if t == nil && a.splitTab != nil && a.splitTab.state == a.passState {
			t = a.splitTab
		}
		if t != nil {
			return a.tabScreen(t)
		}
		if a.passScreen == nil {
			a.passScreen = newTabScreen(a)
		}
		return a.passScreen
	}
	if t := a.activeTabRef(); t != nil {
		return a.tabScreen(t)
	}
	return a.screenFor(0)
}

// tabScreen is t's view state, created on first use and cached on the tab.
func (a *App) tabScreen(t *courtTab) *tabScreen {
	if t.scr == nil {
		t.scr = a.screenFor(a.tabRefFor(t).ID)
	}
	return t.scr
}

// screenForTabState returns the view state for a tab handler's session: the background tab's screen when behind is set,
// otherwise the active screen.
func (a *App) screenForTabState(_ *sessionState, behind *courtTab) *tabScreen {
	if behind != nil {
		return a.tabScreen(behind)
	}
	return a.activeScreen()
}

// resetActiveScreen restores a fresh view state for the active tab (a fresh session resets the taken filter,
// name-column selection and column view state to their defaults).
func (a *App) resetActiveScreen() {
	resetScreen(a.activeScreen(), a)
	if a.passScreen != nil {
		resetScreen(a.passScreen, a)
	}
}

// dropTabScreen frees a closed tab's view state.
func (a *App) dropTabScreen(t *courtTab) {
	if t == nil {
		return
	}
	if t.scr != nil {
		t.scr = nil
	}
	if t.ref == nil {
		return
	}
	if a.ctx != nil {
		a.ctx.ClearFieldHistoryScope(fmt.Sprintf("tab:%d", t.ref.ID))
	}
	delete(a.screens, t.ref.ID)
}

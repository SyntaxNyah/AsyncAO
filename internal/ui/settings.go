package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/parse"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

type settingsState struct {
	mountInput string
	loaded     bool
	statusLine string
	// fpsBufs backs the active, idle and unfocused rows' number entries; reseeded while unfocused, applied on Enter.
	fpsBufs [3]string
	// texBudgetBuf backs the "Memory for art" number field; reseeded while unfocused, applied on Enter.
	texBudgetBuf string
	// logDepthBuf backs the "IC log depth" number entry; reseeded while unfocused, applied on Enter.
	logDepthBuf string
	tab         int                    // active settings tab (index into settingsTabNames)
	tabScroll   [numSettingsTabs]int32 // per-tab page scroll (each tab remembers its position)
	search      string                 // settings search query (jumps to the matching tab)
	// scrollToSection is a lowercased query held one frame after a search jump, for the first matching section card.
	scrollToSection string
	// index is the all-tabs row list for search, built once per search session by a clipped-away, input-blocked draw.
	index      []settingsIndexRow
	indexBuilt bool
	flashTab   int
	flashY     int32
	flashUntil time.Time

	// callAddInput is an empty field, not preloaded: the words render as removable rows below it.
	callAddInput string

	// ignoreInput is reloaded per server likewise, so you can un-ignore a player who has left.
	ignoreInput string
	ignoreKey   string

	// fontInput is the font override chain, semicolon-separated.
	fontInput  string
	fontLoaded bool

	// errorSpriteFocused is whether the custom missing-sprite field had focus last frame; losing it loads the image.
	errorSpriteFocused bool

	// winWInput and winHInput are seeded from the live size and again after a preset or fit.
	winWInput, winHInput string
	winLoaded            bool

	// importArmed routes the next dropped .json into ImportSettings.
	importArmed bool
	// presetName is the "Save as preset" name buffer (setting presets).
	presetName string

	// Macro editor buffers: name, captured key, |-separated lines.
	macroName  string
	macroKey   string
	macroLines string
	// icPhrase is the IC quick-phrase line to bind a key to.
	icPhrase string

	// themeBindKey is the theme-binding picker, sharing the login section's server list cache.
	themeBindKey string
	// assetHostKey is the server whose mirrors the Asset source list shows.
	assetHostKey string

	// Login section: the picked server and its credential buffers, for any known server, connected or not.
	loginKey      string
	loginUser     string
	loginPass     string
	loginAuto     bool
	loginLoaded   bool
	loginNames    []string // picker cache (WebSocketURL allocates)
	loginKeys     []string
	loginSrvCount int
	loginSrvFor   string

	// Theme picker: scanning runs on a goroutine, landing on themeRes (hard rule 2).
	themeName string
	themeDir  string
	themeList []string
	themeRes  *uikit.AsyncResult[themeScan]
	themeBusy bool
	// themeScanUserWant remembers a user-asked rescan across a scan in flight, which scanThemes would drop.
	// Set on every user call, cleared only by the landing that acts on it. Render thread only (hard rules 1 and 8).
	themeScanUserWant bool
	// themeDDWasOpen detects the dropdown opening, so the catalog rescans once per open, not while it stays open.
	themeDDWasOpen bool
	// themeCountText memoizes the "(N found)" line on its count; see themeFoundText.
	themeCountText string
	themeCountFor  int
	// themeRows memoizes the strings drawThemeCatalogRows draws.
	themeRows themeRowText
	// themeArt memoizes the theme-art budget bar's label.
	themeArt themeArtBarText

	// Theme folder picker: dialog output and resolved drops land here from goroutines, never stat on the render thread.
	folderRes  *uikit.AsyncResult[string]
	browseBusy bool
	// mountPickRes carries the Asset source folder dialog's outcome; mountPickBusy keeps it to one dialog (hard rule 4).
	mountPickRes  *uikit.AsyncResult[dialogPick]
	mountPickBusy bool
	// errorSpritePickRes carries the custom missing-sprite file dialog's outcome; errorSpritePickBusy keeps it to one.
	errorSpritePickRes  *uikit.AsyncResult[dialogPick]
	errorSpritePickBusy bool
	// wardHex is the Wardrobe highlight colour's hex field while it is being typed in.
	wardHex string
	// folderScans holds each listed folder's report; checkFolders keeps it to the listed folders (hard rule 4).
	folderScans map[string]baseScan
	// folderOpen is which listed folders show what they contain; checkFolders prunes it with folderScans.
	folderOpen map[string]bool
	// packagesOpen shows each package under the packages row.
	packagesOpen      bool
	folderScanRunning bool
	folderScanStale   map[string]bool
	folderScanRes     *uikit.AsyncResult[baseScan]
	// mountDropRes carries a folder dropped on the Assets tab, resolved off-thread.
	mountDropRes *uikit.AsyncResult[string]

	// The Cache card: which rows show their settings, and the disk counts with when they were taken.
	cacheOpen       [cacheRowCount]bool
	cacheSizes      cacheSizes
	cacheMeasuredAt time.Time
	cacheMeasuring  bool
	// The disk cache's folder: a pick in flight, a picked folder (or the default) awaiting the move question, a
	// move under way, and the last result.
	cachePickBusy  bool
	cachePickRes   *uikit.AsyncResult[dialogPick]
	cacheNewDir    string
	cacheToDefault bool
	cacheMoving    bool
	cacheMoveRes   *uikit.AsyncResult[cacheMoveResult]
	cacheStatus    string
	cacheStatusBad bool
	cacheSizeRes   *uikit.AsyncResult[cacheSizes]

	// ioRes carries one-line results of off-thread file ops back to the status line.
	ioRes [settingsIOCount]*uikit.AsyncResult[string]

	// Tab-label segment drag: the pressed segment (active false = none) and whether the pointer crossed the drag threshold.
	tabLabelDragActive  bool
	tabLabelDragID      tabLabelSegmentID
	tabLabelDragging    bool
	tabLabelDragCapture uikit.WidgetID
}

// themeScan is one result: theme names found, the normalized root, and an auto-pick when the path was a single theme.
type themeScan struct {
	names    []string
	root     string
	pickName string
	// in is the folder this scan was issued for, before normalizing, so pollThemeScan can recognise a stale result.
	// Comparing res.root would misfire: root and the configured folder legitimately differ after normalizing.
	in string
	// fromUser marks a scan the user asked for; only it may auto-resize, or opening Settings would resize the window.
	fromUser bool
}

type settingsIOKind uint8

const (
	settingsIOSavePreset settingsIOKind = iota
	settingsIOApplyPreset
	settingsIOMakePortable
	settingsIOExport
	settingsIOImport
	settingsIOExportLog
	settingsIOCount
)

func newSettingsState(group *uikit.AsyncGroup, wake func()) settingsState {
	s := settingsState{
		themeRes:           uikit.NewAsyncResult[themeScan](group, wake),
		folderRes:          uikit.NewAsyncResult[string](group, wake),
		mountPickRes:       uikit.NewAsyncResult[dialogPick](group, wake),
		errorSpritePickRes: uikit.NewAsyncResult[dialogPick](group, wake),
		folderScans:        map[string]baseScan{},
		folderOpen:         map[string]bool{},
		folderScanStale:    map[string]bool{},
		folderScanRes:      uikit.NewAsyncResult[baseScan](group, wake),
		mountDropRes:       uikit.NewAsyncResult[string](group, wake),
		cacheSizeRes:       uikit.NewAsyncResult[cacheSizes](group, wake),
		cachePickRes:       uikit.NewAsyncResult[dialogPick](group, wake),
		cacheMoveRes:       uikit.NewAsyncResult[cacheMoveResult](group, wake),
	}
	for i := range s.ioRes {
		s.ioRes[i] = uikit.NewAsyncResult[string](group, wake)
	}
	return s
}

var settings = newSettingsState(nil, uikit.PushWake)

var settingsTabNames = [numSettingsTabs]string{
	"General", "Theme", "Assets", "Audio", "Chat", "Account", "Hotkeys", "Studio", "Data", "Power user", "Updates", "Reset",
}

// Tab indices, in settingsTabNames order.
const (
	tabGeneral = iota
	tabTheme
	tabAssets
	tabAudio
	tabChat
	tabAccount
	tabHotkeys
	tabStudio
	tabData
	tabPowerUser
	tabUpdates
	tabReset
	// numSettingsTabs is the tab count, so every per-tab table is sized by the list itself.
	numSettingsTabs
)

// settingsSearchKeywords maps each tab to terms the search box matches, including every section title.
// Keep terms lowercase; when adding a settings section, add its title here.
var settingsSearchKeywords = [numSettingsTabs][]string{
	tabGeneral: {
		// Identity, Display & behaviour, Application, Tab labels, Master list, Log colours, Stage, Scale & text size, Window,
		// Extras box, Wardrobe, Fonts.
		"identity", "showname", "ooc name", "default showname", "force char names", "anti-impersonation",
		"your profile", "profile", "character profile", "pronouns", "bio", "tagline", "theme song", "card",
		"display", "behaviour", "behavior", "animation", "reduce motion", "accessibility",
		"sprite style", "recolour", "recolor", "tint", "glow", "opacity", "hide sprite styles", "hide other", "mex",
		"hidden characters",
		"emote button", "favourite emotes", "favorite emotes", "fav emotes",
		// The table is scanned in tab order with substring matching, so this tab, with four preview settings,
		// takes bare "preview"; Theme keeps the qualified "theme preview".
		"popups", "popup windows", "own window", "pop out",
		"preview", "sprite preview", "hover preview", "preview box", "pin preview", "pinned preview", "preview pin",
		"application", "debug", "performance", "perf hud", "fps", "notify ooc", "unread badge",
		"master list", "master server", "server list", "masterlist", "masterserver",
		"log colours", "log colors", "selection highlight", "highlight colour", "name colour", "name colours",
		"stage", "desk", "hide desk", "scale", "text size", "ui scale", "dpi", "zoom",
		"window", "fullscreen", "window size", "resolution", "extras box", "extras", "tear off",
		"wardrobe", "icon size", "wardrobe font", "wardrobe text", "opens on", "favourites first", "character select",
		"padding", "card padding", "wardrobe padding",
		"tab label", "tab labels", "tab text", "tab name", "tab title", "tab segments", "segment", "segments",
		"server name", "character name", "area name", "chip label",
		"label order", "tab order", "reorder tab labels", "drag to reorder", "separator", "delimiter", "tab separator",
		"fonts", "font", "cjk", "dyslexia", "dyslexic", "emoji", "smooth scaling", "tabs", "server tabs", "max tabs",
		// The system-font toggle is on this tab, under Fonts.
		"system fonts", "installed fonts", "use fonts installed",
	},
	tabTheme: {
		// Theme, Layout & fit, Layout presets, Lobby, Preview & binding.
		"emote icon spacing", "emote spacing", "icon spacing", "emote gap", "spacing", "gap",
		"emote grid", "emote icons",
		"theme", "theme picker", "chatbox", "skin", "default theme",
		// "theme preview", not bare "preview", which General takes above.
		"layout", "fit", "courtroom design", "lobby", "theme preview", "bind", "binding",
		"layout presets", "preset", "presets", "save layout", "stage preset", "theater", "theatre",
		// The table matches forward in tab order, so a term here takes every later tab's query inside it: not "rescan"
		// (Assets) nor anything containing "import" or "portable" (Data).
		"subtheme", "subthemes", "theme variant", "variant",
		"themes folder", "my themes", "where are my themes", "open themes folder",
		"reload themes", "find themes", "theme badge", "watch theme files",
		// Anchored on "themes" or a word no later tab claims. A long term containing a later tab's short query
		// steals it: nothing with "download" (Assets), "source repository" ("source" is Assets') or
		// "new themes" ("new" is Chat's).
		"get themes", "more themes", "free themes", "extra themes",
		"where to get themes", "drop-in themes", "franchise themes",
		"github", "theme repository",
	},
	tabAssets: {
		// Asset source (folders, packs, mirrors), Cache (memory, disk, missing, learned), Missing sprites.
		"extra asset hosts", "asset host", "mirror", "webhost",
		"local assets", "local", "mount",
		// Keep terms specific, since a broad word would take the query.
		"asset source", "layered", "layer", "pack", "content pack", "zip", "override",
		"rescan", "folders", "my folders",
		"cache", "disk cache", "disk", "clear cache", "texture memory",
		"learned format", "learned formats", "learned", "clear learned", "retry missing",
		"placeholder", "missing sprite", "missingno", "missing character", "error sprite", "custom error sprite", "404",
	},

	tabAudio: {
		// Volume, music ducking, custom music streaming.
		"audio", "volume", "master volume", "music volume", "sfx volume", "blip volume", "blip",
		"alert volume", "music ducking", "duck",
		"stream music", "disable music", "stop fetching music", "custom music",
		"music across tabs", "tab music", "keep music playing", "music continuity", "keep music",
	},
	tabChat: {
		// Text & typing, Chat log, Case alerts, Callwords, Messages & connection, Sound effects,
		// Ignored players, Mod tools.
		"text", "typing", "text crawl", "text stay", "text speed", "chat limit", "catch up",
		"chat log", "ic log", "timestamps", "log", "song url", "song link", "full link", "music url",
		// Not bare "smooth", which General's "smooth scaling" owns, nor "scrolling", which contains Studio's "rolling".
		"log scroll", "smooth log scroll", "scroll", "jump to newest", "auto scroll", "autoscroll",
		"case alerts", "casing", "case", "callword", "callwords", "ping", "alert",
		"messages", "connection", "auto reconnect", "reconnect", "disconnect confirm",
		"sound effects", "sfx", "mute sfx",
		"ignored players", "ignore", "block",
		"mod tools", "moderator", "modcall", "ipid",
	},
	tabAccount: {
		// Login, Discord.
		"login", "password", "username", "credential", "auto login",
		"discord", "presence", "rich presence",
	},
	tabHotkeys: {
		// Hotkeys, Macros, IC quick-phrases.
		"hotkey", "hotkeys", "keybind", "keybinding", "shortcut",
		"macro", "macros", "ic quick", "quick phrase", "phrase",
	},
	tabData: {
		// Your settings file, Back up / move, Other data.
		"data", "settings file", "config folder", "config location", "open config", "open settings file",
		"asset_preferences", "where are my settings", "appdata", "export", "import", "backup", "portable", "usb", "move to another pc", "json",
	},
	tabStudio: {
		// Scene recording, Instant replay, Scene maker, Recordings, Replay playback, Export to GIF / WebP.
		"studio", "scene recording", "record", "recording", "instant replay", "clip", "rolling buffer",
		"scene maker", "maker", "aorec", "recordings", "replay", "replay playback", "playback speed",
		"export", "gif", "webp", "video", "mp4", "webm", "movie", "frame rate", "quality", "scene", "capture", "archive",
	},
	tabReset: {
		// Reset / clear data.
		"reset", "factory reset", "reset to defaults", "restore defaults", "wipe", "fresh install",
		"clear settings", "clear data", "defaults",
	},
	tabPowerUser: {
		// Message sequencing, shouts, crossfade, Proxy and the diagnostics panel.
		"power user", "advanced", "expert",
		"message sequencing", "loading mode", "sprite wait", "loading", "crossfade", "shouts", "diagnostics", "debug",
		// Someone looking for this usually cannot connect, so include the terms they might type.
		"proxy", "vpn", "tunnel", "corporate network", "work network",
		"system proxy", "no proxy", "bypass",
	},
	tabUpdates: {
		// Version, Updates, Options.
		"updates", "updater", "check for updates", "version", "about this build", "commit", "compiled", "build date",
		"release", "prerelease", "pre-release", "beta", "stable", "patch notes", "changelog",
	},
}

// settingsSearchMatch returns the first tab whose name or keywords contain the query, or -1.
// Forward only: a reverse match would let "keybind" hit the short "bind".
func settingsSearchMatch(query string) int {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return -1
	}
	// A tab-name match wins.
	for i, name := range settingsTabNames {
		if strings.Contains(strings.ToLower(name), q) {
			return i
		}
	}
	for i, kws := range settingsSearchKeywords {
		for _, kw := range kws {
			if strings.Contains(kw, q) {
				return i
			}
		}
	}
	return -1
}

// settingsIndexRow is one collected row for search: its trimmed label, tab, and y offset at zero scroll.
type settingsIndexRow struct {
	label string
	tab   int
	y     int32
}

// settingsIndexCap bounds the collected index (hard rule 4); past it the collector stops.
const settingsIndexCap = 600

// diskCacheBudgetStepMiB snaps the disk-cache-limit slider to a grid; exact bytes do not matter at this range.
const diskCacheBudgetStepMiB = 128

// diskCacheBudgetLabel formats a positive cap in MiB as "N MiB" below 1 GiB and "N.N GiB" above; 0 is the caller's.
func diskCacheBudgetLabel(mib int) string {
	if mib >= 1024 {
		return fmt.Sprintf("%.1f GiB", float64(mib)/1024)
	}
	return strconv.Itoa(mib) + " MiB"
}

// pollSettingsIO lands one-line file-operation results on the status line.
func (a *App) pollSettingsIO() {
	for _, result := range settings.ioRes {
		if line, err, ok := result.Take(); ok && err == nil && line != "" {
			settings.statusLine = line
		}
	}
}

func (a *App) drawSettings(w, h int32) {
	c := a.ctx
	if settings.tab != tabGeneral || strings.TrimSpace(settings.search) != "" {
		resetTabLabelDrag()
	}
	if c.Layers.IsOpen(resetConfirmLayerID) { // factory-reset pop-up owns the screen + input this frame
		a.drawResetConfirm(w, h)
		return
	}
	c.Draw.Fill(sdl.Rect{X: 0, Y: 0, W: w, H: h}, uikit.ColBackground)

	if !settings.loaded {
		settings.themeName, settings.themeDir = a.d.Prefs.Load().Theme()
		if settings.themeName == "" {
			settings.themeName = theme.DefaultThemeName
		}
		settings.loaded = true
		a.scanThemes(false) // automatic: opening Settings is not a theme pick (#35)
		// Opening the screen asks for a catalog, floored by themeScanMinInterval so bouncing does not rescan.
		a.requestThemeCatalog(themeScanOnOpen)
	}
	// The window regained focus: one off-thread os.Stat of the write root, rescanning only if its mtime moved.
	if a.consumeThemeFocusStat() {
		a.requestThemeCatalog(themeScanOnFocus)
	}

	// These run regardless of the active tab, so async results land and drops are honored from any tab.
	a.pollThemeScan()
	a.pollFolderPick()
	a.pollMountPick()
	a.pollErrorSpritePick()
	a.pollMountDrop()
	if c.Input.Dropped() != "" {
		// The classification is shared with HandleFileDrop (dropclaim.go): a recording or bundle must not also repoint
		// the theme folder at its parent. Anything unclaimed adds a folder on the Assets tab, else points the theme
		// folder.
		claim := claimDroppedFile(c.Input.Dropped(), settings.importArmed)
		if settings.tab == tabAssets && claim == dropClaimNone {
			a.resolveDroppedMount(c.Input.Dropped())
		} else {
			switch settingsDropAction(claim) {
			case settingsDropImportSettings:
				settings.importArmed = false
				importSettingsAsync(a.d, c.Input.Dropped())
			case settingsDropIgnore:
				// HandleFileDrop is the single owner of dropped recordings, theme bundles and theme fonts.
			case settingsDropRepointThemeRoot:
				resolveDroppedFolder(c.Input.Dropped())
			}
		}
	}
	a.pollSettingsIO()

	// Header band: content starts below the app-chrome band (chrometop.go).
	hdrY := a.topChromeH() + pad
	c.Text.Heading(pad, hdrY, "Settings", uikit.ColText)
	// With a term typed, the page lists every matching setting across tabs; click or Enter jumps to that row.
	q, committed := c.Fields.TextField(uikit.ID("settsearch"), sdl.Rect{X: pad + 130, Y: hdrY + 2, W: 240, H: fieldH}, settings.search, "Search settings…")
	settings.search = q
	if strings.TrimSpace(q) != "" {
		c.Text.LabelClipped(pad+382, hdrY+6, w-pad-382-110, "showing every match — click one (or Enter for the top hit)", uikit.ColTextDim)
	}
	if c.Widgets.Button(uikit.ID("App.drawSettings/Back"), sdl.Rect{X: w - 90 - pad, Y: hdrY, W: 90, H: btnH}, "Back") {
		a.d.Prefs.SetTheme(settings.themeName, strings.TrimSpace(settings.themeDir))
		_ = a.d.Prefs.SaveNow() // Settings-Apply synchronous flush
		a.navigation.Back()
		return
	}
	contentTop := hdrY + settContentTop
	c.Draw.Fill(sdl.Rect{X: 0, Y: contentTop - 10, W: w, H: 1}, uikit.ColPanelHi) // hairline under the header

	// Left sidebar.
	navY := contentTop + 4
	for i, name := range settingsTabNames {
		r := sdl.Rect{X: pad, Y: navY, W: settSidebarW, H: settNavItemH}
		active := i == settings.tab
		switch {
		case active:
			c.Draw.Fill(r, uikit.ColPanelHi)
			c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, uikit.ColAccent) // selected accent rail
		case c.Input.Hovering(r):
			c.Draw.Fill(r, uikit.CardColor())
		}
		col := uikit.ColTextDim
		if active {
			col = uikit.ColAccent
		}
		c.Text.LabelClipped(r.X+14, r.Y+8, r.W-20, name, col)
		if c.Input.Pressable(uikit.ID("App.drawSettings/r").At(i), r, uikit.PressOpts{}).Clicked {
			settings.tab = i
		}
		navY += settNavItemH + 2
	}

	// formX and formW define where the section and row helpers draw, so every box lands inside this card.
	cardX := pad + settSidebarW + settSidebarGap
	cardW := (w - uikit.ScrollBarW - pad) - cardX
	cardW = value.Clamp(cardW, settMinCardW, settMaxCardW)
	a.formX = cardX + settCardPadX
	a.formW = cardW - 2*settCardPadX
	// No chrome label may draw past the card: Label, Text.LabelClipped and Checkbox all consult this limit.
	// Popped by defer so early returns cannot truncate the next screen's labels, and again when the card's clip closes.
	// Popping twice with the same saved value is idempotent.
	cardLabelLimit := c.Text.PushRowLabelLimit(a.formX + a.formW)
	defer c.Text.PopRowLabelLimit(cardLabelLimit)

	viewH := h - contentTop - pad
	scroll := &settings.tabScroll[settings.tab]

	// Clip below the header and fill the card surface; settingsSection punches page-coloured gaps between cards.
	clipPrev := c.Draw.PushClip(sdl.Rect{X: cardX, Y: contentTop, W: cardW, H: viewH})
	c.Draw.Fill(sdl.Rect{X: cardX, Y: contentTop, W: cardW, H: viewH}, uikit.CardColor())

	// With a query, the card becomes a list of matching settings. Skipped while the .demo browser is open.
	if q := strings.ToLower(strings.TrimSpace(settings.search)); q != "" && !c.Layers.IsOpen(demoBrowserLayerID) {
		if !settings.indexBuilt {
			a.buildSettingsIndex(w, contentTop)
			settings.indexBuilt = true
		}
		a.drawSettingsSearchResults(q, committed, cardX, cardW, contentTop, viewH)
		c.Draw.PopClip(clipPrev)
		return
	}
	settings.indexBuilt = false // stale the index when the search closes (rows move as prefs change)

	y := contentTop - *scroll
	y = a.drawSettingsTabBody(settings.tab, y, w, h)
	// Pulse a band around the landed row after a search jump.
	if settings.flashUntil.After(time.Now()) && settings.flashTab == settings.tab {
		fy := contentTop - *scroll + settings.flashY
		c.Draw.Border(sdl.Rect{X: cardX + 4, Y: fy - 5, W: cardW - 8, H: 30}, uikit.ColAccent)
		c.Draw.Border(sdl.Rect{X: cardX + 5, Y: fy - 4, W: cardW - 10, H: 28}, uikit.ColAccent)
	}
	if settings.statusLine != "" {
		c.Text.Label(a.formX, y+6, settings.statusLine, uikit.ColAccent)
		y += 28
	}
	if y < contentTop+viewH {
		fy := y
		if fy < contentTop {
			fy = contentTop
		}
		c.Draw.Fill(sdl.Rect{X: cardX, Y: fy, W: cardW, H: contentTop + viewH - fy}, uikit.ColBackground)
	}
	c.Draw.PopClip(clipPrev)
	// Everything below is full-window chrome, so release the card's right edge rather than shorten their labels.
	c.Text.PopRowLabelLimit(cardLabelLimit)

	contentH := (y + *scroll) - contentTop + pad
	// Not under the modal: the page must not scroll behind the .demo browser.
	if !c.Input.Ctrl() && !c.Layers.ModalOpen() {
		*scroll -= c.Input.WheelIn(sdl.Rect{X: 0, Y: contentTop, W: w, H: viewH}) * uikit.ScrollStepPx
	}
	track := sdl.Rect{X: w - uikit.ScrollBarW - 2, Y: contentTop, W: uikit.ScrollBarW, H: viewH}
	*scroll = c.Widgets.VScrollbar(uikit.ID("settscroll"), track, *scroll, contentH, viewH)
	settings.scrollToSection = "" // one-shot: consumed by the matching section this frame, else dropped
	// Fixed position outside the scrolled clip, so it cannot scroll away.
	if warning := a.toast.Line(time.Now()); warning != "" {
		c.Text.LabelClipped(pad, h-24, w-2*pad, warning, uikit.ColDanger)
	}

	// The content panel follows the browser, because a pick closes the browser and opens the panel in the same click.
	a.drawDemoBrowser(uikit.ID("App.drawSettings/drawDemoBrowser"), w, h)
	a.drawContentPanel(w, h)
}

// drawSettingsTabBody dispatches one tab's rows, for the page draw and the search collector.
func (a *App) drawSettingsTabBody(tab int, y, w, h int32) int32 {
	switch tab {
	case tabGeneral:
		y = a.drawSettingsGeneral(y, w)
	case tabTheme:
		y = a.drawSettingsTheme(y, w, h)
	case tabAssets:
		y = a.drawSettingsAssets(y, w)
	case tabAudio:
		y = a.drawSettingsAudio(y, w)
	case tabChat:
		y = a.drawSettingsChat(y, w)
	case tabAccount:
		y = a.drawSettingsAccount(y, w)
	case tabHotkeys:
		y = a.drawSettingsHotkeys(y, w)
	case tabStudio:
		y = a.drawSettingsStudio(y, w)
	case tabData:
		y = a.drawSettingsData(y, w)
	case tabPowerUser:
		y = a.drawSettingsPowerUser(y, w)
	case tabReset:
		y = a.drawSettingsReset(y, w)
	case tabUpdates:
		y = a.drawSettingsUpdates(y, w)
	}
	return y
}

// buildSettingsIndex draws every tab once, input blocked and clipped away, to collect rows through the row collector.
func (a *App) buildSettingsIndex(w, contentTop int32) {
	c := a.ctx
	settings.index = settings.index[:0]
	in := c.Input.Suspend()
	clipPrev := c.Draw.PushClip(sdl.Rect{X: -1 << 14, Y: -1 << 14, W: 1, H: 1}) // off-screen: nothing lands
	curTab := 0
	c.Widgets.SetRowCollector(func(label string, y int32) {
		label = strings.TrimSpace(label)
		if label == "" || len(settings.index) >= settingsIndexCap {
			return
		}
		settings.index = append(settings.index, settingsIndexRow{label: label, tab: curTab, y: y - contentTop})
	})
	for t := 0; t < numSettingsTabs; t++ {
		if t == tabReset {
			continue // the Reset tab is all danger buttons — don't index it
		}
		curTab = t
		a.drawSettingsTabBody(t, contentTop, w, contentTop) // h only matters for the Theme grid's own scroll — harmless here
	}
	c.Widgets.SetRowCollector(nil)
	c.Draw.PopClip(clipPrev)
	c.Input.Resume(in)
}

// drawSettingsSearchResults lists rows matching q; a click, or Enter for the first, jumps there and arms the flash.
func (a *App) drawSettingsSearchResults(q string, enter bool, cardX, cardW, contentTop, viewH int32) {
	c := a.ctx
	const rowH = int32(26)
	y := contentTop + 8
	shown, total := 0, 0
	maxRows := int((viewH - 40) / rowH)
	jump := func(m settingsIndexRow) {
		settings.tab = m.tab
		sc := m.y - 8
		if sc < 0 {
			sc = 0
		}
		settings.tabScroll[m.tab] = sc // the page scrollbar clamps overshoot next frame
		settings.flashTab, settings.flashY, settings.flashUntil = m.tab, m.y, time.Now().Add(2*time.Second)
		settings.search = ""
		settings.indexBuilt = false
	}
	for _, m := range settings.index {
		if !strings.Contains(strings.ToLower(m.label), q) {
			continue
		}
		total++
		if shown >= maxRows {
			continue // keep counting for the "+N more" line
		}
		if enter && shown == 0 {
			jump(m)
			return
		}
		r := sdl.Rect{X: cardX + 6, Y: y, W: cardW - 12, H: rowH - 2}
		if c.Input.Hovering(r) {
			c.Draw.Fill(r, uikit.ColPanelHi)
			c.Draw.Border(r, uikit.ColAccent)
		}
		tabName := "[" + settingsTabNames[m.tab] + "]"
		tw := c.Text.Width(tabName)
		c.Text.Label(r.X+6, r.Y+4, tabName, uikit.ColAccent)
		c.Text.LabelClipped(r.X+6+tw+10, r.Y+4, r.W-tw-24, m.label, uikit.ColText)
		if c.Input.Pressable(uikit.ID("App.drawSettingsSearchResults/r"), r, uikit.PressOpts{}).Clicked {
			jump(m)
			c.Input.TakeClick()
			return
		}
		y += rowH
		shown++
	}
	switch {
	case total == 0:
		// No row label matched, but the keyword table may know the concept.
		if mt := settingsSearchMatch(q); mt >= 0 {
			r := sdl.Rect{X: cardX + 6, Y: y, W: cardW - 12, H: rowH - 2}
			if c.Input.Hovering(r) {
				c.Draw.Fill(r, uikit.ColPanelHi)
				c.Draw.Border(r, uikit.ColAccent)
			}
			c.Text.LabelClipped(r.X+6, r.Y+4, r.W-12, "→ the "+settingsTabNames[mt]+" tab covers this — open it", uikit.ColAccent)
			if enter || c.Input.Pressable(uikit.ID("App.drawSettingsSearchResults/r"), r, uikit.PressOpts{}).Clicked {
				settings.tab = mt
				settings.search = ""
				settings.indexBuilt = false
				c.Input.TakeClick()
			}
			return
		}
		c.Text.LabelClipped(cardX+8, y+4, cardW-16, "No settings match — try a shorter word (matches are by label text).", uikit.ColTextDim)
	case total > shown:
		c.Text.LabelClipped(cardX+8, y+4, cardW-16, fmt.Sprintf("+ %d more — narrow the search to see the rest.", total-shown), uikit.ColTextDim)
	}
}

const (
	settContentTop = 44   // header band height (title + search row)
	settSidebarW   = 140  // left category-nav width (slim: the labels are short)
	settSidebarGap = 12   // gap between the sidebar and the content card
	settNavItemH   = 32   // height of one sidebar nav row
	settCardPadX   = 14   // content card horizontal padding (row inset)
	settMaxCardW   = 1400 // cap the card width on ultrawide; high enough that the
	// widest multi-column rows (offsets up to ~pad+700) never clip on normal monitors.
	settMinCardW   = 320 // floor so rows never collapse on a narrow window
	settCardGap    = 14  // page-coloured gap band separating cards
	settCardTopPad = 14  // padding above a card title
	settSectionMid = 22  // title baseline → hairline
	settSectionBot = 12  // hairline → the section's first row
	// labelBtnPadX is the horizontal padding a label-measured button adds around its text, half each side.
	labelBtnPadX = 14
	// designSizeHintGap separates the design-size button from its hint; the hint's x and clip width derive from it.
	designSizeHintGap = 10
)

// settingsSection punches a gap above the card and draws its title and hairline, returning the first row's y.
// The w param is unused; the region comes from a.formX and a.formW.
func (a *App) settingsSection(y, w int32, title string) int32 {
	c := a.ctx
	c.Widgets.CollectRow("§ "+title, y+settCardTopPad+2) // gather-search: sections are jumpable headers
	// Search jump: the first section titled with the query scrolls to the top, one-shot, clamped next frame.
	if settings.scrollToSection != "" && strings.Contains(strings.ToLower(title), settings.scrollToSection) {
		settings.tabScroll[settings.tab] += y - (pad + settContentTop)
		if settings.tabScroll[settings.tab] < 0 {
			settings.tabScroll[settings.tab] = 0
		}
		settings.scrollToSection = ""
	}
	cardX := a.formX - settCardPadX
	cardW := a.formW + 2*settCardPadX
	c.Draw.Fill(sdl.Rect{X: cardX, Y: y, W: cardW, H: settCardGap}, uikit.ColBackground)
	y += settCardGap + settCardTopPad
	c.Text.Label(a.formX, y, strings.ToUpper(title), uikit.ColAccent)
	y += settSectionMid
	c.Draw.Fill(sdl.Rect{X: a.formX, Y: y, W: a.formW, H: 1}, uikit.ColPanelHi)
	y += settSectionBot
	return y
}

// formW2 returns the value for a helper's w parameter, so its width math resolves inside the content card.
func (a *App) formW2() int32 { return a.formX + a.formW + uikit.ScrollBarW }

// fpsSettingRow draws a frame-rate row: slider, exact-number entry (Enter applies) and no-limit toggle.
// zeroValue is what a slider bottom or typed 0 stores: config.FPSOff for Idle and Background, the min cap for Active.
func (a *App) fpsSettingRow(y int32, id uikit.WidgetID, label string, min, max, def, zeroValue int, get func() int, set func(int), buf *string, tip string) int32 {
	c := a.ctx
	pad := a.formX // settings helpers must shadow the form origin (drawSettings rebase)
	c.Text.Label(pad, y+4, label, uikit.ColText)
	cur := get()
	// Compare against the value passed, so displaying an unlimited pref cannot write a concrete value back.
	passed := 0
	if cur > 0 {
		passed = cur
	}
	track := sdl.Rect{X: pad + 210, Y: y + 2, W: 170, H: 16}
	raw := int(value.Clamp(c.Widgets.Slider(id, track, int32(passed), int32(max)), 0, int32(max)))
	nv := raw
	if raw == 0 {
		nv = zeroValue // bottom of the track: off (Idle/Background) or the min cap (Active)
	}
	c.Tips.Tooltip(track, tip)
	if raw != passed && nv != cur {
		set(nv)
		cur = get()
	}
	fieldID := id.With("num")
	fr := sdl.Rect{X: track.X + track.W + 8, Y: y, W: 52, H: btnH}
	// The getter maps 0 to the default, so cur is FPSUnlimited, FPSOff or a rate; "off" shows as 0, unlimited as blank.
	if c.Focus.ID() != fieldID {
		switch cur {
		case config.FPSUnlimited:
			*buf = ""
		case config.FPSOff:
			*buf = "0"
		default:
			*buf = strconv.Itoa(cur)
		}
	}
	var entered bool
	*buf, entered = c.Fields.TextField(fieldID, fr, *buf, "fps")
	if entered {
		if n, err := strconv.Atoi(strings.TrimSpace(*buf)); err == nil {
			if n <= 0 {
				set(zeroValue) // typed 0 (or blank/negative) = the row's zero action
			} else {
				set(n) // the setter clamps to [min, max]
			}
			cur = get()
		}
		c.Focus.Blur() // commit releases the field so it reseeds from the pref
	}
	// No limit on or off; off returns to the default.
	ub := sdl.Rect{X: fr.X + fr.W + 6, Y: y, W: 28, H: btnH}
	if cur == config.FPSUnlimited {
		c.Draw.Fill(sdl.Rect{X: ub.X - 2, Y: ub.Y - 2, W: ub.W + 4, H: ub.H + 4}, uikit.ColAccent)
	}
	if c.Widgets.Button(id.With("∞"), ub, "∞") {
		if cur == config.FPSUnlimited {
			set(def) // unlimited off → the row's default
		} else {
			set(config.FPSUnlimited)
		}
		cur = get()
	}
	c.Tips.Tooltip(ub, "No limit. Active: uncapped (vsync paces the frames). Idle/Background: render as fast as the active cap in that state.")
	var lbl string
	switch {
	case cur == config.FPSUnlimited:
		lbl = "uncapped"
	case cur == config.FPSOff:
		lbl = "off"
	case cur == def:
		lbl = "default (" + strconv.Itoa(def) + " fps)"
	default:
		lbl = strconv.Itoa(cur) + " fps"
	}
	c.Text.Label(ub.X+ub.W+10, y+4, lbl, uikit.ColTextDim)
	return y + 26
}

// numSliderRow renders a slider with -/+ nudges and an exact-value field; 0 is the off or default sentinel.
func (a *App) numSliderRow(y int32, id uikit.WidgetID, label string, min, max, step, def int, get func() int, set func(int), buf *string, suffix, tip string) int32 {
	c := a.ctx
	pad := a.formX
	c.Text.Label(pad, y+4, label, uikit.ColText)

	cur := get()
	track := sdl.Rect{X: pad + 210, Y: y + 2, W: 110, H: 16}
	raw := int(value.Clamp(c.Widgets.Slider(id, track, int32(cur), int32(max)), 0, int32(max)))
	nv := raw
	if nv != 0 && nv < min {
		nv = 0 // below the floor -> the off/default sentinel
	}
	c.Tips.Tooltip(track, tip)
	if nv != cur {
		set(nv)
		cur = get()
	}

	minus := sdl.Rect{X: track.X + track.W + 6, Y: y, W: 20, H: btnH}
	if c.Widgets.Button(uikit.ID("App.numSliderRow/-"), minus, "-") {
		n := cur - step
		if n < min {
			n = 0 // below the floor -> the off/default sentinel
		}
		set(n)
		cur = get()
	}
	c.Tips.Tooltip(minus, "Decrease by "+strconv.Itoa(step)+suffix)

	plus := sdl.Rect{X: minus.X + minus.W + 4, Y: y, W: 20, H: btnH}
	if c.Widgets.Button(uikit.ID("App.numSliderRow/+"), plus, "+") {
		n := cur
		if n == 0 {
			n = min // sentinel -> the first real value
		} else {
			n += step
			if n > max {
				n = max
			}
		}
		set(n)
		cur = get()
	}
	c.Tips.Tooltip(plus, "Increase by "+strconv.Itoa(step)+suffix)

	fieldID := id.With("num")
	fr := sdl.Rect{X: plus.X + plus.W + 6, Y: y, W: 46, H: btnH}
	if c.Focus.ID() != fieldID {
		*buf = strconv.Itoa(cur)
	}
	var entered bool
	*buf, entered = c.Fields.TextField(fieldID, fr, *buf, suffix)
	if entered {
		if n, err := strconv.Atoi(strings.TrimSpace(*buf)); err == nil {
			if n < min {
				n = 0 // below the floor -> the off/default sentinel
			} else if n > max {
				n = max
			}
			set(n)
			cur = get()
		}
		c.Focus.Blur() // commit releases the field so it reseeds from the pref
	}

	var lbl string
	switch {
	case cur == 0:
		lbl = "off"
	case def > 0 && cur == def:
		lbl = "default (" + strconv.Itoa(def) + suffix + ")"
	default:
		lbl = strconv.Itoa(cur) + suffix
	}
	c.Text.Label(fr.X+fr.W+8, y+4, lbl, uikit.ColTextDim)
	return y + 26
}

// settingsDesc draws a word-wrapped description at (pad, y) inside the card and returns the y past it.
func (a *App) settingsDesc(pad, y int32, text string, col sdl.Color) int32 {
	for _, ln := range a.ctx.Text.Wrap(text, a.formW-8, 0) {
		a.ctx.Text.Label(pad, y, ln, col)
		y += 16
	}
	return y
}

var serversFirstLabels = []string{"Saved servers", "Public servers"}

func (a *App) drawSettingsGeneral(y, _ int32) int32 {
	c := a.ctx
	pad := a.formX // rebase every pad-relative box into the content card
	w := a.formW2()
	y = a.settingsSection(y, w, "Identity")
	// Write through to prefs, so a stale copy cannot overwrite names typed in the courtroom.
	c.Text.Label(pad, y+4, "Showname:", uikit.ColText)
	shown := a.d.Prefs.Load().Showname
	// A non-Latin showname must render as real glyphs while typed; plain ASCII keeps the single-font path.
	snPrimary, snEmoji := a.ctx.Fonts.ICFields(shown)
	if next, _ := c.Fields.TextFieldEmoji(uikit.ID("showname"), sdl.Rect{X: pad + 130, Y: y, W: 240, H: fieldH}, shown, "your saved showname", snPrimary, snEmoji); next != shown {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.Showname = next })
	}
	// Seeds every new tab (blank sends a sticky AsyncAO<n>); the courtroom's OOC-name fields are tab-local.
	c.Text.Label(pad+390, y+4, "OOC name:", uikit.ColText)
	savedOOC := a.d.Prefs.Load().OOCName
	onPrimary, onEmoji := a.ctx.Fonts.ICFields(savedOOC) // CJK-safe OOC name (ASCII stays fast path)
	if next, _ := c.Fields.TextFieldEmoji(uikit.ID("oocdefault"), sdl.Rect{X: pad + 480, Y: y, W: 200, H: fieldH}, savedOOC, "blank = AsyncAO<n>", onPrimary, onEmoji); next != savedOOC {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.OOCName = next })
		a.draftRef().OOCName = next // the ACTIVE tab adopts the new default right away
	}
	y += 38

	// A saved, global list, swapped in-game with keybinds; cleared only by a factory reset.
	c.Text.Label(pad, y+4, "Presets:", uikit.ColText)
	var addNow bool
	saP, saE := a.ctx.Fonts.ICFields(a.activeScreen().shownameAdd) // CJK-safe preset entry (ASCII stays fast path)
	a.activeScreen().shownameAdd, addNow = c.Fields.TextFieldEmoji(uikit.ID("shownameadd"), sdl.Rect{X: pad + 130, Y: y, W: 240, H: fieldH}, a.activeScreen().shownameAdd, "type a name to save…", saP, saE)
	if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Save"), sdl.Rect{X: pad + 378, Y: y, W: 60, H: btnH}, "Save") || addNow {
		if a.d.Prefs.AddShownamePreset(a.activeScreen().shownameAdd) {
			a.activeScreen().shownameAdd = ""
		}
	}
	if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Save current"), sdl.Rect{X: pad + 444, Y: y, W: 110, H: btnH}, "Save current") {
		a.d.Prefs.AddShownamePreset(a.effectiveShowname())
	}
	c.Text.Label(pad+564, y+4, "global · "+a.actionLabel(hotkeyShownameRand)+" random · "+a.actionLabel(hotkeyShownameCycle)+" cycle · bind a key per preset · resets on a factory wipe", uikit.ColTextDim)
	y += 32
	if presets := a.d.Prefs.Load().ShownameList(); len(presets) == 0 {
		c.Text.Label(pad+12, y+2, "(none yet — Save a name above; bind keys to swap them)", uikit.ColTextDim)
		y += 24
	} else {
		active := a.effectiveShowname()
		for _, name := range presets {
			if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/×"), sdl.Rect{X: pad + 12, Y: y, W: 20, H: 18}, "×") {
				a.d.Prefs.RemoveShownamePreset(name)
				a.refreshShownameKeys() // its keybind (if any) was cleared too
			}
			if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Use"), sdl.Rect{X: pad + 38, Y: y, W: 46, H: 18}, "Use") {
				a.draftRef().Showname = name // apply now (the in-courtroom override)
			}
			// Arm the one capture; right-click clears the bind.
			bound := a.shownameKeyFor(name)
			keyLbl := bindChipLabel(bound, a.keyCaptureIs(captureShownameKind, name), "press a key…", "Bind key")
			kr := sdl.Rect{X: pad + 90, Y: y, W: 96, H: 18}
			if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral").With(keyLbl), kr, keyLbl) {
				a.armKeyCapture(captureShownameKind, name)
				c.Focus.Blur()
			}
			if bound != "" && c.Input.RightClicked() && c.Input.Hovering(kr) {
				a.d.Prefs.SetShownameKeyBind(bound, "")
				a.refreshShownameKeys()
			}
			c.Tips.Tooltip(kr, "Bind a key to this showname — press "+bareBindChordPrefix+"that key in the courtroom to swap. Right-click to clear.")
			lbl, col := name, uikit.ColText
			if strings.EqualFold(active, name) {
				lbl, col = name+"   ← active", uikit.ColTierGreen
			}
			a.ctx.Text.LabelName(pad+194, y+1, 280, lbl, col) // CJK-safe saved preset name
			y += 24
		}
	}
	y += 8

	y = a.settingsSection(y, w, "AsyncAO appearance")
	y = a.drawChromeSettings(y, w)
	y = a.drawShapeSettings(y)     // A5 chrome SHAPE presets (sharp/rounded/pill)
	y = a.drawPartColorSettings(y) // per-part layout tints
	y += 8

	y = a.settingsSection(y, w, "Display & behaviour")
	anims := a.d.Prefs.Load().PreferAnimated
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Play animations (off = render first frames only; never affects network probes)"), pad, y, "Play animations (off = render first frames only; never affects network probes)", anims); next != anims {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				PreferAnimated =

				next

		})

	}
	y += 26
	reduce := a.d.Prefs.Load().ReduceMotionOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Reduce motion (accessibility): stop the screen shake / realization flash (effect sounds still play)"), pad, y, "Reduce motion (accessibility): stop the screen shake / realization flash (effect sounds still play)", reduce); next != reduce {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.ReduceMotionOn = next })
		a.applyTimingTo(a.activeState().room) // push the flag to the live room
	}
	y += 26
	// Viewer opt-out of other players' sprite styles; reduce-motion only drops a received style's wobble and spin.
	hideStyles := a.d.Prefs.Load().HideSpriteStyles
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Hide other players' sprite styles: show every character normally (ignore transmitted recolour, glow, spinning, wobble, motion paths and glitch)"), pad, y, "Hide other players' sprite styles: show every character normally (ignore transmitted recolour, glow, spinning, wobble, motion paths and glitch)", hideStyles); next != hideStyles {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				HideSpriteStyles =

				next

		})

		if a.activeState().room != nil {
			a.activeState().room.HideSpriteStyles = next
		}
	}
	y += 26
	inText := a.d.Prefs.Load().StyleInChatText
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/On servers without MEX, hide your sprite style and Text FX in the message text (older AsyncAO versions read it; other players may hear extra blips)"), pad, y, "On servers without MEX, hide your sprite style and Text FX in the message text (older AsyncAO versions read it; other players may hear extra blips)", inText); next != inText {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.StyleInChatText = next })
	}
	y += 26
	emoteImgs := a.d.Prefs.Load().EmoteButtonImages
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Image emote buttons (characters/<char>/emotions/button art — WebP by default, formats in Assets)"), pad, y, "Image emote buttons (characters/<char>/emotions/button art — WebP by default, formats in Assets)", emoteImgs); next != emoteImgs {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteButtonImages =

				next

		})

	}
	y += 26
	emoteCaps := a.d.Prefs.Load().EmoteCaptions
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Emote-name captions (OFF by default): when a character has no button art, overlay the emote name on the fallback icon. Off keeps the buttons clean (just icons); on helps tell identical fallback icons apart."), pad, y, "Emote-name captions (OFF by default): when a character has no button art, overlay the emote name on the fallback icon. Off keeps the buttons clean (just icons); on helps tell identical fallback icons apart.", emoteCaps); next != emoteCaps {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteCaptions =

				next

		})

	}
	y += 26
	favStars := a.d.Prefs.Load().EmoteFavStars
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Emote favourites (OFF by default): show a ★ on every emote button so you can star the ones you use, plus the ★ Favs filter. Off keeps the grid clean if you don't use it."), pad, y, "Emote favourites (OFF by default): show a ★ on every emote button so you can star the ones you use, plus the ★ Favs filter. Off keeps the grid clean if you don't use it.", favStars); next != favStars {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteFavStars =

				next

		})

		a.activeScreen().emoteFavRev++ // rebuild the view for the new state
	}
	y += 26
	favOnly := a.d.Prefs.Load().EmoteFavOnly
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Show favourite emotes only (OFF by default): hides everything but the emotes you've starred. Click the ★ on an emote button to favourite it (per character). The classic grid also has a ★ Favs button."), pad, y, "Show favourite emotes only (OFF by default): hides everything but the emotes you've starred. Click the ★ on an emote button to favourite it (per character). The classic grid also has a ★ Favs button.", favOnly); next != favOnly {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteFavOnly =

				next

		})

		a.activeScreen().emoteFavRev++ // rebuild the visible list for the new filter state
	}
	y += 26
	favBox := a.floatPanelOpen(floatID{layer: floatFavEmotes})
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Favourite-emotes box (OFF by default): a small movable box of just your starred emotes as clickable buttons — press one to use that emote. Also opens with Ctrl+A (rebindable in the Controls tab)."), pad, y, "Favourite-emotes box (OFF by default): a small movable box of just your starred emotes as clickable buttons — press one to use that emote. Also opens with "+a.actionLabel(hotkeyFavEmotes)+" (rebindable in the Controls tab).", favBox); next != favBox {
		if next {
			a.openFloatPanel(floatFavEmotes)
		} else {
			a.closeFloatPanel(floatFavEmotes)
		}
	}
	y += 30
	dbg := a.d.Prefs.Load().DebugOverlay
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Debug overlay (live log of failures: missing assets, theme problems, unhandled server packets)"), pad, y, "Debug overlay (live log of failures: missing assets, theme problems, unhandled server packets)", dbg); next != dbg {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DebugOverlay =

				next

		})

	}
	y += 26
	notifOOC := a.d.Prefs.Load().NotifyOnOOC
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Count OOC in the unread tab badge (OFF by default): otherwise only IC chat lights up a background tab's \"(N)\" — so server auto-messages (hourly reminders, etc.) don't ping you"), pad, y, "Count OOC in the unread tab badge (OFF by default): otherwise only IC chat lights up a background tab's \"(N)\" — so server auto-messages (hourly reminders, etc.) don't ping you", notifOOC); next != notifOOC {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				NotifyOnOOC =

				next

		})

	}
	y += 26
	fcn := a.d.Prefs.Load().ForceCharNames
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Force character names (OFF by default): show everyone's CHARACTER name, not custom shownames — true-roleplay / anti-impersonation (casing)"), pad, y, "Force character names (OFF by default): show everyone's CHARACTER name, not custom shownames — true-roleplay / anti-impersonation (casing)", fcn); next != fcn {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				ForceCharNames =

				next

		})

		if a.activeState().room != nil {
			a.activeState().room.ForceCharNames = next // apply to the running session immediately
		}
	}
	y += 26
	// Hover preview of a character or emote button; this controls only the dwell, right-click previews always work.
	prev := a.d.Prefs.Load().SpritePreviewOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Sprite hover-previews (ON by default): hovering a character or emote button shows the full-size sprite. Off only disables the hover pop-up — right-click still previews"), pad, y, "Sprite hover-previews (ON by default): hovering a character or emote button shows the full-size sprite. Off only disables the hover pop-up — right-click still previews", prev); next != prev {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpritePreviewOn = next })
	}
	y += 26
	if prev {
		ms := a.d.Prefs.Load().PreviewHoverMillis()
		if next := a.previewDelayRow(y, ms); next != ms {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.PreviewHoverMs = next })
		}
		c.Text.Label(pad+340, y+4, "how long to hover before the preview pops (default 5 s)", uikit.ColTextDim)
		y += 30
	}
	// Applies to hover and right-click previews, so it shows regardless of the toggle above.
	ph := a.d.Prefs.Load().PreviewHeightPx()
	c.Text.Label(pad, y+4, "Preview box height:", uikit.ColText)
	phTrack := sdl.Rect{X: pad + 170, Y: y + 5, W: 120, H: 16}
	nph := config.MinPreviewHeightPx + int(c.Widgets.Slider(uikit.ID("previewheight"), phTrack,
		int32(ph-config.MinPreviewHeightPx), int32(config.MaxPreviewHeightPx-config.MinPreviewHeightPx)))
	if ticks := c.Input.WheelIn(sdl.Rect{X: pad, Y: y, W: 300, H: 26}); ticks != 0 {
		nph += int(ticks) * 16
	}
	nph = value.Clamp(nph, config.MinPreviewHeightPx, config.MaxPreviewHeightPx)
	c.Text.Label(pad+298, y+4, strconv.Itoa(nph)+" px", uikit.ColTextDim)
	c.Text.Label(pad+360, y+4, "default size of the sprite preview pop-up (384 px default; the corner grip still resizes per session)", uikit.ColTextDim)
	if nph != ph {
		a.d.Prefs.SetPreviewHeightPx(nph)
	}
	y += 30
	// The box's pin button writes this same pref. A pinned animated preview holds the pacer at the active cap,
	// hence the note. The label says "pin button", not the emoji, which many chrome faces lack (U+1F4CC).
	pinned := a.d.Prefs.Load().PreviewPinned
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Keep the sprite preview pinned: it stays open until you close it (the pin button on the box toggles this too; an animated preview keeps the client at full frame rate while it is up)"), pad, y, "Keep the sprite preview pinned: it stays open until you close it (the pin button on the box toggles this too; an animated preview keeps the client at full frame rate while it is up)", pinned); next != pinned {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PreviewPinned = next })
	}
	y += 26
	popups := a.d.Prefs.Load().PopupsInWindows
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Open popups in windows of their own, which can leave AsyncAO's: sprite preview, Sprite Style, Pair, favourite emotes, evidence, timer, Mod / CM and Debug (the arrow on a popup changes only that one)"), pad, y, "Open popups in windows of their own, which can leave AsyncAO's: sprite preview, Sprite Style, Pair, favourite emotes, evidence, timer, Mod / CM and Debug (the arrow on a popup changes only that one)", popups); next != popups {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SetPopupsInWindows(next) })
	}
	y += 26
	// Name-only tooltip on an emote button, independent of the sprite pop-up above.
	names := a.d.Prefs.Load().EmoteHoverNamesOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Emote name tooltips (ON by default): hovering an emote button shows its name after a short delay"), pad, y, "Emote name tooltips (ON by default): hovering an emote button shows its name after a short delay", names); next != names {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				EmoteHoverNamesOn =

				next

		})

	}
	y += 26
	altRow := a.d.Prefs.Load().DisableAltEmoteRow
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Disable the Alt+1..9 emote number row (OFF by default): the digits pick the emote shown on the current page. Disable to make Alt+1..9 type digits instead."), pad, y, "Disable the Alt+1..9 emote number row (OFF by default): the digits pick the emote shown on the current page. Disable to make Alt+1..9 type digits instead.", altRow); next != altRow {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DisableAltEmoteRow =

				next

		})

	}
	y += 26
	if names {
		ems := a.d.Prefs.Load().EmoteHoverNamesMillis()
		if next := a.emoteNameDelayRow(y, ems); next != ems {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					EmoteHoverNamesMs =

					next

			})

		}
		c.Text.Label(pad+340, y+4, "how long to hover before the name shows (default 5 s)", uikit.ColTextDim)
		y += 30
	}
	// Drag a character to move them, sticking per character until reset; off by default so a stray click cannot nudge.
	move := a.d.Prefs.Load().SpriteMoveOn
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Let me drag character sprites to reposition them (OFF by default; right-click a sprite to reset it)"), pad, y, "Let me drag character sprites to reposition them (OFF by default; right-click a sprite to reset it)", move); next != move {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteMoveOn = next })
	}
	y += 26
	if move {
		if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Reset all moved sprites"), sdl.Rect{X: pad + 20, Y: y, W: 200, H: btnH}, "Reset all moved sprites") {
			clear(a.activeScreen().spriteOv)
			settings.statusLine = "Cleared every sprite reposition."
		}
		c.Text.Label(pad+232, y+5, "drop every drag override back to the server's placement", uikit.ColTextDim)
		y += 32
	}
	// Right-click a sprite to hide it for the session.
	hideRC := a.d.Prefs.Load().RightClickHideSprite
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Right-click a sprite to hide it from the viewport (ON by default): confirms, then hides it for the session. Reshow all with the Reshow-hidden-sprites key (Controls tab)."), pad, y, "Right-click a sprite to hide it from the viewport (ON by default): confirms, then hides it for the session. Reshow all with the Reshow-hidden-sprites key (Controls tab).", hideRC); next != hideRC {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RightClickHideSprite = next })
	}
	y += 26
	if len(a.activeScreen().hiddenSprites) > 0 {
		if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Reshow hidden sprites"), sdl.Rect{X: pad + 20, Y: y, W: 200, H: btnH}, "Reshow hidden sprites") {
			a.reshowSprites()
		}
		c.Text.Label(pad+232, y+5, fmt.Sprintf("%d sprite(s) hidden this session — un-hide them all", len(a.activeScreen().hiddenSprites)), uikit.ColTextDim)
		y += 32
	}
	hideDesk := a.d.Prefs.Load().HideDesk
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Hide the courtroom desk (OFF by default): suppresses the foreground desk so the full character shows."), pad, y, "Hide the courtroom desk (OFF by default): suppresses the foreground desk so the full character shows.", hideDesk); next != hideDesk {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				HideDesk =

				next

		})

	}
	y += 30
	y = a.settingsSection(y, w, "Application")
	alt := a.d.Prefs.Load().AutoLoginToast
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Notify me when auto-login signs me in (toast + desktop notification — ON by default, so a mod knows they're logged in)"), pad, y, "Notify me when auto-login signs me in (toast + desktop notification — ON by default, so a mod knows they're logged in)", alt); next != alt {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				AutoLoginToast =

				next

		})

	}
	y += 26
	tabCap := a.d.Prefs.Load().TabCap()
	if next := a.numberRow(uikit.ID("App.drawSettingsGeneral/numberRow/Max server tabs"), y, "Max server tabs", tabCap, 1, 1, 99,
		"How many servers you can have open at once — each Join opens a tab (up to 99)."); next != tabCap {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.MultiTabCap = next })
	}
	c.Text.Label(pad+270, y+4, "servers you can keep open at once — each is a live connection (default 6)", uikit.ColTextDim)
	y += 30
	restoreTabs := a.d.Prefs.Load().RestoreTabs
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Reopen my server tabs on launch (OFF by default): remembers open servers on exit and reconnects them next time"), pad, y, "Reopen my server tabs on launch (OFF by default): remembers open servers on exit and reconnects them next time", restoreTabs); next != restoreTabs {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.RestoreTabs = next })
	}
	y += 30
	y = a.drawTabLabelSettings(y)
	y = a.settingsSection(y, w, "Server list")
	c.Text.Label(pad, y+4, "Show first:", uikit.ColText)
	first := 0
	if a.d.Prefs.Load().PublicServersFirst {
		first = 1
	}
	if next, changed := c.Dropdowns.Show(uikit.ID("serversfirst"), sdl.Rect{X: pad + 130, Y: y, W: 200, H: btnH}, serversFirstLabels, first); changed {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.PublicServersFirst = next == 1 })
	}
	y += 34
	y = a.settingsSection(y, w, "Master list")
	// Master list override (blank = official). Refresh in the lobby applies.
	c.Text.Label(pad, y+4, "URL:", uikit.ColTextDim)
	master := a.d.Prefs.Load().MasterListURL
	if next, _ := c.Fields.TextField(uikit.ID("masterurl"), sdl.Rect{X: pad + 130, Y: y, W: 400, H: fieldH}, master, network.DefaultMasterServerURL); next != master {
		a.d.Prefs.SetMasterList(next)
	}
	y += 34

	y = a.settingsSection(y, w, "Log colours")
	// Log-selection highlight colour: hue/saturation wheel, brightness slider and hex field.
	y = a.drawHighlightPicker(y, w)
	// Per-speaker name colours: a stable hash per name, with sliders and a preview.
	y = a.drawNameColorPicker(y, w)
	boldNames := a.d.Prefs.Load().BoldNamesOn()
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Bold speaker names + timestamps (ON by default): renders the name prefix (and the IC-log time stamp) in the log and chatbox in bold for readability."), pad, y, "Bold speaker names + timestamps (ON by default): renders the name prefix (and the IC-log time stamp) in the log and chatbox in bold for readability.", boldNames); next != boldNames {
		a.d.Prefs.SetBoldNames(next)
	}
	y += 28
	y = a.settingsSection(y, w, "Stage")
	slideOn := a.d.Prefs.Load().BgSlideshow
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Background slideshow (OFF by default): when the courtroom is idle, cycle the stage through this server's backgrounds as ambiance"), pad, y, "Background slideshow (OFF by default): when the courtroom is idle, cycle the stage through this server's backgrounds as ambiance", slideOn); next != slideOn {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				BgSlideshow =

				next

		})

	}
	y += 26
	if slideOn {
		secs := a.d.Prefs.Load().BgSlideshowSeconds()
		// Bounds match the config clamp; SetBgSlideshowSeconds is authoritative.
		if next := a.numberRow(uikit.ID("App.drawSettingsGeneral/numberRow/Seconds per background"), y, "  Seconds per background", secs, 1, 3, 600); next != secs {
			a.d.Prefs.Update(func(
				sn *config.
					Settings) {

				sn.
					BgSlideshowSecs =

					next

			})

		}
		c.Text.Label(pad+270, y+4, "only while idle — a message instantly shows the real area background again", uikit.ColTextDim)
		y += 30
	}
	dragLay := a.d.Prefs.Load().DragLayout
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Drag panel edges to resize the courtroom (ON by default): grab the viewport's right edge to make it bigger / the log smaller — uncheck for the +/− View/Text/MsgBox/Log/Input knob buttons instead"), pad, y, "Drag panel edges to resize the courtroom (ON by default): grab the viewport's right edge to make it bigger / the log smaller — uncheck for the +/− View/Text/MsgBox/Log/Input knob buttons instead", dragLay); next != dragLay {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DragLayout =

				next

		})

	}
	y += 26
	smooth := a.d.Prefs.Load().SmoothScaling
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Smooth texture scaling (linear filtering; re-streams loaded images when toggled)"), pad, y, "Smooth texture scaling (linear filtering; re-streams loaded images when toggled)", smooth); next != smooth {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SmoothScaling = next })
		// The filter applies at texture creation, so purge and let everything re-stream.
		_ = c.Ren.SetDefaultTextureScaleMode(TextureScaleMode(next))
		a.d.Store.Purge()
		// Purge destroyed the pinned shape masks at once; draw sharp until the next frame builds them again.
		a.shapes.Invalidate()
		a.ctx.Draw.SetShapeMasks(uikit.ShapeMasks{})
		c.Text.PurgeCache()
		a.applyThemeAsync()
		// Purge also destroyed the pinned missingno placeholder, so it is reloaded to survive a filtering swap.
		a.reloadErrorSprite()
		settings.statusLine = "Re-streaming textures with new filtering."
	}
	y += 26
	// Separate from the client-wide toggle above; resolved at draw time from the page memo, so it needs no purge.
	spriteScale := a.d.Prefs.SpriteScalingMode()
	c.Text.Label(pad, y+4, "Sprite filtering:", uikit.ColText)
	if next, changed := c.Dropdowns.Show(uikit.ID("spritescale"),
		sdl.Rect{X: pad + spriteScaleDDX, Y: y, W: spriteScaleDDW, H: fieldH},
		spriteScalingLabels[:], spriteScale); changed {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.SpriteScaling = next })
		spriteScale = config.ClampSpriteScaling(next)
		settings.statusLine = "Sprite filtering: " + spriteScalingLabels[spriteScale]
	}
	y += 26
	c.Text.Label(pad, y+2, spriteScalingHints[spriteScale], uikit.ColTextDim)
	y += 24
	y = a.settingsSection(y, w, "Scale & text size")
	scaleAuto := a.d.Prefs.Load().UIScaleAutoOn
	scaleAutoLabel := "Auto UI scale (fits the window + display DPI)"
	if a.detectedScalePct > 0 {
		scaleAutoLabel = fmt.Sprintf("Auto UI scale — fits the window + display DPI (now: %d%%)", a.detectedScalePct)
	}
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral").With(scaleAutoLabel), pad, y, scaleAutoLabel, scaleAuto); next != scaleAuto {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.UIScaleAutoOn = next })
		a.ctx.Scale.SetUI(a.UIScale())
	}
	y += 26
	if scaleAuto {
		c.Text.Label(pad, y+4, fmt.Sprintf("UI scale %%:  %d (auto)", a.UIScale()), uikit.ColTextDim)
		y += 34
	} else {
		y = a.drawManualUIScale(y)
	}
	y = a.drawViewportSizeRow(y)

	// Scales log and chatbox text without zooming the art; same persisted scales as the in-courtroom Ctrl+wheel zoom.
	if v := a.sliderRow(y, uikit.ID("Chat log text size %"), "Chat log text size %", a.logPct, config.ScaleStepPercent, config.MinLogScalePercent, config.MaxLogScalePercent,
		"Size of the IC/OOC log text only — not the courtroom art. Ctrl+wheel over the log does the same."); v != a.logPct {
		a.logPct = v
		a.saveLayout()
	}
	y += 30
	if v := a.sliderRow(y, uikit.ID("OOC text size %"), "OOC text size %", a.oocPct, config.ScaleStepPercent, config.MinLogScalePercent, config.MaxLogScalePercent,
		"Size of the OOC log text. Ctrl+wheel over the OOC area does the same."); v != a.oocPct {
		a.oocPct = v
		a.saveLayout()
	}
	y += 30
	if v := a.sliderRow(y, uikit.ID("Chatbox text size %"), "Chatbox text size %", a.chatPct, config.ScaleStepPercent, config.MinChatScalePercent, config.MaxChatScalePercent,
		"Size of the message text in the chatbox (the line over the sprite) — not the log."); v != a.chatPct {
		a.chatPct = v
		a.saveLayout()
	}
	y += 30
	// Only affects the flat fallback skin; a theme chatbox keeps its own art.
	op := a.d.Prefs.Load().ChatboxOpacity
	if v := a.sliderRow(y, uikit.ID("Chatbox opacity %"), "Chatbox opacity %", op, 5, config.MinChatboxOpacity, config.MaxChatboxOpacity,
		"How see-through the chatbox panel is: 0 = text only, 100 = solid. Only the flat fallback panel — a theme's own skin keeps its art."); v != op {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				ChatboxOpacity =

				v

		})

	}
	y += 34
	tint := a.d.Prefs.Load().ChatboxTint
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Per-character chatbox tint (OFF by default): the chatbox takes a hint of each speaker's colour"), pad, y, "Per-character chatbox tint (OFF by default): the chatbox takes a hint of each speaker's colour", tint); next != tint {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				ChatboxTint =

				next

		})

	}
	y += 26

	y = a.settingsSection(y, w, "Window")
	// A window bigger than the monitor cannot be dragged smaller; F11 and Fit to screen are the escapes. Render thread.
	full := a.d.Prefs.Load().WindowFull
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Fullscreen (borderless) · F11 toggles"), pad, y, "Fullscreen (borderless) · F11 toggles", full); next != full {
		a.applyFullscreen(next)
	}
	y += 28
	if a.d.Prefs.Load().WindowFull {
		c.Text.LabelClipped(pad, y+4, a.formW, "Press F11 or untick Fullscreen to return to a window.", uikit.ColTextDim)
		y += 28
	} else {
		cw, ch := a.ctx.Window.Size()
		c.Text.Label(pad, y+4, fmt.Sprintf("Current: %d×%d", cw, ch), uikit.ColTextDim)
		bx := pad + 150
		for _, p := range []struct {
			label string
			w, h  int
		}{
			{"1280×720", 1280, 720},
			{"1600×900", 1600, 900},
			{"1920×1080", 1920, 1080},
			{"Default", config.DefaultWindowW, config.DefaultWindowH},
		} {
			bw := c.Text.Width(p.label) + labelBtnPadX
			if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral").With(p.label), sdl.Rect{X: bx, Y: y, W: bw, H: btnH}, p.label) {
				a.applyWindowSize(p.w, p.h)
				settings.winLoaded = false
			}
			bx += bw + 6
		}
		y += btnH + 8
		if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Fit to screen"), sdl.Rect{X: pad, Y: y, W: 110, H: btnH}, "Fit to screen") {
			a.fitWindowToScreen()
			settings.winLoaded = false
		}
		if !settings.winLoaded { // seed/refresh the custom fields from the live size
			sw, sh := a.ctx.Window.Size()
			if sw <= 0 {
				sw, sh = config.DefaultWindowW, config.DefaultWindowH
			}
			settings.winWInput, settings.winHInput = strconv.Itoa(sw), strconv.Itoa(sh)
			settings.winLoaded = true
		}
		c.Text.Label(pad+126, y+4, "Custom:", uikit.ColTextDim)
		var wCommit, hCommit bool
		settings.winWInput, wCommit = c.Fields.TextField(uikit.ID("winw"), sdl.Rect{X: pad + 190, Y: y, W: 66, H: fieldH}, settings.winWInput, "W")
		c.Text.Label(pad+262, y+4, "×", uikit.ColTextDim)
		settings.winHInput, hCommit = c.Fields.TextField(uikit.ID("winh"), sdl.Rect{X: pad + 276, Y: y, W: 66, H: fieldH}, settings.winHInput, "H")
		if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Apply"), sdl.Rect{X: pad + 350, Y: y, W: 70, H: btnH}, "Apply") || wCommit || hCommit {
			if iw, okW := parse.Int32(settings.winWInput, math.MinInt32, math.MaxInt32); okW {
				if ih, okH := parse.Int32(settings.winHInput, math.MinInt32, math.MaxInt32); okH && iw > 0 && ih > 0 {
					a.applyWindowSize(int(iw), int(ih))
					settings.winLoaded = false
				}
			}
		}
		y += btnH + 10
		// Snap to the size the active theme was drawn for; themeDesignSizeOffer also needs the themed layout drawn.
		// The label shows the applied size: canvas + themeDesignWindowInset, as the canvas sits below the chrome band.
		if _, _, ok := a.themeDesignSizeOffer(); ok {
			tw, th, _ := a.themeDesignWindowTarget()
			label := fmt.Sprintf("Theme's design size (%d×%d)", tw, th)
			bw := c.Text.Width(label) + labelBtnPadX
			if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral").With(label), sdl.Rect{X: pad, Y: y, W: bw, H: btnH}, label) {
				a.applyThemeDesignWindowSize()
				settings.winLoaded = false
			}
			// The label carries the size, so drop the hint rather than draw it into a negative width.
			if hintW := w - pad - bw - designSizeHintGap - uikit.ScrollBarW; hintW > 0 {
				c.Text.LabelClipped(pad+bw+designSizeHintGap, y+4, hintW,
					"this theme's canvas plus the menu bar and tab strip above it — the courtroom then draws 1:1, like the stock AO2 client", uikit.ColTextDim)
			}
			y += btnH + 10
		}
	}

	y = a.settingsSection(y, w, "Extras box")
	// Extras box appearance: a hex colour per element (blank is stock), a swatch, and a Background to Gradient fade.
	c.Text.Label(pad, y+4, "Colours:", uikit.ColTextDim)
	c.Text.LabelClipped(pad+150, y+4, w-pad-150-uikit.ScrollBarW, "hex like 78aaff — blank = default · live on the open box", uikit.ColTextDim)
	y += 24
	exBg, exBg2, exBorder, exTitle, exText, exGrad := a.d.Prefs.Load().ExtrasBoxStyle()
	cur := [5]string{exBg, exBg2, exBorder, exTitle, exText}
	next := cur
	for i, label := range [5]string{"Background", "Gradient ↓", "Border", "Title bar", "Text"} {
		c.Text.Label(pad+16, y+4, label, uikit.ColTextDim)
		swatch := uikit.ColPanel
		if c, ok := parse.HexColor(next[i]); ok {
			col := sdl.Color(c)
			swatch = col
		}
		swR := sdl.Rect{X: pad + 120, Y: y + 1, W: 18, H: 18}
		c.Draw.Fill(swR, swatch)
		c.Draw.Border(swR, uikit.ColTextDim)
		next[i], _ = c.Fields.TextField(uikit.ID("excol").At(i), sdl.Rect{X: pad + 146, Y: y, W: 110, H: fieldH}, next[i], "rrggbb")
		y += 26
	}
	nextGrad := exGrad
	if v := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Background gradient (Background → Gradient ↓)"), pad+16, y, "Background gradient (Background → Gradient ↓)", exGrad); v != exGrad {
		nextGrad = v
	}
	y += 30
	if next != cur || nextGrad != exGrad {
		a.d.Prefs.SetExtrasBoxStyle(next[0], next[1], next[2], next[3], next[4], nextGrad)
	}

	y = a.settingsSection(y, w, "Wardrobe")
	y = a.drawWardrobeSettings(y, w)

	y = a.settingsSection(y, w, "Fonts")
	// The scan reads the machine's own fonts, the only text path differing per OS,
	// so a player seeing wrong text can take it out of the picture in one click.
	discovery := a.d.Prefs.Load().FontDiscovery
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Use fonts installed on this computer (ON by default): lets text in scripts the bundled fonts don't cover borrow a font from your system. Turn off if text renders wrongly or goes missing — the client then uses only the fonts it ships with."), pad, y, "Use fonts installed on this computer (ON by default): lets text in scripts the bundled fonts don't cover borrow a font from your system. Turn off if text renders wrongly or goes missing — the client then uses only the fonts it ships with.", discovery); next != discovery {
		a.d.Prefs.Update(func(sn *config.Settings) {
			sn.FontDiscovery = next
		})
	}
	y += 26
	dys := a.d.Prefs.Load().DyslexiaFont
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Dyslexia-friendly font (bundled OpenDyslexic) — applies to the chat & log text"), pad, y, "Dyslexia-friendly font (bundled OpenDyslexic) — applies to the chat & log text", dys); next != dys {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				DyslexiaFont =

				next

		})

		a.applyFontConfig()
		if next {
			settings.statusLine = "Dyslexia-friendly font on (OpenDyslexic)."
		} else {
			settings.statusLine = "Dyslexia-friendly font off."
		}
		dys = next
	}
	y += 28

	// A chain of TTF/TTC paths; first covering font per line wins. Saved even while the dyslexia font overrides it.
	c.Text.Label(pad, y+4, "Custom font:", uikit.ColText)
	if !settings.fontLoaded {
		settings.fontInput = a.d.Prefs.Load().FontOverridePaths
		settings.fontLoaded = true
	}
	var fontCommit bool
	settings.fontInput, fontCommit = c.Fields.TextField(uikit.ID("fontpaths"), sdl.Rect{X: pad + 130, Y: y, W: 400, H: fieldH},
		settings.fontInput, `C:\Windows\Fonts\meiryo.ttc; more fallbacks... (blank = built-in)`)
	if c.Widgets.Button(uikit.ID("App.drawSettingsGeneral/Apply"), sdl.Rect{X: pad + 540, Y: y, W: 70, H: btnH}, "Apply") || fontCommit {
		raw := strings.TrimSpace(settings.fontInput)
		a.d.Prefs.Update(func(sn *config.Settings) { sn.FontOverridePaths = raw })
		a.applyFontConfig()
		switch {
		case dys:
			settings.statusLine = "Saved — turn off the dyslexia font to use this custom font."
		case raw == "":
			settings.statusLine = "Font override cleared — built-in font."
		}
	}
	if dys {
		c.Text.LabelClipped(pad+620, y+4, w-pad-620-uikit.ScrollBarW, "(dyslexia font active — overrides this)", uikit.ColTextDim)
	} else if names := a.ctx.Fonts.ChainNames(); len(names) > 0 {
		c.Text.LabelClipped(pad+620, y+4, w-pad-620-uikit.ScrollBarW, "chain: "+strings.Join(names, " → "), uikit.ColTextDim)
	}
	y += 34

	// Opt-in: chrome's row and button metrics are tuned for the embedded face, so an unusual font can sit tight.
	few := a.d.Prefs.Load().FontEverywhere
	if next := c.Widgets.Checkbox(uikit.ID("App.drawSettingsGeneral/Use the font everywhere — menus, buttons, lists & tabs too (not just chat)"), pad, y, "Use the font everywhere — menus, buttons, lists & tabs too (not just chat)", few); next != few {
		a.d.Prefs.Update(func(
			sn *config.
				Settings) {

			sn.
				FontEverywhere =

				next

		})

		a.applyFontConfig()
		switch {
		case !next:
			settings.statusLine = "Whole-UI font off — chrome back on the built-in font."
		case dys:
			settings.statusLine = "OpenDyslexic now drives the whole UI."
		case strings.TrimSpace(a.d.Prefs.Load().FontOverridePaths) != "":
			settings.statusLine = "Custom font now drives the whole UI."
		default:
			settings.statusLine = "Whole-UI font armed — set a font above (or the dyslexia toggle) to see it."
		}
	}
	y += 28
	return y
}

// Package-level literals because these draw every frame.
const (
	contentToolsLead = "Check what a recording needs — or bundle it so it plays anywhere."
	contentToolsBody = "Enumerates every sprite/background/music/SFX/blip a .demo/.aorec references, probes the origin, and lists what's missing."
	contentToolsPkg  = "Package writes the found assets + a self-contained .aorec into recordings\\<name>-bundle\\ — it replays offline forever."
)

// drawContentToolsCallout draws the content entry points, which reuse the demo browser with a pick purpose.
func (a *App) drawContentToolsCallout(y, w int32) int32 {
	c := a.ctx
	pad := a.formX
	y = a.settingsSection(y, w, "Content report & packaging")

	panelH := int32(96)
	panel := sdl.Rect{X: pad, Y: y, W: w - pad - uikit.ScrollBarW, H: panelH}
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)

	iy := y + 8
	c.Text.Label(pad+12, iy, contentToolsLead, uikit.ColText)
	iy += 20
	c.Text.LabelClipped(pad+12, iy, panel.W-24, contentToolsBody, uikit.ColTextDim)
	iy += 18
	c.Text.LabelClipped(pad+12, iy, panel.W-24, contentToolsPkg, uikit.ColTextDim)
	iy += 22
	if c.Widgets.Button(uikit.ID("App.drawContentToolsCallout/🔍 Check demo content"), sdl.Rect{X: pad + 12, Y: iy, W: 184, H: btnH}, "🔍 Check demo content") {
		a.openDemoBrowserFor(purposeCheck) // pick a recording → probe → report panel
	}
	if c.Widgets.Button(uikit.ID("App.drawContentToolsCallout/📦 Package this RP"), sdl.Rect{X: pad + 204, Y: iy, W: 168, H: btnH}, "📦 Package this RP") {
		a.openDemoBrowserFor(purposePackage) // pick → probe → package once ready
	}
	return y + panelH + 12
}

// TextureScaleMode is the texture filter for "Smooth texture scaling": linear when on, nearest when off.
func TextureScaleMode(smooth bool) sdl.ScaleMode {
	if smooth {
		return sdl.ScaleModeLinear
	}
	return sdl.ScaleModeNearest
}

// noteSearchRow registers a button with the settings search; Checkbox does this itself.
func (a *App) noteSearchRow(label string, y int32) {
	a.ctx.Widgets.CollectRow(label, y)
}

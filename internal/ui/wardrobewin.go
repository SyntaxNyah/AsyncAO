package ui

// The Wardrobe window: the server's characters and iniswaps, and the player's saved characters in folders. It is also
// the character select screen unless the theme has its own. What it lists comes from internal/ui/wardrobe; this file
// owns the window's state and actions, wardrobedraw.go paints it.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/ui/wardrobe"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// wardrobeListTimeout caps the iniswaps.ini download.
	wardrobeListTimeout = 15 * time.Second
	// wardrobeDragThreshold is the cursor travel (logical px) past which a press becomes a drag, as for tabs.
	wardrobeDragThreshold = tabDragThreshold
	// wardrobeAddLimit caps the names one Add takes.
	wardrobeAddLimit = 200
	// wardrobeImageMaxMB caps a folder image file; larger files are refused before decoding.
	wardrobeImageMaxMB    = 8
	wardrobeImageMaxBytes = wardrobeImageMaxMB << 20
	// Permissions for the image folder and the copies in it.
	wardrobeImageDirPerm  = 0o755
	wardrobeImageFilePerm = 0o644
	// wardrobeImageKeyPrefix keys folder images in the texture store; the scheme can't collide with asset URLs.
	wardrobeImageKeyPrefix = "wardrobe://"
)

// Drag kinds.
const (
	wardDragNone = iota
	wardDragChar
	wardDragFolder
)

// Folder image load states.
const (
	wardImageLoading = iota + 1
	wardImageLoaded
	wardImageFailed
)

// wardrobeViewKey is everything the shown list depends on; the list rebuilds only when it changes.
type wardrobeViewKey struct {
	rev        int64
	source     wardrobe.Source
	sort       wardrobe.Sort
	reverse    bool
	folder     string
	search     string
	sess       *courtroom.Session
	rosterRev  int
	me         int
	hideTaken  bool
	serverList int
	isReady    bool
}

type wardrobeListFetch struct {
	key   string
	names []string
	err   error
}

type wardrobeImageLoad struct {
	name string
	dec  *assets.Decoded
	err  error
}

// wardrobeImageImport is a picked or dropped image copied into the image folder for folder id.
type wardrobeImageImport struct {
	folder string
	name   string
	err    error
}

// wardrobeWindow is the window's state; the App holds one as a.ward.
type wardrobeWindow struct {
	windowed bool // presentation mode: floating window over a courtroom, or the character-select screen itself
	store    *config.Wardrobe
	storeRes *uikit.AsyncResult[*config.Wardrobe]

	source wardrobe.Source
	sort   wardrobe.Sort
	// reverse turns the shown order around; clicking the active sort again flips it.
	reverse  bool
	folder   string
	search   string
	listView bool

	key     wardrobeViewKey
	groups  []wardrobe.Group
	cards   []wardrobeCard  // per flat item
	flat    []wardrobe.Item // every shown item in draw order: the icon cache's index space
	entries []config.WardrobeEntry
	folders []config.WardrobeFolder

	iconPx int32 // the size of the character icons, from Settings
	// padPx is the padding inside each card and list row, from Settings.
	padPx int32
	// nameAbove puts a grid card's name above its icon, from Settings.
	nameAbove bool
	// accent is the highlight colour and selected a selected card's fill, from Settings.
	accent   sdl.Color
	selected sdl.Color

	pages        []*render.TexturePage
	pagesGen     uint64
	ask          []time.Time
	scroll       int32
	drawerScroll int32
	// Built with the list, so painting allocates nothing: the drawer's rows, the toolbar's count, and each saved
	// character's folders as the List view shows them ("Defense +1").
	folderLabels map[string]string
	rows         []wardrobeDrawerRow
	countLabel   string
	groupHeads   []string

	// wearAfter is the iniswap to wear once the server gives us wearSlot, picked from Character Select with no
	// character yet.
	wearAfter string
	wearSlot  int

	sel           string
	confirmRemove bool
	nickOpen      bool
	nickText      string
	// moreMenu lists the bottom-bar actions that didn't fit (moreIDs and moreLabels, moreN of them) above moreAt.
	moreN      int
	moreIDs    [wardActCount]int
	moreLabels [wardActCount]string
	moreAt     sdl.Rect

	lookFor    string // folder whose look panel is open
	lookName   string
	renaming   string
	renameText string
	creating   bool
	newName    string
	deleting   string

	dragKind       int
	dragID         string
	dragging       bool
	pressX, pressY int32
	dropKind       int
	dropID         string
	dropOver       bool

	serverFor  string
	serverList []string
	serverBusy bool
	serverErr  string
	serverRes  *uikit.AsyncResult[wardrobeListFetch]

	addServer bool
	addText   string
	addPick   map[string]bool
	addTarget int // index into choices; 0 is Unfiled
	addScroll int32
	// addParsed is addText split into names, kept until the text changes.
	addParsed    []string
	addParsedFor string
	// choices is Unfiled then every folder's name, for the Add window's target and the move menu.
	choices []string

	// members is every saved character, lowercased, rebuilt when the store's revision moves.
	members    map[string]bool
	membersRev int64

	// rosterRev counts changes to the server's character list or its taken marks.
	rosterRev int
	slots     map[string]int // lowercased character folder → server slot
	slotsFor  *courtroom.Session
	slotsRev  int

	// worn is the iniswap worn this frame, and wearNote its "Wearing …" line.
	worn     string
	wearNote string
	// The drawer's own-character block; youFor is the character its icon was fetched for.
	youFor      string
	youName     cutName
	youNote     cutName
	youPages    []*render.TexturePage
	youPagesGen uint64
	youAsk      []time.Time

	images    map[string]int // image file name → load state
	imageRes  map[string]*uikit.AsyncResult[wardrobeImageLoad]
	importRes *uikit.AsyncResult[wardrobeImageImport]
	pickRes   *uikit.AsyncResult[dialogPick]
	pickFor   string // folder a file dialog is open for
}

// startWardrobeLoad reads wardrobe.json (or migrates the old lists) off the main thread; pollWardrobe lands it.
func (a *App) startWardrobeLoad() {
	w := &a.ward
	w.storeRes = uikit.NewAsyncResult[*config.Wardrobe](a.asyncWake)
	w.serverRes = uikit.NewAsyncResult[wardrobeListFetch](a.asyncWake)
	w.imageRes = map[string]*uikit.AsyncResult[wardrobeImageLoad]{}
	w.importRes = uikit.NewAsyncResult[wardrobeImageImport](a.asyncWake)
	w.pickRes = uikit.NewAsyncResult[dialogPick](a.asyncWake)
	w.folder = wardrobe.AllFolders
	old := a.d.Prefs.Load()
	w.storeRes.Start("wardrobe load", func(context.Context) (*config.Wardrobe, error) {
		return config.LoadWardrobe(old)
	})
}

// CloseWardrobe writes any pending change on exit; a no-op until the file has loaded.
func (a *App) CloseWardrobe() {
	if a.ward.store != nil {
		_ = a.ward.store.Close()
	}
}

// charSelectIsWardrobe reports whether the character select on screen is the Wardrobe rather than a theme's own.
func (a *App) charSelectIsWardrobe() bool {
	return a.Screen() == ScreenCharSelect && !a.charSelectPlan(a.winW, a.winH).grid.themed
}

// openCharSelect opens the theme's character select, or the Wardrobe when the theme has none.
func (a *App) openCharSelect() {
	if a.activeState().room == nil || a.charSelectPlan(a.winW, a.winH).grid.themed {
		a.navigation.Go(ScreenCharSelect)
		return
	}
	a.showWardrobeDefault()
	a.openWardrobe()
}

// showWardrobeDefault turns the window to the list the player wants it to open on.
func (a *App) showWardrobeDefault() {
	if a.d.Prefs.Load().WardrobeOpenFavourites {
		a.ward.folder = wardrobe.AllFolders
		a.setWardrobeSource(wardrobe.SourceUser)
	} else {
		a.setWardrobeSource(wardrobe.SourceCharacters)
	}
}

// resetWardrobeForSession starts the window over for a server that was just joined.
func (a *App) resetWardrobeForSession() {
	a.closeWardrobe()
	a.ward.search, a.ward.sel, a.ward.scroll = "", "", 0
	a.showWardrobeDefault()
}

var wardrobeLayerID = uikit.ID("App.drawWardrobePanel/layer")
var wardrobeAddLayerID = uikit.ID("App.drawWardrobePanel/add")
var wardrobeMoveLayerID = uikit.ID("App.drawWardrobePanel/move")
var wardrobeMoreLayerID = uikit.ID("App.drawWardrobePanel/more")

func (a *App) openWardrobeMainLayer() {
	a.ctx.Layers.Open(wardrobeLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: true})
}

func (a *App) openWardrobeAddLayer() {
	a.openWardrobeMainLayer()
	a.ctx.Layers.Open(wardrobeAddLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true})
}

func (a *App) closeWardrobeAddLayer() {
	a.ctx.Layers.Close(wardrobeAddLayerID)
	a.ward.addText, a.ward.addParsed, a.ward.addParsedFor = "", nil, ""
	clear(a.ward.addPick)
}

func (a *App) openWardrobeMoveLayer() {
	a.openWardrobeMainLayer()
	a.ctx.Layers.Open(wardrobeMoveLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true, OutsidePress: true})
}

func (a *App) closeWardrobeMoveLayer() { a.ctx.Layers.Close(wardrobeMoveLayerID) }

func (a *App) openWardrobeMoreLayer() {
	a.openWardrobeMainLayer()
	a.ctx.Layers.Open(wardrobeMoreLayerID, uikit.LayerModal, uikit.CloseOpts{Escape: true, OutsidePress: true})
}

func (a *App) closeWardrobeMoreLayer() {
	a.ctx.Layers.Close(wardrobeMoreLayerID)
	a.ward.moreN = 0
}

func (a *App) closeWardrobeOverlay(id uikit.WidgetID) {
	switch id {
	case wardrobeAddLayerID:
		a.closeWardrobeAddLayer()
	case wardrobeMoveLayerID:
		a.closeWardrobeMoveLayer()
	case wardrobeMoreLayerID:
		a.closeWardrobeMoreLayer()
	}
	if !a.ward.windowed && !a.wardrobeInnerOpen() {
		a.ctx.Layers.Close(wardrobeLayerID)
	}
}

// openWardrobe shows the window; over a character select that already is the Wardrobe there is nothing to open.
func (a *App) openWardrobe() {
	w := &a.ward
	w.windowed = !a.charSelectIsWardrobe()
	if w.windowed {
		a.openWardrobeMainLayer()
	} else {
		a.ctx.Layers.Close(wardrobeLayerID)
	}
	w.confirmRemove, w.nickOpen = false, false
	a.closeWardrobeMoveLayer()
}

// closeWardrobe hides the window and drops every half-finished edit in it. A character select with a courtroom behind
// it closes too.
func (a *App) closeWardrobe() {
	w := &a.ward
	if a.activeState().room != nil && a.charSelectIsWardrobe() {
		a.navigation.Go(ScreenCourtroom)
	}
	a.ctx.Layers.Close(wardrobeLayerID)
	w.windowed = false
	a.closeWardrobeAddLayer()
	a.closeWardrobeMoveLayer()
	a.closeWardrobeMoreLayer()
	w.confirmRemove, w.nickOpen = false, false
	w.lookFor, w.renaming, w.deleting, w.creating = "", "", "", false
	w.dragKind, w.dragging = wardDragNone, false
}

// wardrobeInnerOpen reports whether the Wardrobe has a dialog, menu or editor open.
func (a *App) wardrobeInnerOpen() bool {
	w := &a.ward
	return a.ctx.Layers.IsOpen(wardrobeAddLayerID) || a.ctx.Layers.IsOpen(wardrobeMoveLayerID) || a.ctx.Layers.IsOpen(wardrobeMoreLayerID) || w.nickOpen || w.confirmRemove ||
		w.lookFor != "" || w.renaming != "" || w.deleting != "" || w.creating
}

// closeWardrobeLayer closes the topmost dialog, menu or editor in the window, and reports whether one was open.
func (a *App) closeWardrobeLayer() bool {
	w := &a.ward
	switch {
	case a.ctx.Layers.IsOpen(wardrobeAddLayerID):
		a.closeWardrobeAddLayer()
	case a.ctx.Layers.IsOpen(wardrobeMoveLayerID) || a.ctx.Layers.IsOpen(wardrobeMoreLayerID) || w.nickOpen || w.confirmRemove:
		a.closeWardrobeMoveLayer()
		a.closeWardrobeMoreLayer()
		w.nickOpen, w.confirmRemove = false, false
	case w.lookFor != "" || w.renaming != "" || w.deleting != "" || w.creating:
		w.lookFor, w.renaming, w.deleting, w.creating = "", "", "", false
	default:
		return false
	}
	if !w.windowed && !a.wardrobeInnerOpen() {
		a.ctx.Layers.Close(wardrobeLayerID)
	}
	return true
}

// closeWardrobeTop is Esc: the topmost layer, then the window.
func (a *App) closeWardrobeTop() {
	if !a.closeWardrobeLayer() {
		a.closeWardrobe()
	}
}

// pollWardrobe lands the store load, the server list, folder images and image imports.
func (a *App) pollWardrobe() {
	w := &a.ward
	if w.store == nil {
		if s, err, ok := w.storeRes.Take(); ok && err == nil {
			w.store = s
		}
	}
	if res, err, ok := w.serverRes.Take(); ok {
		if err != nil {
			res.err = err
		}
		if res.key == a.activeState().serverKey {
			w.serverBusy = false
			w.serverList, w.serverErr = res.names, ""
			if res.err != nil {
				w.serverErr = res.err.Error()
			}
		}
	}
	for name, result := range w.imageRes {
		res, err, ok := result.Take()
		if !ok {
			continue
		}
		delete(w.imageRes, name)
		if err != nil {
			res.name, res.err = name, err
		}
		a.landWardrobeImage(res)
	}
	if res, err, ok := w.importRes.Take(); ok {
		if err != nil {
			res.err = err
		}
		if res.err != nil {
			a.wardWarn("Couldn't use that image: " + res.err.Error())
		} else if w.store != nil {
			w.store.SetFolderImage(res.folder, res.name)
		}
	}
	if pick, err, ok := w.pickRes.Take(); ok && err == nil {
		if pick.err == nil && len(pick.paths) > 0 && w.pickFor != "" {
			a.importWardrobeImage(w.pickFor, pick.paths[0])
		}
		w.pickFor = ""
	}
}

func (a *App) wardWarn(line string) {
	a.toast.Show(clampLine(line), time.Now())
}

// fetchWardrobeServerList fetches <origin>/iniswaps.ini once per server; a server without one shows no Server list.
func (a *App) fetchWardrobeServerList() {
	w := &a.ward
	if w.serverFor == a.activeState().serverKey || a.activeState().urls.Origin() == "" {
		return
	}
	w.serverFor, w.serverList, w.serverErr = a.activeState().serverKey, nil, ""
	if w.source == wardrobe.SourceIniswaps {
		a.showWardrobeDefault() // the last server's list is gone
	}
	url, key, mgr := a.activeState().urls.Origin()+wardrobe.ServerListFileName, a.activeState().serverKey, a.d.Media
	w.serverRes.Cancel()
	w.serverBusy = w.serverRes.Start("wardrobe server list", func(ctx context.Context) (wardrobeListFetch, error) {
		ctx, cancel := context.WithTimeout(ctx, wardrobeListTimeout)
		defer cancel()
		data, err := assets.Raw(ctx, mgr, url)
		if err != nil {
			return wardrobeListFetch{key: key, err: err}, nil
		}
		return wardrobeListFetch{key: key, names: wardrobe.ParseServerList(data)}, nil
	})
}

// wardrobeHas reports whether a lowercased character folder is saved; Character Select asks it for every cell.
func (a *App) wardrobeHas(lower string) bool {
	w := &a.ward
	if w.store == nil {
		return false
	}
	if rev := w.store.Rev(); w.members == nil || rev != w.membersRev {
		if w.members == nil {
			w.members = map[string]bool{}
		}
		clear(w.members)
		entries, _ := w.store.Snapshot()
		for _, e := range entries {
			w.members[strings.ToLower(e.Char)] = true
		}
		w.membersRev = rev
	}
	return w.members[lower]
}

// wardrobeSlot is the server slot of a character folder, ignoring case, or -1.
func (a *App) wardrobeSlot(char string) int {
	w := &a.ward
	if a.activeState().sess == nil {
		return -1
	}
	if w.slots == nil || w.slotsFor != a.activeState().sess || w.slotsRev != w.rosterRev {
		w.slots = make(map[string]int, len(a.activeState().sess.Chars))
		for i := range a.activeState().sess.Chars {
			w.slots[strings.ToLower(a.activeState().sess.Chars[i].Name)] = i
		}
		w.slotsFor, w.slotsRev = a.activeState().sess, w.rosterRev
	}
	if i, ok := w.slots[strings.ToLower(char)]; ok {
		return i
	}
	return -1
}

// refreshWardrobeView rebuilds the shown list when anything it depends on changed.
func (a *App) refreshWardrobeView() {
	w := &a.ward
	key := wardrobeViewKey{
		source: w.source, sort: w.sort, reverse: w.reverse, folder: w.folder, search: w.search,
		sess: a.activeState().sess, rosterRev: w.rosterRev, me: protocol.UnpairedCharID,
		hideTaken: !a.activeScreen().charShowTaken, serverList: len(w.serverList), isReady: a.charSelectReady(),
	}
	if w.store != nil {
		key.rev = w.store.Rev()
	}
	if a.activeState().sess != nil {
		key.me = a.activeState().sess.MyCharID
	}
	if key == w.key && w.flat != nil {
		return
	}
	w.key = key
	if w.store != nil {
		w.entries, w.folders = w.store.Snapshot()
	}
	if w.folder != wardrobe.AllFolders && w.folder != wardrobe.Unfiled && a.wardrobeFolderIndex(w.folder) < 0 {
		w.folder = wardrobe.AllFolders // the open folder was deleted
		w.key.folder = w.folder
	}
	q := wardrobe.Query{Source: w.source, Folder: w.folder, Search: w.search, Sort: w.sort, Reverse: w.reverse}
	list := w.serverList
	if w.source == wardrobe.SourceCharacters {
		list = nil
		if key.isReady {
			list = make([]string, len(a.activeState().sess.Chars))
			for i := range a.activeState().sess.Chars {
				list[i] = a.activeState().sess.Chars[i].Name
			}
		}
		if key.hideTaken {
			q.Hidden = func(slot int) bool {
				return a.activeState().sess.Chars[slot].Taken && slot != a.activeState().sess.MyCharID
			}
		}
	}
	w.groups = wardrobe.Build(w.entries, w.folders, list, a.wardrobeSlot, q)
	if w.flat == nil {
		w.flat = []wardrobe.Item{} // an empty list counts as built
	}
	w.flat = w.flat[:0]
	w.groupHeads = w.groupHeads[:0]
	for _, g := range w.groups {
		w.flat = append(w.flat, g.Items...)
		w.groupHeads = append(w.groupHeads, strings.ToUpper(a.wardrobeFolderName(g.Folder))+"  "+strconv.Itoa(len(g.Items)))
	}
	w.cards = make([]wardrobeCard, len(w.flat))
	w.countLabel = strconv.Itoa(len(w.flat)) + " characters"
	if len(w.flat) == 1 {
		w.countLabel = "1 character"
	}
	w.rows = a.wardrobeDrawerRows()
	if w.folderLabels == nil {
		w.folderLabels = map[string]string{}
	}
	clear(w.folderLabels)
	for _, e := range w.entries {
		label := "Unfiled"
		if len(e.Folders) > 0 {
			label = a.wardrobeFolderName(e.Folders[0])
			if more := len(e.Folders) - 1; more > 0 {
				label += " +" + strconv.Itoa(more)
			}
		}
		w.folderLabels[e.Char] = label
	}
	w.choices = a.wardrobeFolderChoices()
	// cachedPage keys pages by index without re-checking the URL, so a reorder must drop them.
	w.pages, w.ask = nil, nil
}

// wardrobeCard is the text a card shows that takes work to build, kept until the list changes.
type wardrobeCard struct {
	hoverID string // the sprite preview's id
	name    cutName
	char    cutName // the real name under a nickname
}

// wardHoverIDPrefix keeps the cards' sprite preview ids apart from other widgets'.
const wardHoverIDPrefix = "ward:"

// wardNameLines is how many lines a name may take before it is cut short.
const wardNameLines = 2

// cutName is text wrapped to width in face, kept until either changes; an unused line is "".
type cutName struct {
	text  string
	width int32
	face  *ttf.Font
	lines [wardNameLines]string
}

// fit returns text on at most maxLines lines of width.
func (n *cutName) fit(c *uikit.Ctx, text string, width int32, maxLines int) [wardNameLines]string {
	if face := c.Fonts.ChromeFace(); n.text != text || n.width != width || n.face != face {
		*n = cutName{text: text, width: width, face: face}
		cutToLines(n.lines[:maxLines], text, width, c.Text.EllipsisFor(face), c.Text.Width)
	}
	return n.lines
}

// cutToLines fills lines with text, breaking after a space, hyphen or underscore where it can and inside a word where
// it can't. Text that doesn't fit ends in marker.
func cutToLines(lines []string, text string, width int32, marker string, measure func(string) int32) {
	for i := range lines {
		if measure(text) <= width {
			lines[i] = text
			return
		}
		if i == len(lines)-1 {
			lines[i] = uikit.TruncateLabelToMarker(text, width, marker, measure)
			return
		}
		at := 0
		for j, r := range text {
			end := j + len(string(r))
			if at > 0 && measure(strings.TrimRight(text[:end], " ")) > width {
				break
			}
			at = min(end, len(text))
		}
		if sep := strings.LastIndexAny(text[:at], " -_"); sep > 0 {
			at = sep + 1
		}
		lines[i], text = strings.TrimRight(text[:at], " "), strings.TrimLeft(text[at:], " ")
	}
}

func (a *App) wardrobeFolderIndex(id string) int {
	for i, f := range a.ward.folders {
		if f.ID == id {
			return i
		}
	}
	return -1
}

// wardrobeFolderName is a folder id's name, "Unfiled" for none.
func (a *App) wardrobeFolderName(id string) string {
	if i := a.wardrobeFolderIndex(id); i >= 0 {
		return a.ward.folders[i].Name
	}
	return "Unfiled"
}

// wardrobeSelected is the selected item in the shown list.
func (a *App) wardrobeSelected() (wardrobe.Item, bool) {
	for _, it := range a.ward.flat {
		if it.Char == a.ward.sel {
			return it, true
		}
	}
	return wardrobe.Item{}, false
}

// wardrobeMine reports whether it is the character we hold on the server.
func (a *App) wardrobeMine(it wardrobe.Item) bool {
	return it.Slot >= 0 && a.activeState().sess != nil && it.Slot == a.activeState().sess.MyCharID
}

// wardrobeTaken reports whether somebody else is using it.
func (a *App) wardrobeTaken(it wardrobe.Item) bool {
	return it.Slot >= 0 && a.activeState().sess != nil && a.activeState().sess.Chars[it.Slot].Taken && !a.wardrobeMine(it)
}

// wardrobeFree reports whether the server would give us it.
func (a *App) wardrobeFree(it wardrobe.Item) bool {
	return it.Slot >= 0 && a.activeState().sess != nil && !a.activeState().sess.Chars[it.Slot].Taken && !a.wardrobeMine(it)
}

// wardrobeTake asks the server for a character slot.
func (a *App) wardrobeTake(slot int) {
	a.markWardrobeWorn(a.activeState().sess.Chars[slot].Name)
	a.closeWardrobe()
	a.pickCharacter(slot) // CC → PV → enterCourtroom, which clears any worn iniswap
}

// wardrobeWear wears char as an iniswap without taking its slot, and reports whether it did. With no character yet it
// takes the first free slot and wears char once the server confirms it (applyWardrobeWear).
func (a *App) wardrobeWear(char string) bool {
	if a.activeState().room == nil {
		slot := a.wardrobeFreeSlot()
		if slot < 0 {
			a.wardWarn("Every character is taken, so there's none to wear " + char + " over")
			return false
		}
		a.markWardrobeWorn(char)
		a.closeWardrobe()
		a.ward.wearAfter, a.ward.wearSlot = char, slot
		a.pickCharacter(slot)
		return true
	}
	a.markWardrobeWorn(char)
	a.closeWardrobe()
	a.setIniswap(char)
	if a.Screen() == ScreenCharSelect {
		a.navigation.Go(ScreenCourtroom)
	}
	return true
}

// takeOffIniswap goes back to the character we hold, if any.
func (a *App) takeOffIniswap() {
	a.setIniswap("")
	if own := a.myCharName(); own != "" {
		a.wardWarn("Back to " + own)
	}
}

// wardrobeFreeSlot is the first character nobody is using, or -1.
func (a *App) wardrobeFreeSlot() int {
	if a.activeState().sess == nil {
		return -1
	}
	for i := range a.activeState().sess.Chars {
		if !a.activeState().sess.Chars[i].Taken {
			return i
		}
	}
	return -1
}

// applyWardrobeWear wears the iniswap wardrobeWear queued, once the server gave us the slot it asked for; any other
// entry drops it.
func (a *App) applyWardrobeWear() {
	w := &a.ward
	if w.wearAfter == "" {
		return
	}
	if a.activeState().sess.MyCharID == w.wearSlot {
		a.setIniswap(w.wearAfter)
	}
	w.wearAfter = ""
}

// wardrobeUse is double-click and Enter: switch when the character is free, go back to our own from an iniswap, else
// wear it, saying why.
func (a *App) wardrobeUse(it wardrobe.Item) {
	switch {
	case a.wardrobeFree(it):
		a.wardrobeTake(it.Slot)
		a.wardWarn("Switched to " + it.Char)
	case a.wardrobeMine(it):
		if a.wornIniswap() != "" {
			a.closeWardrobe()
			a.takeOffIniswap()
		}
	default:
		why := " isn't a character on this server"
		if a.wardrobeTaken(it) {
			why = " is taken"
		}
		if a.wardrobeWear(it.Char) {
			a.wardWarn(it.Char + why + ", so it's worn as an iniswap")
		}
	}
}

func (a *App) markWardrobeWorn(char string) {
	if a.ward.store != nil {
		a.ward.store.MarkWorn(char, time.Now())
	}
}

// wardrobeFolderChoices are the Add window's targets: Unfiled, then the folders in order.
func (a *App) wardrobeFolderChoices() []string {
	out := make([]string, 0, len(a.ward.folders)+1)
	out = append(out, "Unfiled")
	for _, f := range a.ward.folders {
		out = append(out, f.Name)
	}
	return out
}

// wardrobeChoiceFolder maps a folder-choice index back to a folder id.
func (a *App) wardrobeChoiceFolder(i int) string {
	if i <= 0 || i > len(a.ward.folders) {
		return wardrobe.Unfiled
	}
	return a.ward.folders[i-1].ID
}

// wardrobeDragID names the capture for the card or folder currently being dragged.
func (a *App) wardrobeDragID() uikit.WidgetID {
	return uikit.ID("App.wardrobeDrag").At(a.ward.dragKind).With(a.ward.dragID)
}

// startWardrobeDrag arms a press on a card or folder; it becomes a drag past wardrobeDragThreshold.
func (a *App) startWardrobeDrag(kind int, id string) {
	c := a.ctx
	w := &a.ward
	w.dragKind, w.dragID, w.dragging = kind, id, false
	dragID := a.wardrobeDragID()
	c.Input.Capture(dragID)
	mx, my, _, _, _ := c.Input.Drag(dragID)
	w.pressX, w.pressY = mx, my
}

// updateWardrobeDrag runs once per frame before drawing: it promotes a press to a drag and clears last frame's target.
func (a *App) updateWardrobeDrag() {
	c := a.ctx
	w := &a.ward
	w.dropKind, w.dropID, w.dropOver = wardDragNone, "", false
	if w.dragKind == wardDragNone {
		return
	}
	_, _, dx, dy, ok := c.Input.Drag(a.wardrobeDragID())
	if !w.dragging && c.Input.MouseDown() && ok {
		if dx*dx+dy*dy > wardrobeDragThreshold*wardrobeDragThreshold {
			w.dragging = true
		}
	}
}

// offerWardrobeDrop marks r as where the dragged thing would land this frame, when the pointer is over it.
func (a *App) offerWardrobeDrop(r sdl.Rect, kind int, id string) bool {
	w := &a.ward
	if !w.dragging || !a.ctx.Input.Hovering(r) {
		return false
	}
	w.dropKind, w.dropID, w.dropOver = kind, id, true
	return true
}

// finishWardrobeDrag runs after drawing: on release it applies the drop the frame found, and a release without a
// drag leaves the click to the widgets that already saw it.
func (a *App) finishWardrobeDrag() {
	c := a.ctx
	w := &a.ward
	if w.dragKind == wardDragNone || c.Input.MouseDown() {
		return
	}
	if w.dragging && w.dropOver && w.store != nil {
		switch {
		case w.dragKind == wardDragChar && w.dropKind == wardDragChar:
			w.store.Move(w.dragID, w.dropID)
		case w.dragKind == wardDragChar && w.dropKind == wardDragFolder:
			a.dropWardrobeOnFolder(w.dragID, w.dropID)
		case w.dragKind == wardDragFolder && w.dropKind == wardDragFolder:
			w.store.MoveFolder(w.dragID, w.dropID)
		}
	}
	w.dragKind, w.dragID, w.dragging = wardDragNone, "", false
}

// dropWardrobeOnFolder files a dragged character onto a drawer row: from a server list, All favourites or Unfiled it
// adds that folder (Unfiled clears them all); from inside a folder it moves out of that folder into the target.
func (a *App) dropWardrobeOnFolder(char, target string) {
	w := &a.ward
	switch {
	case w.source != wardrobe.SourceUser || w.folder == wardrobe.AllFolders || w.folder == wardrobe.Unfiled:
		w.store.Add([]string{char}, target) // a server character may not be saved yet
		if target == wardrobe.Unfiled {
			w.store.ClearFolders(char)
		} else {
			w.store.AddToFolder(char, target)
		}
	default:
		w.store.MoveToFolder(char, w.folder, target)
	}
}

// wardrobeImagePage is folder image name's texture, loading it off-thread on first use.
func (a *App) wardrobeImagePage(name string) (*render.TexturePage, bool) {
	w := &a.ward
	if name == "" || a.d.Store == nil {
		return nil, false
	}
	key := wardrobeImageKeyPrefix + name
	if page, ok := a.d.Store.Get(key); ok && len(page.Frames) > 0 {
		return page, true
	}
	if w.images == nil {
		w.images = map[string]int{}
	}
	switch w.images[name] {
	case wardImageLoading, wardImageFailed:
		return nil, false
	}
	if len(w.images) >= len(w.folders)+1 {
		clear(w.images) // bounded by the folder count; an evicted image simply loads again
	}
	if w.imageRes == nil {
		w.imageRes = map[string]*uikit.AsyncResult[wardrobeImageLoad]{}
	}
	if _, loading := w.imageRes[name]; loading || len(w.imageRes) >= len(w.folders)+1 {
		return nil, false
	}
	w.images[name] = wardImageLoading
	result := uikit.NewAsyncResult[wardrobeImageLoad](a.asyncWake)
	w.imageRes[name] = result
	result.Start("wardrobe folder image", func(context.Context) (wardrobeImageLoad, error) {
		res := wardrobeImageLoad{name: name}
		dir, err := config.WardrobeImageDir()
		if err == nil {
			var b []byte
			if b, err = os.ReadFile(filepath.Join(dir, name)); err == nil {
				res.dec, err = assets.DecodeImage(b, false)
			}
		}
		res.err = err
		return res, nil
	})
	return nil, false
}

func (a *App) landWardrobeImage(res wardrobeImageLoad) {
	w := &a.ward
	if w.images == nil {
		w.images = map[string]int{}
	}
	if res.err != nil || res.dec == nil || a.d.Store == nil {
		w.images[res.name] = wardImageFailed
		return
	}
	if err := a.d.Store.UploadSmall(wardrobeImageKeyPrefix+res.name, res.dec); err != nil {
		w.images[res.name] = wardImageFailed
		return
	}
	w.images[res.name] = wardImageLoaded
}

// isWardrobeImageFile reports a file name the folder images accept.
func isWardrobeImageFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".webp", ".gif":
		return true
	}
	return false
}

// importWardrobeImage copies an image into the Wardrobe's image folder off-thread, so the folder keeps its icon when
// the original moves; pollWardrobe then sets it on the folder.
func (a *App) importWardrobeImage(folder, path string) {
	if !isWardrobeImageFile(path) {
		a.wardWarn("Folder images must be PNG, WebP or GIF files")
		return
	}
	if a.ward.importRes.Busy() {
		a.wardWarn("A folder image import is already running.")
		return
	}
	a.ward.importRes.Start("wardrobe image import", func(context.Context) (wardrobeImageImport, error) {
		res := wardrobeImageImport{folder: folder}
		res.err = func() error {
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if info.Size() > wardrobeImageMaxBytes {
				return fmt.Errorf("the file is over %d MB", wardrobeImageMaxMB)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if _, err := assets.DecodeImage(b, false); err != nil {
				return err
			}
			dir, err := config.WardrobeImageDir()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, wardrobeImageDirPerm); err != nil {
				return err
			}
			res.name = folder + "-" + strconv.FormatInt(time.Now().UnixNano(), 36) + strings.ToLower(filepath.Ext(path))
			return os.WriteFile(filepath.Join(dir, res.name), b, wardrobeImageFilePerm)
		}()
		return res, nil
	})
}

// browseWardrobeImage opens the file dialog for folder id's image.
func (a *App) browseWardrobeImage(folder string) {
	w := &a.ward
	if w.pickFor != "" {
		a.wardWarn("The file picker is already open, possibly behind this window.")
		return
	}
	w.pickFor = folder
	a.d.Desktop.PickFiles(sdl.DialogOptions{
		Window:  a.ctx.Window.Handle(),
		Title:   "Pick a folder image",
		Filters: wardrobeImageFilters,
	}, func(paths []string, err error) {
		pick := dialogPick{paths: paths, err: err}
		w.pickRes.Start("wardrobe image pick", func(context.Context) (dialogPick, error) { return pick, nil })
	})
}

var wardrobeImageFilters = []sdl.DialogFilter{{Name: "Images", Pattern: "png;webp;gif"}}

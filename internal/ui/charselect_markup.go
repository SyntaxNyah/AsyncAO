package ui

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ui/wardrobe"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const (
	charSelectScrollID    = "charselect-scroll"
	charSelectPickAction  = "charselect.pick"
	charSelectSaveAction  = "charselect.save"
	charSelectInitials    = 2
	charSelectImageAskCap = 1024
)

const (
	charRosterID uikit.Field = iota
	charRosterName
	charRosterChar
	charRosterIcon
	charRosterInitials
	charRosterTaken
	charRosterSelected
	charRosterMine
	charRosterWorn
	charRosterIniswap
	charRosterSaved
	charRosterSaveLabel
	charRosterHeading
	charRosterHeadingRow
	charRosterItemRow
	charRosterNickname
	charRosterTooltip
	charRosterFolder
	charRosterLastWorn
	charRosterDropping
	charRosterFieldCount
)

func charRosterFieldNames() [charRosterFieldCount]string {
	return [charRosterFieldCount]string{
		"id", "name", "char", "icon", "initials", "taken", "selected", "mine", "worn", "iniswap",
		"saved", "save_label", "heading", "heading_row", "item_row", "has_nickname", "tooltip", "folder", "last_worn", "dropping",
	}
}

type wardrobeMarkupRow struct {
	item       wardrobe.Item
	id         int
	icon       string
	initials   string
	heading    string
	tooltip    string
	folder     string
	lastWorn   string
	wornSecond int64
	headingRow bool
}

func (r *wardrobeMarkupRow) wornLabel(now int64) string {
	if r.wornSecond != now {
		r.lastWorn = wardrobeWornLabel(r.item.LastWorn, now)
		r.wornSecond = now
	}
	return r.lastWorn
}

type wardrobeRoster struct {
	app *App
}

func (r *wardrobeRoster) Len() int {
	if r == nil || r.app == nil {
		return 0
	}
	return len(r.app.ward.markupRows)
}

func (r *wardrobeRoster) Version() uint64 {
	if r == nil || r.app == nil {
		return 0
	}
	return r.app.ward.viewVersion
}

func (r *wardrobeRoster) Value(row int, field uikit.Field) uikit.Value {
	if r == nil || r.app == nil || row < 0 || row >= len(r.app.ward.markupRows) {
		return uikit.Value{}
	}
	a := r.app
	w := &a.ward
	entry := &w.markupRows[row]
	it := entry.item
	switch field {
	case charRosterID:
		return uikit.Int(int64(entry.id))
	case charRosterName:
		return uikit.String(it.Name)
	case charRosterChar:
		return uikit.String(it.Char)
	case charRosterIcon:
		return uikit.Asset(entry.icon, assets.AssetTypeCharIcon) // AssetType: CharIcon
	case charRosterInitials:
		return uikit.String(entry.initials)
	case charRosterTaken:
		return uikit.Bool(a.wardrobeTaken(it))
	case charRosterSelected:
		return uikit.Bool(it.Char != "" && w.sel == it.Char)
	case charRosterMine:
		return uikit.Bool(a.wardrobeMine(it))
	case charRosterWorn:
		return uikit.Bool(w.worn != "" && strings.EqualFold(it.Char, w.worn))
	case charRosterIniswap:
		return uikit.Bool(it.Iniswap)
	case charRosterSaved:
		return uikit.Bool(it.Saved)
	case charRosterSaveLabel:
		if it.Saved {
			return uikit.String("★")
		}
		return uikit.String("☆")
	case charRosterHeading:
		return uikit.String(entry.heading)
	case charRosterHeadingRow:
		return uikit.Bool(entry.headingRow)
	case charRosterItemRow:
		return uikit.Bool(!entry.headingRow)
	case charRosterNickname:
		return uikit.Bool(it.HasNickname)
	case charRosterTooltip:
		return uikit.String(entry.tooltip)
	case charRosterFolder:
		return uikit.String(entry.folder)
	case charRosterLastWorn:
		return uikit.String(entry.wornLabel(a.wallNow().Unix()))
	case charRosterDropping:
		return uikit.Bool(w.dropOver && w.dropKind == wardDragChar && w.dropID == it.Char)
	default:
		return uikit.Value{}
	}
}

func (a *App) rebuildWardrobeMarkupRows() {
	w := &a.ward
	w.markupRows = w.markupRows[:0]
	now := a.wallNow().Unix()
	for groupIndex, group := range w.groups {
		if group.Titled {
			w.markupRows = append(w.markupRows, wardrobeMarkupRow{id: -1, heading: w.groupHeads[groupIndex], headingRow: true, wornSecond: now})
		}
		for _, it := range group.Items {
			initials := []rune(it.Char)
			if len(initials) > charSelectInitials {
				initials = initials[:charSelectInitials]
			}
			entry := wardrobeMarkupRow{
				item: it, id: len(w.markupRows), icon: a.activeState().urls.CharIcon(it.Char), initials: string(initials),
				folder: w.folderLabels[it.Char], wornSecond: now,
			}
			if w.source == wardrobe.SourceUser {
				entry.lastWorn = wardrobeWornLabel(it.LastWorn, now)
			}
			entry.tooltip = it.Char
			switch {
			case it.Iniswap:
				entry.tooltip += " — iniswap: worn without taking a server slot"
			case a.wardrobeTaken(it):
				entry.tooltip += " — taken: double-click wears it as an iniswap"
			}
			if a.wardrobeReorderable() {
				entry.tooltip += " · drag to reorder or onto a folder"
			} else if w.store != nil {
				entry.tooltip += " · drag onto a folder to file it"
			}
			w.markupRows = append(w.markupRows, entry)
		}
	}
	w.viewVersion++
}

type charSelectImages struct {
	app  *App
	base *uikit.TextureImages
	last map[string]time.Time
}

var _ uikit.ImageSource = (*charSelectImages)(nil)

func (s *charSelectImages) Page(image uikit.PaintImage) *render.TexturePage {
	if s == nil || s.app == nil {
		return nil
	}
	if s.app.d.Store != nil && image.Key != "" {
		if page, ok := s.app.d.Store.Get(image.Key); ok && len(page.Frames) > 0 {
			return page
		}
	}
	if s.base == nil || !image.Bound || image.Key == "" {
		if s.base != nil {
			return s.base.Page(image)
		}
		return nil
	}
	assetType := assets.AssetType(image.Type)
	if assets.IsMissing(s.app.d.Media, image.Key, assetType) || s.app.iconAskBudget <= 0 {
		return nil
	}
	now := time.Now()
	if last, ok := s.last[image.Key]; ok && now.Sub(last) < charIconRetryInterval {
		return nil
	}
	if len(s.last) >= charSelectImageAskCap {
		clear(s.last)
	}
	s.last[image.Key] = now
	s.app.iconAskBudget--
	key := assets.ChainKey(image.Key, assetType)
	if image.Exact {
		key = assets.ExactKey(image.Key, assetType)
	}
	s.app.d.Media.Get(key, media.Later, 0) // AssetType: from PaintImage
	return nil
}

type charSelectMarkup struct {
	app          *App
	roster       wardrobeRoster
	bindings     *uikit.Bindings
	template     *uikit.ScreenTemplate
	screen       *uikit.ScreenInstance
	painter      *uikit.Painter
	images       *charSelectImages
	measurer     layout.TextMeasurer
	ready        bool
	rect         sdl.Rect
	scroll       int32
	scrollSet    bool
	iconPx       int
	iconSize     string
	padPx        int
	cardPad      string
	cardPx       int
	cardHeight   string
	rowPx        int
	rowHeight    string
	minCardPx    int
	minCardWidth string
	gapPx        int
	rosterGap    string
	listView     bool
	grouped      bool
	nameAbove    bool
	hasSelection bool
	hideTaken    bool
	canSave      bool
}

func (f *charSelectMarkup) init(a *App) {
	f.app = a
	f.roster.app = a
	baseImages := a.d.ThemeImages
	if baseImages == nil {
		baseImages = uikit.NewTextureImages(a.d.Store, a.d.Media)
	}
	f.images = &charSelectImages{app: a, base: baseImages, last: make(map[string]time.Time, charSelectImageAskCap)}
	var fonts uikit.FontSource
	if a.d.Markup != nil {
		fonts = a.d.Markup
		f.measurer = a.d.Markup
	}
	f.painter = uikit.NewPainter(a.ctx, f.images, fonts)
	registry, err := uikit.NewBindings(f.makeBindings())
	if err != nil {
		log.Printf("ui: character select bindings: %v", err)
		return
	}
	f.bindings = registry
	if a.d.Markup.Package() == nil {
		return
	}
	a.d.Markup.CompileScreen("charselect", registry, f.compiled)
}

func (f *charSelectMarkup) compiled(template *uikit.ScreenTemplate, problems []theme.Problem) {
	if len(problems) != 0 {
		log.Printf("ui: character select theme: %v", problems)
		return
	}
	if template == nil || f.measurer == nil {
		return
	}
	f.template = template
	f.screen = uikit.NewScreenInstance(template, f.bindings, nil, f.measurer)
	f.ready = false
	f.scrollSet = false
}

func (f *charSelectMarkup) makeBindings() []uikit.Binding {
	w := &f.app.ward
	fields := charRosterFieldNames()
	return []uikit.Binding{
		uikit.List("charselect.characters", &f.roster, fields[:]...),
		uikit.TextValue("charselect.filter", &w.search),
		uikit.BoolValue("charselect.hide_taken", &f.hideTaken),
		uikit.BoolValue("charselect.list_view", &f.listView),
		uikit.BoolValue("charselect.grouped", &f.grouped),
		uikit.BoolValue("charselect.name_above", &f.nameAbove),
		uikit.BoolValue("charselect.has_selection", &f.hasSelection),
		uikit.BoolValue("charselect.can_save", &f.canSave),
		uikit.TextValue("charselect.icon_size", &f.iconSize),
		uikit.TextValue("charselect.padding", &f.cardPad),
		uikit.TextValue("charselect.card_height", &f.cardHeight),
		uikit.TextValue("charselect.row_height", &f.rowHeight),
		uikit.TextValue("charselect.min_card_width", &f.minCardWidth),
		uikit.TextValue("charselect.gap", &f.rosterGap),
		uikit.Action(charSelectPickAction, f.pick, 1),
		uikit.Action(charSelectSaveAction, f.save, 1),
	}
}

func (f *charSelectMarkup) row(args []uikit.Value) *wardrobeMarkupRow {
	if f.app == nil || len(args) != 1 || args[0].Kind != uikit.ValueInt {
		return nil
	}
	index := int(args[0].Int)
	rows := f.app.ward.markupRows
	if index < 0 || index >= len(rows) || rows[index].headingRow || rows[index].id != index {
		return nil
	}
	return &rows[index]
}

func (f *charSelectMarkup) pick(args []uikit.Value) {
	if f.app.ward.dragging {
		return
	}
	entry := f.row(args)
	if entry == nil {
		return
	}
	f.app.wardrobeMarkupClick(entry.item)
}

func (f *charSelectMarkup) save(args []uikit.Value) {
	entry := f.row(args)
	if entry == nil || f.app.ward.store == nil {
		return
	}
	if entry.item.Saved {
		f.app.ward.store.Remove(entry.item.Char)
	} else {
		f.app.ward.store.Add([]string{entry.item.Char}, "")
	}
}

func (a *App) wardrobeMarkupClick(it wardrobe.Item) {
	w := &a.ward
	takes := w.source == wardrobe.SourceCharacters && a.wardrobeFree(it)
	single := a.d.Prefs.Load().WardrobeSingleClick
	if a.ctx.Input.DoubleClicked() && !single && !takes {
		a.ctx.Input.TakeDoubleClick()
		a.wardrobeUse(it)
		return
	}
	if w.sel != it.Char {
		w.sel, w.confirmRemove, w.nickOpen = it.Char, false, false
		a.closeWardrobeMoveLayer()
	}
	if (single || takes) && a.ctx.Input.ClickCount() == 1 {
		a.wardrobeUse(it)
	}
	a.ctx.Input.TakeDoubleClick()
}

func setCharSelectMetric(value *int, text *string, next int) {
	if *value == next && *text != "" {
		return
	}
	*value = next
	*text = strconv.Itoa(next) + "px"
}

func (f *charSelectMarkup) sync() {
	a := f.app
	w := &a.ward
	prefs := a.d.Prefs.Load()
	w.iconPx = int32(prefs.WardrobeIconPx())
	w.padPx = int32(prefs.WardrobePadPx)
	w.nameAbove = prefs.WardrobeNameAbove
	setCharSelectMetric(&f.iconPx, &f.iconSize, int(w.iconPx))
	setCharSelectMetric(&f.padPx, &f.cardPad, int(w.padPx))
	setCharSelectMetric(&f.cardPx, &f.cardHeight, int(a.wardCardH()))
	setCharSelectMetric(&f.rowPx, &f.rowHeight, int(a.wardListRowH()))
	setCharSelectMetric(&f.minCardPx, &f.minCardWidth, int(a.wardMinCardW()))
	setCharSelectMetric(&f.gapPx, &f.rosterGap, prefs.WardrobeGapPx)
	f.listView = w.listView
	f.nameAbove = w.nameAbove
	f.hasSelection = w.sel != ""
	f.hideTaken = !a.activeScreen().charShowTaken
	f.canSave = w.source != wardrobe.SourceUser && w.store != nil
	f.grouped = false
	for _, group := range w.groups {
		if group.Titled {
			f.grouped = true
			break
		}
	}
}

func (f *charSelectMarkup) updateDragPress() {
	a := f.app
	w := &a.ward
	if !a.ctx.Input.Pressed() || w.store == nil || w.dragKind != wardDragNone {
		return
	}
	source, row, _, holder, ok := f.screen.PressedRowRect(charSelectPickAction)
	if !ok || source != &f.roster || row < 0 || row >= len(w.markupRows) {
		return
	}
	entry := &w.markupRows[row]
	if !entry.headingRow {
		a.startWardrobeDrag(wardDragChar, entry.item.Char, holder)
	}
}

func (f *charSelectMarkup) updateDropTarget() {
	a := f.app
	w := &a.ward
	if !w.dragging || w.dragKind != wardDragChar || !a.wardrobeReorderable() {
		return
	}
	source, row, rect, ok := f.screen.PointerRowRect(a.ctx)
	if !ok || source != &f.roster || row < 0 || row >= len(w.markupRows) {
		return
	}
	entry := &w.markupRows[row]
	if !entry.headingRow && entry.item.Char != w.dragID {
		a.offerWardrobeDrop(rect, wardDragChar, entry.item.Char)
	}
}

func (f *charSelectMarkup) draw(r sdl.Rect) bool {
	if f == nil || f.screen == nil {
		return false
	}
	f.sync()
	w := &f.app.ward
	f.updateDragPress()
	f.updateDropTarget()
	if !f.scrollSet || f.scroll != w.scroll {
		f.screen.SetScroll(charSelectScrollID, layout.Point{Y: float32(w.scroll)})
		f.scroll = w.scroll
		f.scrollSet = true
	}
	f.rect = r
	viewport := layout.Rect{X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)}
	f.screen.BeginFrame(f.app.ctx, viewport, f.app.animationNow())
	if offset, ok := f.screen.ScrollForID(charSelectScrollID); ok {
		f.scroll = int32(offset.Y)
		w.scroll = f.scroll
	}
	f.ready = true
	f.screen.Paint(f.painter)
	f.hover()
	if f.screen.Preparing(f.app.ctx) {
		f.app.NoteAnimating()
	}
	return true
}

func (a *App) charMarkupInputActive() bool {
	if a.charMarkup.screen == nil || !a.charMarkup.ready || a.wardrobeInnerOpen() {
		return false
	}
	if a.ctx.Layers.IsOpen(wardrobeLayerID) {
		return true
	}
	return a.Screen() == ScreenCharSelect && a.charSelectIsWardrobe()
}

func (f *charSelectMarkup) hover() {
	source, row, rect, ok := f.screen.HoveredRowRect()
	if !ok || source != &f.roster || row < 0 || row >= len(f.app.ward.markupRows) {
		return
	}
	entry := &f.app.ward.markupRows[row]
	if entry.headingRow {
		return
	}
	a := f.app
	a.warmCharINI(entry.item.Char)
	id := uikit.ID("App.charSelectMarkup/preview").With(entry.item.Char)
	if a.ctx.Tips.HoverPreview(id, rect) && !a.ward.dragging {
		a.ensurePreviewEmotes(entry.item.Char)
		a.beginHoverPreview()
		a.setCharPortraitPreview(entry.item.Char)
	}
}

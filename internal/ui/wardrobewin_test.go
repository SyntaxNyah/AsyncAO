package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ui/wardrobe"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// wardrobeTestApp is a headless App with an empty Wardrobe store in a temp folder.
func wardrobeTestApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	a.ward.store = config.OpenWardrobe(filepath.Join(t.TempDir(), config.WardrobeFileName), nil)
	t.Cleanup(func() { _ = a.ward.store.Close() })
	a.ward.folder = wardrobe.AllFolders
	return a
}

func wardrobeFoldersOf(t *testing.T, a *App, char string) []string {
	t.Helper()
	entries, _ := a.ward.store.Snapshot()
	for _, e := range entries {
		if e.Char == char {
			return e.Folders
		}
	}
	t.Fatalf("%s is not saved", char)
	return nil
}

func TestWardrobeDropAddsFromAllAndMovesInsideAFolder(t *testing.T) {
	a := wardrobeTestApp(t)
	s := a.ward.store
	defense, _ := s.AddFolder("Defense", "", "", "")
	witnesses, _ := s.AddFolder("Witnesses", "", "", "")
	s.Add([]string{"Phoenix"}, defense)

	a.ward.folder = wardrobe.AllFolders
	a.dropWardrobeOnFolder("Phoenix", witnesses)
	if got := wardrobeFoldersOf(t, a, "Phoenix"); !slices.Equal(got, []string{defense, witnesses}) {
		t.Fatalf("a drop from All favourites must add the folder: %v", got)
	}

	a.ward.folder = witnesses
	a.dropWardrobeOnFolder("Phoenix", wardrobe.Unfiled)
	if got := wardrobeFoldersOf(t, a, "Phoenix"); !slices.Equal(got, []string{defense}) {
		t.Fatalf("a drop on Unfiled from inside a folder must only leave that folder: %v", got)
	}

	a.ward.folder = defense
	a.dropWardrobeOnFolder("Phoenix", witnesses)
	if got := wardrobeFoldersOf(t, a, "Phoenix"); !slices.Equal(got, []string{witnesses}) {
		t.Fatalf("a drop from inside a folder must move: %v", got)
	}

	a.ward.folder = wardrobe.AllFolders
	a.dropWardrobeOnFolder("Phoenix", wardrobe.Unfiled)
	if got := wardrobeFoldersOf(t, a, "Phoenix"); len(got) != 0 {
		t.Fatalf("a drop on Unfiled from All favourites must clear every folder: %v", got)
	}
}

func TestWardrobeFinishDragAppliesTheDrop(t *testing.T) {
	a := wardrobeTestApp(t)
	a.ward.store.Add([]string{"A", "B", "C"}, "")
	a.ward.dragKind, a.ward.dragID, a.ward.dragging = wardDragChar, "A", true
	a.ward.dropKind, a.ward.dropID, a.ward.dropOver = wardDragChar, "C", true
	a.finishWardrobeDrag() // the mouse is up in a fresh Ctx
	entries, _ := a.ward.store.Snapshot()
	var order []string
	for _, e := range entries {
		order = append(order, e.Char)
	}
	if !slices.Equal(order, []string{"B", "C", "A"}) {
		t.Fatalf("order after dropping A on C = %v", order)
	}
	if a.ward.dragKind != wardDragNone || a.ward.dragging {
		t.Fatal("the drag must end on release")
	}
}

func TestWardrobeEscClosesOneLayerAtATime(t *testing.T) {
	const narrowW = int32(320)
	a := wardrobeTestApp(t)
	a.ctx = drawnCtx(t, nil)
	a.openWardrobe()
	a.ward.store.Add([]string{"Phoenix"}, wardrobe.Unfiled)
	a.ward.sel = "Phoenix"
	a.setWardrobeSource(wardrobe.SourceUser)
	a.refreshWardrobeView()
	a.openWardrobeMoreLayer()
	a.ward.moreN = 1
	a.ward.moreIDs[0], a.ward.moreLabels[0] = wardActFolders, "Folders"
	a.openWardrobeAddLayer()
	a.ward.lookFor = "f1"
	escape := func() { driveDrawEscape(a.ctx, func() { a.drawWardrobePanel(narrowW, frameHarnessH) }) }
	escape()
	if a.ctx.Layers.IsOpen(wardrobeAddLayerID) || !a.ctx.Layers.IsOpen(wardrobeMoreLayerID) {
		t.Fatal("Escape must close the Add window first, and only it")
	}
	escape()
	if a.ctx.Layers.IsOpen(wardrobeMoreLayerID) || a.ward.lookFor == "" {
		t.Fatal("then the menus, and only them")
	}
	escape()
	if a.ward.lookFor != "" || !a.ctx.Layers.IsOpen(wardrobeLayerID) {
		t.Fatal("then the folder editors, leaving the window open")
	}
	escape()
	if a.ctx.Layers.IsOpen(wardrobeLayerID) {
		t.Fatal("and last the window itself")
	}
}

func TestWardrobeViewCountsEveryFolderACharacterIsIn(t *testing.T) {
	a := wardrobeTestApp(t)
	s := a.ward.store
	defense, _ := s.AddFolder("Defense", "", "", "")
	prosecution, _ := s.AddFolder("Prosecution", "", "", "")
	s.Add([]string{"Godot"}, defense)
	s.AddToFolder("Godot", prosecution)
	s.Add([]string{"Judge"}, "")
	a.refreshWardrobeView()

	counts := map[string]int{}
	for _, row := range a.ward.rows {
		counts[row.folder.Name] = row.count
	}
	want := map[string]int{"All favourites": 2, "Defense": 1, "Prosecution": 1, "Unfiled": 1}
	for name, n := range want {
		if counts[name] != n {
			t.Errorf("%s count = %d, want %d (all rows: %v)", name, counts[name], n, counts)
		}
	}
	if got := a.ward.folderLabels["Godot"]; got != "Defense +1" {
		t.Errorf("List view folder label = %q, want \"Defense +1\"", got)
	}
}

func TestWardrobeHasFollowsTheStore(t *testing.T) {
	a := wardrobeTestApp(t)
	if a.wardrobeHas("phoenix") {
		t.Fatal("empty store")
	}
	a.ward.store.Add([]string{"Phoenix"}, "")
	if !a.wardrobeHas("phoenix") {
		t.Fatal("an add must show on Character Select's star")
	}
	a.ward.store.Remove("Phoenix")
	if a.wardrobeHas("phoenix") {
		t.Fatal("a remove must show too")
	}
}

func TestWardrobeWornLabel(t *testing.T) {
	const now = int64(1_000_000)
	for _, tc := range []struct {
		worn int64
		want string
	}{
		{0, "Never"},
		{now - secondsPerMinute/2, "Just now"},
		{now - 5*secondsPerMinute, "5 min ago"},
		{now - 3*secondsPerHour, "3 h ago"},
		{now - 2*secondsPerDay, "2 d ago"},
		{now - 3*secondsPerWeek, "3 wk ago"},
	} {
		if got := wardrobeWornLabel(tc.worn, now); got != tc.want {
			t.Errorf("worn %d s ago = %q, want %q", now-tc.worn, got, tc.want)
		}
	}
}

func TestListFontNamesAndSuggestions(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Arial.ttf", "arial.otf", "Comic Sans MS.ttf", "Segoe UI.ttc", "readme.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	names := listFontNames([]string{dir, filepath.Join(dir, "missing")})
	if want := []string{"Arial", "Comic Sans MS", "Segoe UI"}; !slices.Equal(names, want) {
		t.Fatalf("font names = %v, want %v (one per name ignoring case, no non-fonts)", names, want)
	}
	fp := fontPicker{names: names, lower: []string{"arial", "comic sans ms", "segoe ui"}}
	n := fp.fontSuggestions("s")
	var got []string
	for i := range n {
		got = append(got, fp.names[fp.match[i]])
	}
	if want := []string{"Segoe UI", "Comic Sans MS"}; !slices.Equal(got, want) {
		t.Fatalf("suggestions for \"s\" = %v, want names starting with it first: %v", got, want)
	}
}

// joinGivingServer gives a the session of a server that hands out every character one asks for.
func joinGivingServer(a *App, chars ...string) {
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		if p.Header == "CC" {
			a.handleSessionEvents(a.activeState().sess.HandlePacket(protocol.Packet{Header: "PV", Fields: []string{"0", "CID", p.Field(1)}}))
		}
		return nil
	}, "hdid")
	a.activeState().sess.HandlePacket(protocol.Packet{Header: "SC", Fields: chars})
	a.activeState().sess.HandlePacket(protocol.Packet{Header: "DONE"})
}

// TestWardrobeIconSize: icons start at 64 px, and the size the player picked is kept.
func TestWardrobeIconSize(t *testing.T) {
	var sn config.Settings
	if got := int32(sn.WardrobeIconPx()); got != iconCell {
		t.Errorf("default icon size %d, want %d", got, iconCell)
	}
	for _, ch := range wardrobeIconChoices {
		sn.WardrobeIconPxVal = ch.px
		if got := sn.WardrobeIconPx(); got != ch.px {
			t.Errorf("picked %s, got %d", ch.label, got)
		}
	}
}

// layoutWithPadding is the card and row sizes the Wardrobe lays out at the given padding.
func layoutWithPadding(a *App, pad int) (cardH, listRowH int32) {
	a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobePadPx = pad })
	a.ward.padPx = int32(a.d.Prefs.Load().WardrobePadPx)
	return a.wardCardH(), a.wardListRowH()
}

// The default padding lays cards out as before, less padding makes cards and rows smaller, and more makes them larger.
func TestWardrobePaddingSizesCardsAndRows(t *testing.T) {
	a := charSelectApp(t)
	a.ward.iconPx = int32(a.d.Prefs.Load().WardrobeIconPx())
	lh := a.wardLineH()

	cardH, rowH := layoutWithPadding(a, config.WardrobePadDefaultPx)
	if want := a.ward.iconPx + 2*wardPanelPad + wardPanelPad/2 + wardNameLines*lh; cardH != want {
		t.Errorf("card height at the default padding is %d, want %d as before", cardH, want)
	}
	if want := a.ward.iconPx + 2*wardPanelPad; rowH != want {
		t.Errorf("row height at the default padding is %d, want %d as before", rowH, want)
	}

	lowCard, lowRow := layoutWithPadding(a, 0)
	highCard, highRow := layoutWithPadding(a, config.WardrobePadMaxPx)
	if !(lowCard < cardH && cardH < highCard) {
		t.Errorf("card heights none/usual/double = %d/%d/%d, want them to grow", lowCard, cardH, highCard)
	}
	if !(lowRow < rowH && rowH < highRow) {
		t.Errorf("row heights none/usual/double = %d/%d/%d, want them to grow", lowRow, rowH, highRow)
	}
	if lowRow < a.ward.iconPx {
		t.Errorf("a row at no padding is %d high, lower than its %d px icon", lowRow, a.ward.iconPx)
	}
	if lowCard < a.ward.iconPx+wardNameLines*lh {
		t.Errorf("a card at no padding is %d high, too low for its icon and %d lines of text", lowCard, wardNameLines)
	}
}

// At every padding, the icon and the name of a card sit inside the card and do not overlap, with the name below the
// icon or above it.
func TestWardrobeCardKeepsIconAndNameApart(t *testing.T) {
	a := charSelectApp(t)
	a.ward.iconPx = int32(a.d.Prefs.Load().WardrobeIconPx())
	lh := a.wardLineH()
	const cardY = 100
	for _, nameAbove := range []bool{false, true} {
		for _, pad := range []int{0, 1, config.WardrobePadDefaultPx, config.WardrobePadMaxPx} {
			cardH, _ := layoutWithPadding(a, pad)
			p := int32(pad)
			iconY := wardGridIconY(cardY, cardH, a.ward.iconPx, p, nameAbove)
			textY := wardGridTextY(iconY, a.ward.iconPx, p, lh, nameAbove, true)
			textH := lh + (lh - wardRowGap) // the second line is drawn wardRowGap closer than a full line
			iconEnd, textEnd := iconY+a.ward.iconPx, textY+textH
			if iconY < cardY || iconEnd > cardY+cardH || textY < cardY || textEnd > cardY+cardH {
				t.Errorf("name above %v, padding %d: icon %d to %d and name %d to %d do not fit the card %d to %d",
					nameAbove, pad, iconY, iconEnd, textY, textEnd, cardY, cardY+cardH)
			}
			overlap := textY < iconEnd && iconY < textEnd
			if overlap {
				t.Errorf("name above %v, padding %d: the name %d to %d covers the icon %d to %d", nameAbove, pad, textY, textEnd, iconY, iconEnd)
			}
		}
	}
}

// At the usual padding the name and icon are where they were before the padding could be changed.
func TestWardrobeCardKeepsItsUsualLayout(t *testing.T) {
	const cardY, cardH, iconPx, lineH = 100, 120, 64, 18
	if got, want := wardGridIconY(cardY, cardH, iconPx, wardPanelPad, false), int32(cardY+wardPanelPad+wardOutline); got != want {
		t.Errorf("icon top with the name below is %d, want %d", got, want)
	}
	if got, want := wardGridIconY(cardY, cardH, iconPx, wardPanelPad, true), int32(cardY+cardH-wardPanelPad-wardOutline-iconPx); got != want {
		t.Errorf("icon top with the name above is %d, want %d", got, want)
	}
	const iconY = 150
	if got, want := wardGridTextY(iconY, iconPx, wardPanelPad, lineH, false, true), int32(iconY+iconPx+wardPanelPad-wardRowGap); got != want {
		t.Errorf("name top below the icon is %d, want %d", got, want)
	}
	if got, want := wardGridTextY(iconY, iconPx, wardPanelPad, lineH, true, false), int32(iconY-wardPanelPad+wardRowGap-lineH); got != want {
		t.Errorf("one-line name top above the icon is %d, want %d", got, want)
	}
	if got, want := wardGridTextY(iconY, iconPx, wardPanelPad, lineH, true, true), int32(iconY-wardPanelPad+wardRowGap-lineH-(lineH-wardRowGap)); got != want {
		t.Errorf("two-line name top above the icon is %d, want %d", got, want)
	}
}

// The Wardrobe draws in both views at every padding the setting allows, and lays out with the padding that was chosen.
func TestWardrobeDrawsWithEveryPadding(t *testing.T) {
	const w, h = 1280, 720
	a := charSelectApp(t)
	for _, listView := range []bool{false, true} {
		a.ward.listView = listView
		for _, pad := range []int{0, config.WardrobePadDefaultPx, config.WardrobePadMaxPx} {
			a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobePadPx = pad })
			a.drawWardrobePanel(w, h)
			if got := a.ward.padPx; got != int32(pad) {
				t.Errorf("list view %v: the Wardrobe lays out with padding %d, want the chosen %d", listView, got, pad)
			}
		}
	}
}

func TestWardrobeWearWithNoCharacterTakesAFreeSlotFirst(t *testing.T) {
	const freeSlot = 1
	a := emotePreviewFollowTestApp(t) // entering the courtroom fetches the char.ini, so it needs a real Manager
	a.draftRef().Iniswap = ""
	joinGivingServer(a, "Phoenix", "Maya")
	a.d.Viewport = render.NewViewport(nil, false)
	const charINILoads = 2 // entering and then wearing each load a char.ini, and nothing polls them here
	a.charINIres = make(chan charINIFetch, charINILoads)
	a.activeState().sess.Chars[0].Taken = true
	a.activeState().room, a.screen = nil, ScreenCharSelect
	if !a.wardrobeWear("Godot") {
		t.Fatal("a free slot exists, so wearing must go ahead")
	}
	if a.activeState().sess.MyCharID != freeSlot || a.activeCharName() != "Godot" {
		t.Fatalf("slot %d wearing %q, want slot %d wearing Godot", a.activeState().sess.MyCharID, a.activeCharName(), freeSlot)
	}
}

func TestWardrobeWearWithEveryCharacterTakenWearsNothing(t *testing.T) {
	a := wardrobeTestApp(t)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.Chars[0].Taken = true
	a.activeState().room, a.screen = nil, ScreenCharSelect
	if a.wardrobeWear("Godot") || a.ward.wearAfter != "" || a.toast.Line(time.Now()) == "" {
		t.Fatalf("no free slot: wore anyway or said nothing (queued %q, warning %q)", a.ward.wearAfter, a.toast.Line(time.Now()))
	}
}

// wardrobeClickTestApp is an offline App whose pointer rests on a Wardrobe card; slot 1 (Maya) is free.
func wardrobeClickTestApp(t *testing.T, single bool) (*App, sdl.Rect) {
	t.Helper()
	const charINILoads = 2
	a := emotePreviewFollowTestApp(t) // switching enters the courtroom, which fetches the char.ini
	a.draftRef().Iniswap = ""
	joinGivingServer(a, "Phoenix", "Maya")
	a.d.Viewport = render.NewViewport(nil, false)
	a.charINIres = make(chan charINIFetch, charINILoads)
	a.activeState().room, a.screen = nil, ScreenCharSelect
	a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobeSingleClick = single })
	const side = 100
	card := sdl.Rect{W: side, H: side}
	pointAt(a.ctx, side/2, side/2)
	pressAt(a.ctx, side/2, side/2)
	return a, card
}

// click releases the button on the card as the streak's nth same-spot click.
func wardrobeClickOn(a *App, card sdl.Rect, nth int) {
	x, y := card.X+card.W/2, card.Y+card.H/2
	clickAt(a.ctx, x, y)
	for range nth - 1 { // the same spot again at once: the next click of the streak
		pressAt(a.ctx, x, y)
		releaseAt(a.ctx, x, y)
	}
	a.wardrobeItemInput(wardrobe.Item{Char: "Maya", Slot: 1}, card)
	a.ctx.Input.TakeClick()
	a.ctx.Input.TakeDoubleClick()
}

func TestWardrobeSingleClickWearsOnce(t *testing.T) {
	const maya = 1
	a, card := wardrobeClickTestApp(t, true)
	wardrobeClickOn(a, card, 1)
	if a.activeState().sess.MyCharID != maya {
		t.Fatalf("one click left slot %d, want Maya's slot %d", a.activeState().sess.MyCharID, maya)
	}
	wardrobeClickOn(a, card, 2) // the second click of a double-click
	if a.draftRef().Iniswap != "" {
		t.Fatalf("a double-click wore Maya again as an iniswap (%q)", a.draftRef().Iniswap)
	}
}

func TestWardrobeClickOnlySelectsByDefault(t *testing.T) {
	a, card := wardrobeClickTestApp(t, false)
	before := a.activeState().sess.MyCharID
	wardrobeClickOn(a, card, 1)
	if a.activeState().sess.MyCharID != before || a.ward.sel != "Maya" {
		t.Fatalf("a click switched to slot %d or didn't select (sel %q)", a.activeState().sess.MyCharID, a.ward.sel)
	}
}

// TestWardrobeCornersFollowSharp: under the Sharp chrome shape the Wardrobe's panels and controls are square; other
// shapes keep its rounded corners.
func TestWardrobeCornersFollowSharp(t *testing.T) {
	a := wardrobeTestApp(t)
	for _, shape := range []string{uikit.ShapeSharp, uikit.ShapeRounded, uikit.ShapePillKey} {
		a.d.Prefs.SetChromeShape(shape)
		a.refreshShapeMasks()
		want := wardRadRow
		if shape == uikit.ShapeSharp {
			want = 0
		}
		if got := a.wardRad(wardRadRow); got != want {
			t.Errorf("shape %q: row radius %d, want %d", shape, got, want)
		}
	}
}

// iniswapWearingApp is a courtroom App holding Phoenix and wearing Godot.
func iniswapWearingApp(t *testing.T) *App {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 0
	const charINILoads = 2 // wearing and taking off each load a char.ini, and nothing polls them here
	a.charINIres = make(chan charINIFetch, charINILoads)
	a.ward.store = config.OpenWardrobe(filepath.Join(t.TempDir(), config.WardrobeFileName), nil)
	t.Cleanup(func() { _ = a.ward.store.Close() })
	a.setIniswap("Godot")
	return a
}

func TestCourtWardrobeButtonTakesTheIniswapOff(t *testing.T) {
	a := iniswapWearingApp(t)
	r := sdl.Rect{X: 100, Y: 100, W: 90, H: btnH}
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	clickAt(a.ctx, r.X+r.W-1, r.Y+r.H/2)
	a.courtWardrobeButton(uikit.ID("TestCourtWardrobeButtonTakesTheIniswapOff/courtWardrobeButton"), r)
	if a.activeCharName() != "Phoenix" || a.ctx.Layers.IsOpen(wardrobeLayerID) {
		t.Fatalf("the X left %q worn, Wardrobe open %v; want Phoenix and closed", a.activeCharName(), a.ctx.Layers.IsOpen(wardrobeLayerID))
	}
	// Nothing worn now: a new click on the same spot is the Wardrobe button, not a second action from the first click.
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	clickAt(a.ctx, r.X+r.W/2, r.Y+r.H/2)
	a.courtWardrobeButton(uikit.ID("TestCourtWardrobeButtonTakesTheIniswapOff/courtWardrobeButton"), r)
	if !a.ctx.Layers.IsOpen(wardrobeLayerID) {
		t.Error("with nothing worn the whole button must open the Wardrobe")
	}
}

func TestWardrobeBarOffersTakeOffOnlyForTheWornCharacter(t *testing.T) {
	a := iniswapWearingApp(t)
	offers := func(char string) bool {
		var buf [wardActCount]wardBarAction
		return slices.ContainsFunc(a.wardrobeBarActions(wardrobe.Item{Char: char, Slot: -1}, &buf), func(act wardBarAction) bool { return act.id == wardActTakeOff })
	}
	if !offers("godot") || offers("Maya") {
		t.Errorf("take off offered for the worn one %v and for another %v, want true and false", offers("godot"), offers("Maya"))
	}
	a.doWardrobeAction(wardActTakeOff, wardrobe.Item{Char: "Godot", Slot: -1})
	if a.wornIniswap() != "" || offers("Godot") {
		t.Errorf("still wearing %q after taking it off", a.wornIniswap())
	}
}

func TestTakingOffWithNoCharacterClearsTheEmotes(t *testing.T) {
	a := iniswapWearingApp(t)
	a.activeState().sess.MyCharID = -1 // spectating
	a.activeScreen().emotes = []courtroom.Emote{{Anim: "normal"}}
	a.takeOffIniswap()
	if a.activeCharName() != "" || len(a.activeScreen().emotes) != 0 {
		t.Errorf("a spectator kept %q with %d emotes", a.activeCharName(), len(a.activeScreen().emotes))
	}
}

// charSelectApp is a headless App on the character select screen of a server with Phoenix (free), Maya (taken) and
// Godot (free). Its Wardrobe file hasn't loaded.
func charSelectApp(t *testing.T) *App {
	t.Helper()
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	const charINILoads = 4 // each pick loads a char.ini, and nothing polls them here
	a.charINIres = make(chan charINIFetch, charINILoads)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.ThemeLayoutOn = false })
	joinGivingServer(a, "Phoenix", "Maya", "Godot")
	a.activeState().sess.Chars[1].Taken = true
	a.activeState().room, a.draftRef().Iniswap, a.activeScreen().charShowTaken, a.screen = nil, "", true, ScreenCharSelect
	a.resetWardrobeForSession()
	a.refreshWardrobeView()
	return a
}

func shownChars(a *App) []string {
	a.refreshWardrobeView()
	out := []string{}
	for _, it := range a.ward.flat {
		out = append(out, it.Char)
	}
	return out
}

func openTestWardrobe(t *testing.T, a *App) {
	t.Helper()
	a.ward.store = config.OpenWardrobe(filepath.Join(t.TempDir(), config.WardrobeFileName), nil)
	t.Cleanup(func() { _ = a.ward.store.Close() })
}

func TestCharactersCanBePickedBeforeTheWardrobeFileLoads(t *testing.T) {
	const godot = 2
	a := charSelectApp(t)
	if got := shownChars(a); !slices.Equal(got, []string{"Phoenix", "Maya", "Godot"}) {
		t.Fatalf("the character select lists %v, want the server's characters in order", got)
	}
	const side = 100
	card := sdl.Rect{X: side, Y: side, W: side, H: side}
	clickAt(a.ctx, card.X+side/2, card.Y+side/2)
	a.wardrobeItemInput(a.ward.flat[godot], card)
	if a.activeState().sess.MyCharID != godot || a.screen != ScreenCourtroom {
		t.Errorf("one click on a free character left slot %d on screen %v", a.activeState().sess.MyCharID, a.screen)
	}
}

func TestATakenCharacterIsOnlySelectedByAClick(t *testing.T) {
	const maya = 1
	a := charSelectApp(t)
	const side = 100
	card := sdl.Rect{X: side, Y: side, W: side, H: side}
	clickAt(a.ctx, card.X+side/2, card.Y+side/2)
	a.wardrobeItemInput(a.ward.flat[maya], card)
	if a.activeState().sess.MyCharID >= 0 || a.screen != ScreenCharSelect || a.ward.sel != "Maya" {
		t.Errorf("a click on a taken character gave slot %d, screen %v, selection %q", a.activeState().sess.MyCharID, a.screen, a.ward.sel)
	}
}

func TestShowTakenHidesOtherPlayersCharactersOnly(t *testing.T) {
	a := charSelectApp(t)
	a.activeState().sess.MyCharID, a.activeState().sess.Chars[0].Taken = 0, true
	a.activeScreen().charShowTaken = false
	if got := shownChars(a); !slices.Equal(got, []string{"Phoenix", "Godot"}) {
		t.Fatalf("shown without taken ones: %v, want our own Phoenix and the free Godot", got)
	}
	a.activeState().sess.Chars[2].Taken = true
	a.ward.rosterRev++ // what EventCharsUpdated does
	if got := shownChars(a); !slices.Equal(got, []string{"Phoenix"}) {
		t.Errorf("after Godot was taken: %v", got)
	}
}

// The characters come before the server says it is done. A frame drawn in between must not leave the list empty.
func TestCharactersShowOnceTheServerIsDone(t *testing.T) {
	a := charSelectApp(t)
	a.activeState().sess = courtroom.NewSession(func(protocol.Packet) error { return nil }, "hdid")
	receive := func(header string, fields ...string) {
		a.activeState().sess.HandlePacket(protocol.Packet{Header: header, Fields: fields})
		a.ward.rosterRev++ // what EventCharsUpdated does
	}
	receive("SC", "Phoenix", "Maya")
	if got := shownChars(a); len(got) != 0 {
		t.Fatalf("shown before the server is done: %v", got)
	}
	a.activeState().sess.HandlePacket(protocol.Packet{Header: "DONE"})
	if got := shownChars(a); !slices.Equal(got, []string{"Phoenix", "Maya"}) {
		t.Errorf("shown after the server is done: %v", got)
	}
}

func TestWardrobeOpensOnTheChosenList(t *testing.T) {
	a := charSelectApp(t)
	openTestWardrobe(t, a)
	a.ward.store.Add([]string{"Edgeworth"}, "")
	for _, tc := range []struct {
		favourites bool
		want       []string
	}{
		{false, []string{"Phoenix", "Maya", "Godot"}},
		{true, []string{"Edgeworth"}},
	} {
		a.d.Prefs.Update(func(sn *config.Settings) { sn.WardrobeOpenFavourites = tc.favourites })
		a.ward.folder = wardrobe.Unfiled
		a.resetWardrobeForSession()
		if got := shownChars(a); !slices.Equal(got, tc.want) {
			t.Errorf("favourites first %v: opened on %v, want %v", tc.favourites, got, tc.want)
		}
	}
}

func TestWardrobeWindowKeepsItsListAndCharacterSelectResetsIt(t *testing.T) {
	a := iniswapWearingApp(t)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.ThemeLayoutOn = false })
	a.showWardrobeDefault()
	a.setWardrobeSource(wardrobe.SourceUser)
	a.openWardrobe()
	if !a.ctx.Layers.IsOpen(wardrobeLayerID) || a.ward.source != wardrobe.SourceUser {
		t.Fatal("the Wardrobe button must open the list last looked at")
	}
	a.closeWardrobe()
	a.openCharSelect()
	if !a.ctx.Layers.IsOpen(wardrobeLayerID) || a.ward.source != wardrobe.SourceCharacters || a.screen != ScreenCourtroom {
		t.Errorf("opening character select in court: window %v, source %v, screen %v", a.ctx.Layers.IsOpen(wardrobeLayerID), a.ward.source, a.screen)
	}
}

func TestEscOnTheCharacterSelectClosesWhatIsOpenFirst(t *testing.T) {
	a := charSelectApp(t)
	openTestWardrobe(t, a)
	a.openWardrobeAddLayer()
	driveFrame(a)
	driveEscape(a)
	if a.ctx.Layers.IsOpen(wardrobeAddLayerID) || a.screen != ScreenCharSelect {
		t.Error("Escape must close the Add window and stay on character select")
	}
	driveEscape(a)
	if !a.tabLayerOpen(disconnectConfirmLayerID) {
		t.Error("with nothing open, Escape did not reach the character-select screen fallback")
	}
	a.openWardrobeAddLayer()
	a.raiseTabLayer(disconnectConfirmLayerID)
	driveFrame(a)
	driveEscape(a)
	if a.tabLayerOpen(disconnectConfirmLayerID) || !a.ctx.Layers.IsOpen(wardrobeAddLayerID) {
		t.Error("Escape must cancel the disconnect question before anything under it")
	}
}

func TestServerCharactersDroppedOnAFolderAreSaved(t *testing.T) {
	a := charSelectApp(t)
	openTestWardrobe(t, a)
	defense, _ := a.ward.store.AddFolder("Defense", "", "", "")
	a.dropWardrobeOnFolder("Phoenix", defense)
	if got := wardrobeFoldersOf(t, a, "Phoenix"); !slices.Equal(got, []string{defense}) {
		t.Errorf("dropped on Defense, saved in %v", got)
	}
}

func TestBarActionsForServerCharacters(t *testing.T) {
	a := charSelectApp(t)
	openTestWardrobe(t, a)
	a.ward.store.Add([]string{"Maya"}, "")
	a.refreshWardrobeView()
	ids := func(i int) []int {
		var buf [wardActCount]wardBarAction
		out := []int{}
		for _, act := range a.wardrobeBarActions(a.ward.flat[i], &buf) {
			out = append(out, act.id)
		}
		return out
	}
	if got, want := ids(0), []int{wardActSwitch, wardActWear, wardActFolders}; !slices.Equal(got, want) {
		t.Errorf("free, unsaved: %v, want %v", got, want)
	}
	if got, want := ids(1), []int{wardActWear, wardActFolders, wardActRemove}; !slices.Equal(got, want) {
		t.Errorf("taken, saved: %v, want %v", got, want)
	}
}

func TestCutToLines(t *testing.T) {
	const width = 10
	measure := func(s string) int32 { return int32(len([]rune(s))) }
	for _, tc := range []struct{ name, first, second string }{
		{"phoenix", "phoenix", ""},
		{"beatrice elder", "beatrice", "elder"},
		{"eva-beatrice", "eva-", "beatrice"},
		{"beatrice (ougon muso)", "beatrice", "(ougon mu…"},
		{"featherineaugustus", "featherine", "augustus"},
		{"featherineaugustusaurora", "featherine", "augustusa…"},
	} {
		var lines [2]string
		cutToLines(lines[:], tc.name, width, "…", measure)
		if lines != [2]string{tc.first, tc.second} {
			t.Errorf("%q = %q, want %q and %q", tc.name, lines, tc.first, tc.second)
		}
	}
}

func TestWardrobePanelDrawsWithoutASessionOrAFile(t *testing.T) {
	const w, h = 1280, 720
	a := charSelectApp(t)
	a.drawWardrobePanel(w, h)
	a.activeState().sess = nil
	a.drawWardrobePanel(w, h) // still connecting
}

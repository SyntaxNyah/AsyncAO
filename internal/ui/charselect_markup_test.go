package ui

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ui/wardrobe"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func TestRosterFieldsMatchNames(t *testing.T) {
	a := charSelectApp(t)
	const rowID = 7
	now := a.wallNow().Unix()
	a.ward.sel, a.ward.worn = "Maya", "Maya"
	a.ward.dropKind, a.ward.dropID, a.ward.dropOver = wardDragChar, "Maya", true
	a.ward.markupRows = []wardrobeMarkupRow{{
		item: wardrobe.Item{
			Name: "Nickname", Char: "Maya", Slot: 1, Iniswap: true, Saved: true, HasNickname: true,
		},
		id: rowID, icon: "icon-url", initials: "Ma", heading: "Heading", tooltip: "Tip",
		folder: "Folder", lastWorn: "Never", wornSecond: now,
	}}
	feature := &charSelectMarkup{app: a}
	feature.roster.app = a
	names := charRosterFieldNames()
	want := [charRosterFieldCount]uikit.Value{
		uikit.Int(rowID),
		uikit.String("Nickname"),
		uikit.String("Maya"),
		uikit.Asset("icon-url", assets.AssetTypeCharIcon),
		uikit.String("Ma"),
		uikit.Bool(true),
		uikit.Bool(true),
		uikit.Bool(false),
		uikit.Bool(true),
		uikit.Bool(true),
		uikit.Bool(true),
		uikit.String("★"),
		uikit.String("Heading"),
		uikit.Bool(false),
		uikit.Bool(true),
		uikit.Bool(true),
		uikit.String("Tip"),
		uikit.String("Folder"),
		uikit.String("Never"),
		uikit.Bool(true),
	}
	for index, name := range names {
		if got := feature.roster.Value(0, uikit.Field(index)); got != want[index] {
			t.Errorf("field %d (%s) = %+v, want %+v", index, name, got, want[index])
		}
	}
	registry, err := uikit.NewBindings(feature.makeBindings())
	if err != nil {
		t.Fatalf("NewBindings: %v", err)
	}
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("LoadDefaultPackage: %v", err)
	}
	template, problems := uikit.CompileScreen(pkg, "charselect", registry)
	if len(problems) != 0 || template == nil {
		t.Fatalf("CompileScreen: template %v, problems %v", template, problems)
	}
}

func TestCharSelectMarkupLaysOutDistinctRows(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
		pointerStep  = 16
	)
	a := newCharSelectRosterApp(t, rowCount)
	r := a.charMarkup.rect
	rows := make(map[int]sdl.Rect)
	owners := make(map[sdl.Rect]int)
	for x := r.X; x < r.X+r.W; x += pointerStep {
		a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: r.Y + pointerInset})
		_, row, rect, ok := a.charMarkup.screen.HoveredRowRect()
		if !ok {
			continue
		}
		if previous, exists := rows[row]; exists && previous != rect {
			t.Fatalf("row %d has two rectangles: %+v and %+v", row, previous, rect)
		}
		if other, exists := owners[rect]; exists && other != row {
			t.Fatalf("rows %d and %d overlap at %+v", other, row, rect)
		}
		rows[row], owners[rect] = rect, row
	}
	if len(rows) < 2 {
		t.Fatalf("the default grid shows %d column across its first row, want several: %v (list %v, min width %q, card height %q)",
			len(rows), rows, a.charMarkup.listView, a.charMarkup.minCardWidth, a.charMarkup.cardHeight)
	}
}

func TestCharSelectMarkupPressStartsCharacterDrag(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
	)
	a := newCharSelectRosterApp(t, rowCount)
	openTestWardrobe(t, a)
	a.refreshWardrobeView()
	driveFrame(a)
	r := a.charMarkup.rect
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: r.X + pointerInset, Y: r.Y + pointerInset})
	_, row, rect, ok := a.charMarkup.screen.HoveredRowRect()
	if !ok {
		t.Fatal("no character card under the pointer")
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if a.ward.dragKind != wardDragChar || a.ward.dragID != a.ward.markupRows[row].item.Char {
		t.Fatalf("press started drag kind %d for %q, want character %q", a.ward.dragKind, a.ward.dragID, a.ward.markupRows[row].item.Char)
	}
}

func TestCharSelectMarkupSavePressDoesNotStartDrag(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
		saveInset    = 26
	)
	a := newCharSelectRosterApp(t, rowCount)
	openTestWardrobe(t, a)
	a.refreshWardrobeView()
	driveFrame(a)
	r := a.charMarkup.rect
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: r.X + pointerInset, Y: r.Y + pointerInset})
	_, _, rect, ok := a.charMarkup.screen.HoveredRowRect()
	if !ok {
		t.Fatal("no character card under the pointer")
	}
	x, y := rect.X+rect.W-saveInset, rect.Y+saveInset
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	if !a.charMarkup.canSave {
		t.Fatal("the fixture did not enable saving")
	}
	if _, _, _, _, ok := a.charMarkup.screen.PressedRowRect(charSelectSaveAction); !ok {
		t.Fatal("the pointer did not press the save button")
	}
	if _, _, _, _, ok := a.charMarkup.screen.PressedRowRect(charSelectPickAction); ok {
		t.Fatal("the save button press routed to the card's pick action")
	}
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if a.ward.dragKind != wardDragNone {
		t.Fatalf("the save button started a character drag for %q", a.ward.dragID)
	}
}

func TestCharSelectMarkupOffersCharacterDropTarget(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
		pointerStep  = 16
	)
	a := newCharSelectRosterApp(t, rowCount)
	openTestWardrobe(t, a)
	a.ward.store.Add([]string{"Character 0", "Character 1"}, "")
	a.setWardrobeSource(wardrobe.SourceUser)
	a.ward.sort = wardrobe.SortCustom
	a.refreshWardrobeView()
	driveFrame(a)
	a.ward.dragKind, a.ward.dragID, a.ward.dragging = wardDragChar, "Character 0", true
	r := a.charMarkup.rect
	for x := r.X + pointerInset; x < r.X+r.W; x += pointerStep {
		a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: r.Y + pointerInset})
		_, row, _, ok := a.charMarkup.screen.HoveredRowRect()
		if !ok || a.ward.markupRows[row].item.Char == a.ward.dragID {
			continue
		}
		a.charMarkup.updateDropTarget()
		if a.ward.dropOver {
			if a.ward.dropKind != wardDragChar || a.ward.dropID != a.ward.markupRows[row].item.Char {
				t.Fatalf("drop target = kind %d, %q, want character %q", a.ward.dropKind, a.ward.dropID, a.ward.markupRows[row].item.Char)
			}
			return
		}
	}
	t.Fatal("no character drop target was offered")
}

func TestCharSelectFilterNarrowsListAndResetsScroll(t *testing.T) {
	a := charSelectApp(t)
	const staleScroll = 500
	a.ward.scroll = staleScroll
	a.ctx.Focus.Set(uikit.ID("wardsearch"))
	driveTypedText(a, "Maya")
	driveFrame(a)
	if got := shownChars(a); !slices.Equal(got, []string{"Maya"}) {
		t.Fatalf("filtered characters = %v, want [Maya]", got)
	}
	if a.ward.scroll != 0 {
		t.Fatalf("filter left scroll at %d, want 0", a.ward.scroll)
	}
}

func TestCharSelectMarkupClickSelectsCharacter(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
	)
	a := newCharSelectRosterApp(t, rowCount)
	openTestWardrobe(t, a)
	a.refreshWardrobeView()
	driveFrame(a)
	r := a.charMarkup.rect
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: r.X + pointerInset, Y: r.Y + pointerInset})
	_, row, rect, ok := a.charMarkup.screen.HoveredRowRect()
	if !ok {
		t.Fatal("no character card under the pointer")
	}
	want := a.ward.markupRows[row].item.Char
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if a.ward.sel != want {
		t.Fatalf("clicking card %q selected %q", want, a.ward.sel)
	}
}

func TestCharSelectMarkupDragReordersCharacters(t *testing.T) {
	const (
		rowCount     = 12
		pointerInset = 10
	)
	a := newCharSelectRosterApp(t, rowCount)
	openTestWardrobe(t, a)
	a.ward.store.Add([]string{"Character 0", "Character 1"}, "")
	a.setWardrobeSource(wardrobe.SourceUser)
	a.ward.sort = wardrobe.SortCustom
	a.refreshWardrobeView()
	driveFrame(a)
	r := a.charMarkup.rect
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: r.X + pointerInset, Y: r.Y + pointerInset})
	_, fromRow, from, ok := a.charMarkup.screen.HoveredRowRect()
	if !ok {
		t.Fatal("no character card under the pointer")
	}
	dragged := a.ward.markupRows[fromRow].item.Char
	fromX, fromY := from.X+from.W/2, from.Y+from.H/2
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: fromX, Y: fromY})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	toX, toY := fromX+from.W, fromY
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: toX, Y: toY})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: toX, Y: toY})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	a.ctx.Frame.Begin(frameHarnessDt)
	a.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: toX, Y: toY})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	driveFrame(a)
	if a.ward.markupRows[fromRow].item.Char == dragged {
		t.Fatalf("dragging %q onto the next card left it at row %d", dragged, fromRow)
	}
	if a.ward.sel != "" {
		t.Fatalf("a drag selected %q as if clicked", a.ward.sel)
	}
}

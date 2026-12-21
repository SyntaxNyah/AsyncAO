package ui

import (
	"errors"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const testListW, testListH int32 = 1280, 720

// stageServerList is an app on the server list with three public servers, an incompatible one and the given saved ones.
func stageServerList(t *testing.T, saved ...string) (*App, func()) {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		cleanup()
		t.Skipf("Ctx unavailable: %v", err)
	}
	a := newTestApp(t, fullTestApp, nil)
	a.ctx, a.uiScalePct = ctx, 100
	a.navigation.Go(ScreenLobby)
	a.frameNow = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	a.masterEntries = []network.ServerEntry{
		{Name: "Alpha", IP: "a.example", WSSPort: 1, Players: 9, Listed: true, Description: "Casing every day. Discord: https://discord.gg/alpha"},
		{Name: "Beta", IP: "b.example", WSPort: 2, Players: 3, Listed: true, Description: "A quiet place."},
		{Name: "Gamma", IP: "c.example", WSPort: 3, Listed: true},
		{Name: "Relic", IP: "old.example", Port: 27016, Players: 2, Listed: true, Description: "From before."},
	}
	for _, name := range saved {
		a.d.Prefs.AddFavorite(name, "ws://"+strings.ToLower(name)+".home:1", "")
	}
	a.servers = a.mergedFavorites()
	a.layOutServers(testListW, false)
	return a, cleanup
}

func drawServers(a *App) { a.drawLobby(testListW, testListH) }

// shownServers is the names in the list from top to bottom.
func shownServers(a *App) []string {
	a.layOutServers(a.lobby.key.w, a.lobby.key.isNarrow)
	var names []string
	for i := range a.lobby.rows {
		if a.lobby.rows[i].kind == serverRowServer {
			names = append(names, a.lobby.rows[i].entry.Name)
		}
	}
	return names
}

func wantServers(t *testing.T, a *App, want ...string) {
	t.Helper()
	if got := shownServers(a); !slices.Equal(got, want) {
		t.Errorf("the list shows %v, want %v", got, want)
	}
}

// rowMiddle is the middle of a row on the screen, after the list was drawn.
func rowMiddle(t *testing.T, a *App, name string) int32 {
	t.Helper()
	top := a.topChromeH() + serverBarH + serverColumnsH - a.lobby.scroll
	for i := range a.lobby.rows {
		if row := &a.lobby.rows[i]; row.entry.Name == name {
			return top + row.y + serverRowH(false)/2
		}
	}
	t.Fatalf("no row for %s", name)
	return 0
}

func serverEntry(t *testing.T, a *App, name string) *network.ServerEntry {
	t.Helper()
	i := slices.IndexFunc(a.servers, func(e network.ServerEntry) bool { return e.Name == name })
	if i < 0 {
		t.Fatalf("no server %s", name)
	}
	return &a.servers[i]
}

func pressServer(t *testing.T, a *App, do serverAction, name string) {
	t.Helper()
	a.lobby.press(do, serverEntry(t, a, name))
	a.doServerPress()
}

func TestServerGroups(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	wantServers(t, a, "Home", "Friend", "Alpha", "Beta", "Gamma")

	a.d.Prefs.Update(func(s *config.Settings) { s.PublicServersFirst = true })
	wantServers(t, a, "Alpha", "Beta", "Gamma", "Home", "Friend")

	a.lobby.press(serverShowOld, nil)
	a.doServerPress()
	wantServers(t, a, "Alpha", "Beta", "Gamma", "Home", "Friend", "Relic")
}

// Removing a star replaces the list while it is being drawn.
func TestStarClickWhileDrawing(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	drawServers(a)
	cols := serverColumnsFor(serverPadWide, testListW-2*serverPadWide, false)
	clickAt(a.ctx, cols.star.x+cols.star.w/2, rowMiddle(t, a, "Home"))
	drawServers(a)
	wantServers(t, a, "Friend", "Alpha", "Beta", "Gamma")
	if a.lobby.isOpen {
		t.Error("the click on the star also opened the server")
	}

	a.ctx.Input.TakeClick()
	pressServer(t, a, serverStar, "Beta")
	wantServers(t, a, "Friend", "Beta", "Alpha", "Gamma")
}

func TestServerSearch(t *testing.T) {
	a, cleanup := stageServerList(t, "Home")
	defer cleanup()
	a.setSearch("QUIET")
	wantServers(t, a, "Beta")
	if a.lobby.sel != "ws://b.example:2" {
		t.Errorf("the first result is not marked, but %q is", a.lobby.sel)
	}
	a.setSearch("before")
	wantServers(t, a)
	if !slices.ContainsFunc(a.lobby.rows, func(r serverRow) bool { return r.kind == serverRowHidden }) {
		t.Error("the list does not say that an incompatible server matches")
	}
	a.setSearch("nothing like this")
	if !slices.ContainsFunc(a.lobby.rows, func(r serverRow) bool { return r.kind == serverRowNoMatch }) {
		t.Error("the list does not say that nothing matches")
	}
	a.setSearch("")
	wantServers(t, a, "Home", "Alpha", "Beta", "Gamma")
}

func TestServerKeys(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	var mods uint16 // the modifiers held with each press
	press := func(key sdl.Keycode) {
		keyDown(a.ctx, key, mods)
		a.handleServerKeys()
		a.layOutServers(testListW, false)
	}
	if a.lobby.sel != "ws://home.home:1" {
		t.Fatalf("the first server is not marked, but %q is", a.lobby.sel)
	}
	press(sdl.K_UP)
	if a.lobby.sel != "ws://home.home:1" {
		t.Error("Up left the list")
	}
	press(sdl.K_DOWN)
	press(sdl.K_DOWN)
	if a.lobby.sel != "wss://a.example:1" {
		t.Errorf("two times Down marked %q", a.lobby.sel)
	}
	press(sdl.K_PAGEDOWN)
	if a.lobby.sel != "ws://c.example:3" {
		t.Errorf("Page Down marked %q, want the last server", a.lobby.sel)
	}

	a.lobby.mark("ws://friend.home:1")
	mods = sdl.KMOD_ALT
	press(sdl.K_UP)
	mods = 0
	wantServers(t, a, "Friend", "Home", "Alpha", "Beta", "Gamma")

	typeText(a.ctx, "b")
	a.handleServerKeys()
	if a.lobby.search != "b" || a.ctx.Focus.ID() != serverSearchID {
		t.Errorf("typing did not search: search %q, field %d", a.lobby.search, a.ctx.Focus.ID())
	}
}

func TestDragSavedServer(t *testing.T) {
	a, cleanup := stageServerList(t, "One", "Two", "Three")
	defer cleanup()
	drawServers(a)
	c := a.ctx
	pointAt(c, serverColumnsFor(serverPadWide, testListW-2*serverPadWide, false).name.x, pointerY(c))
	drag := func(from, to string) {
		fromY, toY := rowMiddle(t, a, from), rowMiddle(t, a, to)
		x := pointerX(c)
		c.Frame.Begin(frameHarnessDt) // the button was up last frame, so this press is its edge
		pressAt(c, x, fromY)
		drawServers(a)
		c.Frame.Begin(frameHarnessDt) // held since last frame
		pointAt(c, x, fromY+(toY-fromY)/2)
		drawServers(a)
		pointAt(c, x, toY+(toY-fromY)/8)
		drawServers(a)
		drawServers(a)
	}
	drag("One", "Three")
	wantServers(t, a, "Two", "Three", "One", "Alpha", "Beta", "Gamma")
	if got := a.d.Prefs.Load().Favorites[0].Name; got != "One" {
		t.Errorf("the order was saved before the mouse was let go: %s is first", got)
	}
	release(c)
	c.Input.TakeClick()
	drawServers(a)
	if got := a.d.Prefs.Load().Favorites[2].Name; got != "One" {
		t.Errorf("after the drag %s is last, want One", got)
	}

	drag("One", "Two")
	wantServers(t, a, "One", "Two", "Three", "Alpha", "Beta", "Gamma")
	if !a.closeServerPart() {
		t.Error("Escape did not stop the drag")
	}
	wantServers(t, a, "Two", "Three", "One", "Alpha", "Beta", "Gamma")
	release(c)
	c.Input.TakeClick()
	drawServers(a)
	wantServers(t, a, "Two", "Three", "One", "Alpha", "Beta", "Gamma")
}

func TestOpenDropdownDoesNotClickServerRow(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.navigation.Go(ScreenLobby)
	a.d.Prefs.AddFavorite("Home", "ws://home.home:1", "")
	a.servers = a.mergedFavorites()
	driveFrame(a)

	y := rowMiddle(t, a, "Home")
	cols := serverColumnsFor(serverPadWide, testListW-2*serverPadWide, false)
	x := cols.star.x + cols.star.w/2
	rowH := serverRowH(false)
	control := sdl.Rect{X: x - cols.star.w/2, Y: y - rowH, W: cols.star.w, H: rowH}
	id := uikit.ID("TestOpenDropdownDoesNotClickServerRow/dropdown")
	openDropdownList(a.ctx, id, control, []string{"one", "two"})
	if a.ctx.Dropdowns.Open() != id {
		t.Fatal("fixture: the list did not open over the server row")
	}
	before := len(a.d.Prefs.Load().Favorites)
	driveClickAt(a, x, y)
	after := a.d.Prefs.Load().Favorites
	if len(after) != before || len(after) == 0 || after[0].Name != "Home" {
		t.Fatalf("the dropdown click reached the row's star: favorites before=%d after=%v", before, after)
	}
}

func TestServerDragContinuesAcrossFloatingLayer(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.navigation.Go(ScreenLobby)
	const savedCount = 3
	for _, name := range []string{"One", "Two", "Three"} {
		a.d.Prefs.AddFavorite(name, "ws://"+strings.ToLower(name)+".home:1", "")
	}
	a.servers = a.mergedFavorites()
	driveFrame(a)

	c := a.ctx
	cols := serverColumnsFor(serverPadWide, testListW-2*serverPadWide, false)
	x := cols.name.x + 1
	fromY, toY := rowMiddle(t, a, "One"), rowMiddle(t, a, "Three")
	c.Frame.Begin(frameHarnessDt)
	pressAt(c, x, fromY)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	c.Frame.Begin(frameHarnessDt)
	pointAt(c, x, fromY+(toY-fromY)/2)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	drag := &a.lobby.drag
	if !drag.isOn {
		t.Fatal("fixture: the server drag did not start on its own row")
	}
	if c.Input.HasCapture(uikit.NoWidget) {
		t.Fatal("fixture: the row does not hold the press capture")
	}

	rowH := serverRowH(false)
	orderBefore := slices.Clone(drag.order)
	overlay := sdl.Rect{X: x - cols.name.w/2, Y: toY - rowH, W: cols.name.w, H: 2 * rowH}
	c.Frame.Begin(frameHarnessDt)
	c.Frame.BeginDraw()
	overlayLayer := uikit.ID("TestServerDragContinuesAcrossFloatingLayer/window")
	c.Layers.Open(overlayLayer, uikit.LayerFloating, uikit.CloseOpts{})
	if c.Layers.Begin(overlayLayer, overlay) {
		c.Layers.End()
	}
	c.Frame.Finish()
	c.Frame.Begin(frameHarnessDt)
	pointAt(c, x, toY)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if !drag.isOn || slices.Equal(drag.order, orderBefore) {
		t.Fatalf("the drag stopped under the floating window: on=%v order=%v", drag.isOn, drag.order)
	}

	c.Frame.Begin(frameHarnessDt)
	pointAt(c, x, toY+rowH)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	c.Frame.Begin(frameHarnessDt)
	releaseAt(c, x, toY+rowH)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	favorites := a.d.Prefs.Load().Favorites
	if len(favorites) != savedCount || favorites[0].Name != "Two" || favorites[1].Name != "Three" || favorites[2].Name != "One" {
		t.Fatalf("the completed drag saved order %v", favorites)
	}
}

func TestConnectByAddress(t *testing.T) {
	a, cleanup := stageServerList(t)
	defer cleanup()
	a.openAddressForm()
	a.lobby.address = "not an address"
	a.saveAddress()
	if a.lobby.badField != serverAddressID || !a.updateServerStrip() {
		t.Error("a wrong address is not reported")
	}
	a.lobby.address, a.lobby.addressName = "127.0.0.1:50001", "Mine"
	a.saveAddress()
	wantServers(t, a, "Mine", "Alpha", "Beta", "Gamma")
	if a.lobby.isByAddress || a.lobby.badField != uikit.NoWidget {
		t.Error("the form is still open after saving")
	}

	pressServer(t, a, serverEdit, "Mine")
	a.lobby.editName, a.lobby.editAddress = "Renamed", "127.0.0.1:50002"
	pressServer(t, a, serverEditSave, "Mine")
	wantServers(t, a, "Renamed", "Alpha", "Beta", "Gamma")
	if got := a.d.Prefs.Load().Favorites[0].URL; got != "ws://127.0.0.1:50002" {
		t.Errorf("the saved address is %s", got)
	}
}

// addressShareBox is where the row for connecting by address and sharing is on the screen, after the list was drawn.
func addressShareBox(t *testing.T, a *App) sdl.Rect {
	t.Helper()
	top := a.topChromeH() + serverBarH + serverColumnsH - a.lobby.scroll
	for i := range a.lobby.rows {
		if row := &a.lobby.rows[i]; row.kind == serverRowAddressShare {
			return sdl.Rect{X: serverPadWide, Y: top + row.y, W: testListW - 2*serverPadWide, H: row.h}
		}
	}
	t.Fatal("the list has no row for connecting by address and sharing")
	return sdl.Rect{}
}

func isCopyNote(note string) bool {
	return strings.HasPrefix(note, "Copied") || strings.HasPrefix(note, "Not copied")
}

// Connecting by address and sharing saved servers are one row, and the card has no other row for either.
func TestAddressAndShareAreOneRow(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	joined, card := 0, -1
	for i := range a.lobby.rows {
		if a.lobby.rows[i].kind == serverRowAddressShare {
			joined++
			card = a.lobby.rows[i].card
		}
	}
	if joined != 1 {
		t.Fatalf("got %d rows for connecting and sharing, want 1", joined)
	}
	inCard := 0
	for i := range a.lobby.rows {
		if a.lobby.rows[i].card == card {
			inCard++
		}
	}
	if want := 2 + 1; inCard != want {
		t.Errorf("the saved servers' card has %d rows, want %d: two servers and the joined row", inCard, want)
	}
	if got := addressShareBox(t, a).H; got != serverRowH(false) {
		t.Errorf("the row is %d high, want one row (%d)", got, serverRowH(false))
	}
}

// The left half connects, the right half shares, and the middle of the row is where they part.
func TestAddressShareHalvesPress(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	drawServers(a)
	box := addressShareBox(t, a)
	half := splitAddressShare(serverPlace{box: box, cols: serverColumnsFor(serverPadWide, box.W, false)}, true)
	midY := box.Y + box.H/2
	click := func(x int32) {
		a.ctx.Input.TakeClick()
		drawServers(a)
		clickAt(a.ctx, x, midY)
		drawServers(a)
	}

	click(box.X + 10)
	if !a.lobby.isByAddress {
		t.Error("a click at the left end of the row did not open the form for connecting")
	}
	a.closeAddressForm()

	click(box.X + box.W/2 - 2)
	if !a.lobby.isByAddress {
		t.Error("a click just left of the middle did not open the form for connecting")
	}
	a.closeAddressForm()

	click(half.shareTextX + 4)
	if a.lobby.isByAddress {
		t.Error("a click on the text of the sharing half opened the form for connecting")
	}
	if a.lobby.note != "" {
		t.Errorf("a click on the text of the sharing half did something: %q", a.lobby.note)
	}

	click(half.exportR.X + half.exportR.W/2)
	if a.lobby.isByAddress || !isCopyNote(a.lobby.note) {
		t.Errorf("Export: form open %v, note %q", a.lobby.isByAddress, a.lobby.note)
	}
	a.lobby.note = ""

	click(half.importR.X + half.importR.W/2)
	if a.lobby.isByAddress || a.lobby.note == "" || isCopyNote(a.lobby.note) {
		t.Errorf("Import: form open %v, note %q", a.lobby.isByAddress, a.lobby.note)
	}
}

// With nothing saved there is nothing to export, so where its button would be, a click does nothing.
func TestAddressShareHasNoExportWithoutSavedServers(t *testing.T) {
	a, cleanup := stageServerList(t)
	defer cleanup()
	drawServers(a)
	box := addressShareBox(t, a)
	cols := serverColumnsFor(serverPadWide, box.W, false)
	half := splitAddressShare(serverPlace{box: box, cols: cols}, false)
	if half.exportR != (sdl.Rect{}) {
		t.Fatalf("an export button is placed with nothing to export: %+v", half.exportR)
	}
	where := splitAddressShare(serverPlace{box: box, cols: cols}, true).exportR
	clickAt(a.ctx, where.X+where.W/2, box.Y+box.H/2)
	drawServers(a)
	if a.lobby.note != "" || a.lobby.isByAddress {
		t.Errorf("a click where Export would be did something: note %q, form %v", a.lobby.note, a.lobby.isByAddress)
	}
}

// The halves stay apart, and the buttons stay in the right half, at every width the window can have.
func TestAddressShareHalvesFit(t *testing.T) {
	for _, w := range []int32{config.MinWindowW, serverNarrowW - 1, serverNarrowW, config.DefaultWindowW, 1920} {
		isNarrow := w < serverNarrowW
		pad := serverPadWide
		if isNarrow {
			pad = serverPadNarrow
		}
		box := sdl.Rect{X: pad, W: w - 2*pad, H: serverRowH(isNarrow)}
		cols := serverColumnsFor(box.X, box.W, isNarrow)
		for _, hasSaved := range []bool{true, false} {
			half := splitAddressShare(serverPlace{box: box, cols: cols, isNarrow: isNarrow}, hasSaved)
			mid := box.X + box.W/2
			switch {
			case half.left.X != box.X || half.left.X+half.left.W != mid:
				t.Errorf("width %d: the left half is %+v, want it to end at the middle %d", w, half.left, mid)
			case half.divider.X != mid:
				t.Errorf("width %d: the divider is at %d, want the middle %d", w, half.divider.X, mid)
			case half.shareIcon.X <= half.divider.X:
				t.Errorf("width %d: the share icon at %d is not right of the divider %d", w, half.shareIcon.X, half.divider.X)
			case half.shareTextRight <= half.shareTextX:
				t.Errorf("width %d, saved %v: the sharing text has no room: %d to %d", w, hasSaved, half.shareTextX, half.shareTextRight)
			case half.importR.X <= mid || half.importR.X+half.importR.W > box.X+box.W:
				t.Errorf("width %d: Import is at %d to %d, want it right of the middle %d and inside the row", w, half.importR.X, half.importR.X+half.importR.W, mid)
			case hasSaved && (half.exportR.X <= mid || half.exportR.X+half.exportR.W > half.importR.X):
				t.Errorf("width %d: Export is at %d to %d, want it right of the middle %d and left of Import at %d", w, half.exportR.X, half.exportR.X+half.exportR.W, mid, half.importR.X)
			}
		}
	}
}

// The servers the player visited are still there when the public list is not.
func TestServerListFailed(t *testing.T) {
	a, cleanup := stageServerList(t, "Home")
	defer cleanup()
	completeTestAsyncResult(t, a, &a.lobbyResult, lobbyFetch{err: errors.New("no answer")})
	a.pollLobbyFetch()
	wantServers(t, a, "Home", "Alpha", "Beta", "Gamma")

	a.masterEntries = nil
	a.servers = a.mergedFavorites()
	a.d.Prefs.RememberServerVisit("ws://seen.example:5", "Seen", a.wallNow())
	wantServers(t, a, "Home", "Seen")
	if !slices.ContainsFunc(a.lobby.rows, func(r serverRow) bool { return r.kind == serverRowFailed }) {
		t.Error("the list does not say that it did not load")
	}
}

func TestEscapeInServerList(t *testing.T) {
	a, cleanup := stageServerList(t, "Home")
	defer cleanup()
	a.lobby.isOpen = true
	a.ctx.Focus.Set(serverSearchID)
	a.setSearch("alp")
	a.connErr = "refused"
	for _, part := range []struct {
		name   string
		isOpen func() bool
	}{
		{"the search", func() bool { return a.lobby.search != "" }},
		{"the error", func() bool { return a.connErr != "" }},
	} {
		if !a.closeServerPart() || part.isOpen() {
			t.Errorf("Escape did not close %s", part.name)
		}
	}
	if a.closeServerPart() {
		t.Error("Escape closed something although nothing was open")
	}
}

func TestServerLine(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"Casing every day.\n\nOur Discord: https://discord.gg/abc", "Casing every day."},
		{"Join us at https://www.example.com/rules for cases and more.", "Join us at example.com for cases and more."},
		{"Cases daily\nRoleplay too", "Cases daily · Roleplay too"},
		{"https://example.com", ""},
		{"", ""},
	} {
		if got := serverLine(tc.text); got != tc.want {
			t.Errorf("serverLine(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestVisitedWhen(t *testing.T) {
	now := time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		at   time.Time
		want string
	}{
		{now.Add(-30 * time.Minute), "today"},
		{now.Add(-2 * time.Hour), "yesterday"},
		{now.AddDate(0, 0, -5), "5 days ago"},
		{now.AddDate(0, 0, -8), "last week"},
		{now.AddDate(0, 0, -20), "2 weeks ago"},
		{now.AddDate(0, -4, 0), "in August"},
		{now.AddDate(-2, 0, 0), "in December 2024"},
	} {
		if got := visitedWhen(now, tc.at); got != tc.want {
			t.Errorf("a visit at %v was %q, want %q", tc.at, got, tc.want)
		}
	}
}

// The columns stay beside each other at every width the window can have.
func TestServerColumns(t *testing.T) {
	for _, w := range []int32{config.MinWindowW, serverNarrowW - 1, serverNarrowW, config.DefaultWindowW, 1920} {
		isNarrow := w < serverNarrowW
		cols := serverColumnsFor(0, w-2*serverPadNarrow, isNarrow)
		last := int32(0)
		for _, col := range []serverSpan{cols.star, cols.name, cols.about, cols.shield, cols.players, cols.button} {
			if col.x < last || col.w <= 0 {
				t.Errorf("a window %d wide: column %+v starts before %d", w, col, last)
			}
			last = col.right()
		}
		if last > w {
			t.Errorf("a window %d wide: the buttons end at %d", w, last)
		}
	}
}

// Links in a server's text are clickable where they are.
func TestServerTextLinks(t *testing.T) {
	const site, webao = "https://github.com/SyntaxNyah/Nyathena", "www.webao.miku.pizza/client.html"
	a, cleanup := stageServerList(t)
	defer cleanup()
	a.servers[0].Description = "Fork: " + site + ". Web: " + webao
	a.lobby.mark(serverID(&a.servers[0]))
	a.lobby.isOpen = true
	a.lobby.key = serverListKey{}
	a.layOutServers(testListW, false)
	row := a.lobby.row(a.lobby.sel)
	if len(row.links) != 2 {
		t.Fatalf("got %d links, want 2: %+v", len(row.links), row.links)
	}
	for i, want := range []string{site, webao} {
		link := row.links[i]
		if got := row.lines[link.row][link.lo:link.hi]; link.url != want || got != want {
			t.Errorf("link %d opens %q at %q, want %q", i, link.url, got, want)
		}
	}
}

// A link cut by the wrap's ellipsis still opens the whole address.
func TestWrappedLinkSpansEllipsisOpensFullURL(t *testing.T) {
	const url = "https://example.com/long/path"
	rows := []string{"see https://example.com/lo…"}
	spans, _ := wrappedLinkSpans(nil, rows, 0, "see "+url+" more words", rows[0], 0)
	if len(spans) != 1 || spans[0].url != url {
		t.Fatalf("spans = %+v, want one opening %q", spans, url)
	}
}

func TestDrawServerListZeroAlloc(t *testing.T) {
	a, cleanup := stageServerList(t, "Home", "Friend")
	defer cleanup()
	a.lobby.showOld = true
	draw := func() { a.noteScreenTransition(); drawServers(a) }
	for _, stage := range []struct {
		name string
		set  func()
	}{
		{"the list", func() {}},
		{"an opened server", func() { a.lobby.mark(serverID(serverEntry(t, a, "Alpha"))); a.lobby.isOpen = true }},
		{"the address form", func() { a.lobby.isByAddress = true }},
		{"an error", func() {
			a.lobby.isByAddress = false
			a.connErr, a.lastConnName, a.lastConnURL = "refused", "Home", "ws://home.home:1"
		}},
		{"a search", func() { a.connErr, a.lobby.isOpen = "", false; a.setSearch("a") }},
	} {
		stage.set()
		if n := gateZeroAlloc(draw); n != 0 {
			t.Errorf("drawing %s allocates %.1f times a frame, want 0", stage.name, n)
		}
	}
}

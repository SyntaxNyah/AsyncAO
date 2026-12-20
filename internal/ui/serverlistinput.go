package ui

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// What the player does in the server list: keys, dragging, and the clicks on its buttons.

const (
	// serverNoteTime is how long a message stays at the bottom.
	serverNoteTime = 4500 * time.Millisecond
	// serverStopDelay keeps the second click of a double click from stopping the connection the first one started.
	serverStopDelay = 600 * time.Millisecond
	// serverDragSlop is how far the mouse moves before a press becomes a drag.
	serverDragSlop int32 = 5

	// serverPageRows is how far Page Up and Page Down go.
	serverPageRows = 10
)

// The server list's fields.
var (
	serverSearchID      = uikit.ID("servers.search")
	serverAddressID     = uikit.ID("servers.address")
	serverAddressNameID = uikit.ID("servers.addressname")
	serverEditNameID    = uikit.ID("servers.editname")
	serverEditAddressID = uikit.ID("servers.editaddress")
	serverDragID        = uikit.ID("App.drawServer/top")
)

// fanatLines are the in-jokes of the Phone Fanat button.
var fanatLines = []string{"don't forget FantaCrypt!", "SERGEI!!!!"}

type serverAction int

const (
	serverNothing serverAction = iota
	serverJoin
	serverJoinLast
	serverJoinAgain
	serverMark
	serverStar
	serverEdit
	serverEditSave
	serverEditCancel
	serverRemove
	serverByAddress
	serverConnect
	serverSaveAddress
	serverExport
	serverImport
	serverOwners
	serverShowOld
	serverClearSearch
	serverReload
	serverCloseStrip
	serverPrivacy
	serverGlossary
	serverNews
	serverFanat
)

// serverPress is a click: what to do, and with which server.
type serverPress struct {
	do    serverAction
	entry network.ServerEntry
}

// serverDrag moves a saved server to another place. order is the order while it is dragged.
type serverDrag struct {
	// pressed is the server the mouse went down on, at fromY.
	pressed string
	fromY   int32
	isOn    bool
	url     string
	order   []string
	// moves counts the changes of order, so that the rows follow.
	moves int
}

// sayServers shows a message at the bottom of the list.
func (a *App) sayServers(text string) {
	a.lobby.note, a.lobby.noteAt = text, a.now()
	a.Scheduler.Invalidate(reasonDamage)
}

func (a *App) serverNoteIsOn() bool {
	return a.lobby.note != "" && a.now().Sub(a.lobby.noteAt) < serverNoteTime
}

// nextServerListDue is when the list has to be drawn again by itself: a message ends.
func (a *App) nextServerListDue(now time.Time) (time.Duration, bool) {
	if a.screen != ScreenLobby {
		return 0, false
	}
	if rest := serverNoteTime - now.Sub(a.lobby.noteAt); a.lobby.note != "" && rest > 0 {
		return rest, true
	}
	return 0, false
}

// serverListIsCovered reports whether a question or a menu above the list has the keyboard.
func (a *App) serverListIsCovered() bool {
	c := a.ctx
	return c.Layers.ModalOpen() || c.Layers.PopoverOpen() || c.Layers.IsOpen(serverNoticeLayerID) || c.Layers.IsOpen(quitConfirmLayerID) ||
		c.Layers.IsOpen(closeTabConfirmLayerID) || c.Layers.IsOpen(tabRenameLayerID) || c.Layers.IsOpen(resetConfirmLayerID) || c.Layers.IsOpen(paletteLayerID)
}

// handleServerKeys: arrows move the mark, Enter joins, and typing searches.
func (a *App) handleServerKeys() {
	c, list := a.ctx, &a.lobby
	if a.serverListIsCovered() || (c.Focus.ID() != uikit.NoWidget && c.Focus.ID() != serverSearchID) {
		return
	}
	if c.Focus.ID() == uikit.NoWidget && strings.TrimSpace(c.Input.Typed()) != "" && !list.drag.isOn {
		c.Focus.Set(serverSearchID)
		a.setSearch(list.search + c.Input.Typed())
		c.Input.TakeTyped()
	}
	if c.Input.Enter() {
		c.Input.TakeEnter()
		if row := list.row(list.sel); row != nil {
			list.press(serverJoin, &row.entry)
		}
	}
	steps := 0
	switch c.Input.Key() {
	case sdl.K_DOWN:
		steps = 1
	case sdl.K_UP:
		steps = -1
	case sdl.K_PAGEDOWN:
		steps = serverPageRows
	case sdl.K_PAGEUP:
		steps = -serverPageRows
	case sdl.K_RIGHT, sdl.K_LEFT:
		if c.Focus.ID() == uikit.NoWidget {
			list.isOpen, list.wantShow = c.Input.Key() == sdl.K_RIGHT && list.sel != "", true
			c.Input.TakeKey()
		}
		return
	default:
		return
	}
	c.Input.TakeKey()
	list.wantShow = true
	if c.Input.Alt() {
		a.moveMarkedServer(steps)
		return
	}
	if id := list.next(list.sel, steps); id != "" {
		list.mark(id)
	}
}

// savedOrder is the addresses of the saved servers in the order the list shows them.
func (l *serverList) savedOrder() []string {
	var order []string
	for i := range l.rows {
		if r := &l.rows[i]; r.kind == serverRowServer && r.entry.SavedAs != "" {
			order = append(order, r.entry.SavedAs)
		}
	}
	return order
}

// canDrag reports whether a server can be moved: it is saved, others are too, and all of them are shown.
func (l *serverList) canDrag(row *serverRow) bool {
	return row.kind == serverRowServer && row.entry.SavedAs != "" && l.search == "" && l.savedCount() > 1
}

func (l *serverList) savedCount() int {
	count := 0
	for i := range l.rows {
		if l.rows[i].entry.SavedAs != "" {
			count++
		}
	}
	return count
}

func (a *App) saveServerOrder(order []string) {
	a.d.Prefs.Update(func(s *config.Settings) { s.SortFavorites(order) })
}

// moveMarkedServer moves the marked saved server up or down.
func (a *App) moveMarkedServer(steps int) {
	list := &a.lobby
	row := list.row(list.sel)
	if row == nil || !list.canDrag(row) {
		return
	}
	order := list.savedOrder()
	from := slices.Index(order, row.entry.SavedAs)
	moveString(order, from, min(max(from+steps, 0), len(order)-1))
	a.saveServerOrder(order)
}

func moveString(list []string, from, to int) {
	moved := list[from]
	list = slices.Delete(list, from, from+1)
	_ = slices.Insert(list, to, moved)
}

// dragServers lets the player drag saved servers; the others make room at once. top is where the list's content starts.
func (a *App) dragServers(view sdl.Rect, top int32) {
	c, list := a.ctx, &a.lobby
	drag := &list.drag
	if !c.Input.MouseDown() {
		if drag.isOn {
			a.saveServerOrder(drag.order)
			a.endServerDrag()
		}
		drag.pressed = ""
		return
	}
	if c.Input.Pressed() && c.Input.HasCapture(uikit.NoWidget) && c.Input.Hovering(view) {
		for i := range list.rows {
			row := &list.rows[i]
			_, my := c.Input.PressPos()
			if list.canDrag(row) && list.editURL != row.entry.SavedAs && row.holds(my-top) && a.isServerGrip(row, view, top) {
				c.Input.Capture(serverDragID)
				drag.pressed, drag.fromY = row.id, my
			}
		}
	}
	if drag.pressed == "" {
		return
	}
	_, my, _, _, ok := c.Input.Drag(serverDragID)
	if !ok {
		return
	}
	if !drag.isOn {
		if moved := my - drag.fromY; moved < serverDragSlop && moved > -serverDragSlop {
			return
		}
		row := list.row(drag.pressed)
		if row == nil {
			drag.pressed = ""
			return
		}
		drag.isOn, drag.url, drag.order = true, row.entry.SavedAs, list.savedOrder()
		list.mark(row.id)
		list.isOpen = false
		return // the rows are laid out again first, as an opened one was higher
	}
	from := slices.Index(drag.order, drag.url)
	to := from
	for i := range list.rows {
		row := &list.rows[i]
		at := slices.Index(drag.order, row.entry.SavedAs)
		if row.kind != serverRowServer || at < 0 {
			continue
		}
		middle := top + row.y + row.h/2
		switch {
		case at < from && my < middle:
			to = min(to, at)
		case at > from && my > middle:
			to = max(to, at)
		}
	}
	if to != from {
		moveString(drag.order, from, to)
		drag.moves++
	}
}

func (r *serverRow) holds(y int32) bool { return y >= r.y && y < r.y+r.h }

// endServerDrag ends a drag. Letting go of the mouse is no click then.
func (a *App) endServerDrag() {
	a.ctx.Input.ForgetPress()
	a.lobby.drag = serverDrag{moves: a.lobby.drag.moves + 1}
}

// closeServerPart is Escape in the list: it closes or stops the nearest thing, and reports whether there was one.
func (a *App) closeServerPart() bool {
	c, list := a.ctx, &a.lobby
	switch {
	case list.drag.isOn:
		a.endServerDrag()
	case list.editURL != "":
		list.editURL = ""
		c.Focus.Blur()
	case a.dial != nil:
		a.cancelDial()
		a.sayServers("Stopped connecting.")
	case list.isOpen:
		list.isOpen = false
	case list.search != "":
		a.setSearch("")
		c.Focus.Blur()
	case list.isByAddress:
		a.closeAddressForm()
	case c.Focus.ID() != uikit.NoWidget:
		c.Focus.Blur()
	case a.connErr != "" || list.badField != uikit.NoWidget:
		a.connErr, list.badField = "", uikit.NoWidget
	default:
		return false
	}
	return true
}

func (l *serverList) press(do serverAction, e *network.ServerEntry) {
	l.pressed = serverPress{do: do}
	if e != nil {
		l.pressed.entry = *e
	}
}

// doServerPress does what was clicked in this frame.
func (a *App) doServerPress() {
	list := &a.lobby
	pressed := list.pressed
	if pressed.do == serverNothing {
		return
	}
	list.pressed = serverPress{}
	e := &pressed.entry
	switch pressed.do {
	case serverJoin:
		list.mark(serverID(e))
		if !e.Joinable() {
			a.sayServers("This server is incompatible. Only its owner can change that.")
			return
		}
		a.joinServer(e.Name, e.WebSocketURL())
	case serverJoinLast:
		if name, url := a.d.Prefs.Load().LastServer(); url != "" {
			a.joinServer(name, url)
		}
	case serverJoinAgain:
		a.joinServer(a.lastConnName, a.lastConnURL)
	case serverMark:
		wasMarked := list.sel == serverID(e)
		if wasMarked && list.isOpen && e.Joinable() {
			a.joinServer(e.Name, e.WebSocketURL())
			return
		}
		list.mark(serverID(e))
		list.isOpen, list.editURL, list.wantShow = !wasMarked || !list.isOpen, "", true
	case serverStar:
		a.starServer(e)
	case serverEdit:
		list.editURL, list.editName, list.editAddress = e.SavedAs, e.Name, serverAddress(e)
		list.isEditSecure, list.isOpen = e.Security() == network.SecurityWSS, false
		a.ctx.Focus.Request(serverEditNameID)
	case serverEditSave:
		a.saveServerEdit(e)
	case serverEditCancel:
		list.editURL = ""
	case serverRemove:
		list.editURL = ""
		a.starServer(e)
	case serverByAddress:
		if list.isByAddress {
			a.closeAddressForm()
			return
		}
		a.openAddressForm()
	case serverConnect:
		a.connectByAddress()
	case serverSaveAddress:
		a.saveAddress()
	case serverExport:
		a.exportServers()
	case serverImport:
		a.importServers()
	case serverOwners:
		a.prevScreen, a.screen = ScreenLobby, ScreenServerHelp
	case serverShowOld:
		list.showOld = !list.showOld
	case serverClearSearch:
		a.setSearch("")
		a.ctx.Focus.Request(serverSearchID)
	case serverReload:
		list.isReload = true
		a.RefreshServers()
	case serverCloseStrip:
		a.connErr, list.badField = "", uikit.NoWidget
	case serverPrivacy, serverGlossary:
		page := 0
		if pressed.do == serverPrivacy {
			page = 1
		}
		a.prevScreen = ScreenLobby
		a.openHelp(page)
	case serverNews:
		a.prevScreen, a.screen = ScreenLobby, ScreenChangelog
		a.markChangelogSeen()
	case serverFanat:
		a.sayServers(fanatLines[rand.IntN(len(fanatLines))])
	}
}

// serverTab is the tab a server is open in, -1 when it is in none.
func (a *App) serverTab(url string) int {
	for i := range a.tabs {
		if !a.tabs[i].dead && a.tabKey(i) == url {
			return i
		}
	}
	return -1
}

// tabToGoTo is the tab that joining a server leads to, -1 when it connects.
func (a *App) tabToGoTo(url string) int {
	if a.lobby.isForNewTab {
		return -1
	}
	return a.serverTab(url)
}

// joinServer connects to a server, or goes to its tab. While it is connecting, a second press stops it.
func (a *App) joinServer(name, url string) {
	if url == "" {
		return
	}
	switch tab := a.tabToGoTo(url); {
	case tab < 0:
	case tab != a.activeTab:
		a.activateTab(tab)
		return
	case a.activeState().room != nil:
		a.screen = ScreenCourtroom
		return
	default:
		a.screen = ScreenCharSelect
		return
	}
	if a.dial != nil && a.dial.url == url {
		if a.now().Sub(a.dial.startedAt) >= serverStopDelay {
			a.cancelDial()
			a.sayServers("Stopped connecting.")
		}
		return
	}
	a.lobby.note = ""
	a.Connect(name, url)
}

// enterFromServerList tidies the list up behind a player who is now on a server.
func (a *App) enterFromServerList() {
	list := &a.lobby
	a.closeAddressForm()
	list.isOpen, list.editURL, list.note, list.isForNewTab = false, "", "", false
	a.setSearch("")
}

// starServer saves a server, or removes it from the saved ones.
func (a *App) starServer(e *network.ServerEntry) {
	if e.SavedAs != "" {
		a.d.Prefs.RemoveFavorite(e.SavedAs)
		a.sayServers(e.Name + " is no longer saved.")
	} else if url := e.WebSocketURL(); url != "" {
		a.d.Prefs.AddFavorite(e.Name, url, e.Description)
		a.sayServers(e.Name + " is saved and stays on top.")
	}
	a.servers = a.mergedFavorites()
}

func (a *App) openAddressForm() {
	a.setSearch("")
	list := &a.lobby
	list.mark("")
	list.isByAddress, list.editURL = true, ""
	a.ctx.Focus.Request(serverAddressID)
}

func (a *App) closeAddressForm() {
	list := &a.lobby
	list.isByAddress, list.address, list.addressName, list.isAddressSecure, list.addressURL = false, "", "", false, ""
	list.badField = uikit.NoWidget
	if id := a.ctx.Focus.ID(); id == serverAddressID || id == serverAddressNameID {
		a.ctx.Focus.Blur()
	}
}

// typedAddress turns what is in field id into a URL. When it is not an address the field turns red.
func (a *App) typedAddress(id uikit.WidgetID, text string, isSecure bool) (string, bool) {
	url, err := network.ParseDirectAddress(text, isSecure)
	if err != nil {
		a.lobby.badField = id
		a.ctx.Focus.Request(id)
		return "", false
	}
	a.lobby.badField = uikit.NoWidget
	return url, true
}

// keepAddress saves the address of the form under name, or under what the public list calls it.
func (a *App) keepAddress(url, name string) (string, bool) {
	e, err := network.DirectEntry(name, url, "")
	if err != nil {
		return "", false
	}
	if i := slices.IndexFunc(a.servers, func(s network.ServerEntry) bool { return s.WebSocketURL() == url }); i >= 0 {
		e.Description = a.servers[i].Description
		if name == "" {
			e.Name = a.servers[i].Name
		}
	}
	if e.Name == "" {
		e.Name = serverAddress(&e)
	}
	a.d.Prefs.AddFavorite(e.Name, url, e.Description)
	a.servers = a.mergedFavorites()
	return e.Name, true
}

func (a *App) connectByAddress() {
	list := &a.lobby
	if a.dial != nil && a.dial.url == list.addressURL {
		a.joinServer(a.dial.name, a.dial.url) // a second press stops it
		return
	}
	url, isAddress := a.typedAddress(serverAddressID, list.address, list.isAddressSecure)
	if !isAddress {
		return
	}
	name := strings.TrimSpace(list.addressName)
	if name != "" {
		a.keepAddress(url, name)
	} else {
		name = strings.TrimPrefix(strings.TrimPrefix(url, "wss://"), "ws://")
	}
	list.addressURL = url
	a.joinServer(name, url)
}

func (a *App) saveAddress() {
	list := &a.lobby
	url, isAddress := a.typedAddress(serverAddressID, list.address, list.isAddressSecure)
	if !isAddress {
		return
	}
	name, isKept := a.keepAddress(url, strings.TrimSpace(list.addressName))
	if !isKept {
		return
	}
	a.closeAddressForm()
	list.mark(url)
	list.wantShow = true
	a.sayServers(name + " is saved and stays on top.")
}

func (a *App) saveServerEdit(e *network.ServerEntry) {
	list := &a.lobby
	url, isAddress := a.typedAddress(serverEditAddressID, list.editAddress, list.isEditSecure)
	if !isAddress {
		return
	}
	name := strings.TrimSpace(list.editName)
	if name == "" {
		name = strings.TrimSpace(list.editAddress)
	}
	if !a.d.Prefs.UpdateFavorite(e.SavedAs, name, url, e.Description) {
		a.sayServers("You already saved a server with that address.")
		return
	}
	a.servers = a.mergedFavorites()
	list.editURL = ""
	list.mark(url)
	a.sayServers(name + " is saved.")
}

// exportServers copies the saved servers to the clipboard.
func (a *App) exportServers() {
	count := len(a.d.Prefs.Load().Favorites)
	data, err := a.d.Prefs.ExportFavoritesJSON()
	if err == nil {
		err = sdl.SetClipboardText(string(data))
	}
	if err != nil {
		a.sayServers("Not copied: " + err.Error())
		return
	}
	a.sayServers("Copied " + countOf(count, "saved server") + " as text.")
}

// importServers adds the servers of an exported text from the clipboard.
func (a *App) importServers() {
	text, err := sdl.GetClipboardText()
	if err != nil || strings.TrimSpace(text) == "" {
		a.sayServers("The clipboard is empty. Copy the text of the servers first.")
		return
	}
	added, err := a.d.Prefs.MergeFavoritesJSON([]byte(text))
	switch {
	case err != nil:
		a.sayServers("There are no servers on the clipboard.")
	case added == 0:
		a.sayServers("Nothing new, all of them are saved already.")
	default:
		a.servers = a.mergedFavorites()
		a.sayServers(fmt.Sprintf("Added %d from the clipboard.", added))
	}
}

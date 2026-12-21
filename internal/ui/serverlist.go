package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The server list, the first screen: saved servers, the public list and connecting by address, in one list.

const (
	// serverListFontPct is the list's text size: 15 px at the usual scale.
	serverListFontPct = 125
	// serverNarrowW is the window width below which the list uses its narrow layout.
	serverNarrowW int32 = 800
	// serverTextLinesMax bounds the lines of an opened server's text.
	serverTextLinesMax = 12
	// serverVisitsShown bounds the servers listed from memory while the public list is missing.
	serverVisitsShown = 30

	serverHeadH       int32 = 30
	serverCardGap     int32 = 4
	serverCardEdge    int32 = 1
	serverTextLineH   int32 = 21
	serverTextMaxW    int32 = 820
	serverTextGap     int32 = 8
	serverRowPad      int32 = 10
	serverFactsH      int32 = 21
	serverFactsEditH  int32 = 30
	serverAddressH    int32 = 50
	serverEditH       int32 = 53
	serverEditNarrowH int32 = 95
	serverNoticeH     int32 = 66
)

type serverRowKind int

const (
	serverRowServer serverRowKind = iota
	serverRowHead
	serverRowAddressShare
	serverRowOwners
	serverRowHidden
	serverRowLoading
	serverRowFailed
	serverRowNoMatch
)

type serverGroup int

const (
	serverGroupSaved serverGroup = iota
	serverGroupPublic
	serverGroupVisited
	serverGroupOld
	serverGroupLoading
)

// serverRow is one row of the list, at y from the top of its content.
type serverRow struct {
	kind  serverRowKind
	group serverGroup
	y, h  int32
	// card is the rounded box the row is in, -1 for a heading.
	card int

	entry network.ServerEntry
	id    string
	// The texts are cut to their columns when the row is first drawn.
	isCut                                bool
	name, about, players, visit, address string
	// shareName and shareAbout are the texts of the right half of the row for connecting and sharing, shareNameW the
	// width of shareName.
	shareName, shareAbout string
	shareNameW            int32
	nameIsCut             bool
	nameHit, aboutHit     textSpan
	lines                 []string
	links                 []linkSpan
}

// textSpan is a part of a drawn text, in pixels.
type textSpan struct{ x0, x1 int32 }

type serverCard struct{ y, h int32 }

// serverListKey is everything the rows are made from; the list is built again when one of these changes.
type serverListKey struct {
	prefs                                   *config.Settings
	servers                                 *network.ServerEntry
	count, order, yearDay                   int
	w                                       int32
	face                                    *ttf.Font
	search, sel, editURL                    string
	isOpen, showOld, isLoading, isFailed    bool
	isByAddress, isListed, isNarrow, isDrag bool
}

// serverList is the state of the server list screen.
type serverList struct {
	key    serverListKey
	rows   []serverRow
	cards  []serverCard
	height int32
	scroll int32
	// count is the text with the number of servers and players, lastName the last server's name cut to its place.
	count, lastName string
	// oldCount is the number of incompatible servers, oldLabel the tick box that shows them.
	oldCount int
	oldLabel string

	// sel is the marked server (serverID); isOpen shows its text. isMarked is set once the list chose or lost a mark,
	// so that it marks one by itself only at the start.
	sel      string
	isOpen   bool
	isMarked bool
	// isForNewTab says the player came with the "+" button: joining opens another tab, also for a server that has one.
	isForNewTab bool
	// wantShow scrolls to the marked row once the rows are laid out.
	wantShow bool

	search  string
	showOld bool
	// isFailed says the last try to load the public list failed; isReload that the player asked for it.
	isFailed, isReload bool

	// The form for connecting by address. addressURL is the address it is connecting to.
	isByAddress          bool
	address, addressName string
	isAddressSecure      bool
	addressURL           string
	// badField is the field with something that is not an address.
	badField uikit.WidgetID

	editURL, editName, editAddress string
	isEditSecure                   bool

	drag serverDrag

	// note is the message at the bottom, shown for serverNoteTime.
	note   string
	noteAt time.Time

	strip serverStripText
	// pressed is what the player clicked in this frame, done after everything is drawn.
	pressed serverPress
}

// serverID tells servers apart: the address AsyncAO connects to, or where an incompatible one is.
func serverID(e *network.ServerEntry) string {
	if url := e.WebSocketURL(); url != "" {
		return url
	}
	return e.IP + ":" + strconv.Itoa(e.Port)
}

func (a *App) serverListIsLoading() bool { return a.lobbyFetching && len(a.masterEntries) == 0 }

func (a *App) serverListIsFailed() bool {
	return a.lobby.isFailed && len(a.masterEntries) == 0 && !a.lobbyFetching
}

// layOutServers makes the rows for a list w wide, unless nothing changed since the last time.
func (a *App) layOutServers(w int32, isNarrow bool) {
	list := &a.lobby
	prefs := a.d.Prefs.Load()
	key := serverListKey{
		prefs: prefs, count: len(a.servers), order: list.drag.moves, yearDay: a.wallNow().YearDay(), w: w, face: a.ctx.Fonts.ChromeFace(),
		search: list.search, sel: list.sel, editURL: list.editURL, isOpen: list.isOpen, showOld: list.showOld,
		isLoading: a.serverListIsLoading(), isFailed: a.serverListIsFailed(), isByAddress: list.isByAddress,
		isListed: len(a.masterEntries) > 0, isNarrow: isNarrow, isDrag: list.drag.isOn,
	}
	if len(a.servers) > 0 {
		key.servers = &a.servers[0]
	}
	if key == list.key && list.rows != nil {
		return
	}
	list.key = key
	a.countServers()
	b := serverListBuilder{app: a, prefs: prefs, query: strings.ToLower(strings.TrimSpace(list.search)), w: w, isNarrow: isNarrow}
	b.build()
	list.rows, list.cards, list.height = b.rows, b.cards, b.y
	a.markFirstServer()
}

// countServers writes the text with the number of servers and players.
func (a *App) countServers() {
	list := &a.lobby
	servers, players := 0, 0
	list.oldCount = 0
	for i := range a.masterEntries {
		e := &a.masterEntries[i]
		if !e.Joinable() {
			list.oldCount++
			if !list.showOld {
				continue
			}
		}
		servers++
		players += e.Players
	}
	list.oldLabel = fmt.Sprintf("Show incompatible (%d)", list.oldCount)
	switch {
	case a.serverListIsLoading():
		list.count = "Loading …"
	case a.serverListIsFailed():
		list.count = "List not loaded"
	default:
		list.count = fmt.Sprintf("%s, %s", countOf(servers, "server"), countOf(players, "player"))
	}
	name, _ := a.d.Prefs.Load().LastServer()
	list.lastName, _ = cutText(a.ctx, name, serverLastNameW, true)
}

func countOf(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return strconv.Itoa(n) + " " + what + "s"
}

// markFirstServer marks the last visited server, or the first in the list, when the program starts.
func (a *App) markFirstServer() {
	list := &a.lobby
	if list.isMarked {
		return
	}
	if _, last := a.d.Prefs.Load().LastServer(); last != "" && list.row(last) != nil {
		list.mark(last)
		return
	}
	if a.serverListIsLoading() {
		return
	}
	if first := list.next("", 1); first != "" {
		list.mark(first)
	}
}

// mark marks a server; "" marks none.
func (l *serverList) mark(id string) {
	l.isMarked = true
	if l.sel != id {
		l.sel, l.isOpen = id, false
	}
}

func (l *serverList) row(id string) *serverRow {
	for i := range l.rows {
		if r := &l.rows[i]; r.kind == serverRowServer && r.id == id {
			return r
		}
	}
	return nil
}

// next is the server steps rows from id, stopping at the ends of the list; with no such id it is the nearest end.
func (l *serverList) next(id string, steps int) string {
	var ids []string
	for i := range l.rows {
		if l.rows[i].kind == serverRowServer {
			ids = append(ids, l.rows[i].id)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	at := slices.Index(ids, id)
	switch {
	case at < 0 && steps > 0:
		at = 0
	case at < 0:
		at = len(ids) - 1
	default:
		at = min(max(at+steps, 0), len(ids)-1)
	}
	return ids[at]
}

// setSearch changes the search and marks the first server found.
func (a *App) setSearch(search string) {
	list := &a.lobby
	if search == list.search {
		return
	}
	list.search, list.scroll, list.isOpen = search, 0, false
	if strings.TrimSpace(search) == "" {
		list.wantShow = true
		return
	}
	a.layOutServers(list.key.w, list.key.isNarrow)
	list.mark(list.next("", 1))
}

// serverListBuilder puts the rows together from top to bottom.
type serverListBuilder struct {
	app      *App
	prefs    *config.Settings
	query    string
	w        int32
	isNarrow bool

	rows  []serverRow
	cards []serverCard
	y     int32
}

func (b *serverListBuilder) build() {
	b.y = 2
	list := &b.app.lobby
	saved := b.saved()
	public, old, hidden := b.public()
	isLoading, isFailed := list.key.isLoading, list.key.isFailed
	var visited []network.ServerEntry
	if isFailed {
		visited = b.visited()
	}
	found := len(saved) + len(public) + len(old) + len(visited)

	addSaved := func() {
		if b.query != "" && len(saved) == 0 && found > 0 {
			return
		}
		b.head(serverGroupSaved)
		b.openCard()
		b.servers(saved)
		h := b.rowH()
		if list.isByAddress {
			h = serverAddressH
		}
		b.add(serverRow{kind: serverRowAddressShare, h: h})
		b.closeCard()
	}
	addPublic := func() {
		switch {
		case isLoading:
			b.head(serverGroupLoading)
			b.openCard()
			b.add(serverRow{kind: serverRowLoading, h: b.rowH() * b.loadingRows()})
			b.closeCard()
		case isFailed:
			b.notice(serverRowFailed)
		default:
			b.head(serverGroupPublic)
			b.group(public)
		}
	}
	if b.prefs.PublicServersFirst {
		addPublic()
		addSaved()
	} else {
		addSaved()
		addPublic()
	}
	if len(visited) > 0 {
		b.head(serverGroupVisited)
		b.group(visited)
	}
	if len(old) > 0 {
		b.head(serverGroupOld)
		b.openCard()
		b.add(serverRow{kind: serverRowOwners, h: b.rowH()})
		b.servers(old)
		b.closeCard()
	}
	if b.query != "" && found == 0 && hidden == 0 {
		b.notice(serverRowNoMatch)
	}
	if b.query != "" && hidden > 0 {
		matches := "1 of them matches your search. Click to show."
		if hidden > 1 {
			matches = fmt.Sprintf("%d of them match your search. Click to show.", hidden)
		}
		b.openCard()
		b.add(serverRow{kind: serverRowHidden, h: b.rowH(), about: matches})
		b.closeCard()
	}
	b.y += serverCardGap
}

// saved is the saved servers that match the search, in the player's order.
func (b *serverListBuilder) saved() []network.ServerEntry {
	order := b.app.lobby.drag.order
	if !b.app.lobby.drag.isOn {
		order = order[:0:0]
		for i := range b.prefs.Favorites {
			order = append(order, b.prefs.Favorites[i].URL)
		}
	}
	found := b.matching(func(e *network.ServerEntry) bool { return e.SavedAs != "" })
	slices.SortStableFunc(found, func(x, y network.ServerEntry) int {
		return slices.Index(order, x.SavedAs) - slices.Index(order, y.SavedAs)
	})
	return found
}

// public is the servers of the public list that are not saved. hidden is how many incompatible ones are left out.
func (b *serverListBuilder) public() (joinable, old []network.ServerEntry, hidden int) {
	if b.app.lobby.key.isLoading || b.app.lobby.key.isFailed {
		return nil, nil, 0
	}
	joinable = b.matching(func(e *network.ServerEntry) bool { return e.SavedAs == "" && e.Joinable() })
	old = b.matching(func(e *network.ServerEntry) bool { return !e.Joinable() })
	if !b.app.lobby.showOld {
		return joinable, nil, len(old)
	}
	return joinable, old, 0
}

// visited is the remembered servers that are not saved, for when the public list is missing.
func (b *serverListBuilder) visited() []network.ServerEntry {
	var found []network.ServerEntry
	for i := range b.prefs.ServerVisits {
		visit := &b.prefs.ServerVisits[i]
		e, err := network.DirectEntry(visit.Name, visit.URL, "")
		if err != nil || b.prefs.IsFavorite(visit.URL) || !serverMatches(&e, b.query) {
			continue
		}
		if found = append(found, e); len(found) == serverVisitsShown {
			break
		}
	}
	return found
}

func (b *serverListBuilder) matching(isWanted func(*network.ServerEntry) bool) []network.ServerEntry {
	var found []network.ServerEntry
	for i := range b.app.servers {
		if e := &b.app.servers[i]; isWanted(e) && serverMatches(e, b.query) {
			found = append(found, *e)
		}
	}
	return found
}

func (b *serverListBuilder) rowH() int32 { return serverRowH(b.isNarrow) }

func (b *serverListBuilder) loadingRows() int32 {
	if b.isNarrow {
		return 9
	}
	return 15
}

func (b *serverListBuilder) head(group serverGroup) {
	b.rows = append(b.rows, serverRow{kind: serverRowHead, group: group, y: b.y, h: serverHeadH, card: -1})
	b.y += serverHeadH
}

func (b *serverListBuilder) openCard() {
	b.cards = append(b.cards, serverCard{y: b.y})
	b.y += serverCardEdge
}

func (b *serverListBuilder) closeCard() {
	card := &b.cards[len(b.cards)-1]
	b.y += serverCardEdge
	card.h = b.y - card.y
	b.y += serverCardGap
}

func (b *serverListBuilder) add(row serverRow) {
	row.y, row.card = b.y, len(b.cards)-1
	b.y += row.h
	b.rows = append(b.rows, row)
}

// notice adds a card with one message in it.
func (b *serverListBuilder) notice(kind serverRowKind) {
	b.y += serverCardGap
	b.openCard()
	b.add(serverRow{kind: kind, h: serverNoticeH})
	b.closeCard()
}

func (b *serverListBuilder) group(servers []network.ServerEntry) {
	if len(servers) == 0 {
		return
	}
	b.openCard()
	b.servers(servers)
	b.closeCard()
}

func (b *serverListBuilder) servers(servers []network.ServerEntry) {
	list := &b.app.lobby
	for i := range servers {
		row := serverRow{kind: serverRowServer, entry: servers[i], id: serverID(&servers[i]), h: b.rowH()}
		row.players = "–"
		if row.entry.Listed {
			row.players = strconv.Itoa(row.entry.Players)
		}
		row.visit, row.address = b.app.serverVisit(&row), serverAddress(&servers[i])
		switch {
		case list.editURL != "" && list.editURL == row.entry.SavedAs:
			row.h = serverEditH
			if b.isNarrow {
				row.h = serverEditNarrowH
			}
		case list.isOpen && list.sel == row.id:
			b.openText(&row)
		}
		b.add(row)
	}
}

// openText wraps the whole text of an opened server and makes the row as high as it needs.
func (b *serverListBuilder) openText(row *serverRow) {
	c := b.app.ctx
	cols := serverColumnsFor(0, b.w, b.isNarrow)
	text := tidyServerText(row.entry.Description)
	switch {
	case text != "":
	case row.entry.Listed:
		text = "This server has no text."
	default:
		text = "You saved this server. It is not in the public list."
	}
	_, w := cols.openText(b.isNarrow)
	nextLink := int32(0)
	for paragraph := range strings.SplitSeq(text, "\n") {
		room := serverTextLinesMax - len(row.lines)
		if room <= 0 {
			break
		}
		at := len(row.lines)
		lines := c.Text.Wrap(paragraph, w, room)
		row.lines = append(row.lines, lines...)
		row.links, nextLink = wrappedLinkSpans(row.links, lines, at, paragraph, strings.Join(lines, " "), nextLink)
	}
	for i := range row.links {
		link := &row.links[i]
		line := row.lines[link.row]
		link.x0, link.x1 = c.Text.Width(line[:link.lo]), c.Text.Width(line[:link.hi])
	}
	facts := serverFactsH
	if row.canEdit() {
		facts = serverFactsEditH
	}
	top := (b.rowH() - serverTextLineH) / 2
	if b.isNarrow {
		top = b.rowH()
	}
	row.h = top + int32(len(row.lines))*serverTextLineH + serverTextGap + facts + serverRowPad
}

// canEdit: the public list names its servers itself, so only the player's own can be changed.
func (r *serverRow) canEdit() bool { return r.entry.SavedAs != "" && !r.entry.Listed }

func (a *App) serverVisit(row *serverRow) string {
	visits := a.d.Prefs.Load().ServerVisits
	i := slices.IndexFunc(visits, func(v config.ServerVisit) bool { return v.URL == row.id || (v.URL == row.entry.SavedAs) })
	if i < 0 {
		return "Never visited"
	}
	return "Last visit: " + visitedWhen(a.wallNow(), time.Unix(visits[i].At, 0))
}

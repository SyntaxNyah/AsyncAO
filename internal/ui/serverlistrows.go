package ui

import (
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// The rows of the server list: where their columns are and how each kind of row is drawn.

const (
	serverButtonH       int32 = 25
	serverEdgeW         int32 = 4
	serverIcon          int32 = 16
	serverStarIcon      int32 = 17
	serverTickIcon      int32 = 8
	serverGripX         int32 = 9
	serverGripDot       int32 = 2
	serverGripStepX     int32 = 3
	serverGripStepY     int32 = 4
	serverLineInset     int32 = 12
	serverLoadingBarH   int32 = 8
	serverNameFieldW    int32 = 200
	serverAddressFieldW int32 = 280
	// serverHalfAboutMinW is the least room the grey text of a half of the connect and share row needs to be shown.
	serverHalfAboutMinW int32 = 80
	// serverDividerInset is the space above and below the line between the halves of that row.
	serverDividerInset int32 = 6
)

// serverSpan is a column of the list, in pixels from the left of the window.
type serverSpan struct{ x, w int32 }

func (s serverSpan) right() int32 { return s.x + s.w }

type serverColumns struct{ star, name, about, shield, players, button serverSpan }

func serverRowH(isNarrow bool) int32 {
	if isNarrow {
		return 30
	}
	return 32
}

// serverColumnsFor places the columns of a list that is w wide and starts at x.
func serverColumnsFor(x, w int32, isNarrow bool) serverColumns {
	const endPad = 5
	lead, gap, star, name, shield, players, button := int32(18), int32(10), int32(26), int32(230), int32(18), int32(58), int32(78)
	if isNarrow {
		lead, gap, star, name, shield, players, button = 16, 8, 24, 198, 16, 56, 68
	}
	var c serverColumns
	c.star = serverSpan{x + lead, star}
	c.name = serverSpan{c.star.right() + gap, name}
	c.button = serverSpan{x + w - endPad - button, button}
	c.players = serverSpan{c.button.x - gap - players, players}
	c.shield = serverSpan{c.players.x - gap - shield, shield}
	c.about = serverSpan{c.name.right() + gap, c.shield.x - 2*gap - c.name.right()}
	return c
}

// openText is where the text of an opened server goes: in its column, or under the name in a narrow window.
func (c serverColumns) openText(isNarrow bool) (x, w int32) {
	if isNarrow {
		return c.name.x, c.button.right() - c.name.x
	}
	return c.about.x, min(c.about.w, serverTextMaxW)
}

// drawServerRows draws the cards and rows that are in view. r is the whole content.
func (a *App) drawServerRows(r, view sdl.Rect, cols serverColumns, isNarrow bool) {
	c, list := a.ctx, &a.lobby
	inView := func(y, h int32) bool { return y < view.Y+view.H && y+h > view.Y }
	for i := range list.cards {
		card := &list.cards[i]
		if y := r.Y + card.y; inView(y, card.h) {
			c.Draw.RoundRect(sdl.Rect{X: r.X, Y: y, W: r.W, H: card.h}, a.wardRad(wardRadCard), serverCardEdge, lcCard, lcLine)
		}
	}
	for i := range list.rows {
		row := &list.rows[i]
		box := sdl.Rect{X: r.X, Y: r.Y + row.y, W: r.W, H: row.h}
		if !inView(box.Y, box.H) {
			continue
		}
		if row.kind == serverRowHead {
			a.drawServerHead(row.group, box, isNarrow)
			continue
		}
		card := &list.cards[row.card]
		p := serverPlace{box: box, card: sdl.Rect{X: r.X, Y: r.Y + card.y, W: r.W, H: card.h}, cols: cols, isNarrow: isNarrow}
		p.isFirst = i == 0 || list.rows[i-1].card != row.card
		p.isLast = i == len(list.rows)-1 || list.rows[i+1].card != row.card
		isUnderMarked := !p.isFirst && list.rows[i-1].kind == serverRowServer && list.rows[i-1].id == list.sel
		p.hasLine = !p.isFirst && !isUnderMarked
		a.drawServerRow(row, p)
	}
}

// serverPlace is where a row is drawn: its box inside the card it belongs to.
type serverPlace struct {
	box, card                          sdl.Rect
	cols                               serverColumns
	isNarrow, isFirst, isLast, hasLine bool
}

// fill colours a part of the row. At the ends of a card it keeps to the round corners.
func (p serverPlace) fill(a *App, part sdl.Rect, col sdl.Color) {
	c := a.ctx
	inner := sdl.Rect{X: p.card.X + serverCardEdge, Y: p.card.Y + serverCardEdge, W: p.card.W - 2*serverCardEdge, H: p.card.H - 2*serverCardEdge}
	if !p.isFirst && !p.isLast {
		part.X = max(part.X, inner.X)
		part.W = min(part.W, inner.W)
		c.Draw.Fill(part, col)
		return
	}
	prev := c.Draw.PushClip(part)
	c.Draw.FillRound(inner, a.wardRad(wardRadCard-serverCardEdge), col)
	c.Draw.PopClip(prev)
}

// edge draws the coloured edge at the left of the row.
func (p serverPlace) edge(a *App, col sdl.Color) {
	p.fill(a, sdl.Rect{X: p.card.X + serverCardEdge, Y: p.box.Y, W: serverEdgeW, H: p.box.H}, col)
}

// line draws the thin line between this row and the one above.
func (p serverPlace) line(a *App) {
	if p.hasLine {
		a.ctx.Draw.Fill(sdl.Rect{X: p.box.X + serverLineInset, Y: p.box.Y, W: p.box.W - 2*serverLineInset, H: 1}, lcLine)
	}
}

func (a *App) drawServerRow(row *serverRow, p serverPlace) {
	list := &a.lobby
	switch row.kind {
	case serverRowServer:
		if list.editURL != "" && list.editURL == row.entry.SavedAs {
			a.drawServerEdit(row, p)
			return
		}
		a.drawServer(row, p)
	case serverRowAddressShare:
		if list.isByAddress {
			a.drawAddressForm(p)
			return
		}
		a.drawAddressShareRow(row, p)
	case serverRowOwners:
		a.drawServerTool(uikit.ID("App.drawServerRow/drawServerTool/Is one of these yours?"), row, p, uikit.IconHelp, "Is one of these yours?", "How to update your server so that people can join it from here.", serverOwners)
	case serverRowHidden:
		a.drawServerTool(uikit.ID("App.drawServerRow/drawServerTool/Incompatible servers"), row, p, uikit.IconPlus, "Incompatible servers", row.about, serverShowOld)
	case serverRowLoading:
		a.drawServerLoading(p)
	case serverRowFailed:
		a.drawServerMessage(p, "The public list did not load", "The list server did not answer. Saved servers and connecting by address still work.", "Try again", serverReload)
	case serverRowNoMatch:
		a.drawServerMessage(p, "No server matches your search", "The search looks at names, texts and addresses.", "Clear the search", serverClearSearch)
	}
}

func (a *App) drawServerHead(group serverGroup, r sdl.Rect, isNarrow bool) {
	c, list, midY := a.ctx, &a.lobby, r.Y+r.H/2
	face, textY, x := c.Fonts.ChromeFace(), midY-a.wardLineH()/2, r.X+serverLineInset
	title, after, ink := "", "", wcSoft
	switch group {
	case serverGroupSaved:
		title, ink = "Saved", lcGold
		if len(a.d.Prefs.Load().Favorites) == 0 {
			after = "Click the star of a server to keep it here."
		}
		a.drawServerIcon(uikit.IconStarFull, sdl.Rect{X: x, Y: r.Y, W: serverSmallIcon, H: r.H}, serverSmallIcon, lcGold)
		x += serverSmallIcon + serverGap - 2
	case serverGroupPublic:
		title, ink = "Public", a.ward.accent
		if list.oldCount > 0 {
			a.drawShowOld(r, midY)
		}
	case serverGroupVisited:
		title, after = "Visited before", "Not saved."
	case serverGroupOld:
		title, ink, after = "Incompatible", wcDangerSoft, "AsyncAO cannot connect to their software."
		if isNarrow {
			after = "AsyncAO cannot connect to them."
		}
	case serverGroupLoading:
		after = "Loading the public list …"
	}
	if title != "" {
		c.Text.LabelClippedFont(face, x, textY, r.W, title, ink, true)
		w, _ := c.Text.FontWidth(face, title, true)
		x += w + serverGap
	}
	c.Text.LabelClipped(x, textY, r.X+r.W-x, after, lcDim)
}

// drawShowOld draws the tick box for the incompatible servers at the right of the heading.
func (a *App) drawShowOld(r sdl.Rect, midY int32) {
	list := &a.lobby
	x := r.X + r.W - serverGap - serverCheckW(a.ctx, list.oldLabel)
	if a.serverCheck(uikit.ID("App.drawShowOld/serverCheck"), x, midY, list.oldLabel, list.showOld, lcDim) {
		list.press(serverShowOld, nil)
	}
	a.ctx.Tips.Tooltip(sdl.Rect{X: x, Y: r.Y, W: r.X + r.W - x, H: r.H}, "Servers that only take old connections, which AsyncAO cannot make")
}

// isBusy reports whether somebody is on the server.
func (r *serverRow) isBusy() bool { return r.entry.Listed && r.entry.Players > 0 }

// cutRow cuts a row's texts to their columns, the first time it is drawn.
func (a *App) cutRow(row *serverRow, cols serverColumns, isNarrow bool) {
	if row.isCut {
		return
	}
	row.isCut = true
	c, query := a.ctx, strings.ToLower(strings.TrimSpace(a.lobby.search))
	row.name, row.nameIsCut = cutText(c, strings.Join(strings.Fields(row.entry.Name), " "), cols.name.w, row.isBusy())
	row.nameHit = foundSpan(c, row.name, query, row.isBusy())
	row.about, _ = cutText(c, a.aboutServer(row, isNarrow), cols.about.w, false)
	row.aboutHit = foundSpan(c, row.about, query, false)
}

func (a *App) drawServer(row *serverRow, p serverPlace) {
	c, list, face := a.ctx, &a.lobby, a.ctx.Fonts.ChromeFace()
	a.cutRow(row, p.cols, p.isNarrow)
	// top is the line that every row has; an opened one goes on below it.
	top := sdl.Rect{X: p.box.X, Y: p.box.Y, W: p.box.W, H: serverRowH(p.isNarrow)}
	midY, textY := top.Y+top.H/2, top.Y+(top.H-a.wardLineH())/2
	isMarked, isOld, isBusy := row.id == list.sel, !row.entry.Joinable(), row.isBusy()
	isOpen := isMarked && row.lines != nil
	isDragged := list.drag.isOn && list.drag.url == row.entry.SavedAs

	a.drawServerBack(row, p, isMarked, isDragged)
	if (isDragged || c.Input.Hovering(p.box)) && list.canDrag(row) {
		a.drawServerGrip(p.box.X+serverGripX, midY)
	}

	tab := -1
	if len(a.tabs) > 0 {
		tab = a.serverTab(row.id)
	}
	ink, aboutInk, playersInk := wcSoft, lcDim, lcDim
	switch {
	case isOld:
		ink = lcDim
	case isBusy:
		ink, playersInk = wcText, a.ward.accent
	}
	if isMarked {
		aboutInk = wcSoft
	}
	a.drawServerName(row, p.cols.name, textY, ink, tab >= 0)
	if row.nameIsCut {
		c.Tips.Tooltip(sdl.Rect{X: p.cols.name.x, Y: top.Y, W: p.cols.name.w, H: top.H}, row.entry.Name)
	}
	if !isOpen || p.isNarrow {
		c.Text.LabelClipped(p.cols.about.x, textY, p.cols.about.w, row.about, aboutInk)
		a.drawFound(p.cols.about.x, textY, row.about, row.aboutHit, false)
	}
	playersW, _ := c.Text.FontWidth(face, row.players, isBusy)
	c.Text.LabelClippedFont(face, p.cols.players.right()-playersW, textY, p.cols.players.w, row.players, playersInk, isBusy)

	isTaken := false // a button of the row took the click
	if !isOld {
		a.drawServerShield(row.entry.Security() == network.SecurityWSS, sdl.Rect{X: p.cols.shield.x, Y: top.Y, W: p.cols.shield.w, H: top.H})
		isTaken = a.drawServerStar(row, sdl.Rect{X: p.cols.star.x, Y: top.Y, W: p.cols.star.w, H: top.H})
		label, look, isBold := "Join", a.joinLook(), true
		if isMarked {
			look = a.strongLook()
		}
		switch {
		case a.isJoining(row.id):
			label, look, isBold = "Joining…", a.joiningLook(), false
		case tab >= 0 && !list.isForNewTab:
			label = "Go to"
		}
		if a.serverButton(uikit.ID("App.drawServer/serverButton"), sdl.Rect{X: p.cols.button.x, Y: midY - serverButtonH/2, W: p.cols.button.w, H: serverButtonH}, label, look, isBold) {
			list.press(serverJoin, &row.entry)
			isTaken = true
		}
	}
	if isOpen {
		a.drawOpenServer(row, p, top)
	}
	if !isTaken && c.Input.Pressable(uikit.ID("App.drawServer/top"), top, uikit.PressOpts{}).Clicked {
		list.press(serverMark, &row.entry)
	}
}

func (a *App) drawServerBack(row *serverRow, p serverPlace, isMarked, isDragged bool) {
	c := a.ctx
	switch {
	case isDragged:
		p.fill(a, p.box, lcHover)
	case isMarked:
		p.fill(a, p.box, mixColor(lcCard, a.ward.accent, serverMixMarked))
	case c.Input.Hovering(p.box):
		p.fill(a, p.box, lcHover)
	}
	p.hasLine = p.hasLine && !isMarked
	p.line(a)
	p.edge(a, serverSecurityColor(&row.entry))
	if isDragged {
		c.Draw.Border(sdl.Rect{X: p.box.X + serverCardEdge, Y: p.box.Y, W: p.box.W - 2*serverCardEdge, H: p.box.H}, a.ward.accent)
	}
}

// isServerGrip reports whether the mouse is on the part of a row that moves it: not on its buttons or opened text.
func (a *App) isServerGrip(row *serverRow, view sdl.Rect, top int32) bool {
	c, key := a.ctx, &a.lobby.key
	pad := (view.W - key.w) / 2
	cols := serverColumnsFor(pad, key.w, key.isNarrow)
	mx, my := c.Input.PressPos()
	isOnButton := (mx >= cols.star.x && mx < cols.star.right()) || mx >= cols.button.x
	return mx >= pad && !isOnButton && my < top+row.y+serverRowH(key.isNarrow)
}

func (a *App) drawServerGrip(x, midY int32) {
	for col := range int32(2) {
		for row := range int32(3) {
			a.ctx.Draw.Fill(sdl.Rect{X: x + col*serverGripStepX, Y: midY - serverGripStepY - 1 + row*serverGripStepY, W: serverGripDot, H: serverGripDot}, lcDim)
		}
	}
}

func (a *App) drawServerStar(row *serverRow, r sdl.Rect) bool {
	c := a.ctx
	icon, ink, hint := uikit.IconStar, lcStar, "Save, so that it stays on top"
	if row.entry.SavedAs != "" {
		icon, ink, hint = uikit.IconStarFull, lcGold, "Saved. Click to remove"
	} else if c.Input.Hovering(r) {
		ink = lcGold
	}
	a.drawServerIcon(icon, r, serverStarIcon, ink)
	c.Tips.Tooltip(r, hint)
	if !c.Input.Pressable(uikit.ID("App.drawServerStar/r"), r, uikit.PressOpts{}).Clicked {
		return false
	}
	a.lobby.press(serverStar, &row.entry)
	return true
}

func (a *App) drawServerName(row *serverRow, col serverSpan, textY int32, ink sdl.Color, isInTab bool) {
	const tag = "open"
	c, face, w := a.ctx, a.ctx.Fonts.ChromeFace(), col.w
	if isInTab {
		nameW, _ := c.Text.FontWidth(face, row.name, row.isBusy())
		w = min(nameW, col.w-c.Text.Width(tag)-serverGap)
		c.Text.Label(col.x+w+serverGap, textY, tag, a.serverPale())
	}
	c.Text.LabelClippedFont(face, col.x, textY, w, row.name, ink, row.isBusy())
	a.drawFound(col.x, textY, row.name, row.nameHit, row.isBusy())
}

// drawFound draws the searched part of a text again, in the highlight colour.
func (a *App) drawFound(x, y int32, text string, hit textSpan, isBold bool) {
	if hit.x1 <= hit.x0 {
		return
	}
	c := a.ctx
	prev := c.Draw.PushClip(sdl.Rect{X: x + hit.x0, Y: y, W: hit.x1 - hit.x0, H: a.wardLineH()})
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, y, hit.x1, text, a.ward.accent, isBold)
	c.Draw.PopClip(prev)
}

func (a *App) drawServerShield(isEncrypted bool, r sdl.Rect) {
	if !isEncrypted {
		a.drawServerIcon(uikit.IconShield, r, serverIcon, lcYellow)
		a.ctx.Tips.Tooltip(r, "The connection is not encrypted. You can still join.")
		return
	}
	a.drawServerIcon(uikit.IconShieldFull, r, serverIcon, lcGreen)
	a.drawServerIcon(uikit.IconCheck, r, serverTickIcon, lcPanel)
	a.ctx.Tips.Tooltip(r, "The connection is encrypted")
}

// drawOpenServer draws the whole text of an opened server and the facts below it.
func (a *App) drawOpenServer(row *serverRow, p serverPlace, top sdl.Rect) {
	c := a.ctx
	x, w := p.cols.openText(p.isNarrow)
	y := top.Y + (top.H-serverTextLineH)/2
	if p.isNarrow {
		y = top.Y + top.H
	}
	for i, line := range row.lines {
		a.drawServerTextLine(uikit.ID("App.drawOpenServer/drawServerTextLine").At(i), x, y, w, int32(i), line, row.links)
		y += serverTextLineH
	}
	y += serverTextGap
	factsH := serverFactsH
	if row.canEdit() {
		factsH = serverFactsEditH
	}
	textY := y + (factsH-a.wardLineH())/2
	security, ink := "Not encrypted", lcYellow
	switch row.entry.Security() {
	case network.SecurityWSS:
		security, ink = "Encrypted", lcGreen
	case network.SecurityLegacyTCP:
		security, ink = "Incompatible", wcDangerSoft
	}
	x += c.Text.Label(x, textY, row.address, lcDim) + serverFactsGap
	x += c.Text.Label(x, textY, security, ink) + serverFactsGap
	x += c.Text.Label(x, textY, row.visit, lcDim) + serverFactsGap
	if row.canEdit() {
		const edit = "Edit"
		if a.serverButton(uikit.ID("App.drawOpenServer/serverButton"), sdl.Rect{X: x, Y: y, W: a.serverButtonW(edit), H: factsH}, edit, a.outlineLook(false), false) {
			a.lobby.press(serverEdit, &row.entry)
		}
	}
}

// drawServerTextLine draws one line of a server's text. Its links are in the highlight colour and open on a click.
func (a *App) drawServerTextLine(id uikit.WidgetID, x, y, maxW, line int32, text string, links []linkSpan) {
	c, drawn := a.ctx, int32(0)
	for i := range links {
		link := &links[i]
		if link.row != line || link.x0 >= maxW {
			continue
		}
		end := min(link.x1, maxW)
		a.drawServerTextPart(x, y, maxW, drawn, link.x0, text, wcSoft)
		a.drawServerTextPart(x, y, maxW, link.x0, end, text, a.ward.accent)
		if r := (sdl.Rect{X: x + link.x0, Y: y, W: end - link.x0, H: serverTextLineH}); c.Input.Hovering(r) {
			c.Draw.Fill(sdl.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 1}, a.ward.accent)
			c.Tips.Tooltip(r, link.url)
			if c.Input.Pressable(id.With("r").At(i), r, uikit.PressOpts{}).Clicked {
				a.openBrowser(schemeForOpen(link.url))
			}
		}
		drawn = end
	}
	a.drawServerTextPart(x, y, maxW, drawn, maxW, text, wcSoft)
}

// drawServerTextPart draws the pixels lo to hi of a text. It is laid out as a whole, so that the parts line up.
func (a *App) drawServerTextPart(x, y, maxW, lo, hi int32, text string, ink sdl.Color) {
	if hi <= lo {
		return
	}
	c := a.ctx
	prev := c.Draw.PushClip(sdl.Rect{X: x + lo, Y: y, W: hi - lo, H: serverTextLineH})
	c.Text.LabelClipped(x, y+(serverTextLineH-a.wardLineH())/2, maxW, text, ink)
	c.Draw.PopClip(prev)
}

// drawServerTool draws a row that is not a server but does something.
func (a *App) drawServerTool(id uikit.WidgetID, row *serverRow, p serverPlace, icon uikit.Icon, title, about string, do serverAction) {
	c, ink := a.ctx, a.serverPale()
	if c.Input.Hovering(p.box) {
		p.fill(a, p.box, lcHover)
		ink = wcText
	}
	a.drawServerToolText(row, p, icon, title, about, ink, a.ward.accent)
	if c.Input.Pressable(id.With("p.box"), p.box, uikit.PressOpts{}).Clicked {
		a.lobby.press(do, nil)
	}
}

func (a *App) drawServerToolText(row *serverRow, p serverPlace, icon uikit.Icon, title, about string, ink, mark sdl.Color) {
	if !row.isCut {
		row.isCut = true
		row.name, _ = cutText(a.ctx, title, p.cols.name.w, false)
		row.about, _ = cutText(a.ctx, about, p.cols.about.w, false)
	}
	a.drawToolFace(row, p, icon, ink, mark)
}

// drawToolFace draws what a row that does something has in its columns: the line above it, the edge, the icon, and its
// cut name and text.
func (a *App) drawToolFace(row *serverRow, p serverPlace, icon uikit.Icon, ink, mark sdl.Color) {
	c, textY := a.ctx, p.box.Y+(p.box.H-a.wardLineH())/2
	p.line(a)
	p.edge(a, a.serverCalm())
	a.drawServerIcon(icon, sdl.Rect{X: p.cols.star.x, Y: p.box.Y, W: p.cols.star.w, H: p.box.H}, serverIcon, mark)
	c.Text.LabelClipped(p.cols.name.x, textY, p.cols.name.w, row.name, ink)
	c.Text.LabelClipped(p.cols.about.x, textY, p.cols.about.w, row.about, lcDim)
}

// addressShareHalves is where the parts of the row for connecting by address and sharing saved servers are. The
// middle of the row splits it: the left half opens the form for connecting, the right half shares.
type addressShareHalves struct {
	left, divider    sdl.Rect
	shareIcon        sdl.Rect
	shareTextX       int32
	shareTextRight   int32
	exportR, importR sdl.Rect
}

// splitAddressShare places the halves in a row. Export is left out when there is nothing saved to export.
func splitAddressShare(p serverPlace, hasSaved bool) addressShareHalves {
	mid := p.box.X + p.box.W/2
	var h addressShareHalves
	h.left = sdl.Rect{X: p.box.X, Y: p.box.Y, W: mid - p.box.X, H: p.box.H}
	h.divider = sdl.Rect{X: mid, Y: p.box.Y + serverDividerInset, W: 1, H: p.box.H - 2*serverDividerInset}
	h.shareIcon = sdl.Rect{X: mid + serverGap, Y: p.box.Y, W: p.cols.star.w, H: p.box.H}
	h.shareTextX = h.shareIcon.X + h.shareIcon.W + serverGap
	h.importR = sdl.Rect{X: p.cols.button.x, Y: p.box.Y + (p.box.H-serverButtonH)/2, W: p.cols.button.w, H: serverButtonH}
	h.shareTextRight = h.importR.X - serverGap
	if hasSaved {
		h.exportR = h.importR
		h.exportR.X = h.importR.X - serverGap - h.importR.W
		h.shareTextRight = h.exportR.X - serverGap
	}
	return h
}

// cutAddressShare cuts the texts of both halves to the room they have, the first time the row is drawn. The grey text
// of a half is left out when it has too little room to be read.
func (a *App) cutAddressShare(row *serverRow, p serverPlace, half addressShareHalves, hasSaved bool) {
	c := a.ctx
	row.isCut = true
	leftRight := half.left.X + half.left.W - serverGap
	row.name, _ = cutText(c, "Connect by address", max(min(p.cols.name.w, leftRight-p.cols.name.x), 0), false)
	row.about = ""
	if room := leftRight - p.cols.about.x; room >= serverHalfAboutMinW {
		row.about, _ = cutText(c, "A friend's server or your own.", room, false)
	}
	title, about := "Import servers", "Add servers a friend sent as text."
	if hasSaved {
		title, about = "Share saved servers", "Copy as text, or add a friend's."
	}
	shareRoom := max(half.shareTextRight-half.shareTextX, 0)
	row.shareName, _ = cutText(c, title, shareRoom, false)
	row.shareNameW, _ = c.Text.FontWidth(c.Fonts.ChromeFace(), row.shareName, false)
	row.shareAbout = ""
	if room := shareRoom - row.shareNameW - serverGap; room >= serverHalfAboutMinW {
		row.shareAbout, _ = cutText(c, about, room, false)
	}
}

// drawAddressShareRow draws the row with two halves: connecting by address on the left, and on the right copying the
// saved servers as text and adding the ones of such a text.
func (a *App) drawAddressShareRow(row *serverRow, p serverPlace) {
	c, list := a.ctx, &a.lobby
	hasSaved := len(a.d.Prefs.Load().Favorites) > 0
	half := splitAddressShare(p, hasSaved)
	if !row.isCut {
		a.cutAddressShare(row, p, half, hasSaved)
	}
	ink := a.serverPale()
	if c.Input.Hovering(half.left) {
		p.fill(a, half.left, lcHover)
		ink = wcText
	}
	a.drawToolFace(row, p, uikit.IconPlus, ink, a.ward.accent)
	if c.Input.Pressable(uikit.ID("App.drawAddressShareRow/half.left"), half.left, uikit.PressOpts{}).Clicked {
		list.press(serverByAddress, nil)
	}

	c.Draw.Fill(half.divider, lcLine)
	textY := p.box.Y + (p.box.H-a.wardLineH())/2
	a.drawServerIcon(uikit.IconShare, half.shareIcon, serverIcon, a.ward.accent)
	c.Text.LabelClipped(half.shareTextX, textY, half.shareTextRight-half.shareTextX, row.shareName, wcSoft)
	aboutX := half.shareTextX + row.shareNameW + serverGap
	c.Text.LabelClipped(aboutX, textY, half.shareTextRight-aboutX, row.shareAbout, lcDim)
	if hasSaved && a.serverButton(uikit.ID("App.drawAddressShareRow/serverButton/Export"), half.exportR, "Export", a.outlineLook(false), false) {
		list.press(serverExport, nil)
	}
	if a.serverButton(uikit.ID("App.drawAddressShareRow/serverButton/Import"), half.importR, "Import", a.outlineLook(false), false) {
		list.press(serverImport, nil)
	}
}

// followScheme ticks or clears Encrypted when the typed address says it itself.
func followScheme(address string, isSecure *bool) {
	scheme, _, has := strings.Cut(address, "://")
	switch {
	case !has:
	case strings.EqualFold(scheme, "wss"):
		*isSecure = true
	case strings.EqualFold(scheme, "ws"):
		*isSecure = false
	}
}

func (a *App) drawFormBack(p serverPlace) {
	p.fill(a, p.box, mixColor(lcCard, a.ward.accent, serverMixForm))
	p.edge(a, a.serverCalm())
}

// drawAddressForm draws the opened row for connecting by address.
func (a *App) drawAddressForm(p serverPlace) {
	const encrypted, save, connect, joining = "Encrypted", "Save", "Connect", "Joining…"
	c, list, midY := a.ctx, &a.lobby, p.box.Y+p.box.H/2
	a.drawFormBack(p)
	isJoining := a.isJoining(list.addressURL)
	label, look := connect, a.strongLook()
	if isJoining {
		label, look = joining, a.joiningLook()
	}
	connectW, saveW, checkW := max(a.serverButtonW(connect), a.serverButtonW(joining)), a.serverButtonW(save), serverCheckW(c, encrypted)
	x := p.cols.star.x
	room := p.box.X + p.box.W - x - checkW - connectW - saveW - serverBarButtonH - 7*serverGap
	field := sdl.Rect{X: x, Y: midY - serverFormButtonH/2, W: min(serverAddressFieldW, room*3/5), H: serverFormButtonH}
	address, enter := a.serverField(serverAddressID, field, list.address, "127.0.0.1:50001", isJoining)
	if address != list.address {
		list.address = address
		followScheme(address, &list.isAddressSecure)
	}
	field.X += field.W + serverGap
	field.W = min(serverNameFieldW, room-field.W)
	name, enterName := a.serverField(serverAddressNameID, field, list.addressName, "Name, to save it", isJoining)
	list.addressName = name
	x = field.X + field.W + 2*serverGap
	if a.serverCheck(uikit.ID("App.drawAddressForm/serverCheck"), x, midY, encrypted, list.isAddressSecure, wcSoft) && !isJoining {
		list.isAddressSecure = !list.isAddressSecure
	}
	x += checkW + 2*serverGap
	if a.serverButton(uikit.ID("App.drawAddressForm/serverButton"), sdl.Rect{X: x, Y: field.Y, W: connectW, H: field.H}, label, look, false) || enter || enterName {
		c.Input.TakeEnter()
		list.press(serverConnect, nil)
	}
	x += connectW + serverGap
	if a.serverButton(uikit.ID("App.drawAddressForm/serverButton"), sdl.Rect{X: x, Y: field.Y, W: saveW, H: field.H}, save, a.outlineLook(false), false) && !isJoining {
		list.press(serverSaveAddress, nil)
	}
	a.serverClose(uikit.ID("App.drawAddressForm/serverClose"), p.box.X+p.box.W-serverBarButtonH-serverGap/2, midY, serverByAddress)
}

// drawServerEdit draws the form that changes a saved server, in place of its row.
func (a *App) drawServerEdit(row *serverRow, p serverPlace) {
	const encrypted, save, cancel, remove = "Encrypted", "Save", "Cancel", "Remove"
	c, list := a.ctx, &a.lobby
	a.drawFormBack(p)
	midY, x, right := p.box.Y+serverEditH/2, p.cols.star.x, p.box.X+p.box.W-serverLineInset
	saveW, cancelW, removeW, checkW := a.serverButtonW(save), a.serverButtonW(cancel), a.serverButtonW(remove), serverCheckW(c, encrypted)
	room := right - x - checkW - 3*serverGap
	if !p.isNarrow {
		room -= saveW + cancelW + removeW + 4*serverGap
	}
	field := sdl.Rect{X: x, Y: midY - serverFormButtonH/2, W: min(serverNameFieldW, room*2/5), H: serverFormButtonH}
	name, enterName := a.serverField(serverEditNameID, field, list.editName, "Name", false)
	list.editName = name
	field.X += field.W + serverGap
	field.W = min(serverAddressFieldW, room-field.W)
	address, enter := a.serverField(serverEditAddressID, field, list.editAddress, "127.0.0.1:50001", false)
	if address != list.editAddress {
		list.editAddress = address
		followScheme(address, &list.isEditSecure)
	}
	checkX := field.X + field.W + 2*serverGap
	if a.serverCheck(uikit.ID("App.drawServerEdit/serverCheck"), checkX, midY, encrypted, list.isEditSecure, wcSoft) {
		list.isEditSecure = !list.isEditSecure
	}
	button := sdl.Rect{X: checkX + checkW + 2*serverGap, Y: field.Y, W: saveW, H: field.H}
	if p.isNarrow {
		button.X, button.Y = x, p.box.Y+serverEditNarrowH-serverRowPad-field.H
	}
	if a.serverButton(uikit.ID("App.drawServerEdit/serverButton"), button, save, a.strongLook(), false) || enter || enterName {
		c.Input.TakeEnter()
		list.press(serverEditSave, &row.entry)
	}
	button.X, button.W = button.X+button.W+serverGap, cancelW
	if a.serverButton(uikit.ID("App.drawServerEdit/serverButton"), button, cancel, a.outlineLook(false), false) {
		list.press(serverEditCancel, nil)
	}
	button.X, button.W = right-removeW, removeW
	look := a.outlineLook(false)
	look.ink, look.hoverEdge = wcDangerSoft, wcDanger
	if a.serverButton(uikit.ID("App.drawServerEdit/serverButton"), button, remove, look, false) {
		list.press(serverRemove, &row.entry)
	}
}

// drawServerLoading draws grey bars where the servers will be.
func (a *App) drawServerLoading(p serverPlace) {
	c, rowH, cols := a.ctx, serverRowH(p.isNarrow), p.cols
	for i := int32(0); i*rowH < p.box.H; i++ {
		y := p.box.Y + i*rowH
		if i > 0 {
			c.Draw.Fill(sdl.Rect{X: p.box.X + serverLineInset, Y: y, W: p.box.W - 2*serverLineInset, H: 1}, lcLine)
		}
		// Different widths, so that it looks like text.
		nameW, aboutW := 95+i*37%65, cols.about.w*(38+i*29%55)/wardPercent
		for _, bar := range [...]serverSpan{{cols.star.x + 7, 12}, {cols.name.x, nameW}, {cols.about.x, aboutW}, {cols.players.right() - 14, 14}, {cols.button.x + 19, 40}} {
			c.Draw.FillRound(sdl.Rect{X: bar.x, Y: y + (rowH-serverLoadingBarH)/2, W: bar.w, H: serverLoadingBarH}, a.wardRad(wardRadBadge), lcLoading)
		}
	}
}

// drawServerMessage draws a card with a message and one button.
func (a *App) drawServerMessage(p serverPlace, title, text, label string, do serverAction) {
	c, midY, lineH := a.ctx, p.box.Y+p.box.H/2, a.wardLineH()
	x, w := p.box.X+serverBarGap, a.serverButtonW(label)
	button := sdl.Rect{X: p.box.X + p.box.W - serverBarGap - w, Y: midY - serverFormButtonH/2, W: w, H: serverFormButtonH}
	c.Text.LabelClippedFont(c.Fonts.ChromeFace(), x, midY-lineH-1, button.X-x, title, wcText, true)
	c.Text.LabelClipped(x, midY+1, button.X-serverGap-x, text, lcDim)
	if a.serverButton(uikit.ID("App.drawServerMessage/serverButton"), button, label, a.strongLook(), false) {
		a.lobby.press(do, nil)
	}
}

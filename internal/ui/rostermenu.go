package ui

// The player-row action menu: every single-player action lives in one anchored popup, opened by the row's "…" button or
// a right-click, so the rows stay two lanes tall at high text zoom. Esc closes it.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// rosterMenuKind enumerates the single-player actions the menu can carry.
type rosterMenuKind int

const (
	rosterActMessage    rosterMenuKind = iota // open a DM thread in the Group Chat panel
	rosterActPair                             // direct "/pair <uid>"
	rosterActPairManual                       // no live UID → the manual-UID pair popup
	rosterActFollow                           // start/stop trailing this player's area moves
	rosterActCopyUID
	rosterActCopyIPID
	rosterActIgnore // ignore/unignore (showname-else-char key)
)

// rosterMenuItem is one menu row: a kind plus its label, resolved at open since any action closes the menu.
type rosterMenuItem struct {
	kind  rosterMenuKind
	label string
}

var rosterMenuInputID = uikit.ID("App.drawRosterMenu")

const (
	rosterMenuBtnW  = int32(28) // the per-row "…" trigger
	rosterMenuItemH = int32(26)
	rosterMenuPadX  = int32(10)
	rosterMenuMinW  = int32(150)
)

// hasRosterMenu reports whether a row gets the "…" trigger; loose on purpose, openRosterMenu builds the real items.
func hasRosterMenu(p *areaPlayer) bool {
	return p.uid != "" || p.name != ""
}

// openRosterMenu snapshots the row, builds the applicable items and opens the menu preferring `at` (the draw clamps).
// The areaPlayer is copied by value: the roster can refresh while open, and a live index could hit the wrong player.
func (a *App) openRosterMenu(p *areaPlayer, isMe, isSpec bool, at sdl.Point) {
	items := a.activeScreen().rosterMenuItems[:0]
	fk := p.showname
	if fk == "" {
		fk = p.name
	}
	// Message (PM) works for any player; spectators are excluded since DM threads key on character name.
	if !isSpec && p.name != "" && a.activeState().sess != nil {
		items = append(items, rosterMenuItem{rosterActMessage, "Message (PM)"})
	}
	if !a.panelHidden(rosterBtnPair) {
		switch {
		case p.uid != "":
			items = append(items, rosterMenuItem{rosterActPair, "Pair"})
		case !isSpec && p.name != "":
			items = append(items, rosterMenuItem{rosterActPairManual, "Pair… (enter UID)"})
		}
	}
	// Follow rides the header's Follow toggle (default OFF: no follow affordances).
	if a.activeScreen().followShow && p.uid != "" {
		fl := "Follow"
		if a.activeScreen().followUID == p.uid {
			fl = "Unfollow"
		}
		items = append(items, rosterMenuItem{rosterActFollow, fl})
	}
	if p.uid != "" && !a.panelHidden(rosterBtnUID) {
		items = append(items, rosterMenuItem{rosterActCopyUID, "Copy UID"})
	}
	// IPID is mod-only server data; its presence is the authorization.
	if p.ipid != "" && !a.panelHidden(rosterBtnIPID) {
		items = append(items, rosterMenuItem{rosterActCopyIPID, "Copy IPID"})
	}
	if fk != "" && a.activeState().serverKey != "" && !a.panelHidden(rosterBtnIgnore) {
		il := "Ignore"
		if a.d.Prefs.Load().ServerIgnoreMatch(a.activeState().serverKey, fk) {
			il = "Unignore"
		}
		items = append(items, rosterMenuItem{rosterActIgnore, il})
	}
	a.activeScreen().rosterMenuItems = items
	if len(items) == 0 {
		return // nothing applicable (every action hidden in the UI… popup)
	}
	a.activeScreen().rosterMenuP = *p
	a.activeScreen().rosterMenuMe = isMe
	a.activeScreen().rosterMenuAt = at
	a.activeScreen().rosterMenuTab = a.activeTab
	a.activeScreen().rosterMenuOpen = true
}

// rosterMenuFrame publishes the open menu before the screen and keeps an outside press from clicking through.
func (a *App) rosterMenuFrame(w, h int32) {
	s := a.activeScreen()
	live := a.screen == ScreenCourtroom && !a.gifExporting && !a.replaying &&
		!a.makerOpen && a.activeTab == s.rosterMenuTab
	if s.rosterMenuOpen && !live {
		s.rosterMenuOpen = false
	}
	if !s.rosterMenuOpen {
		return
	}
	c := a.ctx
	if c.Layers.ModalOpen() {
		s.rosterMenuOpen = false
		return
	}
	panel := a.rosterMenuRect(w, h)
	c.Layers.Push(uikit.LayerPopover, rosterMenuInputID, panel)
	defer c.Layers.Pop()
	if c.Input.TakePressOutside(panel) {
		s.rosterMenuOpen = false
		c.Input.TakeClick()
	}
	if c.Input.RightClicked() && !c.Input.Hovering(panel) {
		s.rosterMenuOpen = false
		c.Input.TakeRightClick()
	}
}

// rosterMenuRect is the open menu's clamped on-screen panel.
func (a *App) rosterMenuRect(w, h int32) sdl.Rect {
	c := a.ctx
	mw := rosterMenuMinW
	for _, it := range a.activeScreen().rosterMenuItems {
		if lw := c.Text.Width(it.label) + 2*rosterMenuPadX; lw > mw {
			mw = lw
		}
	}
	mh := int32(len(a.activeScreen().rosterMenuItems))*rosterMenuItemH + 8
	x := value.Clamp(a.activeScreen().rosterMenuAt.X, pad, max(pad, w-mw-pad))
	y := value.Clamp(a.activeScreen().rosterMenuAt.Y, pad, max(pad, h-mh-pad))
	return sdl.Rect{X: x, Y: y, W: mw, H: mh}
}

// drawRosterMenu paints the open menu. An item click acts on the snapshot and closes; a click elsewhere closes.
func (a *App) drawRosterMenu(w, h int32) {
	if !a.activeScreen().rosterMenuOpen {
		return
	}
	c := a.ctx
	if c.Layers.ModalOpen() {
		return
	}
	panel := a.rosterMenuRect(w, h)
	c.Layers.Push(uikit.LayerPopover, rosterMenuInputID, panel)
	defer c.Layers.Pop()
	if c.Layers.EscFor(rosterMenuInputID) {
		a.activeScreen().rosterMenuOpen = false
		return
	}
	c.Draw.Fill(panel, uikit.ColBackground)
	c.Draw.Border(panel, uikit.ColAccent)
	y := panel.Y + 4
	for i := range a.activeScreen().rosterMenuItems {
		it := &a.activeScreen().rosterMenuItems[i]
		row := sdl.Rect{X: panel.X + 2, Y: y, W: panel.W - 4, H: rosterMenuItemH - 2}
		press := c.Input.Pressable(rosterMenuInputID.With("row").At(i), row, uikit.PressOpts{})
		if press.Hover {
			c.Draw.Fill(row, uikit.ColPanelHi)
		}
		if press.Clicked {
			a.rosterMenuAct(it.kind)
			a.activeScreen().rosterMenuOpen = false
			c.Input.TakeClick()
			return
		}
		c.Text.LabelClipped(row.X+rosterMenuPadX-2, row.Y+4, row.W-2*rosterMenuPadX+4, it.label, uikit.ColText)
		y += rosterMenuItemH
	}
	c.Input.Pressable(rosterMenuInputID.With("panel"), panel, uikit.PressOpts{})
	// Click-away (or a fresh right-click) closes; the fence kept the press from reaching anything underneath.
	if c.Input.TakePressOutside(panel) {
		a.activeScreen().rosterMenuOpen = false
		c.Input.TakeClick()
	}
	if c.Input.RightClicked() && !c.Input.Hovering(panel) {
		a.activeScreen().rosterMenuOpen = false
		c.Input.TakeRightClick()
	}
}

// rosterMenuAct performs one menu action against the opened row's snapshot.
func (a *App) rosterMenuAct(kind rosterMenuKind) {
	p := &a.activeScreen().rosterMenuP
	fk := p.showname
	if fk == "" {
		fk = p.name
	}
	display := rosterName(p)
	switch kind {
	case rosterActMessage:
		// Open the Group Chat panel on this player's DM thread (keyed by character name); it rides the server's /pm.
		a.activeScreen().showMessages = true
		a.activeScreen().msgSel = p.name
		a.activeScreen().msgSelGroup = 0
		a.activeScreen().msgGroupManage = false
		a.ctx.Focus.Request(uikit.ID("msgcompose"))
	case rosterActPair:
		a.queueOOCLines([]string{"/pair " + p.uid}) // we have the UID — no popup needed
		a.warnLine = clampLine("Sent /pair " + p.uid + " — " + display)
		a.warnAt = a.now()
	case rosterActPairManual:
		a.openPairPopup(p.name)
	case rosterActFollow:
		a.toggleFollow(p.uid)
	case rosterActCopyUID:
		_ = sdl.SetClipboardText(p.uid)
		a.warnLine = clampLine("Copied UID " + p.uid)
		a.warnAt = a.now()
	case rosterActCopyIPID:
		_ = sdl.SetClipboardText(p.ipid)
		a.warnLine = clampLine("Copied IPID for " + display)
		a.warnAt = a.now()
	case rosterActIgnore:
		a.toggleServerIgnore(fk)
	}
}

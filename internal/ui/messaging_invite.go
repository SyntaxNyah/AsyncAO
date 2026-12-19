package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Group invites are explicit: an incoming invite is queued, not auto-joined, and shown as a top-centre banner with
// Accept / Decline, plus a window flash. Accepting joins the group and tells the owner; declining tells the owner to
// drop you.

const maxPendingInvites = 8

var inviteToastLayerID = floatID{layer: floatInvite}.widgetID()

type groupInvite struct {
	gid       uint32
	name      string
	ownerUID  int
	ownerName string
}

// queueGroupInvite records an incoming invite for Accept/Decline and pings. Deduped
// + bounded; ignored if you're already in that group.
func (a *App) queueGroupInvite(gid uint32, name string, ownerUID int, ownerName string) {
	if gid == 0 {
		return
	}
	if _, joined := a.activeScreen().msgGroups[gid]; joined {
		return
	}
	for _, inv := range a.activeScreen().pendingInvites {
		if inv.gid == gid {
			return // already pending
		}
	}
	if len(a.activeScreen().pendingInvites) >= maxPendingInvites {
		return
	}
	a.activeScreen().pendingInvites = append(a.activeScreen().pendingInvites, groupInvite{gid: gid, name: name, ownerUID: ownerUID, ownerName: ownerName})
	if len(a.activeScreen().pendingInvites) == 1 {
		a.openInviteToast()
	}
	a.warnLine = clampLine(ownerName + " invited you to the group \"" + name + "\"")
	a.warnAt = a.now()
	a.flash()
}

// acceptInvite joins the group and tells the owner; opens the new group.
func (a *App) acceptInvite(inv groupInvite) {
	a.applyGroupInvite(inv.gid, inv.name, inv.ownerUID, inv.ownerName)
	if a.activeState().sess != nil {
		body := "[AsyncAO joined the group]" +
			courtroom.WireMessage{Kind: courtroom.MsgJoin, GroupID: inv.gid}.EncodeMarker()
		a.activeState().sess.SendOOC(a.oocNameOrDefault(), courtroom.PMCommand([]int{inv.ownerUID}, body))
	}
	a.removePendingInvite(inv.gid)
	a.openFloatPanel(floatMessages)
	a.activeScreen().msgSelGroup, a.activeScreen().msgSel = inv.gid, ""
}

// declineInvite drops the invite and tells the owner to remove us.
func (a *App) declineInvite(inv groupInvite) {
	if a.activeState().sess != nil {
		body := "[AsyncAO declined the invite]" +
			courtroom.WireMessage{Kind: courtroom.MsgLeave, GroupID: inv.gid}.EncodeMarker()
		a.activeState().sess.SendOOC(a.oocNameOrDefault(), courtroom.PMCommand([]int{inv.ownerUID}, body))
	}
	a.removePendingInvite(inv.gid)
}

func (a *App) removePendingInvite(gid uint32) {
	out := a.activeScreen().pendingInvites[:0]
	for _, inv := range a.activeScreen().pendingInvites {
		if inv.gid != gid {
			out = append(out, inv)
		}
	}
	a.activeScreen().pendingInvites = out
	if len(out) == 0 {
		a.closeInviteToast()
	}
}

func (a *App) openInviteToast() {
	a.openTabLayer(inviteToastLayerID, uikit.LayerFloating, uikit.CloseOpts{})
}

func (a *App) closeInviteToast() {
	a.closeTabLayer(inviteToastLayerID)
}

// inviteToastGapY is the gap between the app-chrome band and the invite banner: the banner draws from the courtroom arm
// before either strip paints, so it starts below topChromeH like everything else at the top of the window.
const inviteToastGapY = int32(8)

func (a *App) inviteToastRect(w int32) sdl.Rect {
	const bw, bh = int32(430), int32(58)
	return sdl.Rect{X: (w - bw) / 2, Y: a.topChromeH() + inviteToastGapY, W: bw, H: bh}
}

// drawGroupInviteToast shows the newest pending invite as a banner under the top
// chrome band, with Accept / Decline. Non-blocking; drawn over the courtroom only,
// and only when an invite is pending (zero cost otherwise).
func (a *App) drawGroupInviteToast(w, h int32) {
	if len(a.activeScreen().pendingInvites) == 0 {
		return
	}
	c := a.ctx
	inv := a.activeScreen().pendingInvites[len(a.activeScreen().pendingInvites)-1]
	r := a.inviteToastRect(w)
	if !a.beginTabLayer(inviteToastLayerID, r) {
		return
	}
	defer c.Layers.End()
	bw, bh := r.W, r.H
	c.Draw.Fill(r, uikit.ColPanel)
	c.Draw.Border(r, uikit.ColAccent)
	c.Text.LabelClipped(r.X+10, r.Y+8, bw-20, inv.ownerName+" invited you to a group chat:", uikit.ColTextDim)
	c.Text.LabelClipped(r.X+10, r.Y+28, bw-170, "\""+inv.name+"\"", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawGroupInviteToast/Accept"), sdl.Rect{X: r.X + bw - 156, Y: r.Y + bh - 28, W: 72, H: 22}, "Accept") {
		a.acceptInvite(inv)
	}
	if c.Widgets.Button(uikit.ID("App.drawGroupInviteToast/Decline"), sdl.Rect{X: r.X + bw - 78, Y: r.Y + bh - 28, W: 70, H: 22}, "Decline") {
		a.declineInvite(inv)
	}
}

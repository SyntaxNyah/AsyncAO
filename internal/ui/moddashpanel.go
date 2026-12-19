package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// modRosterRowH is the height of a rich (two-line) roster row in the mod / CM panels.
const modRosterRowH = int32(40)

// modRosterIconInset is the icon's vertical inset in a row; modRosterSubLineUp is the second line's offset up from
// the row bottom at 100% zoom. Both scale with modDashPct.
const (
	modRosterIconInset = int32(10) // icon = rrow.H - 10 (28px at 100%, where rrow.H = rh-2 = 38 — preserves the historical modRosterRowH-12 icon); grows with the zoomed row
	modRosterSubLineUp = int32(16) // second line sits 16px above the row bottom at 100% (mirrors drawPlayerRow)
)

// rosterIdentityLines composes the two identity lines of a roster row; sub may be empty.
func rosterIdentityLines(p areaPlayer) (ic, sub string) {
	display := rosterDisplayName(p)
	ic = "[" + p.uid + "] " + display
	if p.name != "" && !strings.EqualFold(display, p.name) {
		ic = "[" + p.uid + "] " + display + " · " + p.name // showname (IC name) then the character
	}
	if p.ooc != "" && p.showname != "" { // skip OOC when it was promoted to the identity line above
		sub = "OOC: " + p.ooc
	}
	if p.ipid != "" { // mod-only; show whenever we actually have it
		if sub != "" {
			sub += "   ·   "
		}
		sub += "IPID: " + p.ipid
	}
	return ic, sub
}

// drawModRosterIdentity paints the two-line identity in the chrome font; nameCol recolours line 1, textW leaves room
// for a button.
func (a *App) drawModRosterIdentity(p areaPlayer, x, rowY, textW int32, nameCol sdl.Color) {
	c := a.ctx
	ic, sub := rosterIdentityLines(p)
	c.Text.LabelClipped(x, rowY+3, textW, ic, nameCol)
	if sub != "" {
		c.Text.LabelClipped(x, rowY+21, textW, sub, uikit.ColTextDim)
	}
}

// Mod / CM dashboard panel. Ban and kick go through a box with a live preview of the exact command, because syntax
// differs per server software and a wrong one fails silently. Command builders: courtroom/modcommands.go.

const (
	modDashW    = int32(680)
	modDashH    = int32(520)
	modDashIn   = int32(18)  // inner padding
	modDashMinW = int32(560) // floating-box size floors (resizable down to here)
	modDashMinH = int32(420)
)

// The ban/kick box is a floating window (banWin). Width is shared; height default and floor are per kind (banBoxDims).
const (
	banBoxDefW = int32(560)
	banBoxMinW = int32(440)
)

// banBoxDims gives the default and minimum height for kind 1 ban, 2 kick, 3 bulk ban, 4 bulk kick.
func banBoxDims(kind int) (defH, minH int32) {
	switch kind {
	case 2: // kick — no duration row
		return 416, 384
	case 3: // bulk ban — frozen list + duration (+ custom chips) + reason + summary + readiness
		return 612, 552
	case 4: // bulk kick — frozen list + reason + summary + readiness
		return 476, 436
	default: // ban (kind 1) — duration presets + custom chips + the add/edit manage row
		return 600, 556
	}
}

// banBoxRect is the ban/kick box's floating-window rect, sized for the open kind.
func (a *App) banBoxRect(w, h int32) sdl.Rect {
	defH, minH := banBoxDims(a.activeScreen().banBoxKind)
	if r, ok := a.seedPanelFromSlot(&a.banWin, slotPanelBan, banBoxDefW, defH, banBoxMinW, minH, w, h); ok {
		return r
	}
	return a.banWin.rect(banBoxDefW, defH, banBoxMinW, minH, w, h)
}

// modDashChipOn is the "active" status-chip colour (green).
var modDashChipOn = sdl.Color{R: 70, G: 200, B: 90, A: 255}

// drawReasonTemplateChips draws the reason chips; manage adds Save and Edit controls. Returns the y past the block.
func (a *App) drawReasonTemplateChips(id uikit.WidgetID, x, y, maxW int32, manage bool) int32 {
	c := a.ctx
	tpls := a.d.Prefs.Load().ModReasonTemplatesList()
	editing := manage && a.activeScreen().modTemplatesEdit
	tx := x
	for _, tpl := range tpls {
		label := tpl
		if editing {
			label = "× " + tpl
		}
		tw := c.Text.Width(label) + 16
		if tx+tw > x+maxW {
			tx = x
			y += btnH + 6
		}
		tr := sdl.Rect{X: tx, Y: y, W: tw, H: btnH}
		if c.Widgets.Button(id.With(label), tr, label) {
			if editing {
				a.d.Prefs.RemoveModReasonTemplate(tpl)
			} else {
				a.activeScreen().banBoxReason = tpl
			}
		}
		if !editing && a.activeScreen().banBoxReason == tpl {
			c.Draw.Border(tr, uikit.ColAccent) // outline the active template
		}
		tx += tw + 6
	}
	y += btnH + 6
	if manage {
		if !editing && strings.TrimSpace(a.activeScreen().banBoxReason) != "" {
			if c.Widgets.Button(id.With("+ Save reason"), sdl.Rect{X: x, Y: y, W: 150, H: btnH}, "+ Save reason") {
				a.d.Prefs.AddModReasonTemplate(a.activeScreen().banBoxReason)
			}
		}
		editLabel := "Edit"
		if editing {
			editLabel = "Done"
		}
		if c.Widgets.Button(id.With(editLabel), sdl.Rect{X: x + maxW - 64, Y: y, W: 64, H: btnH}, editLabel) {
			a.activeScreen().modTemplatesEdit = !a.activeScreen().modTemplatesEdit
		}
		y += btnH + 6
	}
	return y + 6
}

// drawDurationChips draws the duration presets and saved custom chips; manage adds the add-custom field and Edit
// toggle. Returns the y past the block.
func (a *App) drawDurationChips(id uikit.WidgetID, x, y, maxW int32, manage bool) int32 {
	c := a.ctx
	dx := x
	chip := func(label string, active bool, onClick func()) {
		dw := c.Text.Width(label) + 16
		if dx+dw > x+maxW {
			dx = x
			y += btnH + 6
		}
		br := sdl.Rect{X: dx, Y: y, W: dw, H: btnH}
		if c.Widgets.Button(id.With(label), br, label) {
			onClick()
		}
		if active {
			c.Draw.Border(br, uikit.ColAccent) // outline the chosen duration
		}
		dx += dw + 6
	}
	for d := courtroom.BanPerma; d < courtroom.BanDurationCount; d++ {
		d := d
		chip(courtroom.BanDurationLabel(d), a.activeScreen().banBoxCustomDur == "" && d == a.activeScreen().banBoxDur, func() {
			a.activeScreen().banBoxDur, a.activeScreen().banBoxCustomDur = d, ""
		})
	}
	editing := manage && a.activeScreen().modDurEdit
	for _, token := range a.d.Prefs.Load().ModDurationsList() {
		token := token
		label := courtroom.BanDurationTokenLabel(token)
		if editing {
			label = "× " + label
		}
		chip(label, !editing && a.activeScreen().banBoxCustomDur == token, func() {
			if editing {
				a.d.Prefs.RemoveModDuration(token)
				if a.activeScreen().banBoxCustomDur == token {
					a.activeScreen().banBoxCustomDur = "" // removing the active chip falls back to the enum preset
				}
			} else {
				a.activeScreen().banBoxCustomDur = token
			}
		})
	}
	y += btnH + 6
	if manage {
		a.activeScreen().modDurInput, _ = c.Fields.TextField(uikit.ID("moddashdur"), sdl.Rect{X: x, Y: y, W: 150, H: fieldH}, a.activeScreen().modDurInput, "e.g. 45m, 2 days")
		if c.Widgets.Button(id.With("+ Save duration"), sdl.Rect{X: x + 156, Y: y, W: 130, H: btnH}, "+ Save duration") {
			if token, ok := courtroom.CanonicalBanDuration(a.activeScreen().modDurInput); ok {
				if a.d.Prefs.AddModDuration(token) {
					a.activeScreen().banBoxCustomDur = token // a fresh chip becomes the pick — what you just typed is what you meant
				}
				a.activeScreen().modDurInput = ""
			} else {
				a.warnLine = "Custom duration not understood — try 45m, 12h, 2 days, 1w or perma"
				a.warnAt = a.now()
			}
		}
		editLabel := "Edit"
		if a.activeScreen().modDurEdit {
			editLabel = "Done"
		}
		if c.Widgets.Button(id.With(editLabel), sdl.Rect{X: x + maxW - 64, Y: y, W: 64, H: btnH}, editLabel) {
			a.activeScreen().modDurEdit = !a.activeScreen().modDurEdit
		}
		y += btnH + 6
	}
	return y + 4
}

// formatModAudit renders the audit log as tab-separated text for the clipboard.
func (a *App) formatModAudit() string {
	var b strings.Builder
	b.WriteString("AsyncAO mod audit")
	if a.activeState().serverName != "" {
		b.WriteString(" — " + a.activeState().serverName)
	}
	b.WriteByte('\n')
	for _, e := range a.activeScreen().modAudit {
		b.WriteString(e.at.Format("2006-01-02 15:04:05"))
		b.WriteByte('\t')
		b.WriteString(e.action)
		b.WriteByte('\t')
		b.WriteString(e.target)
		b.WriteByte('\t')
		b.WriteString(e.cmd)
		b.WriteByte('\n')
	}
	return b.String()
}

// copyModAudit copies the audit log to the clipboard; a file would mean disk I/O on the render thread.
func (a *App) copyModAudit() {
	if len(a.activeScreen().modAudit) == 0 {
		return
	}
	_ = sdl.SetClipboardText(a.formatModAudit())
	a.warnLine = clampLine("Copied " + strconv.Itoa(len(a.activeScreen().modAudit)) + " audit entries to the clipboard.")
	a.warnAt = a.now()
}

// modAuditCap bounds the audit log (hard rule 4); the oldest entries drop first.
const modAuditCap = 100

// modAuditEntry is one logged dashboard command.
type modAuditEntry struct {
	at     time.Time
	action string
	target string
	cmd    string
}

// recordModAudit appends one sent command, dropping the oldest when full.
func (a *App) recordModAudit(action, target, cmd string) {
	if cmd == "" {
		return
	}
	a.activeScreen().modAudit = append(a.activeScreen().modAudit, modAuditEntry{at: a.now(), action: action, target: target, cmd: cmd})
	if len(a.activeScreen().modAudit) > modAuditCap {
		a.activeScreen().modAudit = a.activeScreen().modAudit[len(a.activeScreen().modAudit)-modAuditCap:] // keep the newest modAuditCap entries
	}
}

// modBulkCap caps the bulk selection (hard rule 4) and guards against banning a whole room by accident.
const modBulkCap = 50

// toggleModSelected ticks or unticks a UID, refusing to grow past modBulkCap.
func (a *App) toggleModSelected(uid string) {
	if uid == "" {
		return
	}
	if a.activeScreen().modDashSelected[uid] {
		delete(a.activeScreen().modDashSelected, uid)
		return
	}
	if len(a.activeScreen().modDashSelected) >= modBulkCap {
		a.warnLine = clampLine("Bulk selection is capped at " + strconv.Itoa(modBulkCap) + " players.")
		a.warnAt = a.now()
		return
	}
	if a.activeScreen().modDashSelected == nil {
		a.activeScreen().modDashSelected = make(map[string]bool)
	}
	a.activeScreen().modDashSelected[uid] = true
}

// clearModSelected drops the bulk selection, including players who left and can no longer be unticked.
func (a *App) clearModSelected() {
	for k := range a.activeScreen().modDashSelected {
		delete(a.activeScreen().modDashSelected, k)
	}
}

// selectedPresentUIDs returns the ticked UIDs still in the roster, in roster order.
func (a *App) selectedPresentUIDs() []string {
	if len(a.activeScreen().modDashSelected) == 0 {
		return nil
	}
	roster := a.rosterView()
	out := make([]string, 0, len(a.activeScreen().modDashSelected))
	for i := range roster {
		if uid := roster[i].uid; uid != "" && a.activeScreen().modDashSelected[uid] {
			out = append(out, uid)
		}
	}
	return out
}

// countSelectedPresent counts without allocating, for per-frame labels.
func (a *App) countSelectedPresent() int {
	if len(a.activeScreen().modDashSelected) == 0 {
		return 0
	}
	roster := a.rosterView()
	n := 0
	for i := range roster {
		if uid := roster[i].uid; uid != "" && a.activeScreen().modDashSelected[uid] {
			n++
		}
	}
	return n
}

func (a *App) openBanBox(kind int) {
	if kind == 0 {
		a.closeFloatPanel(floatBan)
		return
	}
	a.activeScreen().banBoxKind = kind
	a.openFloatPanel(floatBan)
	a.closeFloatWindow(floatID{layer: floatModDash})
}

// openModBulkBox freezes the ticked, present UIDs so a roster rebuild can't repoint the batch.
// over from the single box, so default the reason empty and the duration to a sane value.
func (a *App) openModBulkBox(kind int) {
	uids := a.selectedPresentUIDs()
	if len(uids) == 0 {
		return
	}
	a.openBanBox(kind)
	a.activeScreen().bulkBoxUIDs = uids
	a.activeScreen().banBoxReason = ""
	a.activeScreen().banBoxDur = courtroom.Ban1Day
	a.activeScreen().banBoxCustomDur = "" // a fresh box starts on the sane preset, never a stale custom chip
}

// bulkCommandFor builds the OOC command for one UID; empty when the server needs an IPID we don't have yet.
func (a *App) bulkCommandFor(uid string, isBan bool) string {
	ipid := ""
	if row, ok := a.rosterByUID(uid); ok && row.ipid != "" {
		ipid = row.ipid
	} else if ip := a.ipidByUID()[uid]; ip != "" {
		ipid = ip
	}
	sw := a.detectedSoftware()
	if isBan {
		return a.banCmdFor(sw, ipid, uid) // custom-duration-aware, same builder as the single box
	}
	return courtroom.KickCommand(sw, ipid, uid, a.activeScreen().banBoxReason)
}

// toggleModDash opens or closes the dashboard; closing drops any half-filled ban/kick box.
func (a *App) toggleModDash() {
	if a.floatPanelOpen(floatID{layer: floatModDash}) || a.floatPanelOpen(floatID{layer: floatBan}) {
		a.closeFloatPanel(floatBan)
		a.closeFloatPanel(floatModDash)
		return
	}
	a.openFloatPanel(floatModDash)
}

// cycleModDashSoftware advances the software override; SoftwareUnknown means auto-detect.
func (a *App) cycleModDashSoftware() {
	a.activeState().cmSoftwareOverride = (a.activeState().cmSoftwareOverride + 1) % courtroom.ServerSoftwareCount
}

// rosterByUID resolves a roster row by UID; the roster is replaced on every join/leave, so never key by index.
func (a *App) rosterByUID(uid string) (areaPlayer, bool) {
	if uid == "" {
		return areaPlayer{}, false
	}
	for i := range a.activeScreen().liveRoster {
		if a.activeScreen().liveRoster[i].uid == uid {
			return a.activeScreen().liveRoster[i], true
		}
	}
	return areaPlayer{}, false
}

// rosterDisplayName is the human label for a roster row: showname, else character, else a generic.
func rosterDisplayName(p areaPlayer) string {
	if p.showname != "" {
		return p.showname
	}
	if p.name != "" {
		return p.name
	}
	return "Spectator"
}

// sendModCommand sends one built OOC command and toasts what went out.
func (a *App) sendModCommand(cmd string) {
	if cmd == "" || a.activeState().sess == nil {
		return
	}
	a.activeState().sess.SendOOC(a.oocNameOrDefault(), cmd)
	a.warnLine = clampLine("Sent: " + cmd)
	a.warnAt = a.now()
}

// openModDashBox opens the Ban (1) or Kick (2) box and freezes the target; only the IPID may fill in later.
func (a *App) openModDashBox(kind int) {
	row, ok := a.rosterByUID(a.activeScreen().modDashTargetUID)
	if !ok {
		return
	}
	a.openBanBox(kind)
	a.activeScreen().banBoxUID = row.uid
	a.activeScreen().banBoxIPID = row.ipid
	a.activeScreen().banBoxName = rosterDisplayName(row)
	a.activeScreen().banBoxReason = ""
	a.activeScreen().banBoxDur = courtroom.Ban1Day // a sane default duration
	a.activeScreen().banBoxCustomDur = ""          // never a stale custom chip from the last box
	a.activeScreen().modTemplatesEdit = false      // start in normal (fill) mode, not the template editor
}

// fetchAreaForBan sends /getareas, not /getarea: the target may be in another area, and Akashi gives the mod-only
// IPID only there. pairAreaReset starts a clean roster (Akashi's area blocks have no reset marker).
func (a *App) fetchAreaForBan() {
	if a.activeState().sess == nil {
		return
	}
	a.activeScreen().pairAreaReset = true
	a.activeScreen().suppressAreaEchoUntil = a.now().Add(areaEchoSuppressWindow)
	a.queueOOCLines([]string{"/getareas"})
	a.warnLine = "Fetching area info (/getareas) — IPID fills in when the server replies."
	a.warnAt = a.now()
}

// modDashRect is the Mod dashboard's floating-window rect.
func (a *App) modDashRect(w, h int32) sdl.Rect {
	if r, ok := a.seedPanelFromSlot(&a.modWin, slotPanelMod, modDashW, modDashH, modDashMinW, modDashMinH, w, h); ok {
		return r
	}
	return a.modWin.rect(modDashW, modDashH, modDashMinW, modDashMinH, w, h)
}

func (a *App) drawModDashPanel(w, h int32, pressed *bool) {
	c := a.ctx
	wasActive := a.modWin.dragging || a.modWin.resizing // detect the drag/resize-end frame for slot persistence
	panel := a.modDashRect(w, h)                        // floating box: movable / resizable, non-blocking
	pw, ph := panel.W, panel.H
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColAccent)
	c.Draw.Fill(sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: floatTitleH}, uikit.ColPanelHi) // title bar / drag handle
	a.floatWinDrag(&a.modWin, sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W - 84 - modDashIn, H: floatTitleH}, pressed)
	mgrip := sdl.Rect{X: panel.X + panel.W - floatGripSz, Y: panel.Y + panel.H - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.modWin, mgrip, panel, modDashMinW, modDashMinH, pressed)
	a.ctx.Widgets.ResizeGrip(mgrip)
	if wasActive && !a.modWin.dragging && !a.modWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelMod, panel, w, h)
	}
	x := panel.X + modDashIn

	c.Text.Heading(x, panel.Y+12, "Moderation — Ban / Kick", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawModDashPanel/Close"), sdl.Rect{X: panel.X + pw - modDashIn - 74, Y: panel.Y + 12, W: 74, H: btnH}, "Close") {
		a.closeFloatPanel(floatModDash)
		return
	}

	// Server software row; Change cycles the override.
	sw := a.detectedSoftware()
	sy := panel.Y + 48
	c.Text.Label(x, sy+5, "Server:", uikit.ColTextDim)
	vx := x + c.Text.Width("Server:") + 8
	c.Text.Label(vx, sy+5, sw.String(), uikit.ColText)
	mode := "auto-detected"
	if a.activeState().cmSoftwareOverride != courtroom.SoftwareUnknown {
		mode = "manual override"
	}
	c.Text.Label(vx+c.Text.Width(sw.String())+10, sy+5, "("+mode+")", uikit.ColTextDim)
	if c.Widgets.Button(uikit.ID("App.drawModDashPanel/Change"), sdl.Rect{X: panel.X + pw - modDashIn - 90, Y: sy, W: 90, H: btnH}, "Change") {
		a.cycleModDashSoftware()
	}

	cy := panel.Y + 80
	nx := a.drawModDashChip(x, cy, "MOD", a.amIMod())
	nx = a.drawModDashChip(nx, cy, "CM", a.amICM())
	hintW := panel.X + pw - modDashIn - nx - 4
	switch {
	case !a.dashSoftwareKnown():
		c.Text.LabelClipped(nx+4, cy+3, hintW, "Unknown software — pick one with Change to enable commands.", uikit.ColDanger)
	case !a.amIMod() && !a.amICM():
		c.Text.LabelClipped(nx+4, cy+3, hintW, "Neither mod nor CM here — commands stay reference-only.", uikit.ColTextDim)
	}

	c.Draw.Fill(sdl.Rect{X: x, Y: panel.Y + 108, W: pw - 2*modDashIn, H: 1}, uikit.ColPanelHi) // divider

	bodyTop := panel.Y + 118
	bodyBottom := panel.Y + ph - 100 - 14
	leftW := int32(322)
	rightX := x + leftW + 16
	rightW := panel.X + pw - modDashIn - rightX
	rosterLabel := "Players (" + strconv.Itoa(len(a.rosterView())) + ")"
	auditLabel := "Audit (" + strconv.Itoa(len(a.activeScreen().modAudit)) + ")"
	rosterBtn := sdl.Rect{X: x, Y: bodyTop, W: c.Text.Width(rosterLabel) + 22, H: btnH}
	auditBtn := sdl.Rect{X: rosterBtn.X + rosterBtn.W + 8, Y: bodyTop, W: c.Text.Width(auditLabel) + 22, H: btnH}
	if c.Widgets.Button(uikit.ID("App.drawModDashPanel").With(rosterLabel), rosterBtn, rosterLabel) {
		a.activeScreen().modDashShowAudit = false
	}
	if c.Widgets.Button(uikit.ID("App.drawModDashPanel").With(auditLabel), auditBtn, auditLabel) {
		a.activeScreen().modDashShowAudit = true
	}
	if a.activeScreen().modDashShowAudit {
		c.Draw.Border(auditBtn, uikit.ColAccent)
	} else {
		c.Draw.Border(rosterBtn, uikit.ColAccent)
	}
	if a.activeScreen().modDashShowAudit && len(a.activeScreen().modAudit) > 0 { // export the audit log to the clipboard
		if c.Widgets.Button(uikit.ID("App.drawModDashPanel/Copy"), sdl.Rect{X: auditBtn.X + auditBtn.W + 8, Y: bodyTop, W: 60, H: btnH}, "Copy") {
			a.copyModAudit()
		}
	}
	leftRect := sdl.Rect{X: x, Y: bodyTop + btnH + 6, W: leftW, H: bodyBottom - (bodyTop + btnH + 6)}
	if a.activeScreen().modDashShowAudit {
		a.drawModDashAudit(leftRect)
	} else {
		a.drawModDashRoster(leftRect)
	}
	a.drawModDashActions(rightX, bodyTop, rightW)

	fy := bodyBottom + 12
	c.Text.Label(x, fy, "This server's commands:", uikit.ColTextDim)
	fy += 18
	for _, line := range courtroom.CommandReference(sw) {
		c.Text.LabelClipped(x, fy, pw-2*modDashIn, line, uikit.ColTextDim)
		fy += 15
	}
}

func (a *App) drawModDashChip(x, y int32, label string, on bool) int32 {
	c := a.ctx
	cw := c.Text.Width(label) + 16
	r := sdl.Rect{X: x, Y: y, W: cw, H: 20}
	col, txt := uikit.ColPanelHi, uikit.ColTextDim
	if on {
		col, txt = modDashChipOn, uikit.ColBackground
	}
	c.Draw.Fill(r, col)
	c.Text.Label(x+8, y+3, label, txt)
	return x + cw + 8
}

// Claim-CM sits outside the amICM check because you can't be CM yet when you claim it.
func (a *App) drawModDashActions(x, y, w int32) {
	c := a.ctx
	row, hasTarget := a.rosterByUID(a.activeScreen().modDashTargetUID)

	if hasTarget {
		c.Text.LabelClipped(x, y, w, "Target: ["+row.uid+"] "+rosterDisplayName(row), uikit.ColText)
		y += 18
		ip := row.ipid
		if ip == "" {
			ip = "— (mod-only; fetch in the ban box)"
		}
		c.Text.LabelClipped(x, y, w, "IPID: "+ip, uikit.ColTextDim)
		y += 24
	} else {
		c.Text.LabelClipped(x, y, w, "Pick a player on the left.", uikit.ColTextDim)
		y += 26
	}

	c.Text.Label(x, y, "Moderation", uikit.ColAccent)
	y += 20
	switch {
	case !a.amIMod():
		c.Text.LabelClipped(x, y, w, "Log in as mod to ban / kick (Extras → Login).", uikit.ColTextDim)
		y += 24
	case !a.dashSoftwareKnown():
		c.Text.LabelClipped(x, y, w, "Pick the server software (Change) first.", uikit.ColDanger)
		y += 24
	case !hasTarget:
		c.Text.LabelClipped(x, y, w, "Select a player to ban / kick.", uikit.ColTextDim)
		y += 24
	default:
		if c.Widgets.Button(uikit.ID("App.drawModDashActions/Ban…"), sdl.Rect{X: x, Y: y, W: 110, H: btnH}, "Ban…") {
			a.openModDashBox(1)
		}
		if c.Widgets.Button(uikit.ID("App.drawModDashActions/Kick…"), sdl.Rect{X: x + 120, Y: y, W: 110, H: btnH}, "Kick…") {
			a.openModDashBox(2)
		}
		y += btnH + 10
	}

	// Bulk actions act on the ticked set, independent of the single target.
	if n := a.countSelectedPresent(); n > 0 {
		y += 2
		nStr := strconv.Itoa(n)
		c.Text.Label(x, y, "Bulk — "+nStr+" ticked", modDashChipOn)
		if c.Widgets.Button(uikit.ID("App.drawModDashActions/Clear"), sdl.Rect{X: x + w - 64, Y: y - 4, W: 64, H: btnH}, "Clear") {
			a.clearModSelected()
		}
		y += 22
		if a.amIMod() && a.dashSoftwareKnown() {
			if c.Widgets.Button(uikit.ID("App.drawModDashActions/#602"), sdl.Rect{X: x, Y: y, W: 110, H: btnH}, "Ban "+nStr+"…") {
				a.openModBulkBox(3)
			}
			if c.Widgets.Button(uikit.ID("App.drawModDashActions/#605"), sdl.Rect{X: x + 120, Y: y, W: 110, H: btnH}, "Kick "+nStr+"…") {
				a.openModBulkBox(4)
			}
		} else {
			c.Text.LabelClipped(x, y, w, "Log in as mod (known software) to bulk-act.", uikit.ColTextDim)
		}
		y += btnH + 10
	}

	// CM controls live in their own panel, opened from the corner CM chip.
	y += 6
	c.Text.Label(x, y, "Room (CM)", uikit.ColAccent)
	y += 20
	if a.activeState().amICMNow {
		c.Text.LabelClipped(x, y, w, "You hold CM — open the CM panel from the corner chip.", uikit.ColTextDim)
	} else {
		c.Text.LabelClipped(x, y, w, "Type /cm to claim CM; its controls open from the corner chip.", uikit.ColTextDim)
	}
}

// drawModDashRoster renders the live roster, reusing the player list's grouped rows and icon cache (same rosterView
// indices). Selecting a row sets modDashTargetUID by UID, never index.
func (a *App) drawModDashRoster(r sdl.Rect) {
	c := a.ctx
	c.Draw.Border(r, uikit.ColPanelHi)
	if a.modDashPct < config.MinLogScalePercent { // uninit / stale → match the log
		a.modDashPct = a.logPct
	}
	if len(a.rosterView()) == 0 {
		c.Text.LabelClipped(r.X+6, r.Y+6, r.W-12, "No players yet (or no live list on this server).", uikit.ColTextDim)
		return
	}
	// Pass the player list's speaker arg: playerRosterRows memoizes on it, so a mismatch rebuilds the rows every frame.
	speaker := a.currentSpeakerName()
	rows := a.playerRosterRows(speaker) // flat for a /ga, area-grouped (with headers) for a /gas
	a.zoomWheel(r, &a.modDashPct, config.MinLogScalePercent, config.MaxLogScalePercent)
	if !c.Input.Ctrl() {
		a.activeScreen().modDashScroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	contentH := int32(0)
	for i := range rows {
		contentH += modRowHeight(rows[i], a.modDashPct)
	}
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	a.activeScreen().modDashScroll = c.Widgets.VScrollbar(uikit.ID("moddashroster"), track, a.activeScreen().modDashScroll, contentH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowW := r.W - uikit.ScrollBarW - 4
	rowY := r.Y - a.activeScreen().modDashScroll
	for i := range rows {
		rh := modRowHeight(rows[i], a.modDashPct)
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-rh {
			if rows[i].header {
				a.drawAreaHeaderRow(uikit.ID("App.drawModDashRoster/drawAreaHeaderRow").At(i), rows[i], sdl.Rect{X: r.X, Y: rowY, W: rowW, H: rh - 2})
			} else {
				a.drawModRosterRow(uikit.ID("App.drawModDashRoster/drawModRosterRow").At(i), rows[i].idx, sdl.Rect{X: r.X, Y: rowY, W: rowW, H: rh - 2})
			}
		}
		rowY += rh
	}
}

// modRowHeight is a row's height at zoom pct: headers are fixed, player rows scale with the text.
func modRowHeight(row rosterRow, pct int) int32 {
	if row.header {
		return playerHeaderH
	}
	return modRosterRowH * int32(pct) / 100
}

// drawModRosterRow is one player row; a click picks the ban/kick target by UID. idx is the rosterView index, which
// is also the icon-cache key.
func (a *App) drawModRosterRow(id uikit.WidgetID, idx int, rrow sdl.Rect) {
	c := a.ctx
	p := &a.rosterView()[idx]
	selected := p.uid != "" && p.uid == a.activeScreen().modDashTargetUID // single ban/kick target (accent row)
	checked := p.uid != "" && a.activeScreen().modDashSelected[p.uid]     // ticked for the bulk batch (green box)
	switch {
	case selected:
		c.Draw.Fill(rrow, uikit.ColAccent)
	case checked:
		c.Draw.Fill(rrow, sdl.Color{R: modDashChipOn.R, G: modDashChipOn.G, B: modDashChipOn.B, A: 50}) // subtle "ticked" tint
	case c.Input.Hovering(rrow):
		c.Draw.Fill(rrow, uikit.ColPanelHi)
	}

	// The tick-box click is consumed so the row select below doesn't also fire.
	cbSz := int32(18)
	cb := sdl.Rect{X: rrow.X + rrow.W - cbSz - 6, Y: rrow.Y + (rrow.H-cbSz)/2, W: cbSz, H: cbSz}
	clickedCB := false
	if p.uid != "" {
		c.Draw.Border(cb, uikit.ColPanelHi)
		if checked {
			c.Draw.Fill(sdl.Rect{X: cb.X + 4, Y: cb.Y + 4, W: cbSz - 8, H: cbSz - 8}, modDashChipOn)
		}
		if c.Input.Pressable(id.With("cb"), cb, uikit.PressOpts{}).Clicked {
			a.toggleModSelected(p.uid)
			clickedCB = true
		}
	}
	if !clickedCB && c.Input.Pressable(id.With("rrow"), rrow, uikit.PressOpts{}).Clicked && p.uid != "" {
		a.activeScreen().modDashTargetUID = p.uid
	}

	isSpec := strings.EqualFold(p.name, "Spectator")
	// Icon size follows the scaled row height so it grows with the zoom.
	iconSz := rrow.H - modRosterIconInset
	iconR := sdl.Rect{X: rrow.X + 6, Y: rrow.Y + (rrow.H-iconSz)/2, W: iconSz, H: iconSz}
	a.drawPlayerIcon(p, idx, iconR, isSpec)
	nameCol := uikit.ColText
	if selected {
		nameCol = uikit.ColBackground
	}
	textX := rrow.X + 6 + iconSz + 8
	textW := cb.X - 8 - textX // stop the text short of the tick-box
	// Zoom-scaled identity: log font at modDashPct and a scaled second-line baseline.
	ic, sub := rosterIdentityLines(*p)
	c.Text.LabelClippedFont(c.Fonts.LogFor(a.modDashPct, ic), textX, rrow.Y+5, textW, ic, nameCol, false)
	if sub != "" {
		subUp := modRosterSubLineUp * int32(a.modDashPct) / 100 // scale the second-line baseline with the zoom
		c.Text.LabelClippedFont(c.Fonts.LogFor(a.modDashPct, sub), textX, rrow.Y+rrow.H-subUp, textW, sub, uikit.ColTextDim, false)
	}
}

// drawModDashAudit renders the audit log newest first. Read-only; opt-in, so string building is off the hot path.
func (a *App) drawModDashAudit(r sdl.Rect) {
	c := a.ctx
	c.Draw.Border(r, uikit.ColPanelHi)
	if a.modDashPct < config.MinLogScalePercent { // uninit / stale → match the log
		a.modDashPct = a.logPct
	}
	if len(a.activeScreen().modAudit) == 0 {
		c.Text.LabelClipped(r.X+6, r.Y+6, r.W-12, "No ban / kick actions sent yet this session.", uikit.ColTextDim)
		return
	}
	a.zoomWheel(r, &a.modDashPct, config.MinLogScalePercent, config.MaxLogScalePercent)
	if !c.Input.Ctrl() {
		a.activeScreen().modAuditScroll -= c.Input.WheelIn(r) * uikit.ScrollStepPx
	}
	font := c.Fonts.Log(a.modDashPct)
	auditRowH := auditRowHeight(int32(font.Height())) // two-line row, scales with the zoom
	contentH := int32(len(a.activeScreen().modAudit)) * auditRowH
	track := sdl.Rect{X: r.X + r.W - uikit.ScrollBarW, Y: r.Y, W: uikit.ScrollBarW, H: r.H}
	a.activeScreen().modAuditScroll = c.Widgets.VScrollbar(uikit.ID("moddashaudit"), track, a.activeScreen().modAuditScroll, contentH, r.H)
	clipPrev := c.Draw.PushClip(r)
	defer c.Draw.PopClip(clipPrev)
	rowW := r.W - uikit.ScrollBarW - 8
	subLineY := int32(font.Height()) + modAuditSubLinePad // second line sits one scaled line + slack below the first
	rowY := r.Y - a.activeScreen().modAuditScroll
	for i := len(a.activeScreen().modAudit) - 1; i >= 0; i-- { // newest first
		if rowY > r.Y+r.H {
			break
		}
		if rowY >= r.Y-auditRowH {
			e := a.activeScreen().modAudit[i]
			c.Text.LabelClippedFont(font, r.X+6, rowY+3, rowW, e.at.Format("15:04:05")+"   ·   "+e.action+"   ·   "+e.target, uikit.ColText, false)
			c.Text.LabelClippedFont(font, r.X+6, rowY+subLineY, rowW, e.cmd, uikit.ColTextDim, false)
		}
		rowY += auditRowH
	}
}

// modAuditSubLinePad is the slack between an audit row's two lines beyond the font height.
const modAuditSubLinePad = int32(4)

// auditRowHeight is the height of a two-line audit row for a given font height.
func auditRowHeight(fontH int32) int32 {
	return fontH*2 + modAuditSubLinePad + modAuditRowBottomPad
}

// modAuditRowBottomPad is the bottom margin below an audit row's second line.
const modAuditRowBottomPad = int32(4)

// banBoxDurLabel is the label of the chosen duration, custom first.
func (a *App) banBoxDurLabel() string {
	if a.activeScreen().banBoxCustomDur != "" {
		return courtroom.BanDurationTokenLabel(a.activeScreen().banBoxCustomDur)
	}
	return courtroom.BanDurationLabel(a.activeScreen().banBoxDur)
}

// banCmdFor builds the /ban for the chosen duration; preview, single Send and bulk share it.
func (a *App) banCmdFor(sw courtroom.ServerSoftware, ipid, uid string) string {
	if a.activeScreen().banBoxCustomDur != "" {
		return courtroom.BanCommandToken(sw, ipid, uid, a.activeScreen().banBoxCustomDur, a.activeScreen().banBoxReason)
	}
	return courtroom.BanCommand(sw, ipid, uid, a.activeScreen().banBoxDur, a.activeScreen().banBoxReason)
}

// banActionSummary is the plain-English who, how long, why line, shown before the command can be built.
func banActionSummary(isBan bool, who string, durLabel string, reason string) string {
	s := "Kick " + who
	if isBan {
		s = "Ban " + who + " for " + durLabel
	}
	if r := strings.TrimSpace(reason); r != "" {
		return s + " — reason: " + r
	}
	return s + " — (no reason given)"
}

// drawModDashBanBox is the single Ban (1) / Kick (2) box: target, duration, reason and a live command preview.
// If an IPID-only server hasn't surfaced the IPID yet, it offers a fetch instead of disabling Send.
func (a *App) drawModDashBanBox(w, h int32, pressed *bool) {
	if a.activeScreen().banBoxKind >= 3 { // kinds 3/4 are the BULK ban/kick — a different (frozen-list) box
		a.drawModBulkBox(w, h, pressed)
		return
	}
	c := a.ctx
	// Re-resolve the frozen UID's IPID (same person) so a fetch fills the preview live.
	if a.activeScreen().banBoxIPID == "" {
		if row, ok := a.rosterByUID(a.activeScreen().banBoxUID); ok && row.ipid != "" {
			a.activeScreen().banBoxIPID = row.ipid
		} else if ip := a.ipidByUID()[a.activeScreen().banBoxUID]; ip != "" {
			a.activeScreen().banBoxIPID = ip
		}
	}
	isBan := a.activeScreen().banBoxKind == 1
	_, minH := banBoxDims(a.activeScreen().banBoxKind)
	wasActive := a.banWin.dragging || a.banWin.resizing // detect the drag/resize-end frame for slot persistence
	panel := a.banBoxRect(w, h)                         // floating box: movable / resizable, non-blocking
	pw, ph := panel.W, panel.H
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColDanger)
	c.Draw.Fill(sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: floatTitleH}, uikit.ColPanelHi) // title bar / drag handle
	a.floatWinDrag(&a.banWin, sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W - 84 - modDashIn, H: floatTitleH}, pressed)
	bgrip := sdl.Rect{X: panel.X + pw - floatGripSz, Y: panel.Y + ph - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.banWin, bgrip, panel, banBoxMinW, minH, pressed)
	a.ctx.Widgets.ResizeGrip(bgrip)
	if wasActive && !a.banWin.dragging && !a.banWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelBan, panel, w, h)
	}
	x := panel.X + modDashIn
	maxW := pw - 2*modDashIn

	title := "Kick"
	if isBan {
		title = "Ban"
	}
	c.Text.Heading(x, panel.Y+12, title+"  ["+a.activeScreen().banBoxUID+"] "+a.activeScreen().banBoxName, uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawModDashBanBox/Close"), sdl.Rect{X: panel.X + pw - modDashIn - 74, Y: panel.Y + 12, W: 74, H: btnH}, "Close") {
		a.closeFloatPanel(floatBan)
		return
	}
	y := panel.Y + 44
	ipShown := a.activeScreen().banBoxIPID
	if ipShown == "" {
		ipShown = "not fetched yet"
	}
	c.Text.LabelClipped(x, y, maxW, "UID "+a.activeScreen().banBoxUID+"    IPID "+ipShown, uikit.ColTextDim)
	y += 24

	sw := a.detectedSoftware()
	if isBan {
		c.Text.Label(x, y, "Duration:", uikit.ColTextDim)
		y += 20
		y = a.drawDurationChips(uikit.ID("App.drawModDashBanBox/drawDurationChips"), x, y, maxW, true)
	}

	c.Text.Label(x, y, "Reason:", uikit.ColTextDim)
	y += 20
	reasonHint := "reason (optional)"
	if !isBan && courtroom.KickRequiresReason(sw) {
		reasonHint = "reason (required on this server)"
	}
	a.activeScreen().banBoxReason, _ = c.Fields.TextField(uikit.ID("moddashreason"), sdl.Rect{X: x, Y: y, W: maxW, H: fieldH}, a.activeScreen().banBoxReason, reasonHint)
	y += fieldH + 8

	y = a.drawReasonTemplateChips(uikit.ID("App.drawModDashBanBox/drawReasonTemplateChips"), x, y, maxW, true)

	// Summary shown even before the exact command can be built.
	c.Text.LabelClipped(x, y, maxW, banActionSummary(isBan, "["+a.activeScreen().banBoxUID+"] "+a.activeScreen().banBoxName, a.banBoxDurLabel(), a.activeScreen().banBoxReason), uikit.ColText)
	y += 24

	var cmd string
	if isBan {
		cmd = a.banCmdFor(sw, a.activeScreen().banBoxIPID, a.activeScreen().banBoxUID)
	} else {
		cmd = courtroom.KickCommand(sw, a.activeScreen().banBoxIPID, a.activeScreen().banBoxUID, a.activeScreen().banBoxReason)
	}
	c.Text.Label(x, y, "Will send:", uikit.ColTextDim)
	y += 20
	if cmd != "" {
		c.Text.LabelClipped(x, y, maxW, cmd, uikit.ColAccent)
	} else {
		needIPID := a.activeScreen().banBoxIPID == "" && (sw == courtroom.SoftwareTsuserver || sw == courtroom.SoftwareAkashi || sw == courtroom.SoftwareWitches)
		switch {
		case !a.dashSoftwareKnown():
			c.Text.LabelClipped(x, y, maxW, "Pick the server software first (Close, then Change).", uikit.ColDanger)
		case needIPID && sw == courtroom.SoftwareWitches:
			// WAP streams the IPID live in the player list; nothing to fetch.
			c.Text.LabelClipped(x, y, maxW, "WAP sends the IPID to mods in the player list. Log in as a server mod (Extras → Login) and it fills in.", uikit.ColDanger)
		case needIPID:
			c.Text.LabelClipped(x, y, maxW, "This server bans by IPID (mod-only). Fetch it, then it fills in:", uikit.ColDanger)
			if c.Widgets.Button(uikit.ID("App.drawModDashBanBox/Fetch area info (/getareas)"), sdl.Rect{X: x, Y: y + 22, W: 240, H: btnH}, "Fetch area info (/getareas)") {
				a.fetchAreaForBan()
			}
		case !isBan && courtroom.KickRequiresReason(sw) && strings.TrimSpace(a.activeScreen().banBoxReason) == "":
			c.Text.LabelClipped(x, y, maxW, "A reason is required to kick on this server.", uikit.ColDanger)
		default:
			c.Text.LabelClipped(x, y, maxW, "Missing the identifier this server needs to "+title+".", uikit.ColDanger)
		}
	}

	by := panel.Y + ph - btnH - 14
	if cmd != "" {
		send := title + " (send)"
		if c.Widgets.Button(uikit.ID("App.drawModDashBanBox").With(send), sdl.Rect{X: x, Y: by, W: 160, H: btnH}, send) {
			a.recordModAudit(title, "["+a.activeScreen().banBoxUID+"] "+a.activeScreen().banBoxName, cmd) // #13 audit log: record before it goes out
			a.sendModCommand(cmd)
			a.closeFloatPanel(floatBan)
			return
		}
	}
	if c.Widgets.Button(uikit.ID("App.drawModDashBanBox/Cancel"), sdl.Rect{X: x + 172, Y: by, W: 100, H: btnH}, "Cancel") {
		a.closeFloatPanel(floatBan)
	}
}

// drawModBulkBox is the bulk Ban (3) / Kick (4) box over a frozen UID list; Send queues one paced, audited command
// per ready target.
func (a *App) drawModBulkBox(w, h int32, pressed *bool) {
	c := a.ctx
	isBan := a.activeScreen().banBoxKind == 3
	_, minH := banBoxDims(a.activeScreen().banBoxKind)
	wasActive := a.banWin.dragging || a.banWin.resizing // detect the drag/resize-end frame for slot persistence
	panel := a.banBoxRect(w, h)                         // floating box: movable / resizable, non-blocking
	pw, ph := panel.W, panel.H
	c.Draw.Fill(panel, uikit.ColPanel)
	c.Draw.Border(panel, uikit.ColDanger)
	c.Draw.Fill(sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: floatTitleH}, uikit.ColPanelHi) // title bar / drag handle
	a.floatWinDrag(&a.banWin, sdl.Rect{X: panel.X, Y: panel.Y, W: panel.W - 84 - modDashIn, H: floatTitleH}, pressed)
	bgrip := sdl.Rect{X: panel.X + pw - floatGripSz, Y: panel.Y + ph - floatGripSz, W: floatGripSz, H: floatGripSz}
	a.floatWinResize(&a.banWin, bgrip, panel, banBoxMinW, minH, pressed)
	a.ctx.Widgets.ResizeGrip(bgrip)
	if wasActive && !a.banWin.dragging && !a.banWin.resizing { // drag/resize just ended → remember where
		a.persistPanelSlot(slotPanelBan, panel, w, h)
	}
	x := panel.X + modDashIn
	maxW := pw - 2*modDashIn

	title := "Bulk Kick"
	if isBan {
		title = "Bulk Ban"
	}
	n := len(a.activeScreen().bulkBoxUIDs)
	c.Text.Heading(x, panel.Y+12, title+"  —  "+strconv.Itoa(n)+" player(s)", uikit.ColText)
	if c.Widgets.Button(uikit.ID("App.drawModBulkBox/Close"), sdl.Rect{X: panel.X + pw - modDashIn - 74, Y: panel.Y + 12, W: 74, H: btnH}, "Close") {
		a.closeFloatPanel(floatBan)
		return
	}
	y := panel.Y + 44

	// Display is capped (up to modBulkCap targets): show the first rows, then "…and K more".
	const maxListRows = int32(6)
	listH := maxListRows*16 + 8
	listR := sdl.Rect{X: x, Y: y, W: maxW, H: listH}
	c.Draw.Border(listR, uikit.ColPanelHi)
	clipPrev := c.Draw.PushClip(listR)
	ly := listR.Y + 4
	shown, more := a.activeScreen().bulkBoxUIDs, 0
	if int32(len(shown)) > maxListRows {
		more = len(shown) - int(maxListRows-1)
		shown = shown[:maxListRows-1]
	}
	for _, uid := range shown {
		label := "[" + uid + "] (left)"
		if row, ok := a.rosterByUID(uid); ok {
			label = "[" + uid + "] " + rosterDisplayName(row)
		}
		c.Text.LabelClipped(listR.X+6, ly, maxW-12, label, uikit.ColTextDim)
		ly += 16
	}
	if more > 0 {
		c.Text.LabelClipped(listR.X+6, ly, maxW-12, "…and "+strconv.Itoa(more)+" more", uikit.ColTextDim)
	}
	c.Draw.PopClip(clipPrev)
	y += listH + 12

	if isBan {
		c.Text.Label(x, y, "Duration (applied to all):", uikit.ColTextDim)
		y += 20
		y = a.drawDurationChips(uikit.ID("App.drawModBulkBox/drawDurationChips"), x, y, maxW, false) // compact: presets + saved customs, no manage row
	}

	c.Text.Label(x, y, "Reason (applied to all):", uikit.ColTextDim)
	y += 20
	sw := a.detectedSoftware()
	reasonHint := "reason (optional)"
	if !isBan && courtroom.KickRequiresReason(sw) {
		reasonHint = "reason (required on this server)"
	}
	a.activeScreen().banBoxReason, _ = c.Fields.TextField(uikit.ID("modbulkreason"), sdl.Rect{X: x, Y: y, W: maxW, H: fieldH}, a.activeScreen().banBoxReason, reasonHint)
	y += fieldH + 8
	y = a.drawReasonTemplateChips(uikit.ID("App.drawModBulkBox/drawReasonTemplateChips"), x, y, maxW, false) // compact (no manage row) in the busy bulk box

	c.Text.LabelClipped(x, y, maxW, banActionSummary(isBan, strconv.Itoa(n)+" player(s)", a.banBoxDurLabel(), a.activeScreen().banBoxReason), uikit.ColText)
	y += 22

	// Ready = targets whose command builds now; the rest still need an IPID.
	ready := 0
	for _, uid := range a.activeScreen().bulkBoxUIDs {
		if a.bulkCommandFor(uid, isBan) != "" {
			ready++
		}
	}
	switch {
	case !a.dashSoftwareKnown():
		c.Text.LabelClipped(x, y, maxW, "Pick the server software first (Cancel, then Change).", uikit.ColDanger)
	case !isBan && courtroom.KickRequiresReason(sw) && strings.TrimSpace(a.activeScreen().banBoxReason) == "":
		c.Text.LabelClipped(x, y, maxW, "A reason is required to kick on this server.", uikit.ColDanger)
	case ready == 0:
		c.Text.LabelClipped(x, y, maxW, "No targets are ready — this server needs IPIDs (mod-only). Fetch them:", uikit.ColDanger)
		if c.Widgets.Button(uikit.ID("App.drawModBulkBox/Fetch area info (/getarea)"), sdl.Rect{X: x, Y: y + 22, W: 210, H: btnH}, "Fetch area info (/getarea)") {
			a.fetchAreaForBan()
		}
	default:
		msg := "Will send " + strconv.Itoa(ready) + " command(s) — one per player, paced."
		if skipped := n - ready; skipped > 0 {
			msg += "  " + strconv.Itoa(skipped) + " skipped (no IPID yet)."
		}
		c.Text.LabelClipped(x, y, maxW, msg, uikit.ColAccent)
	}

	by := panel.Y + ph - btnH - 14
	if ready > 0 {
		if c.Widgets.Button(uikit.ID("App.drawModBulkBox/#1042"), sdl.Rect{X: x, Y: by, W: 200, H: btnH}, title+" (send "+strconv.Itoa(ready)+")") {
			a.sendBulk(isBan)
			a.closeFloatPanel(floatBan)
			return
		}
	}
	if c.Widgets.Button(uikit.ID("App.drawModBulkBox/Cancel"), sdl.Rect{X: x + 212, Y: by, W: 100, H: btnH}, "Cancel") {
		a.closeFloatPanel(floatBan)
	}
}

// sendBulk queues one paced command per ready target, audits each, then clears the selection.
// It returns the number queued.
func (a *App) sendBulk(isBan bool) int {
	action := "Kick"
	if isBan {
		action = "Ban"
	}
	cmds := make([]string, 0, len(a.activeScreen().bulkBoxUIDs))
	for _, uid := range a.activeScreen().bulkBoxUIDs {
		cmd := a.bulkCommandFor(uid, isBan)
		if cmd == "" {
			continue // not ready (no identifier yet) — never send a broken command
		}
		target := "[" + uid + "]"
		if row, ok := a.rosterByUID(uid); ok {
			target = "[" + uid + "] " + rosterDisplayName(row)
		}
		a.recordModAudit(action, target, cmd)
		cmds = append(cmds, cmd)
	}
	if len(cmds) == 0 {
		return 0
	}
	a.queueOOCLines(cmds) // paced + capped (macroQueueCap)
	a.clearModSelected()
	a.activeScreen().bulkBoxUIDs = nil
	a.warnLine = clampLine("Queued " + strconv.Itoa(len(cmds)) + " " + action + " command(s).")
	a.warnAt = a.now()
	return len(cmds)
}

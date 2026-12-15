package ui

import (
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// AsyncAO DM threads: a mirror of the server's /pm traffic, session-scoped and bounded. Incoming lines are
// best-effort parsed from OOC (detectIncomingPM) or decoded from the DM control frame (routeIncomingPM).

// rosterUIDFor finds a player's current UID by matching their name against the live roster; "" when not visible.
func (a *App) rosterUIDFor(name string) string {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, p := range a.rosterView() {
		if strings.ToLower(p.showname) == want || strings.ToLower(p.name) == want {
			return p.uid
		}
	}
	return ""
}

// pmLine is one line of a PM conversation, a mirror of the OOC log and not a store of record.
type pmLine struct {
	fromMe bool
	text   string
	at     time.Time // local receipt time (the bubble timestamp; zero = no stamp)
}

const (
	pmThreadLineCap = 100 // per-conversation history cap
	pmThreadCap     = 32  // distinct conversations kept (bounds the map)
)

// pmAppend records one PM line under the partner's thread key, bounded per thread and in thread count.
func (a *App) pmAppend(partner string, fromMe bool, text string) {
	// Strip the zero-width control frame (courtroom/msgwire.go, magic 0x74): group invite/join/kick tags ride in PM
	// bodies, and mirroring the wire string into the thread would show them. Zero-alloc when absent.
	text = strings.TrimSpace(courtroom.StripSpriteStyle(text))
	key := a.pmThreadKey(partner)
	if key == "" || text == "" {
		return
	}
	if a.pmThreads == nil {
		a.pmThreads = map[string][]pmLine{}
	}
	if _, ok := a.pmThreads[key]; !ok && len(a.pmThreads) >= pmThreadCap {
		return // already at the conversation cap — drop the new partner, stay bounded
	}
	cur := append(a.pmThreads[key], pmLine{fromMe: fromMe, text: text, at: time.Now()})
	if len(cur) > pmThreadLineCap { // keep the newest; fresh backing so the old head frees
		cur = append([]pmLine(nil), cur[len(cur)-pmThreadLineCap:]...)
	}
	a.pmThreads[key] = cur
}

// pmThreadKey canonicalises a PM partner to a lowercased thread key.
func (a *App) pmThreadKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// detectIncomingPM best-effort parses a received PM from an OOC line into the thread (the line stays in the OOC log).
// It matches "PM from <sender>: <message>" and drops a trailing "(...)" ; formats vary across tsuserver forks.
// Outgoing PMs are recorded in sendDirectMessage.
func (a *App) detectIncomingPM(text string) {
	if sender, msg, ok := parseIncomingPM(text); ok {
		a.pmAppend(sender, false, msg)
	}
}

// routeIncomingPM files a received PM into its DM thread. Nyathena / Athena put the sender in the CT name field as
// "[PM] [UID n] <name>" (courtroom.ParsePMSender), which detectIncomingPM can't see. Control frames are stripped.
func (a *App) routeIncomingPM(uid int, sender, body string) {
	m, clean, ok := courtroom.DecodeMessageFrame(body)
	if ok {
		switch m.Kind {
		case courtroom.MsgInvite:
			a.queueGroupInvite(m.GroupID, m.GroupName, uid, sender) // explicit Accept/Decline, not auto-join
			return
		case courtroom.MsgGroupText:
			a.applyGroupText(m.GroupID, uid, sender, clean)
			return
		case courtroom.MsgJoin:
			a.applyGroupJoin(m.GroupID, uid, sender)
			return
		case courtroom.MsgLeave:
			a.applyGroupLeave(m.GroupID, uid)
			return
		case courtroom.MsgKick:
			a.applyGroupKick(m.GroupID, uid, m.TargetUID)
			return
		}
	}
	a.pmAppend(sender, false, clean) // plain DM (MsgDM or no control frame)
}

// parseIncomingPM extracts (sender, message) from a "PM from <sender>: <message>" OOC line, dropping a trailing
// "(CID 5)" / "(in Area)" annotation; ok=false otherwise. Pure.
func parseIncomingPM(text string) (sender, msg string, ok bool) {
	const prefix = "pm from "
	t := strings.TrimSpace(text)
	if len(t) < len(prefix) || !strings.EqualFold(t[:len(prefix)], prefix) {
		return "", "", false
	}
	rest := t[len(prefix):]
	idx := strings.Index(rest, ": ")
	if idx <= 0 {
		return "", "", false
	}
	sender, msg = rest[:idx], rest[idx+2:]
	if p := strings.Index(sender, " ("); p > 0 {
		sender = sender[:p]
	}
	sender, msg = strings.TrimSpace(sender), strings.TrimSpace(msg)
	if sender == "" || msg == "" {
		return "", "", false
	}
	return sender, msg, true
}

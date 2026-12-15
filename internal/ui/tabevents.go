package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// handleTabEvent is the one place a tab's server events are logged and alerted, for the tab on screen and the tabs
// behind it alike, so the two follow one rule set. s is the tab's state; behind is its tab when it is not on screen,
// nil when it is. What only the screen does (sounds, the window flash, panels, the roster) stays in
// handleSessionEvents. It reports whether the event goes on to the tab's room.
func (a *App) handleTabEvent(s *sessionState, behind *courtTab, ev courtroom.Event) (toRoom bool) {
	var alerts tab.Alerts
	toRoom = a.handleTabEventWith(s, behind, ev, &alerts)
	a.deliverAlertsForState(s, &alerts)
	return toRoom
}

// handleTabEventWith is handleTabEvent plus the per-packet alert collector shared by a connection's players. A nil
// alerts drops alert requests (direct callers use handleTabEvent, which delivers its own).
func (a *App) handleTabEventWith(s *sessionState, behind *courtTab, ev courtroom.Event, alerts *tab.Alerts) (toRoom bool) {
	ad := a.newTabEventAdapter(s, behind)
	front := behind == nil
	if ad.t == nil {
		return false
	}
	// The pinned tab is on screen, so like the active tab it counts no unread messages.
	onScreen := front || behind == a.splitTab
	rules := ad.t.Rules
	switch ev.Kind {
	case courtroom.EventReady:
		a.onTabHandshakeReady(s, behind)
		return true
	case courtroom.EventCharPicked:
		if !front {
			if s.reconnectSide != "" {
				s.draftRef().Side = s.reconnectSide
			}
			if s.reconnectIni != "" {
				s.draftRef().Iniswap = s.reconnectIni
			}
			s.reconnectSide, s.reconnectIni, s.reconnectChar = "", "", ""
		}
		return true
	case courtroom.EventMessage:
		if !a.logTabMessage(ad, ev, alerts) {
			return false
		}
		if ev.Message != nil {
			a.noteEvidencePresentedFor(s, behind, onScreen, ev.Message)
		}
		return true
	case courtroom.EventWTCE:
		if behind != nil {
			a.showWTCEForTab(s, behind, onScreen, ev.Text, ev.Int)
		}
		return true
	case courtroom.EventOOC:
		if rulesIgnored(rules, ev.Name) {
			return false // #81: ignored player's OOC — drop it (the room ignores OOC, so this is a clean skip)
		}
		if front {
			// Received private message (Nyathena / Athena attribute the sender in the CT name as "[PM] [UID n]
			// <name>"): file it in its DM thread; it also stays in the OOC log.
			if uid, sender, ok := courtroom.ParsePMSender(ev.Name); ok {
				a.routeIncomingPM(uid, sender, ev.Text)
			}
			a.pushOOC(ev.Name+": "+ev.Text, ev.Name, ev.FromServer)
		} else {
			// the same path the tab in front takes, against this tab's own logs, DM/group state (per-tab
			// screen) and /gas echo window: point the pass at this tab for the call.
			saved := a.passState
			a.passState = s
			if uid, sender, ok := courtroom.ParsePMSender(ev.Name); ok {
				a.routeIncomingPM(uid, sender, ev.Text)
			}
			logged := a.pushOOC(ev.Name+": "+ev.Text, ev.Name, ev.FromServer)
			a.passState = saved
			// OOC doesn't bump unread by default because servers post auto-messages there. Opt in through Settings.
			if logged && rules.NotifyOnOOC && !onScreen {
				behind.unread++
			}
		}
		// OOC callwords opt-in (default OFF); /ga roster never self-pings. Only record on a match, so a tab whose own
		// names don't match can't swallow a later tab's mention.
		if alerts != nil && rules.CallwordsOOC && !looksLikeAreaList(ev.Text) {
			names := a.mentionNamesFor(ad.t)
			if cw, ok := a.matchCallwordsRules(s, rules, ev.Text, names, isSelfName(ev.Name, names)); ok {
				alerts.RecordCallword(tab.CallwordAlert{Word: cw.Word, Mention: cw.Mention})
			}
		}
	case courtroom.EventModcall:
		a.logTabLine(s, behind, "[MOD CALL] "+ev.Text, rules)
		if alerts != nil {
			alerts.RecordModcall(tab.ModcallAlert{
				Notice:   ev.Text,
				SaveClip: rules.AutoClipModcall,
				Clip:     modcallClipFromLog(s.logsRef().IC()),
			})
		}
	case courtroom.EventBackground:
		// Remember it for next visit's pre-warm; the room still consumes the event.
		a.d.Prefs.RememberServerBackground(s.serverKey, ev.Text)
		if ev.Wipe {
			// Also drop the overlays AO2's set_background teardown drops that live on the tab state, not the Scene:
			// the WT/CE splash and the evidence popup (ui_vp_evidence_display->reset); the session drops the
			// testimony badge. Deliberate deviation: AO2 stops testimony on every BN; we do it only in the wipe
			// branch so a plain /bg is unchanged.
			scr := a.screenForTabState(s, behind)
			scr.wtceName, scr.evShowImg = "", ""
			s.pendingWTCE, s.pendingEvShowImg = "", ""
		}
	case courtroom.EventSetPos:
		// SP, or a KFO-family area change's BN, which carries the pos and sends no SP: the server moved us.
		s.draftRef().Side = ev.Text
	case courtroom.EventMusic:
		// Log "<name> has played a song: <song>" in the IC log like webAO and AO2-Client (handle_song).
		a.logMusicChangeWithRules(s, rules, ev)
		if track, ok := musicTrackForEvent(s, ev); ok {
			t := behind
			if front {
				t = a.activeTabRef()
			}
			plan := a.musicPolicy().TrackChanged(a.tabRefFor(t), track, a.now())
			if !front || a.activeState().room == nil {
				// A hidden room plays nothing, and an active tab without a room (character select) has no room to play
				// it either; otherwise the active room's own EventMusic handling starts the track.
				a.musicApply(plan)
			}
		}
	case courtroom.EventPlayersUpdated, courtroom.EventCommandsUpdated, courtroom.EventSettingsUpdated:
		a.screenForTabState(s, behind).cmdHints.stale = true // the hints offer players, commands and settings
	case courtroom.EventAuth:
		// AO2 surfaces auth transitions as CLIENT lines in the OOC log (on_authentication_state_received).
		switch {
		case ev.Int >= 1:
			a.logTabLine(s, behind, "CLIENT: Logged in as a moderator.", rules)
		case ev.Int == 0:
			a.logTabLine(s, behind, "CLIENT: Login unsuccessful.", rules)
		default:
			a.logTabLine(s, behind, "CLIENT: You were logged out.", rules)
		}
	case courtroom.EventCase:
		a.logTabLine(s, behind, "[CASE] "+ev.Text, rules)
	case courtroom.EventNotice:
		a.logTabLine(s, behind, "[SERVER] "+ev.Text, rules)
	case courtroom.EventMuted:
		if ev.Int == 1 {
			a.logTabLine(s, behind, "[SERVER] You have been muted — you can't speak in-character.", rules)
		} else {
			a.logTabLine(s, behind, "[SERVER] You have been unmuted.", rules)
		}
	case courtroom.EventDisconnect:
		if !front {
			// Detach the conn as well as marking dead: a dead tab that kept s.conn != nil was never reaped by
			// allocateTab and counted against the tab cap.
			a.markBackgroundTabDead(behind, ev.Text) // "Kicked: …" / "Banned: …" — the dialog names it on activation, log line written there
		}
	}
	return true
}

// logTabMessage logs an IC message for its tab and raises its alerts, and reports whether it goes on to the room.
func (a *App) logTabMessage(ad *tabEventAdapter, ev courtroom.Event, alerts *tab.Alerts) bool {
	s, behind, rules := ad.s, ad.behind, ad.t.Rules
	m := ev.Message
	if m == nil {
		return true
	}
	own := s.sess != nil && m.CharID == s.sess.MyCharID
	// Our own message echoed back: the server accepted it, so now the input clears (see noteOwnICEcho). Above the
	// ignore filter: it's our line.
	if own {
		s.noteOwnICEcho()
	}
	if ignoreSpeakerRules(rules, m) {
		return false // #81: ignored player — drop IC entirely (no log, no sprite/blip via room, no recording)
	}
	force := rules.ForceCharNames
	// The log's name resolves through the same char.ini rung as the plate, on the tab's own server.
	shownames := roomCharResolver{roomState{a: a, s: s}}
	line, speaker, bodyRuneStart, styles := icLogEntry(m, force, shownames.IniShownameFor)
	if a.pushICStyled(s, line, m.TextColor, speaker, styles, bodyRuneStart) {
		// The speaker's position (wire Side) rides each entry for the pos filter; a message has a play-queue
		// counterpart only on the tab in front, so ghost text (ghosttext.go) never hides background lines.
		s.logsRef().SetLastICPosSpeech(icPos(m), behind == nil)
	}
	a.noteShowname(s, behind, m.CharName, m.Showname) // live-roster name cache
	a.notePairPartner(s, behind, m)                   // #20: track each player's current pair
	// unread counts IC messages from other players only, on tabs that are not on screen (the pinned tab is).
	if behind != nil && behind != a.splitTab && !own {
		behind.unread++
	}
	if rules.DetailedLog {
		a.logDetailed(s.serverName, s.logSession, m) // detailed transcript (opt-in), the tab's own file
	}
	if alerts != nil {
		names := a.mentionNamesFor(ad.t)
		if cw, ok := a.matchCallwordsRules(s, rules, m.Message, names, isSelfName(m.CharName, names)); ok {
			alerts.RecordCallword(tab.CallwordAlert{Word: cw.Word, Mention: cw.Mention})
		}
	}
	return true
}

// logTabLine adds a system line to a tab's OOC log; a tab behind the screen counts it as unread only when the
// player opted into OOC notifications (the pinned tab is on screen and counts none).
func (a *App) logTabLine(s *sessionState, behind *courtTab, line string, rules tab.AlertRules) {
	if behind == nil {
		a.pushOOC(line, "", false)
		return
	}
	a.appendOOC(s, line, "", false)
	if behind != a.splitTab && rules.NotifyOnOOC {
		behind.unread++
	}
}

// ignoredOOC reports whether an OOC name is ignored on serverKey.
func (a *App) ignoredOOC(serverKey, name string) bool {
	return serverKey != "" && a.d.Prefs.Load().ServerIgnoreMatch(serverKey, name)
}

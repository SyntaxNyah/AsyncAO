package ui

import "github.com/SyntaxNyah/AsyncAO/internal/courtroom"

// handleTabEvent is the one place a tab's server events are logged and alerted, for the tab on screen and the tabs
// behind it alike, so the two follow one rule set. s is the tab's state; behind is its tab when it is not on screen,
// nil when it is. What only the screen does (sounds, the window flash, panels, the roster) stays in
// handleSessionEvents. It reports whether the event goes on to the tab's room.
func (a *App) handleTabEvent(s *sessionState, behind *courtTab, ev courtroom.Event) (toRoom bool) {
	front := behind == nil
	switch ev.Kind {
	case courtroom.EventMessage:
		return a.logTabMessage(s, behind, ev)
	case courtroom.EventOOC:
		if a.ignoredOOC(s.serverKey, ev.Name) {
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
			a.appendOOC(s, stripDisplayTail(ev.Name+": "+ev.Text, ev.Name), ev.Name, ev.FromServer)
			// OOC doesn't bump unread by default because servers post auto-messages there. Opt in through Settings.
			if a.d.Prefs.Load().NotifyOnOOC {
				behind.unread++
			}
		}
		if a.d.Prefs.Load().CallwordsOOC && !looksLikeAreaList(ev.Text) { // OOC callwords opt-in (default OFF); /ga roster never self-pings
			names := a.mentionNames(s)
			a.checkCallwords(ev.Text, names, isSelfName(ev.Name, names))
		}
	case courtroom.EventModcall:
		a.logTabLine(s, behind, "[MOD CALL] "+ev.Text)
		a.signalModcall(s.serverName, ev.Text)            // desktop toast (opt-in), from any tab
		a.autoClipModcall(s.serverName, s.icLog, ev.Text) // freeze IC context for mods (opt-out), on any tab
	case courtroom.EventBackground:
		// Remember it for next visit's pre-warm; the room still consumes the event.
		a.d.Prefs.RememberServerBackground(s.serverKey, ev.Text)
		if ev.Wipe {
			// Also drop the overlays AO2's set_background teardown drops that live on the tab state, not the Scene:
			// the WT/CE splash and the evidence popup (ui_vp_evidence_display->reset); the session drops the
			// testimony badge. Deliberate deviation: AO2 stops testimony on every BN; we do it only in the wipe
			// branch so a plain /bg is unchanged.
			s.wtceName, s.evShowImg = "", ""
		}
	case courtroom.EventSetPos:
		// SP, or a KFO-family area change's BN, which carries the pos and sends no SP: the server moved us.
		s.sidePref = ev.Text
	case courtroom.EventMusic:
		// Log "<name> has played a song: <song>" in the IC log like webAO and AO2-Client (handle_song).
		a.logMusicChange(s, ev)
		if !front {
			// Only an audible cross-tab stream owned by this tab follows from behind; its room is hidden and silent.
			if url, ok := a.backgroundMusicFollow(s); ok {
				a.d.Audio.PlayMusic(url, ev.Loop, ev.MusicEffects) // AssetType: Music
			}
		}
	case courtroom.EventPlayersUpdated, courtroom.EventCommandsUpdated, courtroom.EventSettingsUpdated:
		s.cmdHints.stale = true // the hints offer players, commands and settings
	case courtroom.EventPlayerAdded:
		a.noteAddedPlayer(s, ev)
		return false
	case courtroom.EventPlayerRefused:
		a.showWarning(ev.Text)
		return false
	case courtroom.EventAuth:
		// AO2 surfaces auth transitions as CLIENT lines in the OOC log (on_authentication_state_received).
		switch {
		case ev.Int >= 1:
			a.logTabLine(s, behind, "CLIENT: Logged in as a moderator.")
		case ev.Int == 0:
			a.logTabLine(s, behind, "CLIENT: Login unsuccessful.")
		default:
			a.logTabLine(s, behind, "CLIENT: You were logged out.")
		}
	case courtroom.EventCase:
		a.logTabLine(s, behind, "[CASE] "+ev.Text)
	case courtroom.EventNotice:
		a.logTabLine(s, behind, "[SERVER] "+ev.Text)
	case courtroom.EventMuted:
		if ev.Int == 1 {
			a.logTabLine(s, behind, "[SERVER] You have been muted — you can't speak in-character.")
		} else {
			a.logTabLine(s, behind, "[SERVER] You have been unmuted.")
		}
	case courtroom.EventDisconnect:
		if !front {
			behind.dead = true
			behind.deadReason = ev.Text // "Kicked: …" / "Banned: …" — the dialog names it on activation
			a.appendOOC(s, "SERVER: disconnected: "+ev.Text, "", false)
		}
	}
	return true
}

// logTabMessage logs an IC message for its tab and raises its alerts, and reports whether it goes on to the room.
func (a *App) logTabMessage(s *sessionState, behind *courtTab, ev courtroom.Event) bool {
	m := ev.Message
	if m == nil {
		return true
	}
	// Our own message echoed back: the server accepted it, so now the input clears (see noteOwnICEcho). Above the
	// ignore filter: it's our line.
	if s.sess != nil && m.CharID == s.sess.MyCharID {
		s.noteOwnICEcho()
	}
	if a.ignoreSpeaker(s.serverKey, m) {
		return false // #81: ignored player — drop IC entirely (no log, no sprite/blip via room, no recording)
	}
	fr, fc := a.friendMessage(s.serverKey, m)
	force := a.d.Prefs.Load().ForceCharNames
	// The log's name resolves through the same char.ini rung as the plate, on the tab's own server.
	shownames := roomCharResolver{roomState{a: a, s: s}}
	line, speaker, bodyRuneStart, styles := icLogEntry(m, force, a.friendNick(s.serverKey, m), shownames.IniShownameFor)
	if a.pushICStyled(s, line, m.TextColor, fr, fc, speaker, styles, bodyRuneStart) {
		last := &s.icLog[len(s.icLog)-1]
		last.pos = icPos(m) // the speaker's position (wire Side) per entry, for the advanced pos filter
		// This line has a message in the play queue behind it: the log is written on arrival, the courtroom speaks it
		// later, and ghost text (ghosttext.go) pairs the two by counting. A room behind the screen plays nothing.
		last.speech = behind == nil
	}
	s.noteShowname(m.CharName, m.Showname) // live-roster name cache
	s.notePairPartner(m)                   // #20: track each player's current pair
	if behind != nil {
		behind.unread++
	}
	if fr {
		a.signalFriend(s.serverName, m)
	}
	a.logDetailed(s.serverName, s.logSession, m) // detailed transcript (opt-in), the tab's own file
	names := a.mentionNames(s)
	a.checkCallwords(m.Message, names, isSelfName(m.CharName, names))
	return true
}

// logTabLine adds a system line to a tab's OOC log; a tab behind the screen counts it as unread.
func (a *App) logTabLine(s *sessionState, behind *courtTab, line string) {
	if behind == nil {
		a.pushOOC(line, "", false)
		return
	}
	a.appendOOC(s, line, "", false)
	behind.unread++
}

// ignoredOOC reports whether an OOC name is ignored on serverKey.
func (a *App) ignoredOOC(serverKey, name string) bool {
	return serverKey != "" && a.d.Prefs.Load().ServerIgnoreMatch(serverKey, name)
}

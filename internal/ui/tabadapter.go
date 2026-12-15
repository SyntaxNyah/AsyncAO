package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// tabEventAdapter carries one tab's tab-side state (Logs, Draft, Rules) in a tab.Tab for the duration of a UI event
// handler, then copies it back to the UI's interim sessionState/courtTab storage. tab.Handle consumes packets and
// would re-run Session.HandlePacket, while the UI needs the packet's events for the screen half; this adapter is the
// event-level bridge to the same tab.Tab model and AlertRules policy, so logs, drafts, alert rules and alerts have one
// owner and room/log side effects are not applied twice.
type tabEventAdapter struct {
	a         *App
	s         *sessionState
	behind    *courtTab
	t         *tab.Tab
	origLogs  *tab.Logs
	origDraft *tab.Draft
	prevLogs  *tab.Logs
	prevDraft *tab.Draft
	committed bool
}

// newTabEventAdapter snapshots s's tab-side state into a tab.Tab and points s's logs/draft accessors at it for the
// handler. commit copies the tab state back to the original storage and restores the pointers.
func (a *App) newTabEventAdapter(s *sessionState, behind *courtTab) *tabEventAdapter {
	ad := &tabEventAdapter{a: a, s: s, behind: behind}
	if s == nil {
		return ad
	}
	if behind != nil {
		behind.bindLogs()
	}
	origLogs := s.logsRef()
	origDraft := s.draftRef()
	ad.origLogs, ad.origDraft = origLogs, origDraft
	ad.prevLogs, ad.prevDraft = s.logs, s.draft

	t := tab.New(tab.Deps{Rules: a.tabRulesFor(s), Now: a.now})
	t.Name = s.serverName
	t.Address = s.serverKey
	t.Conn = s.conn
	t.PlayerID = s.playerID
	t.Session = s.sess
	t.Room = nil // the UI feeds s.room itself; tab-side handling must not feed it a second time
	if behind != nil {
		if behind.ref != nil {
			t.ID = behind.ref.ID
		}
		t.Colour = uint8(behind.color)
		t.CustomLabel = behind.customLabel
	}
	if s.conn != nil {
		t.Status = s.conn.Status()
	}
	t.Logs = *origLogs
	t.Draft = *origDraft
	ad.t = t
	// Route the handler's s.logsRef()/s.draftRef() calls into the tab.Tab copies.
	s.logs = &t.Logs
	s.draft = &t.Draft
	return ad
}

// commit copies the adapter's tab-side state back to s's original log/draft storage and restores the state pointers.
func (ad *tabEventAdapter) commit() {
	if ad == nil || ad.committed || ad.t == nil || ad.s == nil {
		return
	}
	ad.committed = true
	*ad.origLogs = ad.t.Logs
	*ad.origDraft = ad.t.Draft
	ad.s.logs, ad.s.draft = ad.prevLogs, ad.prevDraft
	if ad.s.logs == nil {
		ad.s.logs = ad.origLogs
	}
	if ad.s.draft == nil {
		ad.s.draft = ad.origDraft
	}
}

// tabRulesFor builds the per-frame AlertRules snapshot from the active preferences and per-server ignore list. It is
// shared by the event adapter and the Send* helpers so both paths agree on showname, alert opt-ins and ignores.
func (a *App) tabRulesFor(s *sessionState) tab.AlertRules {
	if a.d.Prefs == nil {
		return tab.AlertRules{}
	}
	p := a.d.Prefs.Load()
	rules := tab.AlertRules{
		NotifyOnOOC:     p.NotifyOnOOC,
		CallwordsOOC:    p.CallwordsOOC,
		MentionSelf:     p.MentionSelf,
		ForceCharNames:  p.ForceCharNames,
		DetailedLog:     p.DetailedLog,
		ShowSongURL:     p.ShowSongURL,
		PerAreaScroll:   p.PerAreaScroll,
		AutoClipModcall: p.AutoClipModcall,
		Showname:        p.Showname,
		Callwords:       p.CallWords(),
	}
	if s != nil && s.serverKey != "" {
		rules.Ignored = p.ServerIgnored(s.serverKey)
	}
	return rules
}

// tabForState builds a tab.Tab view over s (and its courtTab when parked), ready for a tab.Send* call. The returned
// commit writes the tab's Draft and Logs back into s; Session points at the live room session.
func (a *App) tabForState(s *sessionState, behind *courtTab) (*tab.Tab, func()) {
	if s == nil {
		return nil, func() {}
	}
	logs := s.logsRef()
	draft := s.draftRef()
	t := tab.New(tab.Deps{
		Transcript: uiTabTranscript{a: a, s: s},
		Rules:      a.tabRulesFor(s),
		Now:        a.now,
	})
	t.Name = s.serverName
	t.Address = s.serverKey
	t.Conn = s.conn
	t.PlayerID = s.playerID
	t.Session = s.sess
	t.Room = s.room
	if behind != nil {
		if behind.ref != nil {
			t.ID = behind.ref.ID
		}
		t.Colour = uint8(behind.color)
		t.CustomLabel = behind.customLabel
	}
	if s.conn != nil {
		t.Status = s.conn.Status()
	}
	t.Logs = *logs
	t.Draft = *draft
	commit := func() {
		*logs = t.Logs
		*draft = t.Draft
	}
	return t, commit
}

// uiTabTranscript adapts a sessionState's detailed transcript writer to tab.Transcript.
type uiTabTranscript struct {
	a *App
	s *sessionState
}

func (w uiTabTranscript) WriteIC(m *protocol.ChatMessage) {
	if w.a == nil || w.s == nil {
		return
	}
	w.a.logDetailed(w.s.serverName, w.s.logSession, m)
}

func (w uiTabTranscript) WriteOOC(line string) {
	if w.a == nil || w.s == nil {
		return
	}
	w.a.logDetailedOOC(w.s.serverName, w.s.logSession, line)
}

// tabForSendState is tabForState for the active sessionState, finding its owning courtTab when parked.
func (a *App) tabForSendState(s *sessionState) (*tab.Tab, func()) {
	if a == nil || s == nil {
		return nil, func() {}
	}
	return a.tabForState(s, a.courtTabForState(s))
}

// courtTabForState finds the courtTab currently owning s, nil for a session not parked in a tab.
func (a *App) courtTabForState(s *sessionState) *courtTab {
	for _, t := range a.tabs {
		if t != nil && t.state == s {
			return t
		}
	}
	return nil
}

// rulesIgnored reports whether name is in rules.Ignored, matching the tab package's ignore rule.
func rulesIgnored(rules tab.AlertRules, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, n := range rules.Ignored {
		if strings.EqualFold(strings.TrimSpace(n), name) {
			return true
		}
	}
	return false
}

// mentionNamesFor returns the tab's effective showname and character names, using the adapter's Draft/Rules snapshot.
func (a *App) mentionNamesFor(t *tab.Tab) []string {
	if t == nil {
		return nil
	}
	charName := ""
	if t.Session != nil && t.Session.MyCharID >= 0 && t.Session.MyCharID < len(t.Session.Chars) {
		charName = t.Session.Chars[t.Session.MyCharID].Name
	}
	return []string{t.Draft.EffectiveShowname(t.Rules.Showname), charName}
}

// matchCallwordsRules is matchCallwords against a rules snapshot rather than re-reading preferences.
func (a *App) matchCallwordsRules(rules tab.AlertRules, text string, selfNames []string, mine bool) (tab.CallwordAlert, bool) {
	if a.inLoginGrace() || text == "" {
		return tab.CallwordAlert{}, false
	}
	lower := strings.ToLower(text)
	for _, w := range rules.Callwords {
		if callwordHit(lower, w) {
			return tab.CallwordAlert{Word: w}, true
		}
	}
	if mine || !rules.MentionSelf {
		return tab.CallwordAlert{}, false
	}
	for _, n := range selfNames {
		n = strings.TrimSpace(n)
		if utf8.RuneCountInString(n) < mentionMinRunes {
			continue
		}
		if containsWord(lower, strings.ToLower(n)) {
			return tab.CallwordAlert{Word: n, Mention: true}, true
		}
	}
	return tab.CallwordAlert{}, false
}

// ignoreSpeakerRules reports whether an IC message is from a player matched by rules.Ignored.
func ignoreSpeakerRules(rules tab.AlertRules, m *protocol.ChatMessage) bool {
	if m == nil {
		return false
	}
	name := strings.TrimSpace(m.Showname)
	if name == "" {
		name = strings.TrimSpace(m.CharName)
	}
	return rulesIgnored(rules, name)
}

package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// tabEventAdapter carries one tab's model (the owning courtTab's *tab.Tab, or a transient tab sharing a tab-less
// session's own Logs/Draft/Prompts) for the duration of a UI event handler. State is shared by pointer, never copied:
// the owning tab's Logs, Draft and Prompts are the session's.
type tabEventAdapter struct {
	a      *App
	s      *sessionState
	behind *courtTab
	t      *tab.Tab
}

// newTabEventAdapter builds the tab model of s with a fresh Rules snapshot for the handler.
func (a *App) newTabEventAdapter(s *sessionState, behind *courtTab) *tabEventAdapter {
	ad := &tabEventAdapter{a: a, s: s, behind: behind}
	if s == nil {
		return ad
	}
	ad.t = a.tabForEvent(s, behind)
	return ad
}

// tabForEvent returns s's tab model for reading by an event handler: the owning courtTab's ref when one owns s,
// otherwise a transient tab over the session's own state. Either way it shares the state pointers.
func (a *App) tabForEvent(s *sessionState, behind *courtTab) *tab.Tab {
	owner := behind
	if owner == nil {
		owner = a.courtTabForState(s)
	}
	if owner != nil {
		ref := a.tabRefFor(owner)
		owner.bind()
		ref.Rules = a.tabRulesFor(s)
		return ref
	}
	// Tab-less state (lobby/tests): a transient model sharing the session's own Logs, Draft and Prompts.
	t := tab.New(tab.Deps{Rules: a.tabRulesFor(s), Now: a.wallNow})
	t.Name = s.serverName
	t.Address = s.serverKey
	t.Conn = s.conn
	t.PlayerID = s.playerID
	t.Session = s.sess
	if s.conn != nil {
		t.Status = s.conn.Status()
	}
	t.Logs, t.Draft, t.Prompts = s.logsRef(), s.draftRef(), s.promptsRef()
	return t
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

// tabForState returns the tab model for a tab.Send* call: the owning tab's own *tab.Tab (no transient copy),
// with a fresh Rules snapshot. Only a tab-less session (lobby/tests) gets a transient tab sharing its own Logs,
// Draft and Prompts. The returned commit is a no-op kept for callers.
func (a *App) tabForState(s *sessionState, behind *courtTab) (*tab.Tab, func()) {
	if s == nil {
		return nil, func() {}
	}
	owner := behind
	if owner == nil {
		owner = a.courtTabForState(s)
	}
	if owner != nil {
		ref := a.tabRefFor(owner)
		owner.bind()
		ref.Rules = a.tabRulesFor(s)
		return ref, func() {}
	}
	t := tab.New(tab.Deps{
		Transcript: uiTabTranscript{a: a, s: s},
		Rules:      a.tabRulesFor(s),
		Now:        a.wallNow,
	})
	t.Name = s.serverName
	t.Address = s.serverKey
	t.Conn = s.conn
	t.PlayerID = s.playerID
	t.Session = s.sess
	t.Room = s.room
	if s.conn != nil {
		t.Status = s.conn.Status()
	}
	t.Logs, t.Draft, t.Prompts = s.logsRef(), s.draftRef(), s.promptsRef()
	return t, func() {}
}

// uiTabTranscript adapts a tab's detailed transcript writer to tab.Transcript; it follows the tab's current session
// state, so a reconnect/reset does not detach it.
type uiTabTranscript struct {
	a   *App
	tab *courtTab
	s   *sessionState
}

func (w uiTabTranscript) state() *sessionState {
	if w.tab != nil {
		return w.tab.state
	}
	return w.s
}

func (w uiTabTranscript) WriteIC(m *protocol.ChatMessage) {
	st := w.state()
	if w.a == nil || st == nil {
		return
	}
	w.a.logDetailed(st.serverName, st.logSession, m)
}

func (w uiTabTranscript) WriteOOC(line string) {
	st := w.state()
	if w.a == nil || st == nil {
		return
	}
	w.a.logDetailedOOC(st.serverName, st.logSession, line)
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

// matchCallwordsRules finds the highlight word or self-mention in text, if any (AO2-Client's word_call sfx), against
// a rules snapshot rather than the live preferences, with the login grace window taken from the session text belongs
// to (per tab). It only matches; the alert pings and flashes once tabs.DeliverAlerts hands it to the alert sink.
func (a *App) matchCallwordsRules(s *sessionState, rules tab.AlertRules, text string, selfNames []string, mine bool) (tab.CallwordAlert, bool) {
	if a.inLoginGraceFor(s) || text == "" {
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

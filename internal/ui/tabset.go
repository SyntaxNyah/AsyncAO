package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/connection"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// tabRefFor is t's model in the tab set: created on first use (and it owns Logs, Draft and Prompts from then on),
// refreshed from the current UI tab state. Colour and custom label belong to the model and are not touched here.
func (a *App) tabRefFor(t *courtTab) *tab.Tab {
	if t == nil {
		return nil
	}
	if t.ref == nil {
		a.nextTabID++
		t.ref = tab.New(tab.Deps{Transcript: uiTabTranscript{a: a, tab: t}, Now: a.wallNow})
		t.ref.ID = a.nextTabID
	}
	ref := t.ref
	if s := t.state; s != nil {
		ref.Name = s.serverName
		ref.Conn = s.conn
		ref.PlayerID = s.playerID
		ref.Session = s.sess
		ref.Room = s.room
		// Always written so the mirror never keeps a previous connection's status; a tab with no connection that is
		// not marked dead reports the zero status (it is not reaped: reapable() needs dead).
		switch {
		case s.conn != nil:
			ref.Status = s.conn.Status()
		case t.dead:
			ref.Status = connection.Status{Phase: connection.Ended}
		default:
			ref.Status = connection.Status{}
		}
	}
	return ref
}

// courtTabForRef finds the courtTab for a tab-set reference.
func (a *App) courtTabForRef(ref *tab.Tab) *courtTab {
	if ref == nil {
		return nil
	}
	for _, t := range a.tabs {
		if t != nil && t.ref == ref {
			return t
		}
	}
	return nil
}

// syncTabSet refreshes the tab set from the UI's tab list and active/pinned pointers, and returns it. The UI list stays
// the view read by drawing code; the set owns reconnect scheduling and the active/pinned/history bookkeeping.
func (a *App) syncTabSet() *tabs.Set {
	if a.tabSet == nil {
		limit, across := config.DefaultMultiTabCap, false
		if a.d.Prefs != nil {
			limit = a.d.Prefs.Load().TabCap()
			across = a.d.Prefs.Load().MusicAcrossTabs
		}
		a.tabSet = tabs.NewSet(limit, across)
	}
	// Lobby fast path: with no tabs open and none in the set there is nothing to mirror, so the per-frame reconnect
	// pump does not pay two preference loads. The first tab opening syncs limit and membership.
	if len(a.tabs) == 0 && len(a.tabSet.Tabs()) == 0 && a.splitTab == nil {
		return a.tabSet
	}
	limit := config.DefaultMultiTabCap
	if a.d.Prefs != nil {
		limit = a.d.Prefs.Load().TabCap()
	}
	a.tabSet.SetLimit(limit)
	a.tabRefs = a.tabRefs[:0]
	for _, t := range a.tabs {
		a.tabRefs = append(a.tabRefs, a.tabRefFor(t))
	}
	active := a.tabRefFor(a.activeTabRef())
	pinned := a.tabRefFor(a.splitTab)
	s := a.tabSet
	need := len(s.Tabs()) != len(a.tabRefs) || s.Active() != active || s.Pinned() != pinned
	if !need {
		for i, ref := range a.tabRefs {
			if s.At(i) != ref {
				need = true
				break
			}
		}
	}
	if need {
		s.Sync(a.tabRefs, active, pinned)
	}
	return s
}

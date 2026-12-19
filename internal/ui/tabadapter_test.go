package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// sending from a tab uses that tab's own model value, not a transient copy.
func TestSendUsesTheTabsOwnModel(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	first := &courtTab{state: &sessionState{serverName: "A", serverKey: "ws://a", sess: courtroom.NewOfflineSession("Phoenix")}}
	a.tabs = []*courtTab{first}
	a.activeTab = 0
	a.activeState().sess = first.state.sess
	got, commit := a.tabForState(a.activeState(), nil)
	defer commit()
	if want := a.tabRefFor(first); got != want {
		t.Errorf("tabForState returned transient model %p, want the tab's own model %p", got, want)
	}
}

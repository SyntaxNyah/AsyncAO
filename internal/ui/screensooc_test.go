package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// on return the log marks where the unread messages start: the first draw must not wipe the read mark and
// must show the log at the first unread line with the new-messages pill, not jump to the bottom as read.
func TestReturningTabKeepsTheUnreadDivider(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activateTab(1) // tab 0 is in court, now in the background
	tab0 := a.tabs[0]
	logs := tab0.state.logsRef()
	logs.MarkICRead()
	marked := len(logs.IC())
	a.pushIC(tab0.state, "Edgeworth: first missed line", 0, "Edgeworth")
	a.pushIC(tab0.state, "Edgeworth: second missed line", 0, "Edgeworth")

	a.activateTab(0)
	if got := logs.ICReadMark(); got != marked {
		t.Fatalf("activation moved the read mark: %d, want %d", got, marked)
	}
	a.drawICLogList(sdl.Rect{X: 0, Y: 0, W: 420, H: 300}, false)
	if got := logs.ICReadMark(); got != marked {
		t.Errorf("first draw after return marked the log read (%d, want %d), erasing the unread divider", got, marked)
	}
	if a.activeScreen().icStick {
		t.Error("returning tab with unread messages stuck to the bottom; the divider and 'new' pill must be visible")
	}
}

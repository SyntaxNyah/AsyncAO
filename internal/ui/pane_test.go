package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

// TestDrawingPaneFollowsThePass pins that graphics follow the visible pane, not appState: the default pass draws
// through the main pane, a special pass (pinned, preview, replay) redirects App.pane to its own stage, and restoring
// the pane pointer brings the main stage back.
func TestDrawingPaneFollowsThePass(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	mainStage := render.NewViewport(nil, false)
	a.mainPane = paneForStage(mainStage)
	if a.stage() != mainStage {
		t.Fatal("with no pass override, the main pane must be the drawing pane")
	}
	otherStage := render.NewViewport(nil, false)
	other := paneForStage(otherStage)
	a.pane = other
	if a.stage() != otherStage {
		t.Fatal("App.pane must redirect the drawing pane for a pinned/preview/replay pass")
	}
	laterStage := render.NewViewport(nil, false)
	a.pane = paneForStage(laterStage)
	if a.stage() != laterStage {
		t.Fatal("switching the pass pane must follow the new viewport")
	}
	a.pane = nil
	if a.stage() != mainStage {
		t.Fatal("clearing the pass pane must return to the main stage")
	}
}

// TestParkAndUnpinClearThePanesPageCaches pins the no-image rule at its visible boundaries: a tab leaving the main stage or a
// tab leaving the pin drops the pane's index-keyed icon/emote/player page caches, so no background stage keeps
// another tab's pictures and the next render re-resolves its own.
func TestParkAndUnpinClearThePanesPageCaches(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()

	mp := a.mainDrawingPane()
	mp.iconPages = make([]*render.TexturePage, 1)
	mp.emoteBtnOff = make([]*render.TexturePage, 1)
	mp.playerIconPages = make([]*render.TexturePage, 1)
	a.activateTab(1)
	if mp.iconPages != nil || mp.emoteBtnOff != nil || mp.playerIconPages != nil {
		t.Fatal("parking the main tab left its icon/emote/player page caches on the main pane")
	}

	a.pinToSplit(a.tabs[0])
	sp := a.splitPane
	if sp == nil {
		t.Fatal("pinning allocated no pin pane")
	}
	sp.iconPages = make([]*render.TexturePage, 1)
	sp.emoteBtnOn = make([]*render.TexturePage, 1)
	sp.playerIconPages = make([]*render.TexturePage, 1)
	a.clearSplit()
	if sp.iconPages != nil || sp.emoteBtnOn != nil || sp.playerIconPages != nil {
		t.Fatal("unpinning left the pin pane's page caches behind")
	}
}

package ui

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestTabRenameCustomLabel pins the rename flow: the modal starts from the current custom label, confirming applies
// the trimmed, capped name to the chip, and a blank name restores the automatic server, character and area label.
func TestTabRenameCustomLabel(t *testing.T) {
	s := &sessionState{serverName: "Srv", curArea: "Lobby", sess: courtroom.NewOfflineSession("Phoenix")}
	s.sess.MyCharID = 0
	tab := &courtTab{state: s}
	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{tab}
	a.activeTab = 0
	a.tabs[0].state = s

	a.openTabRename(0)
	if a.tabRename != tab || a.ctx.Focus.ID() != tabRenameFieldID {
		t.Fatal("rename modal did not open focused on the tab")
	}
	if a.tabRenameInput != "" {
		t.Fatalf("fresh rename input = %q, want blank", a.tabRenameInput)
	}
	a.tabRenameInput = "  Main Case  "
	a.confirmTabRename()
	if tab.ref.CustomLabel != "Main Case" {
		t.Fatalf("custom label = %q, want trimmed name", tab.ref.CustomLabel)
	}
	if got := a.tabChipLabel(0); got != "Main Case · Phoenix · Lobby" {
		t.Errorf("renamed chip = %q, want custom name then character and area", got)
	}
	if a.tabRename != nil || a.ctx.Focus.ID() == tabRenameFieldID {
		t.Error("confirming must close the modal and release its field")
	}

	// The modal starts from the current custom label; Cancel leaves it unchanged.
	a.openTabRename(0)
	if a.tabRenameInput != "Main Case" {
		t.Fatalf("rename input = %q, want the current custom label", a.tabRenameInput)
	}
	a.tabRenameInput = "Discarded"
	a.closeTabRename()
	if tab.ref.CustomLabel != "Main Case" {
		t.Errorf("cancelling changed the label to %q", tab.ref.CustomLabel)
	}

	// A blank label restores the automatic label; a long name is capped.
	a.openTabRename(0)
	a.tabRenameInput = "   "
	a.confirmTabRename()
	if tab.ref.CustomLabel != "" {
		t.Errorf("blank rename left label %q, want automatic", tab.ref.CustomLabel)
	}
	if got := a.tabChipLabel(0); got != "Srv · Phoenix · Lobby" {
		t.Errorf("automatic chip = %q", got)
	}
	a.openTabRename(0)
	a.tabRenameInput = strings.Repeat("x", tabRenameMaxLen+5)
	a.confirmTabRename()
	if len([]rune(tab.ref.CustomLabel)) != tabRenameMaxLen {
		t.Errorf("custom label rune length = %d, want capped at %d", len([]rune(tab.ref.CustomLabel)), tabRenameMaxLen)
	}
}

// TestTabRenameEscClosesModal pins that Esc peels the rename modal before any screen-level action.
func TestTabRenameEscClosesModal(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: &sessionState{serverName: "Srv"}}}
	a.activeTab = 0
	a.ctx = drawnCtx(t, nil)
	a.openTabRename(0)
	driveDrawEscape(a.ctx, func() { a.drawTabRename(frameHarnessW, frameHarnessH) })
	if a.tabRename != nil || a.ctx.Focus.ID() == tabRenameFieldID {
		t.Error("Esc must clear the rename modal and its focus")
	}
}

func TestModalKeepsFocusAndReturnsIt(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.tabs = []*courtTab{{state: &sessionState{serverName: "Srv"}}}
	a.activeTab = 0
	a.ctx = drawnCtx(t, nil)
	baseID := uikit.ID("rename-focus-base")
	a.ctx.Focus.Set(baseID)
	a.openTabRename(0)
	draw := func() {
		a.ctx.Fields.TextField(baseID, sdl.Rect{X: 10, Y: 10, W: 100, H: fieldH}, "", "base")
		a.drawTabRename(frameHarnessW, frameHarnessH)
	}
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	draw()
	a.ctx.Frame.Finish()
	if a.ctx.Focus.ID() != tabRenameFieldID {
		t.Fatal("opening the modal did not move focus into its field")
	}
	keyDown(a.ctx, sdl.K_TAB, 0)
	a.ctx.Frame.Begin(0)
	if a.ctx.Focus.ID() != tabRenameFieldID {
		t.Fatal("Tab moved focus outside the modal")
	}
	driveDrawEscape(a.ctx, draw)
	if a.tabRename != nil || a.ctx.Focus.ID() != baseID {
		t.Fatal("closing the modal did not restore the previous focus")
	}
}

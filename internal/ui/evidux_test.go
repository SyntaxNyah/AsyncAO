package ui

import "testing"

// TestRequestEvidenceSelectionAsksWhileEditing pins the Stop-editing? gate: a
// selection swap (or Add new) while the editor is open must ask first and leave
// the current selection untouched; a swap while not editing applies directly.
func TestRequestEvidenceSelectionAsksWhileEditing(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeScreen().evidIdx = 0
	a.activeScreen().evidEditing = true
	a.requestEvidenceSelection(2)
	if !a.tabLayerOpen(evidDiscardConfirmLayerID) || a.activeScreen().evidDiscardTarget != 2 {
		t.Fatalf("swap while editing must ask: confirm=%v target=%d", a.tabLayerOpen(evidDiscardConfirmLayerID), a.activeScreen().evidDiscardTarget)
	}
	if a.activeScreen().evidIdx != 0 {
		t.Fatalf("selection must not change while the confirm is pending, got %d", a.activeScreen().evidIdx)
	}

	// Add new also routes through the confirm when editing.
	a.closeEvidenceDiscardConfirm()
	a.startEvidenceAdd()
	if !a.tabLayerOpen(evidDiscardConfirmLayerID) || a.activeScreen().evidDiscardTarget != -1 {
		t.Fatalf("Add new while editing must ask: confirm=%v target=%d", a.tabLayerOpen(evidDiscardConfirmLayerID), a.activeScreen().evidDiscardTarget)
	}

	// Not editing: swaps (and Add new) apply directly.
	a.activeScreen().evidEditing = false
	a.closeEvidenceDiscardConfirm()
	a.requestEvidenceSelection(3)
	if a.tabLayerOpen(evidDiscardConfirmLayerID) || a.activeScreen().evidIdx != 3 {
		t.Fatalf("swap while not editing must apply directly: confirm=%v idx=%d", a.tabLayerOpen(evidDiscardConfirmLayerID), a.activeScreen().evidIdx)
	}
}

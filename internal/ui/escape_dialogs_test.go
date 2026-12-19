package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

func TestEscapeTakesTheSafeDialogAnswer(t *testing.T) {
	const (
		packCount     = 2
		otherEvidence = 1
	)
	tests := []struct {
		name  string
		open  func(*App)
		draw  func(*App)
		check func(*testing.T, *App)
	}{
		{
			name: "hide sprite cancels",
			open: func(a *App) { a.openHideSpriteConfirm("normal") },
			draw: func(a *App) { a.drawHideSpriteConfirm(frameHarnessW, frameHarnessH) },
			check: func(t *testing.T, a *App) {
				if a.activeScreen().hidePrompt != "" || len(a.activeScreen().hiddenSprites) != 0 {
					t.Error("Escape hid the sprite instead of cancelling")
				}
			},
		},
		{
			name: "evidence discard keeps editing",
			open: func(a *App) {
				s := a.activeScreen()
				s.evidEditing, s.evidIdx = true, 0
				a.openEvidenceDiscardConfirm(otherEvidence)
			},
			draw: func(a *App) { a.drawEvidenceDiscardConfirm(frameHarnessW, frameHarnessH) },
			check: func(t *testing.T, a *App) {
				s := a.activeScreen()
				if a.tabLayerOpen(evidDiscardConfirmLayerID) || !s.evidEditing || s.evidIdx != 0 {
					t.Error("Escape discarded the evidence edit instead of keeping it")
				}
			},
		},
		{
			name: "server evidence picker closes",
			open: func(a *App) {
				a.activeState().sess = courtroom.NewOfflineSession()
				a.openServerEvidencePicker()
				a.activeScreen().evidImage = "before.png"
			},
			draw: func(a *App) { a.drawServerEvidencePicker(frameHarnessW, frameHarnessH) },
			check: func(t *testing.T, a *App) {
				if a.tabLayerOpen(evidServerPickerLayerID) || a.activeScreen().evidImage != "before.png" {
					t.Error("Escape did not close the server evidence picker without changing the pick")
				}
			},
		},
		{
			name: "missing font warning acknowledges",
			open: func(a *App) { a.maybeWarnMissingFonts("test", []string{"Family"}, "body", "") },
			draw: func(a *App) { a.drawFontWarnDialog(frameHarnessW, frameHarnessH) },
			check: func(t *testing.T, a *App) {
				if a.ctx.Layers.IsOpen(fontWarnLayerID) {
					t.Error("Escape did not acknowledge the missing-font warning")
				}
			},
		},
		{
			name: "archive export cancels",
			open: func(a *App) {
				a.openExportPackConfirm(packCount)
				a.makerExportScene = &sceneRecording{Origin: "keep"}
				a.makerExportPackOK = true
			},
			draw: func(a *App) { a.drawExportPackConfirm(frameHarnessW, frameHarnessH) },
			check: func(t *testing.T, a *App) {
				if a.makerExportPack != 0 || a.makerExportScene != nil || a.makerExportPackOK {
					t.Error("Escape did not cancel the archive export without consent")
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t, fullTestApp, nil)
			a.ctx = drawnCtx(t, nil)
			tc.open(a)
			driveDrawEscape(a.ctx, func() { tc.draw(a) })
			tc.check(t, a)
		})
	}
}

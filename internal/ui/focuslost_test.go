package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestNoteFocusLostClearsFocus pins the window-focus-loss fix: clicking away
// drops the focused text field (caret stops blinking, typing goes elsewhere)
// and a nil-ctx App (headless) is safe.
func TestNoteFocusLostClearsFocus(t *testing.T) {
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	a.ctx.Focus.Set(icFieldID)

	a.NoteFocusLost()

	if a.ctx.Focus.ID() != uikit.NoWidget {
		t.Errorf("focusID = %d after focus loss, want cleared", a.ctx.Focus.ID())
	}

	// A headless/partial App must not panic.
	bare := *newTestApp(t, bareTestApp, nil)
	bare.NoteFocusLost()
}

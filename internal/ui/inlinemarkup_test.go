package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestInsertICInlineAtCaret pins the caret splice: the code lands at the caret and
// the caret advances past it (issue #131).
func TestInsertICInlineAtCaret(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.draftRef().IC = "hello"
	a.ctx.Focus.Set(icFieldID)
	driveFrame(a) // the caret lands at the end
	const back = 3
	for range back {
		a.ctx.Frame.Begin(frameHarnessDt)
		keyDown(a.ctx, sdl.K_LEFT, 0)
		a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	}
	a.insertICInline(`\s`)
	if a.draftRef().IC != "he\\sllo" {
		t.Fatalf("icInput = %q, want %q", a.draftRef().IC, "he\\sllo")
	}
	driveTypedText(a, "X")
	if a.draftRef().IC != "he\\sXllo" {
		t.Errorf("typing after the insert gave %q, want %q: the caret did not move past the code", a.draftRef().IC, "he\\sXllo")
	}
}

// TestInsertICInlineAppendsWhenUnfocused pins the fallback: an unfocused field
// appends, so the button always lands the code.
func TestInsertICInlineAppendsWhenUnfocused(t *testing.T) {
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	a.draftRef().IC = "hi"
	a.ctx.Focus.Set(uikit.NoWidget)
	a.insertICInline(`\f`)
	if a.draftRef().IC != "hi\\f" {
		t.Fatalf("icInput = %q, want %q", a.draftRef().IC, "hi\\f")
	}
}

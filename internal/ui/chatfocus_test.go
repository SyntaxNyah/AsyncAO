package ui

// Gates for the IC input's focus policy (chatfocus.go) and the bare-key namespaces
// it retired (bareBindChord, qol.go).

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// focusTestApp is a courtroom App with nothing focused.
func focusTestApp(t testing.TB) *App {
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	a.navigation.Go(ScreenCourtroom)
	return a
}

// drawnICApp is a courtroom App whose IC field drew on the last painted frame, with nothing focused: the state
// claimTypingForIC requires before it will take a keystroke. Two frames, because the drawn order is published at the
// next Frame.BeginDraw.
func drawnICApp(t testing.TB) *App {
	a, cleanup := stageFrameDrivenApp(t)
	t.Cleanup(cleanup)
	driveFrames(a, 2)
	if !a.ctx.Fields.DrewLastFrame(icFieldID) {
		t.Fatal("the fixture's courtroom painted no IC input")
	}
	a.ctx.Focus.Set(uikit.NoWidget)
	return a
}

// TestTypingClaimsTheICInputOnTheFIRSTKeystroke is half (a) of the Discord model, and the half that distinguishes it
// from plain click-to-focus: the character that arms the focus is the character that gets typed. Driven by real frames,
// because App.Frame empties the drawn-field list before the claim runs.
func TestTypingClaimsTheICInputOnTheFIRSTKeystroke(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()

	// TWO settled frames, because the drawn order is PUBLISHED at the next
	// Frame.BeginDraw: after frame 1 the IC input is in the list this pass built, after
	// frame 2 it is in the list a pre-screen reader sees. That one-frame lag is the
	// same one the Tab cycle has always run on.
	driveFrames(a, 2)
	if !a.ctx.Fields.DrewLastFrame(icFieldID) {
		t.Fatal("the fixture's courtroom painted no IC input, so nothing below is measuring the claim")
	}
	a.ctx.Focus.Set(uikit.NoWidget) // nothing focused, which is the whole precondition
	before := a.draftRef().IC

	driveTypedText(a, "h")

	if a.ctx.Focus.ID() != icFieldID {
		t.Fatalf("focus = %d after typing with nothing focused, want %d — the claim refused a real "+
			"frame's keystroke (it reads the list BeginDraw just emptied)", a.ctx.Focus.ID(), icFieldID)
	}
	if want := before + "h"; a.draftRef().IC != want {
		t.Fatalf("the IC input holds %q, want %q — the FIRST keystroke was swallowed: the claim has to "+
			"land before the field draws, in the same frame, or this is plain click-to-focus", a.draftRef().IC, want)
	}
	if !a.ctx.Focus.CaretShown() {
		t.Error("the caret must land visible, as the Tab cycle does")
	}
}

// TestTypingClaimRefusesWhereTheKeyBelongsToSomethingElse walks every refusal in
// claimTypingForIC. Each row is a place a keystroke has an owner that is not the
// chat box; a claim there would swallow it.
func TestTypingClaimRefusesWhereTheKeyBelongsToSomethingElse(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mangle func(*App)
	}{
		{"another field is focused", func(a *App) { a.ctx.Focus.Set(uikit.ID("areasearch")) }},
		{"no text this frame", func(a *App) { a.ctx.Input.TakeTyped() }},
		{"not in the courtroom", func(a *App) { a.navigation.Go(ScreenSettings) }},
		{"a Ctrl chord", func(a *App) { holdMods(a.ctx, sdl.KMOD_CTRL) }},
		{"an Alt chord (a relocated bind namespace)", func(a *App) { holdMods(a.ctx, sdl.KMOD_ALT) }},
		{"a key-bind capture is armed", func(a *App) { a.armKeyCapture(captureShownameKind, "Judge") }},
		{"the layout editor owns the keyboard", func(a *App) { a.startLayoutEdit() }},
		{"the classic editor owns the keyboard", func(a *App) { a.startClassicEdit() }},
		{"the IC field is not on screen", func(a *App) { a.ctx.Frame.BeginDraw(); a.ctx.Frame.BeginDraw() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := drawnICApp(t)
			typeText(a.ctx, "h")
			tc.mangle(a)
			before := a.ctx.Focus.ID()
			a.claimTypingForIC()
			if a.ctx.Focus.ID() != before {
				t.Errorf("%s: focus moved to %d — that keystroke was not the chat box's", tc.name, a.ctx.Focus.ID())
			}
		})
	}
}

func TestTypingClaimRefusesAModalThroughAFrame(t *testing.T) {
	a := drawnICApp(t)
	a.openQuitConfirm()
	driveTypedText(a, "h")
	if a.ctx.Focus.ID() == icFieldID {
		t.Fatal("the IC field took a keystroke while a modal owned the keyboard")
	}
}

// TestBounceFocusToICQueuesRatherThanAssigns pins half (b) and HOW it is done.
// AO2 calls focus_ic_input after an emote pick (emotes.cpp:225), a colour pick
// (courtroom.cpp:6402) and the additive space insert (:6572). Queuing
// (Focus.Request) is what survives the same frame's click-away unfocus regardless of
// where the calling widget sits in draw order.
func TestBounceFocusToICQueuesRatherThanAssigns(t *testing.T) {
	a := focusTestApp(t)
	a.bounceFocusToIC()
	if next := pendingFocus(a.ctx); next != icFieldID {
		t.Errorf("focus queued onto %d, want %d", next, icFieldID)
	}
	if a.ctx.Focus.ID() == icFieldID {
		t.Error("the bounce must QUEUE focus, not assign it — an assignment loses to the same frame's click-away")
	}
	// Shared widgets (the SFX picker also appears in the theme editor's preview)
	// call it unconditionally, so it must be inert off the courtroom.
	b := focusTestApp(t)
	b.navigation.Go(ScreenSettings)
	b.bounceFocusToIC()
	if next := pendingFocus(b.ctx); next != uikit.NoWidget {
		t.Error("the bounce must be a no-op outside the courtroom")
	}
	// …and while a bind capture owns the next key.
	d := focusTestApp(t)
	d.armKeyCapture(captureShownameKind, "Judge")
	d.bounceFocusToIC()
	if next := pendingFocus(d.ctx); next != uikit.NoWidget {
		t.Error("the bounce must be a no-op while a key-bind capture is armed")
	}
}

// TestBounceOnToggleFiresOnTheCHANGEOnly pins the checkbox half of (b). A
// checkbox is drawn every frame and returns its value every frame, so a bounce on
// the VALUE rather than on the change would re-focus the IC box on every single
// frame — stealing focus from the OOC box, the search fields and the layout editor
// for as long as the bar is on screen. Only a click bounces.
func TestBounceOnToggleFiresOnTheCHANGEOnly(t *testing.T) {
	a := focusTestApp(t)
	if got := a.bounceOnToggle(true, false); !got {
		t.Error("the toggle's new value must pass straight through")
	}
	if next := pendingFocus(a.ctx); next != icFieldID {
		t.Fatalf("a flipped toggle queued focus onto %d, want %d", next, icFieldID)
	}
	// Unchanged: no bounce. This is also what keeps Flip's two views (the IC bar and
	// the Pair panel) from bouncing each other — the second draw carries the value
	// the first already wrote.
	b := focusTestApp(t)
	if got := b.bounceOnToggle(true, true); !got {
		t.Error("an unchanged toggle must still pass its value through")
	}
	if next := pendingFocus(b.ctx); next != uikit.NoWidget {
		t.Errorf("an unchanged toggle queued focus onto %d — every frame would steal the keyboard", next)
	}
}

// TestSFXPickBouncesFocusAndAuditions pins the dropdown half. on_sfx_dropdown_changed
// is `custom_sfx = ""; focus_ic_input();` (courtroom.cpp:5498-5502) — picking a sound
// is a step in composing the line, so the keyboard goes back to the line.
func TestSFXPickBouncesFocusAndAuditions(t *testing.T) {
	a := focusTestApp(t)
	a.applySFXPick(0) // row 0 is "auto": no audition, so no audio device is needed
	if a.draftRef().SFXChoice != 0 {
		t.Errorf("the pick did not land (idx %d)", a.draftRef().SFXChoice)
	}
	if next := pendingFocus(a.ctx); next != icFieldID {
		t.Errorf("an SFX pick queued focus onto %d, want %d (courtroom.cpp:5501)", next, icFieldID)
	}
}

// TestICColorPickBouncesFocusExceptTheColourWheel drives the applier both IC bars
// call, because the source census above only proves they REACH it.
//
// on_text_color_changed's focus_ic_input is the handler's last statement, outside
// its if/else (courtroom.cpp:6402), so it runs on both the wrap branch and the
// whole-message branch — this walks both. The one arm that must not bounce is
// Custom…, which has no canon counterpart at all (AO2's dropdown holds only the
// palette names, set_text_color_dropdown :6302-6341) and which opens a float that
// owns the keyboard.
func TestICColorPickBouncesFocusExceptTheColourWheel(t *testing.T) {
	// Whole-message branch: no frozen selection, a standard palette pick.
	a := colorPickTestApp(t)
	a.applyICColorPick(2)
	if a.draftRef().ICColor != 2 {
		t.Fatalf("the pick did not land (icColor %d) — nothing below is measuring the bounce", a.draftRef().ICColor)
	}
	if next := pendingFocus(a.ctx); next != icFieldID {
		t.Errorf("a colour pick queued focus onto %d, want %d (courtroom.cpp:6402)", next, icFieldID)
	}

	// Wrap branch: a selection frozen through captureICColorSel (the real path —
	// the strip snapshots while the field is still focused) and wrapped in AO2
	// markup. Canon bounces here too: the focus call sits below the if/else, not
	// inside the else.
	b, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	b.draftRef().IC = "hello world"
	b.ctx.Focus.Set(icFieldID)
	driveFrame(b) // the caret lands at the end
	b.ctx.Frame.Begin(frameHarnessDt)
	keyDown(b.ctx, sdl.K_LEFT, sdl.KMOD_CTRL|sdl.KMOD_SHIFT) // select the word before the caret
	b.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	const worldLo, worldHi = 6, 11
	if lo, hi, ok := b.ctx.Fields.SelectionFor(icFieldID, b.draftRef().IC); !ok || lo != worldLo || hi != worldHi {
		t.Fatalf("selection = [%d,%d) ok=%v, want \"world\" [%d,%d)", lo, hi, ok, worldLo, worldHi)
	}
	b.captureICColorSel()
	b.ctx.Focus.Set(uikit.NoWidget) // the dropdown's open-click unfocuses the field
	b.applyICColorPick(1)
	if b.draftRef().IC != "hello `world`" {
		t.Fatalf("the wrap did not land (%q) — nothing below is measuring the bounce", b.draftRef().IC)
	}
	if next := pendingFocus(b.ctx); next != icFieldID {
		t.Errorf("a selection-wrapping pick queued focus onto %d, want %d — focus_ic_input is the last "+
			"statement of on_text_color_changed, not the tail of its else branch", next, icFieldID)
	}

	// Custom…: opens the free-hex wheel, which carries its own text field and whose
	// Enter must not reach the IC input's send. The ONE documented divergence.
	d := colorPickTestApp(t)
	d.applyICColorPick(icColorCustomIdx)
	if !d.floatPanelOpen(floatID{layer: floatColorWheel}) {
		t.Fatal("Custom… did not open the colour wheel — this case is no longer the one being excepted")
	}
	if next := pendingFocus(d.ctx); next != uikit.NoWidget {
		t.Errorf("Custom… queued focus onto %d — the wheel's own hex field and the IC box's "+
			"Enter-to-send would be fighting over the keyboard", next)
	}
	if !icColorPickOpensWheel(icColorCustomIdx) || icColorPickOpensWheel(icColorRainbowIdx) {
		t.Error("icColorPickOpensWheel no longer names exactly the Custom… row — the exception has drifted " +
			"off the arm that sets showICColorWheel")
	}
}

// colorPickTestApp is a courtroom App with real preferences — applyICColorChoice
// writes the rainbow/random flags through them — and no bind capture armed.
//
// The zero KeyCapture is disarmed, so these fixtures do not suppress focus bounces.
func colorPickTestApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	a.navigation.Go(ScreenCourtroom)
	return a
}

// TestBareBindChordRequiresAlt pins the gate every plain-key bind namespace moved
// onto. The bare-letter space now belongs to the IC input, so a bare key must
// return no chord; AltGr (Ctrl+Alt on Windows) produces real text and must return no chord too,
// or every accented character on a European layout would fire a bind while being
// typed.
func TestBareBindChordRequiresAlt(t *testing.T) {
	for _, tc := range []struct {
		name           string
		alt, ctrl, arm bool
		key            sdl.Keycode
		want           sdl.Keycode
	}{
		{"bare key", false, false, false, sdl.K_m, 0},
		{"alt chord", true, false, false, sdl.K_m, sdl.K_m},
		{"AltGr (ctrl+alt)", true, true, false, sdl.K_m, 0},
		{"ctrl chord", false, true, false, sdl.K_m, 0},
		{"a capture owns the key", true, false, true, sdl.K_m, 0},
		{"no key this frame", true, false, false, 0, 0},
	} {
		a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
		var mod uint16
		if tc.alt {
			mod |= sdl.KMOD_ALT
		}
		if tc.ctrl {
			mod |= sdl.KMOD_CTRL
		}
		keyDown(a.ctx, tc.key, mod)
		if tc.arm {
			a.armKeyCapture(captureShownameKind, "Judge")
		}
		got, ok := a.bareBindChord()
		gotKey := sdl.Keycode(sdl.K_UNKNOWN)
		if ok {
			gotKey = sdl.GetKeyFromName(got.Key)
		}
		if gotKey != tc.want {
			t.Errorf("%s: bareBindChord = %+v, %v, want key %v", tc.name, got, ok, tc.want)
		}
	}
	// Focus is deliberately NOT a fence any more: an Alt chord is never text, so a
	// bind must still fire while the user is in the chat box.
	a := newTestApp(t, bareTestApp, &App{ctx: uikit.NewBareCtx(nil, nil)})
	keyDown(a.ctx, sdl.K_m, sdl.KMOD_ALT)
	a.ctx.Focus.Set(icFieldID)
	if chord, ok := a.bareBindChord(); !ok || !strings.EqualFold(chord.Key, "m") || !chord.Alt {
		t.Error("an Alt chord must fire even with the IC box focused — it can never be mistaken for typing")
	}
}

// TestBindChipLabelIsTheOnlyWayToSpellAChip is the seam's encapsulation gate
// (CLAUDE.md rule 11). It drives bindChipLabel rather than restating its switch,
// and the load-bearing assertion is the last one: whatever a caller passes, a
// non-empty bind can only come back as the CHORD. A surface cannot opt out of the
// Alt+ prefix through this function, which is what makes the census above worth
// counting.
func TestBindChipLabelIsTheOnlyWayToSpellAChip(t *testing.T) {
	const (
		arming  = "press…"
		unbound = "+key"
	)
	if got := bindChipLabel("m", true, arming, unbound); got != arming {
		t.Errorf("an armed chip reads %q, want %q — the capture is in flight, the old bind is not the answer", got, arming)
	}
	if got := bindChipLabel("", true, arming, unbound); got != arming {
		t.Errorf("an armed unbound chip reads %q, want %q", got, arming)
	}
	if got := bindChipLabel("", false, arming, unbound); got != unbound {
		t.Errorf("an unbound chip reads %q, want the surface's own wording %q", got, unbound)
	}
	// Every bound spelling, whatever case the capture stored, comes back as the
	// chord — never the bare letter.
	for _, key := range []string{"m", "M", "f5", "space", "1"} {
		got := bindChipLabel(key, false, arming, unbound)
		if !strings.HasPrefix(got, bareBindChordPrefix) {
			t.Errorf("bindChipLabel(%q) = %q — a bound chip must advertise the chord that fires it", key, got)
		}
		if got == strings.ToUpper(key) {
			t.Errorf("bindChipLabel(%q) = %q, the bare key: that press only types into the IC box now", key, got)
		}
	}
	// Bind lists paint one of these per bound row on every frame they are up, so
	// the single-character case — every real bind — must not allocate. `"Alt+" + s` does; the table lookup does not.
	if n := testing.AllocsPerRun(bindChipAllocRuns, func() {
		_ = bindChipLabel("m", false, arming, unbound)
	}); n != 0 {
		t.Errorf("a one-key bind chip allocates %v per paint — the memo in bindlabel.go is being bypassed", n)
	}
	if n := testing.AllocsPerRun(bindChipAllocRuns, func() {
		_ = bindChipLabel("", false, arming, unbound)
	}); n != 0 {
		t.Errorf("an unbound chip allocates %v per paint", n)
	}
}

// bindChipAllocRuns is the sample count for the chip's alloc gate. Small: the
// operation is a bounds check and an array read, and AllocsPerRun discards a
// warm-up run of its own.
const bindChipAllocRuns = 100

// TestHotkeySheetAdvertisesTheChordThatFires closes the loop the cheat sheet used
// to leave open: it printed a bare letter (and, for macros, a Ctrl chord that
// never fired at all) for binds that are Alt chords.
func TestHotkeySheetAdvertisesTheChordThatFires(t *testing.T) {
	if got := bareBindLabel("m"); got != bareBindChordPrefix+"m" {
		t.Errorf("bareBindLabel(m) = %q, want %q", got, bareBindChordPrefix+"m")
	}
	if got := bareBindLabel(""); got != "(no key)" {
		t.Errorf("an unbound row reads %q, want %q", got, "(no key)")
	}
	if !strings.HasPrefix(bareBindChordPrefix, "alt") {
		t.Errorf("the advertised prefix is %q but bareBindChord gates on Alt — the sheet would lie", bareBindChordPrefix)
	}
}

package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Keyboard toggles for the two chrome bars.
//
// They exist because the only way to hide or show them was the UI-chrome panel,
// which is itself a piece of chrome: anything drawn over it, or a layout that put
// it awkwardly, left no route back except the mouse. A key that does not depend
// on being able to click the thing it controls is the whole point.

// TestChromeTogglesAreRebindableAndListed is the pair of properties the owner
// asked for, and both come from one place: an entry in keyActions drives the
// Settings row AND the F1 cheat sheet. This fails if either surface stops being
// generated from that table, which is the only way these could silently become
// unbindable or undiscoverable.
func TestChromeTogglesAreRebindableAndListed(t *testing.T) {
	want := map[string]string{
		hotkeyToggleMenuBar: "f5",
		hotkeyToggleToolbox: "f6",
	}
	found := map[string]string{}
	for _, def := range keyActions {
		if _, ok := want[def.id]; ok {
			found[def.id] = def.def
			if def.label == "" {
				t.Errorf("%s has no label — the Settings row and the F1 sheet would both be blank", def.id)
			}
		}
	}
	for id, key := range want {
		got, ok := found[id]
		if !ok {
			t.Errorf("%s is not in keyActions, so it is neither rebindable nor listed", id)
			continue
		}
		if got != key {
			t.Errorf("%s defaults to %q, want %q", id, got, key)
		}
	}

	// And they really do reach the F1 sheet, which is built from the same table.
	a := newTestApp(t, fullTestApp, nil)
	sheet := a.hotkeyCheatEntries()
	for id := range want {
		label := ""
		for _, def := range keyActions {
			if def.id == id {
				label = def.label
			}
		}
		listed := false
		for _, e := range sheet {
			if e.label == label {
				listed = true
				break
			}
		}
		if !listed {
			t.Errorf("%q is missing from the F1 hotkey sheet", label)
		}
	}
}

// TestChromeToggleDefaultsAvoidThePlainFunctionKeys: the cheat sheet lists plain
// F1, F3 and F8 as fixed keys in the same window as these Ctrl chords. They are
// separate namespaces and would not actually clash, but a Ctrl+F3 printed
// directly under a plain F3 reads as a bug to whoever is looking at the list.
func TestChromeToggleDefaultsAvoidThePlainFunctionKeys(t *testing.T) {
	fixed := map[string]bool{"f1": true, "f3": true, "f8": true}
	for _, id := range []string{hotkeyToggleMenuBar, hotkeyToggleToolbox} {
		for _, def := range keyActions {
			if def.id == id && fixed[def.def] {
				t.Errorf("%s defaults to %q, which the cheat sheet also lists as a plain fixed key", id, def.def)
			}
		}
	}
}

// TestChromeToggleDefaultsAvoidTheTakenSpace: the Ctrl+letter, Ctrl+digit and
// Ctrl+symbol space is documented as exhausted, and the clipboard and
// editor-undo chords claim what is left. These two therefore have to live in the
// function-key band, and must not collide with anything already there or with
// each other.
func TestChromeToggleDefaultsAvoidTheTakenSpace(t *testing.T) {
	seen := map[string]string{}
	for _, def := range keyActions {
		if prev, dup := seen[def.def]; dup {
			t.Errorf("default %q is claimed by both %q and %q", def.def, prev, def.id)
		}
		seen[def.def] = def.id
	}
	for _, id := range []string{hotkeyToggleMenuBar, hotkeyToggleToolbox} {
		for _, def := range keyActions {
			if def.id != id {
				continue
			}
			if !strings.HasPrefix(def.def, "f") || len(def.def) < 2 {
				t.Errorf("%s defaults to %q — the printable Ctrl space is full, these belong on a function key",
					id, def.def)
			}
		}
	}
}

// TestChromeToggleFlipsAndReports: pressing it has to do something visible. A
// bind whose whole purpose is being usable when you cannot see the panel would
// be useless if it gave no feedback about which way it went.
func TestChromeToggleFlipsAndReports(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if a.panelHidden(panelToolbox) {
		t.Fatal("the toolbox starts hidden in this fixture; the test assumes shown")
	}
	a.toggleChromePanel(panelToolbox, "Toolbox")
	if !a.panelHidden(panelToolbox) {
		t.Fatal("the toggle did not hide the toolbox")
	}
	if !strings.Contains(a.toast.Line(time.Now()), "hidden") {
		t.Errorf("no feedback after hiding: %q", a.toast.Line(time.Now()))
	}
	a.toggleChromePanel(panelToolbox, "Toolbox")
	if a.panelHidden(panelToolbox) {
		t.Fatal("the toggle did not bring the toolbox back")
	}
	if !strings.Contains(a.toast.Line(time.Now()), "shown") {
		t.Errorf("no feedback after showing: %q", a.toast.Line(time.Now()))
	}
}

// TestEveryBuiltInRowIsRebindableFromTheSheet: the F1 window is where people go
// to find out what a key does, so it is where they want to change it. Every row
// built from keyActions must carry its action id — that is what makes it
// clickable — while the fixed keys and the sections with their own editors must
// NOT, or clicking them would arm a capture that binds nothing.
func TestEveryBuiltInRowIsRebindableFromTheSheet(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	byLabel := map[string]string{}
	for _, def := range keyActions {
		byLabel[def.label] = def.id
	}
	seen := 0
	for _, e := range a.hotkeyCheatEntries() {
		if e.header {
			continue
		}
		id, isBuiltIn := byLabel[e.label]
		switch {
		case isBuiltIn && e.action != id:
			t.Errorf("row %q carries action %q, want %q — it would rebind the wrong action or none", e.label, e.action, id)
		case isBuiltIn:
			seen++
		case e.action != "":
			t.Errorf("row %q is not a keyActions action but carries %q — clicking it would arm a capture that binds nothing",
				e.label, e.action)
		}
	}
	if seen != len(keyActions) {
		t.Errorf("%d of %d built-in actions reached the sheet as rebindable rows", seen, len(keyActions))
	}
}

// TestHotkeyCaptureCompletesOutsideSettings is the bug the shared capture exists
// to prevent. Consuming the keypress used to live inside the Settings draw, so a
// rebind armed from the F1 sheet would never complete — the row would sit on
// "press a key…" until the user opened Settings, which is exactly the detour the
// sheet-side rebinding was added to remove.
func TestHotkeyCaptureCompletesOutsideSettings(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.armKeyCapture(captureHotkeyKind, hotkeyToggleToolbox)
	a.hkCache = a.hotkeyCheatEntries()
	keyDown(a.ctx, sdl.K_F9, 0)

	a.handleKeyCapture()

	if a.capturingKey() {
		t.Error("the capture never completed — the row would stay armed forever")
	}
	if got := a.actionChord(hotkeyToggleToolbox); got.Key != "f9" || !got.Ctrl {
		t.Errorf("bound chord = %+v, want Ctrl+F9", got)
	}
	if a.ctx.Input.Key() != 0 {
		t.Error("the captured key was not consumed; it would also fire whatever else it is bound to")
	}
	if a.hkCache != nil {
		t.Error("the sheet's cached rows survived a rebind — it would keep showing the old key")
	}

}

// TestHotkeyDispatchUsesChordOverride proves a saved modifier is part of dispatch, not just the label.
func TestHotkeyDispatchUsesChordOverride(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().sess = &courtroom.Session{}
	a.d.Prefs.SetHotkey(hotkeyToggleToolbox, "alt+f9")
	keyDown(a.ctx, sdl.K_F9, sdl.KMOD_ALT)
	a.handleHotkeys()
	if !a.panelHidden(panelToolbox) {
		t.Fatal("Alt+F9 did not dispatch the rebound toolbox action")
	}
	if chord, ok := a.ctx.Input.Chord(); ok {
		t.Fatalf("dispatched chord remained pending: %+v", chord)
	}
}

// TestKeyCaptureRunsBeforeFixedKeys proves the shared capture owns F1 before the sheet's fixed toggle sees it.
func TestKeyCaptureRunsBeforeFixedKeys(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.armKeyCapture(captureHotkeyKind, hotkeyToggleToolbox)
	a.ctx.Frame.Begin(frameHarnessDt)
	keyDown(a.ctx, sdl.K_F1, 0)
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if a.capturingKey() {
		t.Fatal("F1 did not complete the armed capture")
	}
	if got := a.actionChord(hotkeyToggleToolbox); got.Key != "f1" || !got.Ctrl {
		t.Fatalf("captured chord = %+v, want the default Ctrl modifier with F1", got)
	}
	if a.ctx.Layers.IsOpen(hotkeyLayerID) {
		t.Fatal("the captured F1 also ran the fixed sheet toggle")
	}
}

// TestQuickConnectObeysHotkeysEnabled pins the common enable gate on the offline dispatcher. With no saved server,
// reaching quickConnect is observable through its toast and starts no network dial.
func TestQuickConnectObeysHotkeysEnabled(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	key := sdl.GetKeyFromName("q")
	if key == sdl.K_UNKNOWN {
		t.Skip("SDL key names unavailable headless")
	}
	a.d.Prefs.Update(func(sn *config.Settings) { sn.HotkeysEnabled = false })
	a.ctx.Frame.Begin(0)
	keyDown(a.ctx, key, sdl.KMOD_CTRL)
	a.handleQuickConnect()
	if strings.Contains(a.toast.Line(time.Now()), "No saved server") {
		t.Fatal("quick-connect fired while hotkeys were disabled")
	}

	a.d.Prefs.Update(func(sn *config.Settings) { sn.HotkeysEnabled = true })
	a.toast.Clear()
	a.ctx.Frame.Begin(0)
	keyDown(a.ctx, key, sdl.KMOD_CTRL)
	a.handleQuickConnect()
	if !strings.Contains(a.toast.Line(time.Now()), "No saved server") {
		t.Fatal("quick-connect did not dispatch through the Keymap while hotkeys were enabled")
	}
}

// TestChromeToggleCannotStrandYou is the reason the hotkey routes through the
// GUARDED setter. A key that can hide the last mouse route back to the client's
// controls is worse than no key at all, because the person who pressed it is by
// definition the one who could not find the way back.
func TestChromeToggleCannotStrandYou(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	// Hide every lifeline but the last, the way a determined user would.
	a.setPanelHiddenGuarded(ctrlSettingsSlot, true)
	a.setPanelHiddenGuarded(panelToolbox, true)
	a.toast.Clear()

	a.toggleChromePanel(panelMenuBar, "Menu bar")
	if a.panelHidden(panelMenuBar) {
		t.Error("the hotkey hid the LAST mouse lifeline — there would be no way back to the controls")
	}
	if a.toast.Line(time.Now()) == "" {
		t.Error("the refusal was silent; the user would think the key does nothing")
	}
	if strings.Contains(a.toast.Line(time.Now()), "hidden") {
		t.Errorf("the refusal reported success: %q", a.toast.Line(time.Now()))
	}
}

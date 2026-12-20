package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/saver"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	hotkeyTestChord       = "ctrl+f9"
	hotkeyTestOtherChord  = "ctrl+f10"
	hotkeyTestKey         = "m"
	hotkeyTestShowname    = "Judge"
	hotkeyTestSheetW      = int32(640)
	hotkeyTestSheetH      = int32(480)
	screenshotTestTimeout = 5 * time.Second
	screenshotTestPoll    = time.Millisecond
)

func hotkeyBehaviourApp(t *testing.T) *App {
	t.Helper()
	a := newTestApp(t, fullTestApp, nil)
	addAssets(t, a, assets.NewLocalFetcher([]string{t.TempDir()}), t.TempDir())
	a.d.Audio = &render.Audio{}
	a.navigation.Go(ScreenCourtroom)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 0
	return a
}

func pressBehaviourChord(a *App, key sdl.Keycode, mod uint16) {
	a.ctx.Frame.Begin(0)
	keyDown(a.ctx, key, mod)
	a.ctx.Input.RouteUndoChords()
	a.handleHotkeys()
}

func behaviourKey(t *testing.T, name string) sdl.Keycode {
	t.Helper()
	key := sdl.GetKeyFromName(name)
	if key == sdl.K_UNKNOWN {
		t.Fatalf("SDL has no key named %q", name)
	}
	return key
}

func behaviourChordEvent(t *testing.T, chord uikit.Chord) (sdl.Keycode, uint16) {
	t.Helper()
	key := sdl.GetKeyFromName(chord.Key)
	if key == sdl.K_UNKNOWN {
		t.Fatalf("SDL has no key named %q", chord.Key)
	}
	var mod uint16
	if chord.Ctrl {
		mod |= sdl.KMOD_CTRL
	}
	if chord.Shift {
		mod |= sdl.KMOD_SHIFT
	}
	if chord.Alt {
		mod |= sdl.KMOD_ALT
	}
	return key, mod
}

func TestHotkeyDefaultsResolveEveryAction(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	for _, def := range keyActions {
		t.Run(def.id, func(t *testing.T) {
			chord := uikit.ParseChord(def.def, uikit.Chord{Ctrl: true})
			key, mod := behaviourChordEvent(t, chord)
			a.ctx.Frame.Begin(0)
			keyDown(a.ctx, key, mod)
			got, ok := a.ctx.Input.Chord()
			if !ok {
				t.Fatalf("default %q produced no input chord", def.def)
			}
			action, ok := a.keymap().Resolve(got)
			if !ok || action != def.id {
				t.Fatalf("default %q resolved to %q, %v; want %q (input %+v)", def.def, action, ok, def.id, got)
			}
		})
	}
}

func TestHotkeyActionsConsumeTheirResolvedChord(t *testing.T) {
	for _, def := range keyActions {
		if def.id == hotkeyPinNote || def.id == hotkeyScreenshot {
			continue // Pin-note is pointer-contextual; screenshot needs a real renderer and a temporary output root.
		}
		t.Run(def.id, func(t *testing.T) {
			a := hotkeyBehaviourApp(t)
			chord := uikit.ParseChord(def.def, uikit.Chord{Ctrl: true})
			key, mod := behaviourChordEvent(t, chord)
			pressBehaviourChord(a, key, mod)
			if got, ok := a.ctx.Input.Chord(); ok {
				t.Fatalf("resolved action left its chord pending: %+v", got)
			}
		})
	}
}

func TestPinNoteHotkeyRequiresHoveredLogRow(t *testing.T) {
	for _, tc := range []struct {
		name string
		x    int32
		y    int32
		want bool
	}{
		{name: "hovered row", x: 410, y: 210, want: true},
		{name: "away from log", x: 900, y: 700, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, cleanup := stageFrameDrivenApp(t)
			defer cleanup()
			notebook := &config.Notebook{Saver: saver.New("", 0, nil)}
			t.Cleanup(func() { _ = notebook.Close() })
			a.activeState().notebook = notebook
			driveFrames(a, 2)
			a.ctx.Frame.Begin(frameHarnessDt)
			pointAt(a.ctx, tc.x, tc.y)
			keyDown(a.ctx, behaviourKey(t, "n"), sdl.KMOD_CTRL)
			a.handleHotkeys()
			const listX, listY, listW, listH = int32(400), int32(200), int32(400), int32(300)
			a.drawICLogList(sdl.Rect{X: listX, Y: listY, W: listW, H: listH}, false)
			if got := notebook.Len() != 0; got != tc.want {
				t.Fatalf("pin-note fired = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestScreenshotHotkeyFiresWithRenderer(t *testing.T) {
	root := withExeDataRoot(t)
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	driveFrames(a, 2)
	chord := a.actionChord(hotkeyScreenshot)
	key, mod := behaviourChordEvent(t, chord)
	pressBehaviourChord(a, key, mod)
	if !strings.Contains(a.toast.Line(time.Now()), "Screenshot saved") {
		t.Fatalf("screenshot hotkey did not fire: %q", a.toast.Line(time.Now()))
	}
	deadline := time.Now().Add(screenshotTestTimeout)
	for {
		matches, _ := filepath.Glob(filepath.Join(root, "screenshots", "*.png"))
		for _, path := range matches {
			f, err := os.Open(path)
			if err != nil {
				continue
			}
			_, decodeErr := png.Decode(f)
			_ = f.Close()
			if decodeErr == nil {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("screenshot hotkey did not produce a readable PNG")
		}
		time.Sleep(screenshotTestPoll)
	}
}

func TestMuteSFXDefaultFiresShiftedChord(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	pressBehaviourChord(a, behaviourKey(t, "["), sdl.KMOD_CTRL|sdl.KMOD_SHIFT)
	if !a.activeState().sfxMuted {
		t.Fatal("Ctrl+Shift+[ did not fire the mute-SFX action")
	}
}

func TestHotkeyConflictPriorityAndRebind(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.d.Prefs.SetHotkey(hotkeySpotlight, hotkeyTestChord)
	a.d.Prefs.SetHotkey(hotkeyIdleBreath, hotkeyTestChord)
	if got := a.hotkeyConflictKeys(); !got[hotkeyTestChord] {
		t.Fatalf("shared chord was not reported: %v", got)
	}
	pressBehaviourChord(a, behaviourKey(t, "f9"), sdl.KMOD_CTRL)
	if !a.d.Prefs.Load().Spotlight || a.d.Prefs.Load().IdleBreath {
		t.Fatalf("priority dispatch = spotlight %v, idle %v; want spotlight only", a.d.Prefs.Load().Spotlight, a.d.Prefs.Load().IdleBreath)
	}
	a.d.Prefs.SetHotkey(hotkeyIdleBreath, hotkeyTestOtherChord)
	if got := a.hotkeyConflictKeys(); len(got) != 0 {
		t.Fatalf("rebind left conflicts: %v", got)
	}
	pressBehaviourChord(a, behaviourKey(t, "f10"), sdl.KMOD_CTRL)
	if !a.d.Prefs.Load().IdleBreath {
		t.Fatal("rebound action did not fire")
	}
}

func TestHotkeyFocusRouting(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     string
		mod     uint16
		focused bool
		want    bool
	}{
		{name: "select all belongs to field", key: "a", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "copy belongs to field", key: "c", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "cut belongs to field", key: "x", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "paste belongs to field", key: "v", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "undo belongs to field", key: "z", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "redo belongs to field", key: "y", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "word delete belongs to field", key: "backspace", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "forward delete belongs to field", key: "delete", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "word left belongs to field", key: "left", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "word right belongs to field", key: "right", mod: sdl.KMOD_CTRL, focused: true, want: false},
		{name: "unused ctrl chord passes", key: "f", mod: sdl.KMOD_CTRL, focused: true, want: true},
		{name: "select all passes without field", key: "a", mod: sdl.KMOD_CTRL, want: true},
		{name: "copy passes without field", key: "c", mod: sdl.KMOD_CTRL, want: true},
		{name: "cut passes without field", key: "x", mod: sdl.KMOD_CTRL, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := hotkeyBehaviourApp(t)
			a.d.Prefs.SetHotkey(hotkeyHoldIt, "ctrl+"+tc.key)
			if tc.focused {
				a.ctx.Focus.Set(icFieldID)
			}
			pressBehaviourChord(a, behaviourKey(t, tc.key), tc.mod)
			if got := a.draftRef().ICShout != 0; got != tc.want {
				t.Fatalf("hotkey fired = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAltMapKindsFire(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		setup func(*testing.T, *App)
		fired func(*App) bool
	}{
		{
			name: "macro", key: "m",
			setup: func(t *testing.T, a *App) {
				a.d.Prefs.SetMacros([]config.MacroSpec{{Name: "test", Key: "m", Lines: []string{"/test"}}})
			},
			fired: func(a *App) bool { return len(a.activeState().oocQueue) != 0 },
		},
		{
			name: "jukebox", key: "m",
			setup: func(t *testing.T, a *App) {
				j := config.OpenJukebox(filepath.Join(t.TempDir(), "jukebox.json"))
				t.Cleanup(func() { _ = j.Close() })
				j.AddPlaylist("set")
				j.AddEntry(0, "song", "https://example.invalid/song")
				j.SetEntryKey(0, 0, "m")
				a.juke = j
			},
			fired: func(a *App) bool {
				return len(a.activeState().oocQueue) != 0 && strings.Contains(a.activeState().oocQueue[0].line, "/play ")
			},
		},
		{
			name: "showname", key: "m",
			setup: func(t *testing.T, a *App) {
				a.d.Prefs.SetShownameKeyBind("m", hotkeyTestShowname)
				a.refreshShownameKeys()
			},
			fired: func(a *App) bool { return a.draftRef().Showname == hotkeyTestShowname },
		},
		{
			name: "IC phrase", key: "m",
			setup: func(t *testing.T, a *App) {
				a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
				a.activeState().sess.MyCharID = 0
				a.d.Prefs.SetICPhraseKey("m", "hello")
				a.refreshICPhraseKeys()
			},
			fired: func(a *App) bool { return !a.activeState().lastICSend.IsZero() },
		},
		{
			name: "style preset", key: "m",
			setup: func(t *testing.T, a *App) {
				a.d.Prefs.AddStylePreset(config.StylePreset{Name: "Calm", Key: "m", Color: 7})
			},
			fired: func(a *App) bool { return a.draftRef().ICColor == 7 },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := hotkeyBehaviourApp(t)
			tc.setup(t, a)
			pressBehaviourChord(a, behaviourKey(t, tc.key), sdl.KMOD_ALT)
			if !tc.fired(a) {
				t.Fatal("Alt map did not fire")
			}
		})
	}
}

func TestAltMapPassesThroughFocusedField(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.d.Prefs.SetShownameKeyBind(hotkeyTestKey, hotkeyTestShowname)
	a.refreshShownameKeys()
	a.ctx.Focus.Set(icFieldID)
	pressBehaviourChord(a, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	if got := a.draftRef().Showname; got != hotkeyTestShowname {
		t.Fatalf("Alt map did not pass through focused field: showname %q", got)
	}
}

func newHotkeyReloadApp(t *testing.T, path string) *App {
	t.Helper()
	prefs, err := config.New(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	a := newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}, ctx: uikit.NewBareCtx(nil, nil)})
	a.navigation.Go(ScreenCourtroom)
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activeState().sess.MyCharID = 0
	return a
}

func reloadHotkeyAppPrefs(t *testing.T, a *App, path string) {
	t.Helper()
	if err := a.d.Prefs.SaveNow(); err != nil {
		t.Fatal(err)
	}
	if err := a.d.Prefs.Close(); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.New(path)
	if err != nil {
		t.Fatal(err)
	}
	a.d.Prefs = prefs
	t.Cleanup(func() { _ = prefs.Close() })
}

func TestAltCapturesSurvivePreferencesReload(t *testing.T) {
	for _, tc := range []struct {
		name    string
		setup   func(*App)
		arm     func(*App)
		refresh func(*App)
		fired   func(*App) bool
	}{
		{
			name:    "showname",
			arm:     func(a *App) { a.armKeyCapture(captureShownameKind, hotkeyTestShowname) },
			refresh: func(a *App) { a.refreshShownameKeys() },
			fired:   func(a *App) bool { return a.draftRef().Showname == hotkeyTestShowname },
		},
		{
			name:    "IC phrase",
			arm:     func(a *App) { a.armKeyCapture(captureICPhraseKind, "hello") },
			refresh: func(a *App) { a.refreshICPhraseKeys() },
			fired:   func(a *App) bool { return !a.activeState().lastICSend.IsZero() },
		},
		{
			name: "style preset",
			setup: func(a *App) {
				a.d.Prefs.AddStylePreset(config.StylePreset{Name: "Calm", Color: 7})
			},
			arm:     func(a *App) { a.armKeyCapture(captureStylePresetKind, "Calm") },
			refresh: func(a *App) {},
			fired:   func(a *App) bool { return a.draftRef().ICColor == 7 },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), config.PrefsFileName)
			a := newHotkeyReloadApp(t, path)
			if tc.setup != nil {
				tc.setup(a)
			}
			tc.arm(a)
			keyDown(a.ctx, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
			a.handleKeyCapture()
			reloadHotkeyAppPrefs(t, a, path)
			tc.refresh(a)
			pressBehaviourChord(a, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
			if !tc.fired(a) {
				t.Fatal("captured Alt map did not fire after preferences reload")
			}
		})
	}
}

func TestMacroCaptureSurvivesPreferencesReload(t *testing.T) {
	oldKey := settings.macroKey
	t.Cleanup(func() { settings.macroKey = oldKey })
	path := filepath.Join(t.TempDir(), config.PrefsFileName)
	a := newHotkeyReloadApp(t, path)
	a.armKeyCapture(captureMacroKind, "edit")
	keyDown(a.ctx, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	a.handleKeyCapture()
	a.d.Prefs.SetMacros([]config.MacroSpec{{Name: "test", Key: settings.macroKey, Lines: []string{"/test"}}})
	reloadHotkeyAppPrefs(t, a, path)
	pressBehaviourChord(a, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	if len(a.activeState().oocQueue) == 0 {
		t.Fatal("captured macro did not fire after preferences reload")
	}
}

func TestJukeCaptureSurvivesReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jukebox.json")
	j := config.OpenJukebox(path)
	t.Cleanup(func() { _ = j.Close() })
	j.AddPlaylist("set")
	j.AddEntry(0, "song", "https://example.invalid/song")
	a := hotkeyBehaviourApp(t)
	a.juke = j
	a.armKeyCapture(captureJukeKind, "e:0:0")
	keyDown(a.ctx, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	a.handleKeyCapture()
	if err := j.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	reloaded := config.OpenJukebox(path)
	t.Cleanup(func() { _ = reloaded.Close() })
	a.juke = reloaded
	pressBehaviourChord(a, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	if len(a.activeState().oocQueue) == 0 {
		t.Fatal("captured jukebox bind did not fire after reload")
	}
}

func TestHoldCaptureWaitsForAnUnmodifiedKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), config.PrefsFileName)
	a := newHotkeyReloadApp(t, path)
	before := a.d.Prefs.Load().HoldClearKey
	a.armKeyCapture(captureHoldKind, "key")
	keyDown(a.ctx, sdl.K_F9, sdl.KMOD_CTRL)
	a.handleKeyCapture()
	if !a.capturingKey() {
		t.Fatal("a modified chord completed the single-key hold-to-clear capture")
	}
	if got := a.d.Prefs.Load().HoldClearKey; got != before {
		t.Fatalf("modified chord changed the hold key to %q", got)
	}
	keyDown(a.ctx, sdl.K_F9, 0)
	a.handleKeyCapture()
	if a.capturingKey() {
		t.Fatal("the unmodified key did not complete capture")
	}
	if got := sdl.GetKeyFromName(a.d.Prefs.Load().HoldClearKey); got != sdl.K_F9 {
		t.Fatalf("hold key = %q, want F9", a.d.Prefs.Load().HoldClearKey)
	}
}

func TestHoldCaptureSurvivesPreferencesReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), config.PrefsFileName)
	a := newHotkeyReloadApp(t, path)
	a.armKeyCapture(captureHoldKind, "key")
	keyDown(a.ctx, sdl.K_F9, 0)
	a.handleKeyCapture()
	reloadHotkeyAppPrefs(t, a, path)
	on, key, _ := a.d.Prefs.Load().HoldClear()
	if !on || sdl.GetKeyFromName(key) != sdl.K_F9 {
		t.Fatalf("hold-to-clear binding after reload = on %v, key %q", on, key)
	}
	if got, want := uikit.ParseChord(key).String(), strings.ToLower(sdl.GetKeyName(sdl.K_F9)); got != want {
		t.Fatalf("hold-to-clear label = %q, want %q", got, want)
	}
}

func TestHoldCaptureFiresAfterPreferencesReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), config.PrefsFileName)
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	prefs, err := config.New(path)
	if err != nil {
		t.Fatal(err)
	}
	a.d.Prefs = prefs
	t.Cleanup(func() { _ = prefs.Close() })
	a.d.Prefs.Update(func(sn *config.Settings) {
		sn.HoldClearOn = true
		sn.HoldClearMs = config.MinHoldClearMs
		sn.HotkeysEnabled = true
	})
	a.armKeyCapture(captureHoldKind, "key")
	keyDown(a.ctx, sdl.K_F9, 0)
	a.handleKeyCapture()
	reloadHotkeyAppPrefs(t, a, path)
	driveFrames(a, 2)
	a.ctx.Focus.Set(icFieldID)
	a.draftRef().IC = "clear me"
	driveFrame(a)

	state := sdl.GetKeyboardState()
	scancode := sdl.GetScancodeFromKey(sdl.K_F9)
	if scancode == 0 || int(scancode) >= len(state) {
		t.Fatalf("SDL cannot report the F9 key state (scancode %d, state length %d)", scancode, len(state))
	}
	state[scancode] = 1
	defer func() { state[scancode] = 0 }()
	holdDuration := time.Duration(config.MinHoldClearMs) * time.Millisecond
	a.ctx.Frame.Begin(holdDuration)
	keyDown(a.ctx, sdl.K_F9, 0)
	a.Frame(holdDuration, frameHarnessW, frameHarnessH)
	if got := a.draftRef().IC; got != "" {
		t.Fatalf("held captured key left IC text %q", got)
	}
}

func TestEscapeCancelsAltCaptureWithoutClearingBind(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.d.Prefs.SetShownameKeyBind(hotkeyTestKey, hotkeyTestShowname)
	a.refreshShownameKeys()
	a.armKeyCapture(captureShownameKind, "New name")
	keyDown(a.ctx, sdl.K_ESCAPE, 0)
	a.handleKeyCapture()
	a.handleHotkeys()
	if a.capturingKey() {
		t.Fatal("Escape left the capture armed")
	}
	if got := a.draftRef().Showname; got != "" {
		t.Fatalf("Escape fired the old Alt map: showname %q", got)
	}
	pressBehaviourChord(a, behaviourKey(t, hotkeyTestKey), sdl.KMOD_ALT)
	if got := a.draftRef().Showname; got != hotkeyTestShowname {
		t.Fatalf("Escape cleared the old bind: showname %q", got)
	}
}

func TestCapturedChordDoesNotFireOldAction(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.d.Prefs.SetHotkey(hotkeyHoldIt, hotkeyTestChord)
	a.armKeyCapture(captureHotkeyKind, hotkeyObjection)
	keyDown(a.ctx, behaviourKey(t, "f9"), sdl.KMOD_CTRL)
	a.handleKeyCapture()
	a.handleHotkeys()
	if a.draftRef().ICShout != 0 {
		t.Fatal("the chord used for capture also fired its old action")
	}
	if got := a.actionChord(hotkeyObjection); got.String() != hotkeyTestChord {
		t.Fatalf("captured chord = %q, want %q", got.String(), hotkeyTestChord)
	}
}

func TestHotkeyCaptureSurvivesPreferencesReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), config.PrefsFileName)
	a := newHotkeyReloadApp(t, path)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.HotkeysEnabled = true })
	a.armKeyCapture(captureHotkeyKind, hotkeySpotlight)
	keyDown(a.ctx, behaviourKey(t, "f9"), sdl.KMOD_ALT)
	a.handleKeyCapture()
	reloadHotkeyAppPrefs(t, a, path)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.HotkeysEnabled = true })
	pressBehaviourChord(a, behaviourKey(t, "f9"), sdl.KMOD_ALT)
	if !a.d.Prefs.Load().Spotlight {
		t.Fatal("captured hotkey did not fire after preferences reload")
	}
	if got := a.actionLabel(hotkeySpotlight); got != "alt+f9" {
		t.Fatalf("label after reload = %q, want alt+f9", got)
	}
}

func TestFocusedFieldOwnsModifiedNavigationChords(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mod   uint16
		bind  func(*App)
		fired func(*App) bool
	}{
		{
			name: "Alt map", mod: sdl.KMOD_ALT,
			bind: func(a *App) {
				a.d.Prefs.SetShownameKeyBind("left", hotkeyTestShowname)
				a.refreshShownameKeys()
			},
			fired: func(a *App) bool { return a.draftRef().Showname == hotkeyTestShowname },
		},
		{
			name: "Keymap", mod: sdl.KMOD_SHIFT,
			bind:  func(a *App) { a.d.Prefs.SetHotkey(hotkeyHoldIt, "shift+left") },
			fired: func(a *App) bool { return a.draftRef().ICShout != 0 },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, cleanup := stageFrameDrivenApp(t)
			defer cleanup()
			driveFrames(a, 2)
			a.ctx.Focus.Set(icFieldID)
			tc.bind(a)
			a.ctx.Frame.Begin(frameHarnessDt)
			keyDown(a.ctx, sdl.K_LEFT, tc.mod)
			a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
			if tc.fired(a) {
				t.Fatal("a navigation chord fired a bind before the focused field could consume it")
			}
		})
	}
}

func TestQuickConnectOnlyFiresInLobby(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen Screen
	}{
		{name: "lobby", screen: ScreenLobby},
		{name: "character select", screen: ScreenCharSelect},
		{name: "courtroom", screen: ScreenCourtroom},
		{name: "settings", screen: ScreenSettings},
		{name: "about", screen: ScreenAbout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t, fullTestApp, nil)
			a.navigation.Go(tc.screen)
			a.ctx.Frame.Begin(0)
			keyDown(a.ctx, behaviourKey(t, "q"), sdl.KMOD_CTRL)
			a.handleQuickConnect()
			fired := strings.Contains(a.toast.Line(time.Now()), "No saved server")
			if want := tc.screen == ScreenLobby; fired != want {
				t.Fatalf("screen %v quick-connect fired = %v, want %v", tc.screen, fired, want)
			}
		})
	}
}

func TestAltBindOnFixedFunctionKeyReachesApp(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	a.d.Prefs.SetShownameKeyBind("f1", hotkeyTestShowname)
	a.refreshShownameKeys()
	driveFrames(a, 2)
	a.ctx.Frame.Begin(frameHarnessDt)
	keyDown(a.ctx, sdl.K_F1, sdl.KMOD_ALT)
	a.ctx.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYUP, Keysym: sdl.Keysym{Sym: sdl.K_F1}})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if got := a.draftRef().Showname; got != hotkeyTestShowname {
		t.Fatalf("Alt+F1 showname = %q, want %q; fixed key consumed the bind", got, hotkeyTestShowname)
	}
	if a.ctx.Layers.IsOpen(hotkeyLayerID) {
		t.Fatal("Alt+F1 also toggled the fixed hotkey sheet")
	}
}

func TestPlainFixedKeyStillFiresAfterKeyRelease(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	driveFrames(a, 2)
	a.ctx.Frame.Begin(frameHarnessDt)
	keyDown(a.ctx, sdl.K_F1, 0)
	a.ctx.Input.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYUP, Keysym: sdl.Keysym{Sym: sdl.K_F1}})
	a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	if !a.ctx.Layers.IsOpen(hotkeyLayerID) {
		t.Fatal("plain F1 did not open the fixed hotkey sheet")
	}
}

func TestHotkeySheetCacheFollowsPreferenceChanges(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.openHotkeyCheatSheet()
	a.d.Prefs.SetHotkey(hotkeySpotlight, hotkeyTestChord)
	_ = a.hkSheetRect(hotkeyTestSheetW, hotkeyTestSheetH)
	for _, entry := range a.hkCache {
		if entry.action == hotkeySpotlight && entry.key != hotkeyTestChord {
			t.Fatalf("sheet kept stale label %q after rebind", entry.key)
		}
	}
	a.d.Prefs.SetHotkey(hotkeySpotlight, "")
	_ = a.hkSheetRect(hotkeyTestSheetW, hotkeyTestSheetH)
	for _, entry := range a.hkCache {
		if entry.action == hotkeySpotlight && entry.key != "ctrl+[" {
			t.Fatalf("sheet kept stale label %q after reset", entry.key)
		}
	}
}

func TestHotkeyLabelsFollowRebind(t *testing.T) {
	a := hotkeyBehaviourApp(t)
	a.d.Prefs.SetHotkey(hotkeySpotlight, hotkeyTestChord)
	if got := a.actionLabel(hotkeySpotlight); got != hotkeyTestChord {
		t.Fatalf("action label = %q, want %q", got, hotkeyTestChord)
	}
	for _, entry := range a.hotkeyCheatEntries() {
		if entry.action == hotkeySpotlight && entry.key != hotkeyTestChord {
			t.Fatalf("sheet label = %q, want %q", entry.key, hotkeyTestChord)
		}
	}
	a.armKeyCapture(captureHotkeyKind, hotkeySpotlight)
	keyDown(a.ctx, behaviourKey(t, "f10"), sdl.KMOD_ALT)
	a.handleKeyCapture()
	if got := a.actionLabel(hotkeySpotlight); got != "alt+f10" {
		t.Fatalf("label after capture = %q, want alt+f10", got)
	}
	if a.hkCache != nil {
		t.Fatal("sheet cache survived capture")
	}
	for _, entry := range a.hotkeyCheatEntries() {
		if entry.action == hotkeySpotlight && entry.key != "alt+f10" {
			t.Fatalf("rebuilt sheet label = %q, want alt+f10", entry.key)
		}
	}
	if !strings.Contains(a.actionLabel(hotkeySpotlight), "f10") {
		t.Fatal("rebound label does not name the firing key")
	}
}

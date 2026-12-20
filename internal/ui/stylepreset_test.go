package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func presetTestApp(t *testing.T) *App {
	t.Helper()
	prefs, err := config.New(filepath.Join(t.TempDir(), config.PrefsFileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Close() })
	return newTestApp(t, bareTestApp, &App{d: Deps{Prefs: prefs}, ctx: uikit.NewBareCtx(nil, nil)})
}

// TestStylePresetSaveApply pins #126's round-trip: saving captures the current style + colour +
// the selected emote's NAME, and applying restores all three (the emote resolved by name into
// the current character's emote list).
func TestStylePresetSaveApply(t *testing.T) {
	a := presetTestApp(t)
	a.activeScreen().emotes = []courtroom.Emote{{Anim: "happy"}, {Anim: "angry"}}
	a.draftRef().EmoteIdx = 1 // "angry"
	a.draftRef().ICColor = 3
	a.d.Prefs.SetSpriteStyle(config.SpriteStylePref{Tint: true, R: 200, Glow: true})

	a.saveStylePreset("Rage")
	ps := a.d.Prefs.Load().StylePresets()
	if len(ps) != 1 || ps[0].Name != "Rage" || ps[0].Color != 3 || ps[0].Emote != "angry" {
		t.Fatalf("saved preset = %+v", ps)
	}
	if !ps[0].Style.Tint || ps[0].Style.R != 200 || !ps[0].Style.Glow {
		t.Errorf("saved style fields wrong: %+v", ps[0].Style)
	}

	// Change everything, then apply the preset back.
	a.draftRef().ICColor, a.draftRef().EmoteIdx = 0, 0
	a.d.Prefs.SetSpriteStyle(config.SpriteStylePref{})
	a.applyStylePreset(ps[0])
	if a.draftRef().ICColor != 3 {
		t.Errorf("colour not applied: %d", a.draftRef().ICColor)
	}
	if a.draftRef().EmoteIdx != 1 {
		t.Errorf("emote-by-name not applied: emoteIdx=%d, want 1 (angry)", a.draftRef().EmoteIdx)
	}
	if s := a.d.Prefs.Load().MySpriteStyle; !s.Tint || s.R != 200 || !s.Glow {
		t.Errorf("style not applied: %+v", s)
	}
}

// TestStylePresetCaptureStoresBareKeyAndFiresOnAlt pins the one storage spelling for user Alt maps.
func TestStylePresetCaptureStoresBareKeyAndFiresOnAlt(t *testing.T) {
	a := presetTestApp(t)
	key := strings.ToLower(sdl.GetKeyName(sdl.K_F2))
	if key == "" {
		t.Skip("SDL key names unavailable headless")
	}
	a.d.Prefs.AddStylePreset(config.StylePreset{Name: "Calm", Color: 5})
	a.armKeyCapture(captureStylePresetKind, "Calm")
	keyDown(a.ctx, sdl.K_F2, sdl.KMOD_ALT)
	a.handleKeyCapture()
	presets := a.d.Prefs.Load().StylePresets()
	if len(presets) != 1 || presets[0].Key != key {
		t.Fatalf("captured key = %+v, want bare %q", presets, key)
	}

	keyDown(a.ctx, sdl.K_F2, sdl.KMOD_ALT)
	if !a.handleStylePresetKeys() {
		t.Fatal("saved bare key did not fire on Alt+key")
	}
	if a.draftRef().ICColor != 5 {
		t.Errorf("preset colour = %d, want 5", a.draftRef().ICColor)
	}
}

// TestStylePresetKeyApply pins the keybind path: a key-bound preset applies on
// ALT + the bound key (the shared bareBindChord gate, qol.go) and consumes it, while
// a BARE press of the same key does nothing — the plain-letter space belongs to
// the IC input under the Discord focus model (chatfocus.go).
func TestStylePresetKeyApply(t *testing.T) {
	a := presetTestApp(t)
	// Bind whatever name SDL gives this keycode (headless GetKeyName may differ), so the bind
	// and the lookup agree; skip only if key names aren't resolvable at all.
	key := strings.ToLower(sdl.GetKeyName(sdl.K_F2))
	if key == "" {
		t.Skip("SDL key names unavailable headless")
	}
	a.d.Prefs.AddStylePreset(config.StylePreset{Name: "Calm", Color: 5})
	a.d.Prefs.SetStylePresetKey(0, key)

	// Bare: inert. This is the arm that USED to be the passing one, and it is the
	// whole point of the move — the old fence was "no field is focused", which the
	// first-keystroke IC claim retired.
	keyDown(a.ctx, sdl.K_F2, 0)
	if a.handleStylePresetKeys() {
		t.Fatal("a BARE bound key must no longer apply a preset")
	}
	keyDown(a.ctx, sdl.K_F2, sdl.KMOD_ALT)
	if !a.handleStylePresetKeys() {
		t.Fatal("Alt + a bound key didn't apply its preset")
	}
	if a.draftRef().ICColor != 5 {
		t.Errorf("preset colour not applied via keybind: %d", a.draftRef().ICColor)
	}

	// Ctrl+Alt is AltGr on Windows and DOES produce text: it must never reach a
	// bind namespace, or every accented character on a European layout would swap
	// the style while you type it.
	a.draftRef().ICColor = 0
	keyDown(a.ctx, sdl.K_F2, sdl.KMOD_CTRL|sdl.KMOD_ALT)
	if a.handleStylePresetKeys() {
		t.Error("style keybind fired on Ctrl+Alt (AltGr)")
	}
}

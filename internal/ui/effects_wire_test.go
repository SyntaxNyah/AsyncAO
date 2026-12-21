package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
)

func setupEffectWireApp(t *testing.T) (*App, *effectManager, courtroom.URLBuilder, string) {
	t.Helper()
	fixture := newChatboxRuntimeFixture(t)
	t.Cleanup(fixture.cleanup)
	app := fixture.app
	app.activeState().urls = courtroom.NewURLBuilder("https://server/")
	app.draftRef().Iniswap = "Mira"
	manager := app.effects()
	urls := app.activeState().urls
	char := app.activeCharName()
	const folder = "folder"
	if app.charMetaCache == nil {
		app.charMetaCache = make(map[string]charMeta)
	}
	app.charMetaCache[app.charINIURL(char)] = charMeta{effects: folder, done: true}
	roster := &overlayRoster{config: &theme.EffectConfig{Effects: []string{"newfx", "legacy"}}}
	manager.rosters[urls.Origin()+"|"+char+"|"+folder] = roster
	newAsset := compileEffectAsset(t, app, "newfx", `:root { z-index: var(--over); }`)
	newAsset.effect.Format = theme.EffectFormatNew
	legacyAsset := compileEffectAsset(t, app, "legacy", `:root { z-index: var(--over); }`)
	legacyAsset.effect.Format = theme.EffectFormatLegacy
	legacyAsset.effect.WireSound = "inisound"
	manager.assets[effectKey{origin: urls.Origin(), name: "newfx", folder: folder}] = newAsset
	manager.assets[effectKey{origin: urls.Origin(), name: "legacy", folder: folder}] = legacyAsset
	return app, manager, urls, folder
}

func TestNewEffectSentSoundEmpty(t *testing.T) {
	app, _, _, folder := setupEffectWireApp(t)
	app.draftRef().OverlayChoice = 1
	app.draftRef().SFXChoice = 1
	app.draftRef().ICPreanim = false
	if got, want := app.outgoingEffectsField(), "newfx|"+folder+"|"; got != want {
		t.Errorf("new effect field = %q, want %q", got, want)
	}
}

func TestLegacyEffectSendsIniSoundOrZero(t *testing.T) {
	app, _, _, folder := setupEffectWireApp(t)
	app.draftRef().OverlayChoice = 2
	if got, want := app.outgoingEffectsField(), "legacy|"+folder+"|inisound"; got != want {
		t.Errorf("legacy field = %q, want %q", got, want)
	}
	app.draftRef().SFXChoice = 1
	app.draftRef().ICPreanim = false
	if got, want := app.outgoingEffectsField(), "legacy|"+folder+"|0"; got != want {
		t.Errorf("legacy anti-overlap field = %q, want %q", got, want)
	}
}

func TestRealizationSoundFromCharIni(t *testing.T) {
	app, manager, urls, _ := setupEffectWireApp(t)
	char := app.activeCharName()
	meta := app.charMetaCache[app.charINIURL(char)]
	meta.realization = "mine"
	app.charMetaCache[app.charINIURL(char)] = meta
	asset := compileEffectAsset(t, app, "realization", `:root { z-index: var(--chat); }`)
	trigger := scene.SceneEffect{Name: "realization", CharName: char, Realization: true}
	if got, want := manager.effectSound(asset, trigger, urls), urls.SFX("mine"); got != want {
		t.Errorf("realization sound = %q, want %q", got, want)
	}
}

func TestLegacyEffectPlaysWireSound(t *testing.T) {
	app, manager, urls, _ := setupEffectWireApp(t)
	asset := compileEffectAsset(t, app, "legacy", `:root { z-index: var(--over); }`)
	asset.effect.Format = theme.EffectFormatLegacy
	trigger := scene.SceneEffect{Name: "legacy", WireSound: "wire"}
	if got, want := manager.effectSound(asset, trigger, urls), urls.SFX("wire"); got != want {
		t.Errorf("wire sound = %q, want %q", got, want)
	}
	trigger.WireSound = "0"
	if got := manager.effectSound(asset, trigger, urls); got != "" {
		t.Errorf("zero wire sound = %q, want silence", got)
	}
}

func TestMissingEffectMessagePlays(t *testing.T) {
	app, manager, urls, folder := setupEffectWireApp(t)
	key := effectKey{origin: urls.Origin(), name: "missing", folder: folder}
	manager.assets[key] = &effectAsset{doc: &chatboxDocument{status: chatboxDocumentMissing}}
	manager.start(app.d.Viewport, sdl.Rect{W: 640, H: 480}, &app.activeState().room.Scene, scene.SceneEffect{Name: "missing", Visible: true, Gen: 1}, app.activeState().room)
	manager.startPending(app.d.Viewport, sdl.Rect{W: 640, H: 480}, &app.activeState().room.Scene, app.activeState().room)
	if app.d.Viewport.RunningEffects() != 0 {
		t.Error("a missing effect started running")
	}
}

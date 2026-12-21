package ui

import (
	"errors"
	"slices"
	"testing"
)

func TestMountPickLabelMatchesThePlatform(t *testing.T) {
	if got, want := mountPickLabel(true), "Add folders…"; got != want {
		t.Errorf("many: got %q, want %q", got, want)
	}
	if got, want := mountPickLabel(false), "Add folder…"; got != want {
		t.Errorf("one: got %q, want %q", got, want)
	}
}

func TestMergeMountsSkipsDuplicatesAndStopsAtTheLimit(t *testing.T) {
	const limit = 3
	next, added, refused := mergeMounts([]string{"a", "b"}, []string{"b", "c", "d"}, limit)
	if want := []string{"a", "b", "c"}; !slices.Equal(next, want) {
		t.Errorf("next = %v, want %v", next, want)
	}
	if added != 1 || refused != 1 {
		t.Errorf("added %d, refused %d; want 1 and 1", added, refused)
	}
}

func TestPollMountPickAddsTheChosenFolders(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.SetLocalAssets(false, nil)
	t.Cleanup(func() { settings.mountPickBusy = false })

	settings.mountPickBusy = true
	completeTestAsyncResult(t, a, &settings.mountPickRes, dialogPick{paths: []string{"one", "two"}})
	a.pollMountPick()
	if settings.mountPickBusy {
		t.Error("the picker still counts as open")
	}
	if _, got := a.d.Prefs.LocalAssets(); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("mounts = %v", got)
	}

	for _, pick := range []dialogPick{{}, {err: errors.New("no portal")}} {
		completeTestAsyncResult(t, a, &settings.mountPickRes, pick)
		a.pollMountPick()
		if _, got := a.d.Prefs.LocalAssets(); !slices.Equal(got, []string{"one", "two"}) {
			t.Errorf("%+v changed the mounts to %v", pick, got)
		}
	}
}

// TestPickedPacksJoinTheList: .zip packs from the pack dialog join the list like picked folders, and only one
// folder-or-pack dialog opens at a time.
func TestPickedPacksJoinTheList(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	settings = newSettingsState(a.async, a.asyncWake)
	a.d.Prefs.SetLocalAssets(false, nil)
	t.Cleanup(func() { settings.mountPickBusy = false })

	if !a.mountPickOpen() {
		t.Fatal("the first dialog was refused")
	}
	if a.mountPickOpen() {
		t.Error("a second dialog opened while one was up")
	}
	packs := []string{`C:\packs\witches.zip`, `C:\packs\music.zip`}
	drawn(a)
	a.deliverMountPick(packs, nil)
	waitTestAsyncResult(t, settings.mountPickRes)
	if !isDue(a, true) {
		t.Error("the answer of the dialog waits for the next input to show")
	}
	a.pollMountPick()
	if settings.mountPickBusy {
		t.Error("the picker still counts as open")
	}
	if _, got := a.d.Prefs.LocalAssets(); !slices.Equal(got, packs) {
		t.Errorf("mounts = %v, want %v", got, packs)
	}
}

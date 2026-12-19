package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// TestFreshSessionSeedsDraft pins a fresh session's draft defaults: the saved OOC name and Pre ticked.
func TestFreshSessionSeedsDraft(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.Update(func(sn *config.Settings) { sn.OOCName = "DefaultName" })
	a.resetSessionState()
	d := a.draftRef()
	if !d.ICPreanim || d.OOCName != "DefaultName" {
		t.Fatalf("fresh draft pre=%v oocName=%q, want true + saved default", d.ICPreanim, d.OOCName)
	}
	if d.IC != "" || d.OOC != "" || d.ICColor != 0 || d.SFXChoice != 0 || d.OverlayChoice != 0 ||
		d.EmoteIdx != 0 || d.Flip || d.PairOffX != 0 || d.PairOffY != 0 || d.EvidencePresent || d.EvidenceImage != "" {
		t.Errorf("fresh draft kept old picks: %+v", *d)
	}
	if d.RecallIC(true) || d.RecallOOC(true) {
		t.Error("a fresh tab's recall rings must be empty")
	}
}

// TestDraftIsPerTabAcrossParkAndReset pins that each tab owns its draft and sent history, and that a park/reset
// hands the live session a pristine draft without touching the parked tab.
func TestDraftIsPerTabAcrossParkAndReset(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if !a.allocateTab() {
		t.Fatal("first allocate must succeed")
	}
	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	d := a.draftRef()
	d.IC = "first tab line"
	d.SendIC(tab.SendOptions{})
	d.IC = "typing"
	d.OOC = "first tab ooc"
	d.SendOOC()
	d.ICColor, d.SFXChoice, d.EmoteIdx, d.Flip, d.PairOffX, d.PairOffY = 3, 2, 4, true, 10, -5
	d.Showname, d.EvidencePresent, d.EvidenceImage = "Nick", true, "ev.png"

	a.parkActive()
	if a.draftRef().IC != "" || a.draftRef().ICColor != 0 || a.draftRef().SFXChoice != 0 || a.draftRef().EmoteIdx != 0 ||
		a.draftRef().Flip || a.draftRef().PairOffX != 0 || a.draftRef().PairOffY != 0 || a.draftRef().EvidencePresent ||
		a.draftRef().EvidenceImage != "" || a.draftRef().Showname != "" || !a.draftRef().ICPreanim {
		t.Fatalf("park must leave a pristine draft: %+v", *a.draftRef())
	}
	if !a.allocateTab() {
		t.Fatal("second allocate must succeed")
	}
	a.resetSessionState()
	if a.draftRef().IC != "" || a.draftRef().ICColor != 0 || a.draftRef().EmoteIdx != 0 {
		t.Fatalf("new tab inherited the first tab's draft: %+v", *a.draftRef())
	}
	old := a.tabs[0].state.draftRef()
	if old.IC != "typing" || old.ICColor != 3 || old.SFXChoice != 2 || old.EmoteIdx != 4 || !old.Flip ||
		old.PairOffX != 10 || old.PairOffY != -5 || old.Showname != "Nick" || !old.EvidencePresent ||
		old.EvidenceImage != "ev.png" {
		t.Fatalf("parked tab lost its draft: %+v", *old)
	}
	if !old.RecallIC(true) || old.IC != "first tab line" {
		t.Errorf("parked tab's IC recall = %q, want the sent line", old.IC)
	}
	if !old.RecallOOC(true) || old.OOC != "first tab ooc" {
		t.Errorf("parked tab's OOC recall = %q, want the sent line", old.OOC)
	}
	if a.draftRef().IC != "" || a.draftRef().OOC != "" {
		t.Error("recalling in the parked tab leaked into the new tab")
	}

	a.activeState().sess = courtroom.NewOfflineSession("Phoenix")
	a.activateTab(0)
	if a.draftRef() != old || a.draftRef().IC != "first tab line" || a.draftRef().Showname != "Nick" ||
		a.draftRef().PairOffX != 10 || !a.draftRef().Flip {
		t.Fatalf("activation must restore the tab's draft: %+v", *a.draftRef())
	}
}

// TestRecordSentOOC pins the OOC recall ring (mirrors IC #8): newest-last, blanks skipped,
// consecutive duplicates collapsed, capped, and any send resets the walk to the live draft.
func TestRecordSentOOC(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	d := a.draftRef()
	a.activeScreen().oocRecalling = true // pretend we were browsing history
	for _, line := range []string{"hi", "   ", "hi", "there"} {
		d.OOC = line
		d.SendOOC()
		if d.OOC != "" {
			t.Fatalf("a send must clear the OOC box, got %q", d.OOC)
		}
	}
	a.ctx.Focus.Set(oocBoxFieldID)
	up := func() string {
		keyDown(a.ctx, sdl.K_UP, 0)
		a.recallOOC()
		return d.OOC
	}
	if got := up(); got != "there" {
		t.Fatalf("first Up = %q, want newest non-blank line", got)
	}
	if got := up(); got != "hi" {
		t.Fatalf("second Up = %q, want the earlier line", got)
	}
	if got := up(); got != "hi" {
		t.Fatalf("Up past the oldest = %q, want it to hold", got)
	}
	for i := 0; i < tab.SentHistoryCap+10; i++ {
		d.OOC = "m" + string(rune('a'+i%26)) + string(rune('0'+i/26))
		d.SendOOC()
	}
	d.OOC = "draft"
	if got := up(); got != "m"+string(rune('a'+(tab.SentHistoryCap+9)%26))+string(rune('0'+(tab.SentHistoryCap+9)/26)) {
		t.Fatalf("first Up after the cap = %q, want the newest line", got)
	}
	for i := 1; i < tab.SentHistoryCap; i++ {
		up()
	}
	wantOldest := "m" + string(rune('a'+10)) + "0" // message number 10: letter 'a'+10, digit 10/26 = 0
	if d.OOC != wantOldest {
		t.Errorf("oldest kept = %q, want %q (history bounded at %d)", d.OOC, wantOldest, tab.SentHistoryCap)
	}
}

// TestRecallOOC pins the Up/Down walk driven by BOTH OOC fields (the "oocmsg" box and the "ooc"
// bar — they share the OOC box and one ring), and that IC focus never touches the OOC ring.
func TestRecallOOC(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	d := a.draftRef()
	for _, line := range []string{"first", "second", "third"} { // oldest..newest
		d.OOC = line
		d.SendOOC()
	}
	d.OOC = "draft"
	press := func(focus string, k sdl.Keycode) {
		a.ctx.Focus.Set(uikit.ID(focus))
		keyDown(a.ctx, k, 0)
		a.recallOOC()
	}

	press("oocmsg", sdl.K_UP) // the OOC box: stash draft, load newest
	if d.OOC != "third" || a.ctx.Input.Key() != 0 {
		t.Fatalf("first Up (oocmsg): input=%q key=%d, want third + consumed", d.OOC, a.ctx.Input.Key())
	}
	press("ooc", sdl.K_UP) // the bottom bar drives the SAME ring
	if d.OOC != "second" {
		t.Errorf("Up from the 'ooc' bar walked to %q, want second", d.OOC)
	}
	press("ooc", sdl.K_DOWN)
	if d.OOC != "third" {
		t.Errorf("Down walked to %q, want third", d.OOC)
	}
	press("oocmsg", sdl.K_DOWN) // past newest -> restore the draft
	if d.OOC != "draft" || a.activeScreen().oocRecalling {
		t.Errorf("past newest: input=%q recalling=%v, want draft + false", d.OOC, a.activeScreen().oocRecalling)
	}

	// IC focus must NOT drive the OOC ring (each input owns its own history).
	d.OOC = "untouched"
	press("ic", sdl.K_UP)
	if d.OOC != "untouched" || a.ctx.Input.Key() != sdl.K_UP {
		t.Errorf("IC focus fired OOC recall: input=%q key=%d", d.OOC, a.ctx.Input.Key())
	}
}

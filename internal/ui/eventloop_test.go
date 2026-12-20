package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
)

// TestPollCharINIForcesRedraw pins the emote-load redraw: draining the async
// char.ini result clears the "Loading emotes…" state AND asks for a frame, so the
// loop renders the freshly-loaded emote list at idle=0 instead of
// leaving it stranded until cursor motion. A nil-ini result takes the default
// (empty char.ini) branch — enough to exercise the clear and the request
// without firing the success path's network prefetch.
// Wearing an iniswap from Character Select fetches the slot's char.ini and the iniswap's at once; the iniswap's emote
// list must survive the slot's landing second.
func TestPollCharINIKeepsTheIniswapsEmotesWhenTheSlotsLandsLater(t *testing.T) {
	const (
		slotChar = "ange"
		worn     = "witch"
	)
	a := newTestApp(t, fullTestApp, nil)
	wireEmptyPackManager(t, a) // the success path warms the first sprites
	scr := a.activeScreen()
	ensureTestAsyncResult(a, &scr.charINIres)
	a.draftRef().Iniswap = worn
	scr.charINIBusy = true
	emotesOf := func(anim string) *courtroom.CharINI {
		return &courtroom.CharINI{Emotes: []courtroom.Emote{{Comment: anim, Anim: anim, Preanim: "-"}}}
	}
	completeTestAsyncResult(t, a, &scr.charINIres, charINIFetch{key: a.activeState().serverKey, char: worn, ini: emotesOf("worn")})
	a.pollCharINI()
	completeTestAsyncResult(t, a, &scr.charINIres, charINIFetch{key: a.activeState().serverKey, char: slotChar, ini: emotesOf("slot")})
	a.pollCharINI()
	if len(a.activeScreen().emotes) != 1 || a.activeScreen().emotes[0].Anim != "worn" {
		t.Fatalf("emotes %v: the slot character's char.ini replaced the iniswap's", a.activeScreen().emotes)
	}
}

func TestPollCharINIForcesRedraw(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	scr := a.activeScreen()
	ensureTestAsyncResult(a, &scr.charINIres)
	scr.charINIBusy = true
	completeTestAsyncResult(t, a, &scr.charINIres, charINIFetch{key: a.activeState().serverKey, char: a.activeCharName()})
	a.pollCharINI()
	if a.activeScreen().charINIBusy {
		t.Error("pollCharINI must clear charINIBusy on a matching result")
	}
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonDamage) == 0 {
		t.Error("the loaded emote list asked for no frame")
	}
}

// TestPollUpdateForcesRedraw pins the self-update redraw: when the download +
// stage finishes, pollUpdate clears busy, marks the binary staged, AND asks for
// a frame — so the modal's button flips "Downloading…" → "Restart to apply" at
// idle=0 instead of waiting for cursor motion.
func TestPollUpdateForcesRedraw(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	ensureTestAsyncResult(a, &a.updateApplyRes)
	a.updateBusy = true
	a.updateStaged = false
	completeTestAsyncResult(t, a, &a.updateApplyRes, struct{}{}) // download + stage succeeded
	a.pollUpdate()
	if a.updateBusy || !a.updateStaged {
		t.Errorf("pollUpdate must clear busy and stage on success: busy=%v staged=%v", a.updateBusy, a.updateStaged)
	}
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonDamage) == 0 {
		t.Error("the finished download asked for no frame")
	}
}

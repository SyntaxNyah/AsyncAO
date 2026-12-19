package ui

import (
	"testing"
	"time"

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
	a.charINIres = make(chan charINIFetch, 2)
	a.draftRef().Iniswap = worn
	a.activeScreen().charINIBusy = true
	emotesOf := func(anim string) *courtroom.CharINI {
		return &courtroom.CharINI{Emotes: []courtroom.Emote{{Comment: anim, Anim: anim, Preanim: "-"}}}
	}
	a.charINIres <- charINIFetch{key: a.activeState().serverKey, char: worn, ini: emotesOf("worn")}
	a.charINIres <- charINIFetch{key: a.activeState().serverKey, char: slotChar, ini: emotesOf("slot")}
	a.pollCharINI()
	a.pollCharINI()
	if len(a.activeScreen().emotes) != 1 || a.activeScreen().emotes[0].Anim != "worn" {
		t.Fatalf("emotes %v: the slot character's char.ini replaced the iniswap's", a.activeScreen().emotes)
	}
}

func TestPollCharINIForcesRedraw(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if a.charINIres == nil {
		a.charINIres = make(chan charINIFetch, 1)
	}
	a.activeScreen().charINIBusy = true
	a.charINIres <- charINIFetch{key: a.activeState().serverKey, char: a.activeCharName()}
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
	if a.updateApplyRes == nil {
		a.updateApplyRes = make(chan error, 1)
	}
	a.updateBusy = true
	a.updateStaged = false
	a.updateApplyRes <- nil // download + stage succeeded
	a.pollUpdate()
	if a.updateBusy || !a.updateStaged {
		t.Errorf("pollUpdate must clear busy and stage on success: busy=%v staged=%v", a.updateBusy, a.updateStaged)
	}
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonDamage) == 0 {
		t.Error("the finished download asked for no frame")
	}
}

// TestNextHoverDue pins the Ctx hover deadlines: a pending TooltipAfter dwell
// reports its remainder, an already-shown one reports nothing (the reveal
// frame already drew), and the hover-preview dwell honours its enable flag.
func TestNextHoverDue(t *testing.T) {
	c := &Ctx{}
	if _, ok := c.NextHoverDue(); ok {
		t.Error("no pending dwells: ok must be false")
	}
	c.tipHoverID = "btn"
	c.tipHoverSince = time.Now().Add(-tooltipDwell / 2)
	if due, ok := c.NextHoverDue(); !ok || due <= 0 || due > tooltipDwell/2+50*time.Millisecond {
		t.Errorf("pending tooltip: due = %v ok=%v, want ≈ %v", due, ok, tooltipDwell/2)
	}
	c.tipHoverSince = time.Now().Add(-2 * tooltipDwell) // already showing
	if _, ok := c.NextHoverDue(); ok {
		t.Error("a shown tooltip needs no further wakes")
	}
	c.tipHoverID = ""
	c.hoverID = "emote:x"
	c.hoverSince = time.Now()
	c.hoverPreviewDelay = 3 * time.Second
	if _, ok := c.NextHoverDue(); ok {
		t.Error("hover previews disabled: no dwell to schedule")
	}
	c.hoverPreviewOn = true
	if due, ok := c.NextHoverDue(); !ok || due <= 0 || due > 3*time.Second {
		t.Errorf("pending preview dwell: due = %v ok=%v", due, ok)
	}
}

// TestCaretFlipQuery pins the two Ctx caret exposers the loop schedules with.
func TestCaretFlipQuery(t *testing.T) {
	c := &Ctx{}
	if _, ok := c.NextCaretFlip(); ok {
		t.Error("no focused field: no caret deadline")
	}
	if _, focused := c.CaretVisible(); focused {
		t.Error("no focused field: focused must be false")
	}
	c.focusID = "f"
	c.caretAcc = caretBlink - 100*time.Millisecond
	if due, ok := c.NextCaretFlip(); !ok || due != 100*time.Millisecond {
		t.Errorf("caret flip due = %v ok=%v, want 100ms", due, ok)
	}
	c.caretAcc = caretBlink + time.Millisecond // overdue clamps to 0
	if due, ok := c.NextCaretFlip(); !ok || due != 0 {
		t.Errorf("overdue caret flip = %v ok=%v, want 0", due, ok)
	}
}

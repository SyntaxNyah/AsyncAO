package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// notSoon is past every wait these tests expect.
const notSoon = time.Hour

func TestHasActiveFramesSeparatesAnimationFromIdleClocks(t *testing.T) {
	var a App
	now := time.Now()
	a.Scheduler.Request(reasonIdle, now)
	if a.HasActiveFrames() {
		t.Fatal("an idle clock counted as active animation or input")
	}
	a.Scheduler.Request(reasonStage, now)
	if !a.HasActiveFrames() {
		t.Fatal("a stage animation did not count as active")
	}
}

// drawn makes the app's last frame now.
func drawn(a *App) {
	a.lastFrameDrawn = time.Now()
	a.Scheduler.Begin(a.lastFrameDrawn)
}

// nextFrame asks for frames as the main loop does. It returns how long after the last frame the next one comes, notSoon
// when none does, and what asked for it.
func nextFrame(a *App, isFocused bool) (time.Duration, platform.FrameReasons) {
	a.RequestFrames(time.Now(), isFocused)
	now := time.Now()
	wait := a.Scheduler.Sleep(now, notSoon)
	a.Scheduler.Woke()
	if wait == notSoon {
		return notSoon, 0
	}
	return now.Add(wait).Sub(a.lastFrameDrawn), a.nextFrameFor
}

func isDue(a *App, isFocused bool) bool {
	a.RequestFrames(time.Now(), isFocused)
	return a.Scheduler.Due(time.Now()) != 0
}

// setRates sets the active, idle and background frame rates.
func setRates(a *App, active, idle, unfocused int) {
	a.d.Prefs.Update(func(s *config.Settings) { s.FPSCapVal, s.IdleFPSVal, s.UnfocusedFPSVal = active, idle, unfocused })
}

// courtApp is in a courtroom with an empty stage.
func courtApp(t *testing.T) *App {
	a := newTestApp(t, fullTestApp, nil)
	a.activeState().room, a.activeState().sess = &courtroom.Courtroom{}, &courtroom.Session{}
	a.navigation.Go(ScreenCourtroom)
	return a
}

func expectFrame(t *testing.T, a *App, isFocused bool, want time.Duration, reason platform.FrameReason) {
	t.Helper()
	got, reasons := nextFrame(a, isFocused)
	const tolerance = 2 * time.Millisecond // what is measured from now rather than from the last frame
	if got < want-tolerance || got > want+tolerance {
		t.Errorf("next frame after %v, want %v", got, want)
	}
	if reasons&platform.FrameReasonsOf(reason) == 0 {
		t.Errorf("next frame for %b, want it for %q", reasons, frameReasonLabels[reason])
	}
}

func TestAStillScreenDrawsNothing(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	for _, screen := range []Screen{ScreenLobby, ScreenSettings, ScreenAbout, ScreenHelp, ScreenLogs} {
		a.navigation.Go(screen)
		drawn(a)
		if wait, reasons := nextFrame(a, true); wait != notSoon {
			t.Errorf("screen %d asks for a frame after %v for %b", screen, wait, reasons)
		}
	}
	a = courtApp(t)
	drawn(a)
	// The box of a preview left behind by a screen switch is drawn by nobody, so its state asks for nothing.
	a.previewBase = "srv/characters/witch/(a)normal"
	if wait, reasons := nextFrame(a, true); wait != notSoon {
		t.Errorf("a still courtroom asks for a frame after %v for %b", wait, reasons)
	}
}

// The looks that animate count once they are drawn on a stage, not while they are only switched on.
func TestEffectSettingsAloneDrawNothing(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.d.Prefs.Update(func(s *config.Settings) {
		s.RainbowSprites, s.SpriteWobble, s.SpriteSpin, s.IdleBreath = true, true, true, true
	})
	a.d.Prefs.SetWeatherType(1)
	drawn(a)
	if wait, reasons := nextFrame(a, true); wait != notSoon {
		t.Errorf("a frame after %v for %b", wait, reasons)
	}
}

func TestWhatMovesKeepsDrawing(t *testing.T) {
	const active = 60
	cases := []struct {
		name   string
		start  func(a *App)
		reason platform.FrameReason
	}{
		{"a lobby refresh", func(a *App) { a.lobbyFetching = true }, reasonScreen},
		{"animated UI", func(a *App) { a.drawnAnimChrome = true }, reasonAnimChrome},
		{"a replay", func(a *App) { a.replaying = true }, reasonTool},
		{"the F3 overlay", func(a *App) { a.perfHUD = true }, reasonPerfHUD},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newTestApp(t, fullTestApp, nil)
			setRates(a, active, 2, 10)
			drawn(a)
			c.start(a)
			expectFrame(t, a, true, time.Second/active, c.reason)
			expectFrame(t, a, false, time.Second/10, c.reason)
		})
	}
}

// Without a cap, what moves forever still gets a rate: vsync does not block on every system.
func TestAnimatedUIHasARateWithoutACap(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	setRates(a, config.FPSUnlimited, config.FPSOff, config.FPSUnlimited)
	drawn(a)
	a.drawnAnimChrome = true
	expectFrame(t, a, true, time.Second/config.FPSCapUnlimitedOff, reasonAnimChrome)
	a.drawnAnimChrome = false
	setRates(a, config.FPSUnlimited, config.FPSUnlimited, config.FPSUnlimited)
	expectFrame(t, a, true, time.Second/config.FPSCapUnlimitedOff, reasonIdle)
}

func TestInputDrawsAtOnce(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	setRates(a, config.FPSUnlimited, config.FPSOff, 5)
	drawn(a)
	a.NoteInput()
	if !isDue(a, true) {
		t.Error("input waits for its frame")
	}
	drawn(a)
	a.NoteInteraction()
	if !isDue(a, true) {
		t.Error("no frame after a click to show what it changed")
	}
}

func TestPointerMotion(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	a.NoteMotion()
	drawn(a)
	if isDue(a, true) {
		t.Error("with a redraw per motion event, motion holds the rate after its own frame")
	}
	a.d.Prefs.Update(func(s *config.Settings) { s.MotionRedrawPerEvent = false })
	a.NoteMotion()
	drawn(a)
	if !isDue(a, true) {
		t.Error("a moving pointer does not hold the rate")
	}
	a.lastMotionAt = time.Now().Add(-2 * motionInputGrace)
	if isDue(a, true) {
		t.Error("a pointer that stopped holds the rate")
	}
}

func TestTheCapsHoldBackConstantChanges(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	setRates(a, 30, config.FPSOff, 5)
	drawn(a)
	a.Scheduler.Invalidate(reasonDamage)
	expectFrame(t, a, true, time.Second/30, reasonDamage)
	expectFrame(t, a, false, time.Second/5, reasonDamage)
	// Full rate in the background treats the window as focused.
	a.d.Prefs.Update(func(s *config.Settings) { s.UnfocusedFullRate = true })
	expectFrame(t, a, false, time.Second/30, reasonDamage)
	a.d.Prefs.Update(func(s *config.Settings) { s.DisableFrameLimiter = true })
	if !isDue(a, true) {
		t.Error("a frame waits although the limiter is off")
	}
}

func TestUnfocusedFullRateShipsOff(t *testing.T) {
	if newTestApp(t, fullTestApp, nil).d.Prefs.Load().UnfocusedFullRate {
		t.Error("full rate in the background must be a choice")
	}
}

func TestNothingIsDrawnWithTheBackgroundRateOff(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	setRates(a, 60, 10, config.FPSOff)
	drawn(a)
	a.replaying = true
	a.Scheduler.Invalidate(reasonDamage)
	if wait, _ := nextFrame(a, false); wait != notSoon {
		t.Errorf("a frame after %v", wait)
	}
	expectFrame(t, a, true, time.Second/60, reasonDamage)
}

func TestIdleRate(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	setRates(a, 60, 4, 5)
	drawn(a)
	expectFrame(t, a, true, time.Second/4, reasonIdle)
}

func TestAnUploadDraws(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	driveFrames(a, 2)
	frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := a.d.Store.Upload("picture", &assets.Decoded{Width: 2, Height: 2, Frames: []*image.RGBA{frame}}); err != nil {
		t.Fatal(err)
	}
	a.RequestFrames(time.Now(), true)
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonUpload) == 0 {
		t.Fatal("an uploaded picture asks for no frame")
	}
	driveFrame(a)
	a.RequestFrames(time.Now(), true)
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonUpload) != 0 {
		t.Error("the picture still asks for a frame after one")
	}
}

func TestTheCaretDrawsAtItsBlink(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	drawn(a)
	const shown = 300 * time.Millisecond
	a.ctx.Focus.Set(uikit.ID("field"))
	a.ctx.Frame.Begin(shown)
	a.drawnCaretOn = true
	flip, _ := a.ctx.Focus.NextCaretFlip()
	expectFrame(t, a, true, flip, reasonCaret)
	a.ctx.Frame.Begin(flip) // the caret blinks off
	if !isDue(a, true) {
		t.Error("a blink that is not on screen yet waits")
	}
}

func TestPendingDropdownPickAsksForAFrame(t *testing.T) {
	const (
		pickRectW     = int32(120)
		pickRectH     = int32(24)
		pickWheelDown = int32(-1)
	)
	a := newTestApp(t, fullTestApp, &App{ctx: drawnCtx(t, nil)})
	drawn(a)
	rect := sdl.Rect{W: pickRectW, H: pickRectH}
	options := []string{"zero", "one"}
	a.ctx.Frame.Begin(0)
	a.ctx.Frame.BeginDraw()
	a.ctx.Input.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: rect.W / 2, Y: rect.H / 2})
	a.ctx.Input.HandleEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: pickWheelDown})
	a.ctx.Dropdowns.Show(uikit.ID("frame-pick"), rect, options, 0)
	if _, ok := a.ctx.Dropdowns.NextPickDue(); !ok {
		t.Fatal("the wheel did not leave a pending pick")
	}
	a.RequestFrames(time.Now(), true)
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonPick) == 0 {
		t.Fatal("a pending dropdown pick asks for no frame")
	}
}

func TestARunningTimerDrawsEachSecond(t *testing.T) {
	a := courtApp(t)
	drawn(a)
	a.activeState().sess.Timers[0] = courtroom.TimerState{Visible: true, Running: true, Deadline: time.Now().Add(2400 * time.Millisecond)}
	expectFrame(t, a, true, 400*time.Millisecond+timerTickSlack, reasonClock)
	a.activeState().sess.Timers[0] = courtroom.TimerState{Visible: true, Left: 90 * time.Second}
	if wait, _ := nextFrame(a, true); wait != notSoon {
		t.Errorf("a paused timer asks for a frame after %v", wait)
	}
}

func TestBlankCellsKeepAsking(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	drawn(a)
	a.drawnDemandPending = true
	expectFrame(t, a, true, assetDemandWakeInterval, reasonLoading)
	a.drawnDemandPending = false
	if wait, _ := nextFrame(a, true); wait != notSoon {
		t.Errorf("a filled grid asks for a frame after %v", wait)
	}
}

// stageApp is in a courtroom whose stage the tests animate.
func stageApp(t *testing.T) (*App, *render.TextureStore) {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Skipf("texture store unavailable: %v", err)
	}
	a := courtApp(t)
	a.d.Viewport = render.NewViewport(store, false)
	return a, store
}

func TestTheStageDrawsAtItsOwnSpeed(t *testing.T) {
	a, store := stageApp(t)
	const flip = 80 * time.Millisecond
	setRates(a, 60, config.FPSOff, 10)
	animSpeaker(t, store, a, "anim://speaker", flip)
	drawn(a)
	expectFrame(t, a, true, flip, reasonStage)
	expectFrame(t, a, false, time.Second/10, reasonStage) // the background cap is slower
	setRates(a, 5, config.FPSOff, 10)
	expectFrame(t, a, true, time.Second/5, reasonStage)
}

// A pass that draws nothing, such as one a packet woke, gives its time to the stage.
func TestTheStageLosesNoTimeBetweenFrames(t *testing.T) {
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	const flip, pass = 100 * time.Millisecond, 20 * time.Millisecond
	a.activeState().room.HandleEvent(courtroom.Event{Kind: courtroom.EventBackground, Text: "animated"})
	frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := a.d.Store.Upload(a.activeState().room.Scene.BackgroundBase, &assets.Decoded{Width: 2, Height: 2,
		Frames: []*image.RGBA{frame, frame}, Delays: []time.Duration{flip, flip}, Animated: true}); err != nil {
		t.Fatal(err)
	}
	driveFrame(a)
	before, ok := a.d.Viewport.NextAnimDue(&a.activeState().room.Scene)
	if !ok {
		t.Fatal("the background does not animate")
	}
	a.Background(pass)
	a.Background(pass)
	if after, _ := a.d.Viewport.NextAnimDue(&a.activeState().room.Scene); after != before-2*pass {
		t.Errorf("next picture in %v after two passes of %v, want %v", after, pass, before-2*pass)
	}
}

// The stage moves on in passes that may not draw, such as below a background cap. What they moved past stays due.
func TestAPictureReachedWithoutAFrameIsStillDrawn(t *testing.T) {
	a, store := stageApp(t)
	setRates(a, 60, config.FPSOff, 5)
	const flip, pastFlip = 150 * time.Millisecond, 160 * time.Millisecond // the change after it is past the cap
	animSpeaker(t, store, a, "anim://speaker", flip)
	a.activeState().room.Scene.Speaker.PlayOnce = true // its second picture is the last change
	start := time.Now()
	a.lastFrameDrawn = start
	a.Scheduler.Begin(start)
	a.RequestFrames(start, false)

	pass := start.Add(pastFlip)
	if a.Scheduler.Due(pass) != 0 {
		t.Fatal("a frame is due below the background cap")
	}
	a.d.Viewport.Update(&a.activeState().room.Scene, pastFlip)
	a.RequestFrames(pass, false)
	allowed := start.Add(time.Second / 5)
	if a.Scheduler.Due(allowed)&platform.FrameReasonsOf(reasonStage) == 0 {
		t.Error("the picture is not drawn once the cap allows it")
	}

	a.d.Viewport.Update(&a.activeState().room.Scene, flip)
	a.lastFrameDrawn = allowed
	a.Scheduler.Begin(allowed)
	a.RequestFrames(allowed, false)
	if a.Scheduler.Pending()&platform.FrameReasonsOf(reasonStage) != 0 {
		t.Error("the finished animation still asks for frames after its last picture was drawn")
	}
}

// The sleep ends a little early or late, and the stage has to be asked from the time it was moved to.
func TestTheStagesNextPictureCountsFromThePass(t *testing.T) {
	a, store := stageApp(t)
	const flip, late = 100 * time.Millisecond, 10 * time.Millisecond
	animSpeaker(t, store, a, "anim://speaker", flip)
	start := time.Now()
	a.lastFrameDrawn = start
	a.Scheduler.Begin(start)
	a.RequestFrames(start, true)
	early := start.Add(flip - time.Millisecond/2)
	a.d.Viewport.Update(&a.activeState().room.Scene, early.Sub(start))
	a.RequestFrames(early, true)
	if wait := a.Scheduler.Sleep(early, notSoon); wait != time.Millisecond/2 {
		t.Errorf("after waking half a millisecond early the loop waits %v, want the rest", wait)
	}
	a.Scheduler.Woke()
	drawnAt := start.Add(flip + late)
	a.d.Viewport.Update(&a.activeState().room.Scene, drawnAt.Sub(early))
	a.lastFrameDrawn = drawnAt
	a.Scheduler.Begin(drawnAt)
	a.RequestFrames(drawnAt, true)
	if wait := a.Scheduler.Sleep(drawnAt, notSoon); wait != flip-late {
		t.Errorf("after a late frame the loop waits %v, want %v", wait, flip-late)
	}
	a.Scheduler.Woke()
}

// Playback speed stays right below this, as the stage moves by the time that passed.
func TestAVeryFastAnimationIsDrawnAtSixty(t *testing.T) {
	a, store := stageApp(t)
	setRates(a, config.FPSUnlimited, config.FPSOff, 5)
	animSpeaker(t, store, a, "anim://fast", 5*time.Millisecond)
	drawn(a)
	expectFrame(t, a, true, render.MinAnimFrameDelay, reasonStage)
}

// A message plays at its own rate over a slow animation, and a faster animation still gets its frames.
func TestAMessageIsNotSlowedByTheStage(t *testing.T) {
	a, store := stageApp(t)
	a.activeState().room = newRoomForTest(t)
	setRates(a, config.FPSUnlimited, 10, 5)
	a.activeState().room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: msgFor(1, "Witch", "the text must keep crawling")})
	if !a.roomBusy() {
		t.Fatal("the message never started")
	}
	a.activeState().room.Typewriter.Interval = 50 * time.Millisecond
	animSpeaker(t, store, a, "anim://slowtalk", 200*time.Millisecond)
	drawn(a)
	expectFrame(t, a, true, time.Second/staticTalkFPS, reasonMessage)
	animSpeaker(t, store, a, "anim://fasttalk", 20*time.Millisecond)
	drawn(a)
	expectFrame(t, a, true, 20*time.Millisecond, reasonStage)
}

// The loop is back when a phase of the live message ends, so that the next one begins in time.
func TestTheLoopIsBackWhenAPhaseEnds(t *testing.T) {
	a := newTestApp(t, fullTestApp, nil)
	if got := a.MaxSleep(); got != maxHousekeepingGap {
		t.Errorf("sleeps up to %v with nothing going on, want %v", got, maxHousekeepingGap)
	}
	a.activeState().room = newRoomForTest(t)
	a.activeState().room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: msgFor(3, "Phoenix", "hello there")})
	const stay = 30 * time.Millisecond
	a.activeState().room.TextStay = stay
	for a.activeState().room.Phase() == courtroom.PhaseTalking {
		a.activeState().room.Update(time.Millisecond)
	}
	if got := a.MaxSleep(); got != stay {
		t.Errorf("sleeps up to %v, want the %v the message stays", got, stay)
	}
	a.makerOpen = true // the live room stands still, so its timer never ends
	if got := a.MaxSleep(); got != maxHousekeepingGap {
		t.Errorf("sleeps up to %v under the scene maker, want %v", got, maxHousekeepingGap)
	}
}

// Sounds go on while the main loop is held up, so the text catches up; after the computer slept it must not.
func TestTheRoomCatchesUpAfterAStallButNotAfterSleep(t *testing.T) {
	for _, test := range []struct{ stall, want time.Duration }{
		{200 * time.Millisecond, 200 * time.Millisecond},
		{time.Hour, 0},
	} {
		a := newTestApp(t, fullTestApp, nil)
		a.activeState().room = newRoomForTest(t)
		a.activeState().room.Typewriter.Interval = 10 * time.Millisecond
		a.activeState().room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: msgFor(3, "Phoenix", strings.Repeat("a", 100))})
		before := a.activeState().room.Typewriter.Visible()
		a.NoteStall(test.stall)
		a.advanceRoom(a.takeStalled())
		if got := time.Duration(a.activeState().room.Typewriter.Visible()-before) * a.activeState().room.Typewriter.Interval; got != test.want {
			t.Errorf("a stall of %v moved the text by %v, want %v", test.stall, got, test.want)
		}
	}
}

func TestRequestingFramesAllocatesNothing(t *testing.T) {
	a := courtApp(t)
	if got := testing.AllocsPerRun(100, func() { a.RequestFrames(time.Now(), true) }); got != 0 {
		t.Errorf("%.0f allocations a pass, want 0", got)
	}
}

// animSpeaker uploads a looping frames×delay speaker under base and binds it
// as the visible speaker (shared by the ceremony-ordering tests).
func animSpeaker(t *testing.T, store *render.TextureStore, a *App, base string, delay time.Duration) {
	t.Helper()
	dec := &assets.Decoded{
		Frames:   []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4)), image.NewRGBA(image.Rect(0, 0, 4, 4))},
		Delays:   []time.Duration{delay, delay},
		Animated: true,
		Width:    4, Height: 4,
	}
	if err := store.Upload(base, dec); err != nil {
		t.Fatalf("upload %s: %v", base, err)
	}
	a.activeState().room.Scene.Speaker.Visible = true
	a.activeState().room.Scene.Speaker.Active = base
	a.d.Viewport.Update(&a.activeState().room.Scene, 0) // bind the page (fresh frame: full delay due)
}

// TestEaseICScrollAnimates pins the IC-log smooth scroll onto the anim-chrome
// hook: mid-glide it marks frameAnimChrome, so at idle=0 the loop keeps
// rendering until the ease settles instead of freezing a message half-scrolled
// (the "the chat log jumps then stops" report). A settled offset or a 1:1
// scrollbar-drag snap marks nothing.
func TestEaseICScrollAnimates(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	a.activeScreen().frameDtMs = 16 // frame-rate-independent ease constant (promoted from sessionState)

	// Target far from the visual offset → still easing → animates, advancing partway.
	a.activeScreen().icScroll, a.activeScreen().icScrollVis, a.frameAnimChrome = 500, 0, false
	if got := a.easeICScroll(1000, false); got <= 0 || a.activeScreen().icScrollVis >= 500 {
		t.Errorf("ease should advance partway toward the target, got %v (vis=%v)", got, a.activeScreen().icScrollVis)
	}
	if !a.frameAnimChrome {
		t.Error("mid-ease must mark frameAnimChrome so the glide keeps rendering at idle=0")
	}

	// Settled within the deadband → no animation.
	a.activeScreen().icScroll, a.activeScreen().icScrollVis, a.frameAnimChrome = 500, 500, false
	a.easeICScroll(1000, false)
	if a.frameAnimChrome {
		t.Error("a settled scroll must not keep rendering")
	}

	// A scrollbar drag snaps 1:1 (no ease) → no animation even when far from target.
	a.activeScreen().icScroll, a.activeScreen().icScrollVis, a.frameAnimChrome = 0, 500, false
	a.easeICScroll(1000, true)
	if a.frameAnimChrome || a.activeScreen().icScrollVis != 0 {
		t.Errorf("a 1:1 drag snap must pin vis to target and not animate (vis=%v anim=%v)", a.activeScreen().icScrollVis, a.frameAnimChrome)
	}
}

// TestTalkBudget pins the blip-cadence floor (playtest: the blip rate fell with
// the frame rate): while a message plays, the frame
// budget must never be slower than the typewriter's rune interval — one rune
// per frame keeps every blip boundary on its own frame — and never faster than
// the user's cap.
func TestTalkBudget(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	full := paceBudget(60)

	// No room: the flat staticTalkFPS cadence.
	if got, want := a.talkBudget(full), paceBudget(staticTalkFPS); got != want {
		t.Fatalf("no-room talk budget = %v, want %v", got, want)
	}

	// A faster typewriter tightens the budget to its rune interval.
	a.activeState().room = &courtroom.Courtroom{}
	a.activeState().room.Typewriter.Interval = 20 * time.Millisecond
	if got := a.talkBudget(full); got != 20*time.Millisecond {
		t.Fatalf("fast text talk budget = %v, want the 20ms rune interval", got)
	}

	// …but never past the frame cap.
	a.activeState().room.Typewriter.Interval = 5 * time.Millisecond
	if got := a.talkBudget(full); got != full {
		t.Fatalf("talk budget must floor at the cap budget: got %v, want %v", got, full)
	}

	// A slower typewriter than staticTalkFPS keeps the base cadence (the crawl
	// doesn't need MORE frames, but motion between runes still reads smoother).
	a.activeState().room.Typewriter.Interval = 200 * time.Millisecond
	if got, want := a.talkBudget(full), paceBudget(staticTalkFPS); got != want {
		t.Fatalf("slow text talk budget = %v, want the base %v", got, want)
	}
}

// TestPaceHelpers pins the tiny pace math: non-positive fps = uncapped for
// paceBudget and rateBudget's off/∞ trichotomy.
func TestPaceHelpers(t *testing.T) {
	if paceBudget(0) != 0 || paceBudget(-3) != 0 {
		t.Error("non-positive fps must mean uncapped (0)")
	}
	if paceBudget(50) != 20*time.Millisecond {
		t.Errorf("paceBudget(50) = %v, want 20ms", paceBudget(50))
	}

	// rateBudget: the landmine guard — a 0 budget must be distinguishable as
	// "uncapped" (∞) vs "off" (FPSOff), never conflated.
	if b, off := rateBudget(config.FPSUnlimited); b != 0 || off {
		t.Errorf("rateBudget(∞) = (%v,%v), want (0,false) uncapped", b, off)
	}
	if b, off := rateBudget(config.FPSOff); b != 0 || !off {
		t.Errorf("rateBudget(off) = (%v,%v), want (0,true) off", b, off)
	}
	if b, off := rateBudget(4); b != 250*time.Millisecond || off {
		t.Errorf("rateBudget(4) = (%v,%v), want (250ms,false)", b, off)
	}
}

// the pinned tab is a background tab that is on screen, so its room keeps running while the window is minimised.
func TestPinnedRoomAdvancesWhileMinimised(t *testing.T) {
	a, cleanup := stageTwoTabs(t)
	defer cleanup()
	a.activateTab(1)
	pinned := a.tabs[0]
	a.pinToSplit(pinned)
	deliverBehind(a, pinned, courtroom.Event{Kind: courtroom.EventMessage,
		Message: &protocol.ChatMessage{CharName: "Edgeworth", Emote: "normal",
			Message: "keep talking while minimised", EmoteMod: protocol.EmoteModIdle}})
	if a.splitRoom == nil {
		t.Fatal("setup: expected the pinned room")
	}
	before := a.splitRoom.Phase()
	for range 20 {
		a.Background(100 * time.Millisecond)
	}
	if after := a.splitRoom.Phase(); after == before {
		t.Errorf("pinned room did not advance while minimised: phase stayed %v", before)
	}
}

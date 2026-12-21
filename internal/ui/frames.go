package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/platform"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// What needs a frame. Each reason says in RequestFrames when it needs the next one; input and damage ask at once, where
// they happen. The debug panel names the lowest reason a frame was drawn for.
const (
	reasonInput        platform.FrameReason = iota // an event, and the frame after it that shows what it changed
	reasonNoLimit                                  // the frame limiter is off
	reasonScreen                                   // a screen that always draws
	reasonInputGrace                               // the hold after input
	reasonPointer                                  // the pointer moving
	reasonScreenEffect                             // a screen shake or flash
	reasonTool                                     // a replay, the scene maker or a GIF export
	reasonPerfHUD                                  // the F3 overlay
	reasonPinnedTab                                // a pinned tab drawing beside this one
	reasonWarning                                  // a warning showing
	reasonFonts                                    // fonts loading
	reasonAnimChrome                               // animated UI outside the stage
	reasonDamage                                   // a packet or the result of background work
	reasonUpload                                   // an uploaded picture
	reasonCaret                                    // the caret blinking
	reasonHover                                    // a tooltip or preview about to show
	reasonClock                                    // a timer's next second
	reasonServers                                  // the server list's countdown
	reasonLoading                                  // pictures still to ask for, or a content job
	reasonIdle                                     // the idle rate
	reasonMessage                                  // a message playing
	reasonStage                                    // the stage's animation
	reasonPick                                     // a closed-dropdown wheel pick about to settle
	reasonCount
)

// frameReasonLabels names each reason in the debug panel.
var frameReasonLabels = [reasonCount]string{
	reasonInput: "input", reasonNoLimit: "no limit", reasonScreen: "screen", reasonInputGrace: "input hold",
	reasonPointer: "pointer moving", reasonScreenEffect: "shake or flash", reasonTool: "replay or export",
	reasonPerfHUD: "F3 overlay", reasonPinnedTab: "pinned tab", reasonWarning: "warning",
	reasonFonts: "fonts", reasonAnimChrome: "animated UI", reasonDamage: "changes", reasonUpload: "pictures",
	reasonCaret: "caret", reasonHover: "tooltip", reasonClock: "timer", reasonServers: "server list",
	reasonLoading: "loading", reasonIdle: "idle rate", reasonMessage: "message", reasonStage: "stage",
	reasonPick: "dropdown pick",
}

var (
	// partialReasons change one region of the window alone.
	partialReasons = platform.FrameReasonsOf(reasonMessage, reasonStage)
	// wholeWindowReasons need a whole frame even before its time has come: any frame, a partial one too, counts as
	// theirs and moves their next one on.
	wholeWindowReasons = platform.FrameReasonsOf(reasonScreen, reasonWarning, reasonFonts, reasonAnimChrome, reasonUpload)
)

const (
	// inputGraceFrameDuration is one frame of the hold counted by InputGraceFrames, a fixed 60 fps so the count means the
	// same at any cap. Pointer motion uses motionInputGrace instead.
	inputGraceFrameDuration = time.Second / 60
	// motionInputGrace holds full rate after bare pointer motion: drags keep renewing it, and waving over dead space
	// stops costing frames soon after.
	motionInputGrace = 200 * time.Millisecond
	// staticTalkFPS paces a message over all-static art: runes reveal at about 40 ms or slower, so 30 fps samples them.
	staticTalkFPS = 30
	// maxHousekeepingGap is the longest the loop sleeps when nothing is due: Background must keep pumping (keepalive at
	// 45 s, queue drains).
	maxHousekeepingGap = 500 * time.Millisecond
	// timerTickSlack puts a clock's frame just past the second, so it shows the new one.
	timerTickSlack = 20 * time.Millisecond
	// assetDemandWakeInterval is how often a grid with blank cells draws again, so it keeps asking for their pictures.
	assetDemandWakeInterval = 250 * time.Millisecond
)

// NoteInput records input other than pointer motion: it starts the hold and earns a frame.
func (a *App) NoteInput() {
	a.lastInputAt = time.Now()
	a.Scheduler.Invalidate(reasonInput)
}

// NoteMotion records a pass whose only events were pointer motion.
func (a *App) NoteMotion() {
	a.Scheduler.Invalidate(reasonInput)
	if !a.d.Prefs.Load().MotionRedrawPerEvent {
		a.lastMotionAt = time.Now()
	}
}

// NoteInteraction earns one more frame after input was drawn, as a change made while drawing only shows on the next.
func (a *App) NoteInteraction() { a.Scheduler.Invalidate(reasonInput) }

var activeFrameReasons = platform.FrameReasonsOf(
	reasonInput, reasonNoLimit, reasonScreen, reasonInputGrace, reasonPointer, reasonScreenEffect,
	reasonTool, reasonPerfHUD, reasonPinnedTab, reasonAnimChrome, reasonDamage, reasonUpload,
	reasonMessage, reasonStage, reasonPick,
)

// HasActiveFrames reports whether pending frames are driven by input or animation rather than idle clocks.
func (a *App) HasActiveFrames() bool { return a.Scheduler.Pending()&activeFrameReasons != 0 }

// NoteAnimating marks that this draw rendered a self-driven UI animation, so frames continue at the active cap. Each
// animating frame arms the next. For a one-off change invalidate reasonDamage instead.
func (a *App) NoteAnimating() {
	if a.drawnPopup != nil { // only its window goes on
		a.drawnPopup.isAnimated = true
		return
	}
	a.frameAnimChrome = true
}

// RequestFrames tells the scheduler the frame cap and when each reason needs its next frame. The main loop calls it
// after every pass, so a reason that has ended drops its request. now is when the pass began, the time the stage and the
// caret were advanced to: from a later one their next change would pass unseen.
func (a *App) RequestFrames(now time.Time, windowFocused bool) {
	prefs := a.d.Prefs.Load()
	fullGap := paceBudget(prefs.FPSCap())
	a.limitFrames(prefs, fullGap, windowFocused)

	// steady is the next frame of what moves for as long as it is there: at the cap, and not without one, or an
	// animated theme would keep a client with no cap at full load.
	steady := a.lastFrameDrawn.Add(backstopBudget(fullGap))
	ask := func(reason platform.FrameReason, isNeeded bool, at time.Time) {
		if !isNeeded {
			at = time.Time{}
		}
		a.Scheduler.Request(reason, at)
	}
	ask(reasonNoLimit, prefs.DisableFrameLimiter, now)
	ask(reasonScreen, !a.screenSkippable(), steady)
	full := a.fullRateReason()
	for r := reasonInputGrace; r <= reasonPinnedTab; r++ {
		ask(r, r == full, now)
	}
	ask(reasonWarning, a.toast.Line(time.Now()) != "", steady)
	ask(reasonFonts, a.fontWorkPending(), steady)
	// Reported from the draw sites, not from state such as previewBase: a preview left behind by a screen switch has
	// nobody to close it, and its state would keep the client drawing forever.
	animAt, animNeeded := steady, a.drawnAnimChrome
	if a.Screen() == ScreenAbout {
		if due, ok := a.about.nextDue(now); ok {
			animAt, animNeeded = due, true
		}
	}
	ask(reasonAnimChrome, animNeeded, animAt)
	ask(reasonUpload, a.d.Store != nil && a.d.Store.Generation() != a.drawnGen, steady)
	a.requestUIClocks(ask, now)

	idleGap, isIdleOff, isIdleUnlimited := idleBudget(prefs, fullGap)
	ask(reasonIdle, !isIdleOff, a.lastFrameDrawn.Add(idleGap))

	messageGap := fullGap
	if !isIdleOff && !isIdleUnlimited {
		messageGap = min(a.talkBudget(fullGap), idleGap)
	}
	ask(reasonMessage, a.roomBusy(), a.lastFrameDrawn.Add(messageGap))
	a.requestStage(ask, now)

	a.nextFrameFor = a.Scheduler.Next()
}

// idleBudget is the time between frames of the idle setting, for the main window and every tool window alike. Unlimited
// idle runs at the backstop rate.
func idleBudget(prefs *config.Settings, fullGap time.Duration) (gap time.Duration, isOff, isUnlimited bool) {
	gap, isOff = rateBudget(prefs.IdleFPS())
	isUnlimited = !isOff && gap == 0
	if isUnlimited {
		gap = backstopBudget(fullGap)
	}
	return gap, isOff, isUnlimited
}

// requestStage asks for a frame at the stage's next change. A change that came in a pass without a frame stays due: the
// stage then names the one after it, or none after the last picture, and this one would never be drawn.
func (a *App) requestStage(ask func(platform.FrameReason, bool, time.Time), now time.Time) {
	isUnseen := a.stageChange.After(a.lastFrameDrawn) && !a.stageChange.After(now)
	if !isUnseen {
		a.stageChange = time.Time{}
		if a.d.Viewport != nil && a.activeState().room != nil {
			if due, isMoving := a.d.Viewport.NextAnimDue(a.renderScene()); isMoving {
				a.stageChange = now.Add(due)
			}
		}
	}
	if a.chatboxSkins != nil {
		if due, ok := a.chatboxSkins.nextDue(now); ok && (a.stageChange.IsZero() || due.Before(a.stageChange)) {
			a.stageChange = due
		}
	}
	at := a.stageChange
	// A transition changes with every frame, so only pictures wait.
	if soonest := a.lastFrameDrawn.Add(render.MinAnimFrameDelay); at.After(now) && at.Before(soonest) {
		at = soonest
	}
	ask(reasonStage, !a.stageChange.IsZero(), at)
}

// limitFrames applies the cap of the window's focus. A background cap of off draws nothing while tabbed out, except
// what an event asks for, and that still obeys the active cap.
func (a *App) limitFrames(prefs *config.Settings, fullGap time.Duration, windowFocused bool) {
	unfocusedGap, isUnfocusedOff := rateBudget(prefs.UnfocusedFPS())
	switch {
	case prefs.DisableFrameLimiter:
		a.Scheduler.SetLimit(0, false)
	case windowFocused || prefs.UnfocusedFullRate:
		a.Scheduler.SetLimit(fullGap, false)
	case isUnfocusedOff:
		a.Scheduler.SetLimit(fullGap, true)
	default:
		a.Scheduler.SetLimit(unfocusedGap, false)
	}
}

// requestUIClocks asks for the frames whose time is known: the caret, picks, tooltips, timers and countdowns.
func (a *App) requestUIClocks(ask func(platform.FrameReason, bool, time.Time), now time.Time) {
	caretAt, hasCaret, hoverAt, hasHover := time.Time{}, false, time.Time{}, false
	pickAt, hasPick := time.Time{}, false
	if a.ctx != nil {
		var due time.Duration
		if due, hasCaret = a.ctx.Focus.NextCaretFlip(); hasCaret {
			caretAt = now.Add(due)
		}
		if on, isFocused := a.ctx.Focus.CaretVisible(); isFocused && on != a.drawnCaretOn {
			caretAt, hasCaret = now, true
		}
		due, hasHover = a.ctx.Tips.NextHoverDue()
		hoverAt = now.Add(due)
		if due, hasPick = a.ctx.Dropdowns.NextPickDue(); hasPick {
			pickAt = now.Add(due)
		}
	}
	ask(reasonCaret, hasCaret, caretAt)
	ask(reasonHover, hasHover, hoverAt)
	ask(reasonPick, hasPick, pickAt)

	second, isTicking := time.Duration(0), false
	tick := func(left time.Duration) {
		if left <= 0 {
			return
		}
		if next := left%time.Second + timerTickSlack; !isTicking || next < second {
			second, isTicking = next, true
		}
	}
	if a.activeState().sess != nil {
		for i := range a.activeState().sess.Timers {
			if t := &a.activeState().sess.Timers[i]; t.Visible && t.Running {
				tick(t.Remaining(now))
			}
		}
	}
	if a.timerRunning() { // the local alarm goes off in Frame
		tick(a.timerRemaining())
	}
	ask(reasonClock, isTicking, now.Add(second))

	serversDue, isCounting := a.nextServerListDue(now)
	ask(reasonServers, isCounting, now.Add(serversDue))
	// A batch that all 404s uploads nothing, and a job on a dead host changes nothing, so neither would be drawn again.
	ask(reasonLoading, a.drawnDemandPending || a.contentJobRunning(), a.lastFrameDrawn.Add(assetDemandWakeInterval))
}

// MaxSleep is the longest the main loop may sleep when no frame is due sooner.
func (a *App) MaxSleep() time.Duration {
	longest := a.UntilPhaseEnd()
	if limit := a.toolWakeCap(); limit > 0 {
		longest = min(longest, limit)
	}
	return longest
}

// PartialRedraw returns the one region that can change when only the stage's animation or a playing message is due, so a
// renderer that keeps the window's pixels can redraw that region alone: the stage, the chatbox while a message plays,
// and the F8 panel while it is open, all where the last frame drew them.
func (a *App) PartialRedraw(sawEvent bool) (sdl.Rect, bool) {
	due := a.Scheduler.Due(time.Now())
	if sawEvent || !a.stageRectOK || due == 0 || (due|a.Scheduler.Pending()&wholeWindowReasons)&^partialReasons != 0 {
		return sdl.Rect{}, false
	}
	region := a.stageRect
	if a.roomBusy() {
		if !a.chatRectOK {
			return sdl.Rect{}, false
		}
		region = region.Union(&a.chatRect)
	}
	if a.floatOpen(floatID{layer: floatDebug}) {
		if !a.debugRectOK {
			return sdl.Rect{}, false
		}
		region = region.Union(&a.debugRect)
	}
	return region, true
}

// NoteRedraw records why the frame about to be drawn is drawn, and whether it redraws one region or the whole window.
func (a *App) NoteRedraw(partial, sawEvent bool) {
	reason := reasonInput
	if due := a.Scheduler.Due(time.Now()); !sawEvent && due != 0 {
		reason = due.First()
	}
	a.frameReasons[a.frameReasonIdx] = reason
	a.framePartial[a.frameReasonIdx] = partial
	a.frameReasonIdx = (a.frameReasonIdx + 1) % perfHUDFrames
	a.frameReasonsFilled = min(a.frameReasonsFilled+1, perfHUDFrames)
}

// paceBudget converts an fps knob to the time between frames (0 = uncapped); for the active cap, which is never off.
func paceBudget(fps int) time.Duration {
	if fps <= 0 {
		return 0
	}
	return time.Second / time.Duration(fps)
}

// rateBudget converts a rate knob to the time between frames: FPSUnlimited gives (0, false), FPSOff (0, true), N
// (1s/N, false). Callers must check off first, because a 0 budget otherwise means uncapped, the opposite of off.
func rateBudget(fps int) (budget time.Duration, off bool) {
	switch fps {
	case config.FPSOff:
		return 0, true
	case config.FPSUnlimited:
		return 0, false
	}
	return paceBudget(fps), false
}

// backstopBudget returns b when finite, else about 60 fps (FPSCapUnlimitedOff): a zero budget leaves only vsync, which
// does not block on some windowed present paths.
func backstopBudget(b time.Duration) time.Duration {
	if b > 0 {
		return b
	}
	return paceBudget(config.FPSCapUnlimitedOff)
}

// roomBusy reports a message mid-ceremony on the active room, or anything still queued.
func (a *App) roomBusy() bool {
	return a.activeState().room != nil && (a.activeState().room.Phase() != courtroom.PhaseIdle || a.activeState().room.QueueLen() > 0)
}

// talkBudget is the time between frames for a message over static art, revealing at most one rune per frame.
func (a *App) talkBudget(full time.Duration) time.Duration {
	talk := paceBudget(staticTalkFPS)
	if a.activeState().room != nil {
		if iv := a.activeState().room.Typewriter.Interval; iv > 0 && iv < talk {
			talk = iv
		}
	}
	return max(talk, full) // never above the cap
}

// screenSkippable reports whether the current screen may stand still; others always draw.
func (a *App) screenSkippable() bool {
	switch a.Screen() {
	case ScreenCourtroom, ScreenCharSelect:
		return a.activeState().sess != nil
	case ScreenLobby:
		return !a.lobbyFetching
	case ScreenSettings, ScreenAbout, ScreenChangelog, ScreenServerHelp, ScreenHelp, ScreenLogs:
		return true
	default:
		return false
	}
}

// fullRateReason is what holds the full frame rate: recent input, stage effects, or an open surface. It returns
// reasonInput when nothing does. Ambient motion counts only while a stage draws it (Viewport.AmbientAnimating), or
// every screen would hold full rate.
func (a *App) fullRateReason() platform.FrameReason {
	switch {
	case time.Since(a.lastInputAt) < time.Duration(a.d.Prefs.Load().InputGraceFrames())*inputGraceFrameDuration:
		return reasonInputGrace // configurable post-input hold (default 1 frame); 0 would be the input's own frame only
	case time.Since(a.lastMotionAt) < motionInputGrace:
		return reasonPointer // a moving pointer renders live; the short grace ends with it
	case a.activeState().room != nil && a.activeState().room.Scene.ShakeLeft > 0:
		return reasonScreenEffect // sub-second effect countdowns, self-terminating
	case a.replaying || a.makerOpen || a.gifExporting:
		return reasonTool
	case a.perfHUD:
		return reasonPerfHUD
	case a.splitActive():
		return reasonPinnedTab
	}
	return reasonInput
}

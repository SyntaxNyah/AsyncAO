package ui

import (
	"bytes"
	"fmt"
	"regexp"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/mainwait"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	mainWaitSettleFrames = 10
	mainWaitScrollFrames = 40
	mainWaitMessageFrame = 90
	mainWaitScrollSteps  = 3
	mainWaitAboutFrames  = 4000
	mainWaitAboutGap     = time.Millisecond
	mainWaitMinFields    = 3
	mainWaitBlockedFor   = 5 * time.Millisecond
)

// mainWaitFrameFunctions mark a stack as the frame path: the entry points of one frame and the scenario that drives it.
var mainWaitFrameFunctions = []string{"ui.(*App).Frame", "ui.(*App).HandleEvent", "ui.(*App).DrawToolWindows", "ui.runMainThreadScenario", "ui.driveBlockedFrame"}

// mainWaitAllowed are the frame-path functions whose blocking is meant, with the longest each may block.
var mainWaitAllowed = map[string]time.Duration{}

var (
	profileRecord = regexp.MustCompile(`^(\d+) (\d+) @`)
	profileRate   = regexp.MustCompile(`^cycles/second=(\d+)`)
)

// blockingEvent is one stack of the block or mutex profile: how many events and how long they took on average.
type blockingEvent struct {
	count   int64
	average time.Duration
	stack   []string
}

// readBlockProfile parses the runtime's text form of the named profile ("block" or "mutex").
func readBlockProfile(t *testing.T, name string) []blockingEvent {
	t.Helper()
	var buf bytes.Buffer
	if err := pprof.Lookup(name).WriteTo(&buf, 1); err != nil {
		t.Fatalf("%s profile: %v", name, err)
	}
	var events []blockingEvent
	var cyclesPerSecond float64
	for _, line := range strings.Split(buf.String(), "\n") {
		if m := profileRate.FindStringSubmatch(line); m != nil {
			rate, _ := strconv.ParseFloat(m[1], 64)
			cyclesPerSecond = rate
			continue
		}
		if m := profileRecord.FindStringSubmatch(line); m != nil {
			cycles, _ := strconv.ParseFloat(m[1], 64)
			count, _ := strconv.ParseInt(m[2], 10, 64)
			var average time.Duration
			if count > 0 && cyclesPerSecond > 0 {
				average = time.Duration(cycles / float64(count) / cyclesPerSecond * float64(time.Second))
			}
			events = append(events, blockingEvent{count: count, average: average})
			continue
		}
		if strings.HasPrefix(line, "#") && len(events) > 0 {
			fields := strings.Split(line, "\t")
			if len(fields) >= mainWaitMinFields {
				last := &events[len(events)-1]
				last.stack = append(last.stack, fields[2])
			}
		}
	}
	return events
}

// frameBlocks are the events of the profile whose stack passes through the frame path, past the threshold and not
// allowed.
func frameBlocks(events []blockingEvent) []string {
	var found []string
	for _, e := range events {
		if e.average <= mainwait.Threshold || !onFramePath(e.stack) {
			continue
		}
		if allowedBlock(e) {
			continue
		}
		found = append(found, fmt.Sprintf("%d x %v average:\n\t%s", e.count, e.average, strings.Join(e.stack, "\n\t")))
	}
	return found
}

func onFramePath(stack []string) bool {
	for _, fn := range stack {
		for _, marker := range mainWaitFrameFunctions {
			if strings.Contains(fn, marker) {
				return true
			}
		}
	}
	return false
}

func allowedBlock(e blockingEvent) bool {
	for _, fn := range e.stack {
		for name, bound := range mainWaitAllowed {
			if strings.Contains(fn, name) && e.average <= bound+mainwait.Threshold {
				return true
			}
		}
	}
	return false
}

// runMainThreadScenario drives real frames through a courtroom message, scrolling, a theme reload on the theme worker
// and the About screen built by real markup services.
func runMainThreadScenario(t *testing.T, a *App) {
	t.Helper()
	driveFrames(a, mainWaitSettleFrames)
	room := newRoomForTest(t)
	a.activeState().room = room
	room.HandleEvent(courtroom.Event{Kind: courtroom.EventMessage, Message: &protocol.ChatMessage{
		CharName: "Phoenix", Emote: "normal", Side: "def", Message: "Hold it, the witness is lying!",
		Pair: protocol.PairInfo{CharID: protocol.UnpairedCharID},
	}})
	driveFrames(a, mainWaitMessageFrame)
	scrollFrames(a)

	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("load default theme: %v", err)
	}
	images := uikit.NewTextureImages(a.d.Store, nil)
	services, _ := newMarkupTestServices(t, a.ctx, pkg, "", a.d.Store, images)
	a.d.Markup = services
	a.d.ThemeImages = images
	driveUntilThemeApplied(t, a)
	driveUntilThemeApplied(t, a)

	a.navigation.Go(ScreenAbout)
	a.about.init(a, func(string) error { return nil })
	for i := 0; a.about.screen == nil; i++ {
		if i >= mainWaitAboutFrames {
			t.Fatal("About template did not arrive from the markup worker")
		}
		driveFrame(a)
		time.Sleep(mainWaitAboutGap)
	}
	scrollFrames(a)
}

func scrollFrames(a *App) {
	for range mainWaitScrollFrames {
		a.ctx.Frame.Begin(frameHarnessDt)
		wheelBy(a.ctx, -mainWaitScrollSteps)
		a.Frame(frameHarnessDt, frameHarnessW, frameHarnessH)
	}
}

// TestTheMainThreadNeverBlocks runs the scenario on one locked thread with the block and mutex profiles recording every
// event, and fails on any event past the threshold whose stack is on the frame path.
func TestTheMainThreadNeverBlocks(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a, cleanup := stageFrameDrivenApp(t)
	defer cleanup()
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	defer runtime.SetBlockProfileRate(0)
	defer runtime.SetMutexProfileFraction(0)

	runMainThreadScenario(t, a)

	for _, name := range []string{"block", "mutex"} {
		for _, stack := range frameBlocks(readBlockProfile(t, name)) {
			t.Errorf("%s profile: the frame path blocked: %s", name, stack)
		}
	}
	if count, worst := a.ctx.Waits.Totals(); count != 0 {
		t.Fatalf("%d metered waits overran their bound; the worst was %q at %v", count, worst.Site, worst.Waited)
	}
}

// driveBlockedFrame stands in for a frame that waits on another goroutine.
func driveBlockedFrame() {
	done := make(chan struct{})
	go func() {
		time.Sleep(mainWaitBlockedFor)
		close(done)
	}()
	<-done
}

// TestTheBlockProfileSeesAWaitOnTheFramePath proves the detector reports a frame-path wait, naming its stack.
func TestTheBlockProfileSeesAWaitOnTheFramePath(t *testing.T) {
	runtime.SetBlockProfileRate(1)
	defer runtime.SetBlockProfileRate(0)
	driveBlockedFrame()
	found := frameBlocks(readBlockProfile(t, "block"))
	if len(found) == 0 || !strings.Contains(strings.Join(found, "\n"), "driveBlockedFrame") {
		t.Fatalf("the wait on the frame path was not reported: %v", found)
	}
}

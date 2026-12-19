package uikit

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	dropdownWheelTestX            = int32(20)
	dropdownWheelTestY            = int32(20)
	dropdownWheelTestW            = int32(140)
	dropdownWheelTestH            = int32(24)
	dropdownWheelTestRowH         = int32(24)
	dropdownWheelTestThumbW       = int32(12)
	dropdownWheelTestOtherX       = int32(200)
	dropdownWheelTestStep         = 100 * time.Millisecond
	dropdownWheelTestNotches      = 3
	dropdownWheelTestSecondOption = 1
	dropdownWheelTestDown         = int32(-1)
	dropdownWheelTestUp           = int32(1)
)

type dropdownWheelFixture struct {
	ctx     *Ctx
	id      WidgetID
	rect    sdl.Rect
	options []string
	shown   int
}

func newDropdownWheelFixture(ctx *Ctx, id WidgetID, x int32, options []string) *dropdownWheelFixture {
	return &dropdownWheelFixture{
		ctx: ctx, id: id, options: options,
		rect: sdl.Rect{X: x, Y: dropdownWheelTestY, W: dropdownWheelTestW, H: dropdownWheelTestH},
	}
}

func (f *dropdownWheelFixture) draw(cur int) (int, bool) {
	f.shown = -1
	return f.ctx.Dropdowns.ShowThumbs(f.id, f.rect, f.options, cur, dropdownWheelTestRowH, dropdownWheelTestThumbW,
		func(idx int, _ sdl.Rect) { f.shown = idx })
}

func dropdownWheelTestFrame(ctx *Ctx, dt time.Duration, events ...sdl.Event) {
	ctx.Frame.Begin(dt)
	ctx.Frame.BeginDraw()
	for _, ev := range events {
		ctx.Input.HandleEvent(ev)
	}
}

func dropdownWheelTestMotion(f *dropdownWheelFixture) sdl.Event {
	return &sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: f.rect.X + f.rect.W/2, Y: f.rect.Y + f.rect.H/2}
}

func dropdownWheelTestWheel(ticks int32) sdl.Event {
	return &sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: ticks}
}

func dropdownWheelTestClick(f *dropdownWheelFixture) []sdl.Event {
	x, y := f.rect.X+f.rect.W/2, f.rect.Y+f.rect.H/2
	return []sdl.Event{
		dropdownWheelTestMotion(f),
		&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y},
		&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y},
	}
}

func TestDropdownWheelDrawsBeforeReporting(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-draw"), dropdownWheelTestX, []string{"zero", "one", "two"})
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestDown))
	next, changed := fixture.draw(0)
	want := dropdownWheelTestSecondOption
	if next != 0 || changed {
		t.Fatalf("first wheel returned (%d, %v), want (0, false)", next, changed)
	}
	if fixture.shown != want {
		t.Fatalf("first wheel drew option %d, want %d", fixture.shown, want)
	}
	if due, ok := ctx.Dropdowns.NextPickDue(); !ok || due != dropdownWheelSettle {
		t.Fatalf("NextPickDue = (%v, %v), want (%v, true)", due, ok, dropdownWheelSettle)
	}

	dropdownWheelTestFrame(ctx, dropdownWheelSettle)
	next, changed = fixture.draw(0)
	if next != want || !changed {
		t.Fatalf("settled wheel returned (%d, %v), want (%d, true)", next, changed, want)
	}
	if fixture.shown != want {
		t.Fatalf("settled wheel drew option %d, want %d", fixture.shown, want)
	}
	dropdownWheelTestFrame(ctx, 0)
	next, changed = fixture.draw(next)
	if next != want || changed {
		t.Fatalf("next frame returned (%d, %v), want (%d, false)", next, changed, want)
	}
	if _, ok := ctx.Dropdowns.NextPickDue(); ok {
		t.Fatal("a reported pick remains pending")
	}
}

func TestDropdownWheelUpSelectsPrevious(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-up"), dropdownWheelTestX, []string{"zero", "one", "two"})
	const cur = dropdownWheelTestSecondOption
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestUp))
	next, changed := fixture.draw(cur)
	want := cur - 1
	if next != cur || changed || fixture.shown != want {
		t.Fatalf("wheel up returned (%d, %v), drew %d; want (%d, false), drew %d", next, changed, fixture.shown, cur, want)
	}
	dropdownWheelTestFrame(ctx, dropdownWheelSettle)
	next, changed = fixture.draw(cur)
	if next != want || !changed {
		t.Fatalf("settled wheel up returned (%d, %v), want (%d, true)", next, changed, want)
	}
}

func TestDropdownWheelBatchesNotches(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-batch"), dropdownWheelTestX, []string{"zero", "one", "two", "three"})
	for i := 0; i < dropdownWheelTestNotches; i++ {
		dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestDown))
		next, changed := fixture.draw(0)
		want := i + 1
		if next != 0 || changed || fixture.shown != want {
			t.Fatalf("notch %d returned (%d, %v), drew %d; want (0, false), drew %d", i, next, changed, fixture.shown, want)
		}
	}
	dropdownWheelTestFrame(ctx, dropdownWheelSettle)
	next, changed := fixture.draw(0)
	if next != dropdownWheelTestNotches || !changed {
		t.Fatalf("batched wheel returned (%d, %v), want (%d, true)", next, changed, dropdownWheelTestNotches)
	}
	dropdownWheelTestFrame(ctx, 0)
	next, changed = fixture.draw(next)
	if next != dropdownWheelTestNotches || changed {
		t.Fatalf("batched pick reported twice: (%d, %v)", next, changed)
	}
}

func TestDropdownWheelClampsAtEnds(t *testing.T) {
	options := []string{"zero", "one", "two"}
	tests := []struct {
		name  string
		cur   int
		ticks int32
		want  int
	}{
		{name: "first", cur: 0, ticks: dropdownWheelTestUp, want: 0},
		{name: "last", cur: len(options) - 1, ticks: dropdownWheelTestDown, want: len(options) - 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := drawnCtx(t)
			fixture := newDropdownWheelFixture(ctx, ID("wheel-clamp-"+test.name), dropdownWheelTestX, options)
			dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(test.ticks))
			next, changed := fixture.draw(test.cur)
			if next != test.want || changed || fixture.shown != test.want {
				t.Fatalf("clamped wheel returned (%d, %v), drew %d; want (%d, false), drew %d", next, changed, fixture.shown, test.want, test.want)
			}
			dropdownWheelTestFrame(ctx, dropdownWheelSettle)
			next, changed = fixture.draw(test.cur)
			if next != test.want || changed {
				t.Fatalf("settled clamp returned (%d, %v), want (%d, false)", next, changed, test.want)
			}
		})
	}
}

func TestDropdownWheelOnAnotherDropdownFlushesFirst(t *testing.T) {
	ctx := drawnCtx(t)
	options := []string{"zero", "one", "two"}
	first := newDropdownWheelFixture(ctx, ID("wheel-first"), dropdownWheelTestX, options)
	second := newDropdownWheelFixture(ctx, ID("wheel-second"), dropdownWheelTestOtherX, options)
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(first), dropdownWheelTestWheel(dropdownWheelTestDown))
	next, changed := first.draw(0)
	if next != 0 || changed {
		t.Fatalf("first dropdown returned (%d, %v) before the flush", next, changed)
	}

	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(second), dropdownWheelTestWheel(dropdownWheelTestDown))
	next, changed = second.draw(0)
	if next != 0 || changed {
		t.Fatalf("second dropdown returned (%d, %v) on its first notch", next, changed)
	}
	dropdownWheelTestFrame(ctx, 0)
	next, changed = first.draw(0)
	want := dropdownWheelTestSecondOption
	if next != want || !changed {
		t.Fatalf("flushed first dropdown returned (%d, %v), want (%d, true)", next, changed, want)
	}
	next, changed = second.draw(0)
	if next != 0 || changed {
		t.Fatalf("second dropdown lost its pending pick: (%d, %v)", next, changed)
	}
	dropdownWheelTestFrame(ctx, dropdownWheelSettle)
	next, changed = second.draw(0)
	if next != want || !changed {
		t.Fatalf("second dropdown settled at (%d, %v), want (%d, true)", next, changed, want)
	}
}

func TestDropdownClickFlushesPendingPick(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-click"), dropdownWheelTestX, []string{"zero", "one", "two"})
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestDown))
	next, changed := fixture.draw(0)
	if next != 0 || changed {
		t.Fatalf("wheel before click returned (%d, %v)", next, changed)
	}

	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestClick(fixture)...)
	next, changed = fixture.draw(0)
	if next != 0 || changed {
		t.Fatalf("opening click returned (%d, %v), want (0, false)", next, changed)
	}
	if ctx.Dropdowns.Open() != fixture.id {
		t.Fatal("the opening click did not open the dropdown")
	}
	dropdownWheelTestFrame(ctx, 0)
	next, changed = fixture.draw(0)
	want := dropdownWheelTestSecondOption
	if next != want || !changed {
		t.Fatalf("click-flushed pick returned (%d, %v), want (%d, true)", next, changed, want)
	}
}

func TestNextPickDueTracksDropdownWheelSettle(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-due"), dropdownWheelTestX, []string{"zero", "one", "two"})
	if _, ok := ctx.Dropdowns.NextPickDue(); ok {
		t.Fatal("NextPickDue reports a pick before any wheel input")
	}
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestDown))
	_, _ = fixture.draw(0)
	if due, ok := ctx.Dropdowns.NextPickDue(); !ok || due != dropdownWheelSettle {
		t.Fatalf("initial NextPickDue = (%v, %v), want (%v, true)", due, ok, dropdownWheelSettle)
	}
	dropdownWheelTestFrame(ctx, dropdownWheelTestStep)
	_, _ = fixture.draw(0)
	if due, ok := ctx.Dropdowns.NextPickDue(); !ok || due != dropdownWheelSettle-dropdownWheelTestStep {
		t.Fatalf("remaining NextPickDue = (%v, %v), want (%v, true)", due, ok, dropdownWheelSettle-dropdownWheelTestStep)
	}
	dropdownWheelTestFrame(ctx, dropdownWheelSettle-dropdownWheelTestStep)
	next, changed := fixture.draw(0)
	if next != dropdownWheelTestSecondOption || !changed {
		t.Fatalf("due pick returned (%d, %v), want (%d, true)", next, changed, dropdownWheelTestSecondOption)
	}
	if _, ok := ctx.Dropdowns.NextPickDue(); ok {
		t.Fatal("NextPickDue remains true after the owner consumes the pick")
	}
}

// TestDropdownWheelPickDropsWhenItsDropdownIsGone: leaving the screen mid-scroll must not apply the pick later, nor
// keep the loop drawing.
func TestDropdownWheelPickDropsWhenItsDropdownIsGone(t *testing.T) {
	ctx := drawnCtx(t)
	fixture := newDropdownWheelFixture(ctx, ID("wheel-gone"), dropdownWheelTestX, []string{"zero", "one", "two"})
	dropdownWheelTestFrame(ctx, 0, dropdownWheelTestMotion(fixture), dropdownWheelTestWheel(dropdownWheelTestDown))
	fixture.draw(0)
	dropdownWheelTestFrame(ctx, dropdownWheelSettle) // a pass without the dropdown
	dropdownWheelTestFrame(ctx, 0)
	if _, due := ctx.Dropdowns.NextPickDue(); due {
		t.Fatal("a pick whose dropdown is no longer drawn still asks for frames")
	}
	if next, changed := fixture.draw(0); next != 0 || changed {
		t.Fatalf("returning to the dropdown applied the old pick: (%d, %v)", next, changed)
	}
}

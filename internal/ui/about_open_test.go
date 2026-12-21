package ui

import (
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
)

func TestAboutOpenTimeoutUsesPresentedClock(t *testing.T) {
	presented := time.Now().Add(-time.Hour)
	a := newTestApp(t, bareTestApp, &App{})
	a.d.AnimationNow = func() render.PresentedTime { return render.PresentedTime(presented) }
	a.openAbout()
	if a.aboutOpenTimedOut() {
		t.Fatal("About timed out right after opening")
	}
	presented = presented.Add(aboutOpenWait)
	if !a.aboutOpenTimedOut() {
		t.Error("About did not time out after the presented clock advanced by aboutOpenWait")
	}
}

func TestThemeElapsedUsesPresentedClock(t *testing.T) {
	const elapsed = 3 * time.Second
	presented := time.Now().Add(-time.Hour)
	a := newTestApp(t, bareTestApp, &App{})
	a.d.AnimationNow = func() render.PresentedTime { return render.PresentedTime(presented) }
	a.themeAt = a.animationNow()
	presented = presented.Add(elapsed)
	if got := a.themeElapsed(); got != elapsed {
		t.Errorf("themeElapsed = %v, want %v on the presented clock", got, elapsed)
	}
}

func TestEffectDocumentTakesPresentedTime(t *testing.T) {
	const step = time.Second
	source := &effectImageSource{}
	start := render.PresentedTime(time.Unix(1, 0))
	source.update(start)
	source.update(render.PresentedTime(start.Time().Add(step)))
	if source.now.Sub(start) != step {
		t.Errorf("image clock advanced %v, want %v", source.now.Sub(start), step)
	}
}

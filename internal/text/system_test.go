package text

import (
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/goregular"

	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
)

const (
	testSize       = 18
	testLeading    = 5
	testCallers    = 16
	testRounds     = 20
	shutdownCycles = 6
	waitLimit      = 5 * time.Second
	waitStep       = time.Millisecond
)

// fontBytes returns a distinct slice whose first byte is the fake face's leading.
func fontBytes(leading int) []byte {
	data := make([]byte, 2)
	data[0] = byte(leading)
	return data
}

// becomeMainThread makes the test goroutine the System's main thread until the test ends; call it before newSystem.
func becomeMainThread(tb testing.TB) {
	tb.Helper()
	runtime.LockOSThread()
	tb.Cleanup(runtime.UnlockOSThread)
}

func newFake(t *testing.T) (*System, *fakeBinding) {
	t.Helper()
	b := &fakeBinding{}
	becomeMainThread(t)
	s, err := newSystem(threadChecked{b})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s, b
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(waitStep)
	}
}

func TestMeasureUsesOpeningThread(t *testing.T) {
	b := &fakeBinding{}
	becomeMainThread(t)
	s, err := newSystem(threadChecked{b})
	if err != nil {
		t.Fatal(err)
	}
	ref := s.AddFont(fontBytes(testLeading))
	var wg sync.WaitGroup
	for range testCallers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for round := range testRounds {
				// Unlocked goroutines move between OS threads; the face must stay on its own.
				style := Style{Font: ref, Size: testSize + round}
				if m := s.Measure("", style); m.LineSpacing != float32(style.Size+testLeading) {
					t.Errorf("LineSpacing = %v, want %d", m.LineSpacing, style.Size+testLeading)
				}
				if m := s.Measure("ab", style); m.Width != float32(2*style.Size) {
					t.Errorf("Width = %v, want %d", m.Width, 2*style.Size)
				}
				runtime.Gosched()
			}
		}()
	}
	wg.Wait()
	closed := make(chan struct{})
	go func() { // Close from a thread that opened nothing.
		s.Close()
		close(closed)
	}()
	<-closed
	if _, open, _ := b.counts(); open != 0 {
		t.Fatalf("%d faces still open after Close", open)
	}
}

func TestThreadCheckRejectsOtherThreads(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	f, err := threadChecked{&fakeBinding{}}.open(faceSpec{data: fontBytes(0), size: testSize})
	if err != nil {
		t.Fatal(err)
	}
	panicked := make(chan any, 1)
	go func() {
		runtime.LockOSThread()
		defer func() { panicked <- recover() }()
		f.height()
	}()
	got := <-panicked
	if got == nil || !strings.Contains(got.(string), "height") {
		t.Fatalf("a call from another thread did not panic with the call name: %v", got)
	}
	f.close()
}

func TestFontDataGenerationInvalidatesMeasure(t *testing.T) {
	s, b := newFake(t)
	first := s.AddFont(fontBytes(testLeading))
	old := Style{Font: first, Size: testSize}
	if s.Measure("", old).LineSpacing == 0 {
		t.Fatal("a registered font did not measure")
	}
	s.ReleaseFont(first)
	if m := s.Measure("", old); m != (Metrics{}) {
		t.Fatalf("a released font still answered: %+v", m)
	}
	second := s.AddFont(fontBytes(testLeading + 1))
	if second == first {
		t.Fatal("a reused slot kept the old reference")
	}
	if m := s.Measure("", old); m != (Metrics{}) {
		t.Fatalf("an old generation answered for the new font: %+v", m)
	}
	if got := s.Measure("", Style{Font: second, Size: testSize}).LineSpacing; got != float32(testSize+testLeading+1) {
		t.Fatalf("new font LineSpacing = %v", got)
	}
	waitFor(t, "the released font's face to close", func() bool { _, open, _ := b.counts(); return open == 1 })
}

func TestFontBytesOutliveOpenFaces(t *testing.T) {
	s, b := newFake(t)
	b.closeGate = make(chan struct{})
	data := fontBytes(0)
	ref := s.AddFont(data)
	offMain := make(chan struct{})
	go func() {
		defer close(offMain)
		s.Measure("", Style{Font: ref, Size: testSize})
	}()
	<-offMain
	s.ReleaseFont(ref)
	if s.FontData(ref) != nil {
		t.Fatal("a released reference still hands out bytes")
	}
	waitFor(t, "the worker to reach the face's close", func() bool { return s.fonts.openFaces() == 1 })
	if s.fonts.bytes != len(data) {
		t.Fatalf("bytes freed while a face still reads them: %d held", s.fonts.bytes)
	}
	close(b.closeGate)
	waitFor(t, "the bytes to be freed", func() bool { return s.fonts.openFaces() == 0 })
	s.fonts.mu.Lock()
	held := s.fonts.bytes
	s.fonts.mu.Unlock()
	if held != 0 {
		t.Fatalf("bytes held after the last face closed: %d", held)
	}
}

func TestSameBytesShareOneFont(t *testing.T) {
	s, _ := newFake(t)
	data := fontBytes(0)
	a, b := s.AddFont(data), s.AddFont(data)
	if a != b {
		t.Fatal("the same bytes got two references")
	}
	s.ReleaseFont(a)
	if s.FontData(b) == nil {
		t.Fatal("the first release dropped a font with another owner")
	}
	s.ReleaseFont(b)
	if s.FontData(b) != nil {
		t.Fatal("the last release kept the font")
	}
}

func TestFontFileCap(t *testing.T) {
	s, _ := newFake(t)
	for range maxFontFiles {
		if s.AddFont(fontBytes(0)) == (FontRef{}) {
			t.Fatal("a font under the cap was refused")
		}
	}
	if s.AddFont(fontBytes(0)) != (FontRef{}) {
		t.Fatal("a font past the file cap was accepted")
	}
}

func TestFontByteCap(t *testing.T) {
	s, _ := newFake(t)
	s.fonts.maxBytes = 2 * len(fontBytes(0))
	if s.AddFont(fontBytes(0)) == (FontRef{}) {
		t.Fatal("a font under the byte cap was refused")
	}
	if s.AddFont(fontBytes(0)) == (FontRef{}) {
		t.Fatal("a font up to the byte cap was refused")
	}
	if s.AddFont(fontBytes(0)) != (FontRef{}) {
		t.Fatal("a font past the byte cap was accepted")
	}
}

func TestFacesPerThreadCap(t *testing.T) {
	s, b := newFake(t)
	ref := s.AddFont(fontBytes(0))
	for size := 1; size <= facesPerThread+testCallers; size++ {
		if got := s.Measure("", Style{Font: ref, Size: size}).Height; got != float32(size) {
			t.Fatalf("size %d measured %v", size, got)
		}
	}
	if _, _, most := b.counts(); most > facesPerThread {
		t.Fatalf("%d faces open at once, cap %d", most, facesPerThread)
	}
}

func TestMetricsCacheStaysUnderItsCap(t *testing.T) {
	s, b := newFake(t)
	ref := s.AddFont(fontBytes(0))
	for size := 1; size <= metricsCacheCap+testCallers; size++ {
		s.Measure("", Style{Font: ref, Size: size})
	}
	s.cacheMu.RLock()
	n := len(s.metrics)
	s.cacheMu.RUnlock()
	if n > metricsCacheCap {
		t.Fatalf("%d cached styles, cap %d", n, metricsCacheCap)
	}
	before, _, _ := b.counts()
	style := Style{Font: ref, Size: metricsCacheCap + testCallers}
	s.Measure("", style)
	if after, _, _ := b.counts(); after != before {
		t.Fatal("a cached style opened another face")
	}
}

func TestRequestQueueBoundsWork(t *testing.T) {
	s, b := newFake(t)
	b.sizeGate = make(chan struct{})
	ref := s.AddFont(fontBytes(0))
	const callers = requestQueueCap + testCallers
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := s.Measure("ab", Style{Font: ref, Size: testSize}).Width; got != float32(2*testSize) {
				t.Errorf("Width = %v", got)
			}
		}()
	}
	waitFor(t, "the queue to fill", func() bool { return len(s.measure.queue) == requestQueueCap })
	close(b.sizeGate)
	wg.Wait()
	if b.mostSize != 1 {
		t.Fatalf("%d measurements ran at once on one worker", b.mostSize)
	}
}

func TestMeasureAfterCloseAnswersNothing(t *testing.T) {
	s, _ := newFake(t)
	ref := s.AddFont(fontBytes(0))
	s.Close()
	s.Close()
	if m := s.Measure("ab", Style{Font: ref, Size: testSize}); m != (Metrics{}) {
		t.Fatalf("a closed system measured %+v", m)
	}
	var none *System
	if none.Measure("", Style{}) != (Metrics{}) || none.AddFont(fontBytes(0)) != (FontRef{}) {
		t.Fatal("a nil system must answer nothing")
	}
	none.Close()
}

func TestUnopenableFontMeasuresNothing(t *testing.T) {
	s, b := newFake(t)
	b.failOpen = true
	ref := s.AddFont(fontBytes(0))
	if m := s.Measure("", Style{Font: ref, Size: testSize}); m != (Metrics{}) {
		t.Fatalf("a font that will not open measured %+v", m)
	}
	if s.Measure("", Style{Font: ref}) != (Metrics{}) {
		t.Fatal("a zero size measured")
	}
	if got := s.fonts.openFaces(); got != 0 {
		t.Fatalf("%d faces counted for a font that did not open", got)
	}
}

func TestMeasureLineMetricsDoNotAllocate(t *testing.T) {
	s, _ := newFake(t)
	style := Style{Font: s.AddFont(fontBytes(0)), Size: testSize}
	s.Measure("", style)
	if n := testing.AllocsPerRun(100, func() { s.Measure("", style) }); n != 0 {
		t.Fatalf("a cached Measure allocated %v times", n)
	}
}

func TestTextSystemShutdown(t *testing.T) {
	for range shutdownCycles {
		becomeMainThread(t)
		s, err := newSystem(threadChecked{ttfBinding{}})
		if err != nil {
			t.Skipf("SDL_ttf unavailable: %v", err)
		}
		ref := s.AddFont(goregular.TTF)
		for size := testSize; size < testSize+testRounds; size++ {
			if s.Measure("shutdown", Style{Font: ref, Size: size}).Width <= 0 {
				t.Fatal("a real face measured nothing")
			}
		}
		s.Close()
		if open := ttf.OpenFonts(); open != 0 {
			t.Fatalf("%d faces still open after Close", open)
		}
	}
}

func TestMainThreadClosesReleasedFacesOnItsNextCall(t *testing.T) {
	s, b := newFake(t)
	ref := s.AddFont(fontBytes(0))
	s.Measure("", Style{Font: ref, Size: testSize})
	s.ReleaseFont(ref)
	other := s.AddFont(fontBytes(testLeading))
	s.Measure("", Style{Font: other, Size: testSize})
	if _, open, _ := b.counts(); open != 1 {
		t.Fatalf("%d faces open after the main thread's next call, want 1", open)
	}
}

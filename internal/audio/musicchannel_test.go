package audio

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	songSec  = 1.0
	songStep = 0.1
	testTail = 4096
)

// ramp is a song whose level tells the second it is at.
func ramp(sec float64) []byte {
	pcm := make([]float32, int(sec*testRate))
	for i := range pcm {
		pcm[i] = float32(secondLevel(float64(i) / testRate))
	}
	return wav(pcm)
}

const levelPerSecond = 0.1

func secondLevel(sec float64) float64 { return testLevel/2 + sec*levelPerSecond }

func levelSecond(v float32) float64 { return (float64(v) - testLevel/2) / levelPerSecond }

// download is a file still arriving: reads past what is there wait for the rest, or for Close. The tags at its
// end can be read, as a real download fetches a part asked for out of turn.
type download struct {
	media.Stream
	there  atomic.Int64
	rest   chan struct{}
	closed chan struct{}
	once   sync.Once
}

func newDownload(data []byte, there int) *download {
	d := &download{Stream: media.BytesStream(data), rest: make(chan struct{}), closed: make(chan struct{})}
	d.there.Store(int64(there))
	return d
}

func (d *download) ReadAt(p []byte, off int64) (int, error) {
	if off < d.Size()-testTail && off+int64(len(p)) > d.there.Load() {
		select {
		case <-d.rest:
		case <-d.closed:
			return 0, media.ErrStreamClosed
		}
	}
	return d.Stream.ReadAt(p, off)
}

func (d *download) finish() { close(d.rest) }

func (d *download) Close() error {
	d.once.Do(func() { close(d.closed) })
	return nil
}

func (d *download) isClosed() bool {
	select {
	case <-d.closed:
		return true
	default:
		return false
	}
}

func musicChannel(t *testing.T, m *mix.Mixer) *MusicChannel {
	t.Helper()
	c := NewMusicChannel(m, func() {})
	t.Cleanup(c.Close)
	return c
}

func song(name string, sec float64) Song {
	return Song{Name: name, Source: media.BytesStream(ramp(sec))}
}

// waitFor waits for the goroutines, without mixing.
func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(testWait); !done(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}
	}
}

func waitStarted(t *testing.T, c *MusicChannel, name string) {
	t.Helper()
	waitFor(t, name+" starts", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.current != nil && c.current.Name == name && c.current.hasStarted()
	})
}

// listen mixes sec seconds, leaving the goroutines time to keep up.
func listen(t *testing.T, m *mix.Mixer, sec float64) (out []float32) {
	t.Helper()
	for at := 0.0; at < sec-songStep/2; at += songStep {
		out = append(out, mixed(t, m, time.Duration(songStep*float64(time.Second)))...)
		time.Sleep(2 * time.Millisecond)
	}
	return out
}

func TestASongPlaysToItsEnd(t *testing.T) {
	m := testMixer(t)
	var changes atomic.Int32
	c := NewMusicChannel(m, func() { changes.Add(1) })
	t.Cleanup(c.Close)
	src := newDownload(ramp(songSec), math.MaxInt64)
	c.Play(Song{Name: "a", Source: src})
	if c.Current() != "a" {
		t.Fatalf("current %q right after Play", c.Current())
	}
	waitStarted(t, c, "a")
	out := listen(t, m, songSec/2)
	if got := levelSecond(out[len(out)-1]); math.Abs(got-songSec/2) > testSlack {
		t.Fatalf("the output is at %.3fs", got)
	}
	if pos, length := c.Position(); math.Abs(pos-songSec/2) > testSlack || math.Abs(length-songSec) > testSlack {
		t.Fatalf("position %.3f of %.3f", pos, length)
	}
	listen(t, m, songSec/2+songStep)
	waitFor(t, "it ends", func() bool { return c.Current() == "" })
	waitFor(t, "its file closes", src.isClosed)
	waitFor(t, "both changes are told", func() bool { return changes.Load() == 2 })
}

func TestALoopHasNoGapAndKeepsItsPoints(t *testing.T) {
	const loopStart, loopEnd, passes = 0.3, 0.8, 4
	m := testMixer(t)
	c := musicChannel(t, m)
	s := song("a", songSec)
	s.Loop, s.LoopStart, s.LoopEnd = true, loopStart, loopEnd
	c.Play(s)
	waitStarted(t, c, "a")
	out := listen(t, m, loopEnd+passes*(loopEnd-loopStart))
	for i, v := range out {
		at := float64(i) / testRate
		if at >= loopEnd {
			at = loopStart + math.Mod(at-loopEnd, loopEnd-loopStart)
		}
		isSeam := math.Abs(at-loopStart) < testSlack || math.Abs(at-loopEnd) < testSlack // a frame may fall either side
		if got := levelSecond(v); math.Abs(got-at) > testSlack && !isSeam {
			t.Fatalf("frame %d is second %.3f of the song, want %.3f", i, got, at)
		}
	}
	if pos, _ := c.Position(); pos < loopStart-testSlack || pos > loopEnd {
		t.Fatalf("position %.3f is outside the loop", pos)
	}
}

func TestLoopPointsApplyToThePlayingSong(t *testing.T) {
	const sec, loopEnd = 6.0, 4.0
	m := testMixer(t)
	c := musicChannel(t, m)
	s := song("a", sec)
	s.Loop = true
	c.Play(s)
	waitStarted(t, c, "a")
	c.SetLoop("b", 0, 1)
	c.SetLoop("a", 0, loopEnd)
	out := listen(t, m, loopEnd+songSec)
	if got := levelSecond(out[len(out)-1]); math.Abs(got-songSec) > testSlack {
		t.Fatalf("at %.2fs, want %.2fs into the second pass", got, songSec)
	}
}

func TestASongStartsWhereItIsAsked(t *testing.T) {
	const sec = 3.0
	for name, test := range map[string]struct{ start, want float64 }{
		"inside":                {1, 1},
		"past the end it wraps": {sec*2 + 1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			m := testMixer(t)
			c := musicChannel(t, m)
			s := song("a", sec)
			s.Start = test.start
			asked := time.Now()
			c.Play(s)
			waitStarted(t, c, "a")
			late := time.Since(asked).Seconds()
			if got := levelSecond(listen(t, m, songStep)[0]); got < test.want-testSlack || got > test.want+late+testSlack {
				t.Fatalf("it starts at %.3fs, want %.3fs and at most the %.3fs that took", got, test.want, late)
			}
		})
	}
}

func TestALoopStartPastTheEndPlaysTheWholeSong(t *testing.T) {
	m := testMixer(t)
	c := musicChannel(t, m)
	s := song("a", songSec)
	s.Loop, s.LoopStart = true, songSec*2
	c.Play(s)
	waitStarted(t, c, "a")
	out := listen(t, m, songSec*1.5)
	if got := levelSecond(out[len(out)-1]); math.Abs(got-songSec/2) > testSlack {
		t.Fatalf("at %.2fs, want %.2fs", got, songSec/2)
	}
}

func TestTheLastSongFadesOnlyOnceTheNewOneStarts(t *testing.T) {
	const sec, fade = 8.0, 500 * time.Millisecond
	m := testMixer(t)
	c := musicChannel(t, m)
	c.Play(song("a", sec))
	waitStarted(t, c, "a")
	data := ramp(sec)
	src := newDownload(data, len(data)/100)
	c.Play(Song{Name: "b", Source: src, FadeOutLast: fade})
	if out := listen(t, m, songSec); out[len(out)-1] == 0 {
		t.Fatal("the last song stopped while the new one was still downloading")
	}
	src.finish()
	waitStarted(t, c, "b")
	if v := listen(t, m, songStep)[0]; float64(v) < secondLevel(songSec)+secondLevel(0)-testSlack {
		t.Fatalf("level %v, want both songs at the start of the fade", v)
	}
	out := listen(t, m, fade.Seconds()+songStep)
	if got := levelSecond(out[len(out)-1]); got > songSec {
		t.Fatalf("the last song is still there after its fade (%.2f)", got)
	}
	waitFor(t, "the last song is let go", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.last == nil
	})
}

func TestTheLastSongGoesOnWhenTheNewOneIsNoSong(t *testing.T) {
	m := testMixer(t)
	c := musicChannel(t, m)
	c.Play(song("a", songSec*4))
	waitStarted(t, c, "a")
	c.Play(Song{Name: "b", Source: media.BytesStream([]byte("not a song at all")), FadeOutLast: time.Second})
	waitFor(t, "the last song is current again", func() bool { return c.Current() == "a" })
	if out := listen(t, m, songStep); out[len(out)-1] == 0 {
		t.Fatal("it went silent")
	}
}

func TestWithoutAFadeOrVolumeTheLastSongEndsAtOnce(t *testing.T) {
	for name, gain := range map[string]float32{"no fade": 1, "no volume": 0} {
		m := testMixer(t)
		c := musicChannel(t, m)
		c.SetGain(gain)
		last := newDownload(ramp(songSec), math.MaxInt64)
		c.Play(Song{Name: "a", Source: last})
		waitStarted(t, c, "a")
		s := song("b", songSec)
		if gain == 0 {
			s.FadeOutLast = time.Second
		}
		c.Play(s)
		if !last.isClosed() {
			t.Errorf("%s: the last song goes on", name)
		}
	}
}

func TestASongWaitsForItsDownloadAndGoesOn(t *testing.T) {
	const sec = 4.0
	m := testMixer(t)
	c := musicChannel(t, m)
	data := ramp(sec)
	src := newDownload(data, len(data)/2)
	c.Play(Song{Name: "a", Source: src})
	waitStarted(t, c, "a")
	listen(t, m, sec)
	if c.Current() != "a" {
		t.Fatal("a song still downloading was dropped")
	}
	if out := listen(t, m, songStep); out[0] != 0 {
		t.Fatal("there is sound where nothing was downloaded")
	}
	src.finish()
	waitFor(t, "it goes on", func() bool { return mixed(t, m, testStep)[0] != 0 })
	if pos, _ := c.Position(); pos < sec/4 || pos > sec*3/4 {
		t.Fatalf("it went on at %.2fs, want where it was", pos)
	}
}

func TestStopEndsASongAtOnce(t *testing.T) {
	m := testMixer(t)
	c := musicChannel(t, m)
	data := ramp(songSec * 4)
	src := newDownload(data, len(data)/2)
	c.Play(Song{Name: "a", Source: src})
	waitStarted(t, c, "a")
	c.Stop()
	if c.Current() != "" || !src.isClosed() {
		t.Fatalf("current %q, file closed %v", c.Current(), src.isClosed())
	}
	if out := listen(t, m, songStep); out[0] != 0 {
		t.Fatal("it is still heard")
	}
	done := make(chan struct{})
	go func() { c.playing.Wait(); close(done) }()
	waitFor(t, "its goroutine ends", func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	})
}

func TestMusicVolumeChangesWhatPlays(t *testing.T) {
	m := testMixer(t)
	c := musicChannel(t, m)
	c.Play(song("a", songSec))
	waitStarted(t, c, "a")
	c.SetGain(0)
	if out := listen(t, m, songStep); out[0] != 0 {
		t.Fatal("it is still heard")
	}
}

func TestWithoutAMixerASongIsClosed(t *testing.T) {
	c := musicChannel(t, nil)
	src := newDownload(ramp(songStep), math.MaxInt64)
	c.Play(Song{Name: "a", Source: src})
	if c.Current() != "" || !src.isClosed() {
		t.Fatal("it was kept")
	}
}

// One bad loop point must not take a good one along (decision D19).
func TestLoopPointsAreCheckedApart(t *testing.T) {
	for name, c := range map[string]struct{ start, end, length, wantStart, wantEnd float64 }{
		"both fine":                       {10, 50, 100, 10, 50},
		"a start past the end is 0":       {150, 50, 100, 0, 50},
		"a start at the end is 0":         {100, 50, 100, 0, 50},
		"an end at the start is the file": {20, 20, 100, 20, 0},
		"no length known yet":             {10, 50, 0, 10, 50},
	} {
		s := &playingSong{Song: Song{LoopStart: c.start, LoopEnd: c.end}, length: c.length}
		if start, end := s.loopPoints(); start != c.wantStart || end != c.wantEnd {
			t.Errorf("%s: %v to %v, want %v to %v", name, start, end, c.wantStart, c.wantEnd)
		}
	}
}

func TestALoopEndPastTheFileLoopsAtItsEnd(t *testing.T) {
	m := testMixer(t)
	c := musicChannel(t, m)
	s := song("a", songSec)
	s.Loop, s.LoopStart, s.LoopEnd = true, songSec/2, songSec*9
	c.Play(s)
	waitStarted(t, c, "a")
	out := listen(t, m, songSec+songSec/4)
	if got := levelSecond(out[len(out)-1]); math.Abs(got-songSec*3/4) > testSlack+songStep/2 {
		t.Fatalf("at %.2fs, want %.2fs", got, songSec*3/4)
	}
}

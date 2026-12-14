package audio

import (
	"slices"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const blipFrames = 480

func soundChannel(t *testing.T, m *mix.Mixer, options SoundOptions) *SoundChannel {
	t.Helper()
	c := NewSoundChannel(m, options)
	t.Cleanup(c.Close)
	return c
}

func TestPlannedPlaysKeepTheirTimesWhileNobodyLooksAfterThem(t *testing.T) {
	const apart, count = 80 * time.Millisecond, 15
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	var at []time.Duration
	for i := range time.Duration(count) {
		at = append(at, i*apart)
	}
	c.Play(loaded(t, level(blipFrames)), at...)
	got := starts(mixed(t, m, count*apart))
	if len(got) != count {
		t.Fatalf("%d plays, want %d", len(got), count)
	}
	for i := range got {
		// Handing it over takes a moment, which moves all but the first play alike.
		if i > 1 && got[i]-got[i-1] != frames(apart) {
			t.Errorf("play %d came %d frames after the last, want %d", i, got[i]-got[i-1], frames(apart))
		}
	}
	if off := frames(apart) - (got[1] - got[0]); off < 0 || off > frames(onTime) {
		t.Errorf("the second play is %d frames off", off)
	}
}

func TestAPlayStartsWithTheNextBlock(t *testing.T) {
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	file := loaded(t, level(blipFrames))
	mixed(t, m, testStep)
	c.Play(file)
	if got := starts(mixed(t, m, testStep)); !slices.Equal(got, []int{0}) {
		t.Fatalf("it starts at %v, want the block's first frame", got)
	}
}

func TestAFileThatComesLateStartsWhatWaitsForIt(t *testing.T) {
	const late = 60 * time.Millisecond
	for name, test := range map[string]struct {
		maxLate time.Duration
		at      []time.Duration
		want    int
	}{
		"a single sound plays at once":      {time.Second, nil, 1},
		"too late, it doesn't":              {late / 2, nil, 0},
		"missed plays of many are left out": {time.Second, []time.Duration{0, 1, 5 * late, 6 * late}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			m := testMixer(t)
			c := soundChannel(t, m, SoundOptions{Voices: 1, MaxLate: test.maxLate})
			file := NewFile()
			c.Play(file, test.at...)
			time.Sleep(late)
			if err := file.Load(wav(level(blipFrames))); err != nil {
				t.Fatal(err)
			}
			if got := starts(mixed(t, m, soundAhead)); len(got) != test.want {
				t.Fatalf("%d plays, want %d", len(got), test.want)
			}
		})
	}
}

func TestStopDropsWhatHasNotBegun(t *testing.T) {
	const apart = 100 * time.Millisecond
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	playing := c.Play(loaded(t, level(blipFrames)), 0, apart, 2*apart)
	if got := starts(mixed(t, m, apart/2)); len(got) != 1 {
		t.Fatalf("%d plays before Stop, want 1", len(got))
	}
	playing.Stop()
	if got := starts(mixed(t, m, 3*apart)); len(got) != 0 {
		t.Fatalf("%d plays after Stop", len(got))
	}
	file := NewFile()
	c.Play(file).Stop()
	if err := file.Load(wav(level(blipFrames))); err != nil {
		t.Fatal(err)
	}
	if got := starts(mixed(t, m, apart)); len(got) != 0 {
		t.Fatal("a sound stopped while its file was on the way still played")
	}
}

func TestStopLetsTheLastPlayFinish(t *testing.T) {
	const length = 200 * time.Millisecond
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	playing := c.Play(loaded(t, level(frames(length))))
	mixed(t, m, testStep)
	playing.Stop()
	out := mixed(t, m, length-testStep)
	if out[len(out)-1] == 0 {
		t.Fatal("a sound that had begun was cut")
	}
}

func TestAFullChannelReplacesOrDrops(t *testing.T) {
	const voices = 2
	long := frames(soundAhead)
	for _, replaces := range []bool{false, true} {
		m := testMixer(t)
		c := soundChannel(t, m, SoundOptions{Voices: voices, ReplacesOldest: replaces})
		for range voices {
			c.Play(loaded(t, level(long)))
		}
		// The new one is half as loud, so the sum tells who plays.
		quiet := level(long)
		for i := range quiet {
			quiet[i] /= 2
		}
		c.Play(loaded(t, quiet))
		want := float32(testLevel * voices)
		if replaces {
			want = testLevel * (voices - 0.5)
		}
		if got := mixed(t, m, testStep)[0]; !near(got, want) {
			t.Errorf("replaces %v: level %v, want %v", replaces, got, want)
		}
	}
}

func TestVoicesAreFreeAgainWhenTheirSoundEnds(t *testing.T) {
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	file := loaded(t, level(blipFrames))
	for i := range 4 {
		c.Play(file)
		if got := starts(mixed(t, m, 3*testStep)); len(got) != 1 {
			t.Fatalf("round %d: %d plays", i, len(got))
		}
	}
}

func TestTheVolumeChangesWhatAlreadyPlays(t *testing.T) {
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	c.Play(loaded(t, level(frames(soundAhead))))
	mixed(t, m, testStep)
	c.SetGain(0.5)
	if got := mixed(t, m, testStep)[0]; !near(got, testLevel/2) {
		t.Fatalf("level %v, want %v", got, testLevel/2)
	}
}

func TestWithoutAMixerNothingPlays(t *testing.T) {
	c := soundChannel(t, nil, SoundOptions{Voices: 1})
	c.SetGain(0.5)
	c.Play(NewFile(), 0, time.Second).Stop()
}

func TestAFileThatIsNoSoundPlaysNothing(t *testing.T) {
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1})
	file := NewFile()
	c.Play(file)
	if err := file.Load([]byte("not a sound")); err == nil {
		t.Fatal("it loaded")
	}
	c.Play(file)
	if got := starts(mixed(t, m, testStep)); len(got) != 0 || file.IsLoaded() {
		t.Fatal("it played")
	}
}

// A track that plays keeps some of its sound prepared, which must not be heard in front of the next one.
func TestNothingOfAReplacedSoundIsLeft(t *testing.T) {
	const oldRate = 44100 // not the mixer's, so that there is more to prepare
	m := testMixer(t)
	c := soundChannel(t, m, SoundOptions{Voices: 1, ReplacesOldest: true})
	old := NewFile()
	old.settle(&samples{pcm: level(oldRate), rate: oldRate, channels: 1}, nil)
	c.Play(old)
	mixed(t, m, testStep)
	quiet := loaded(t, append(make([]float32, frames(testStep)/2), level(blipFrames)...))
	c.Play(quiet)
	if got, want := starts(mixed(t, m, testStep)), frames(testStep)/2; len(got) != 1 || got[0] != want {
		t.Fatalf("sound begins at %v, want only at %d", got, want)
	}
}

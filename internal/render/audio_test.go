package render

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	testMixFrequency = 48000
	testMixChannels  = 2
	// testSongRate is the synthesized sounds' sample rate.
	testSongRate = 8000
	testBlockSec = 0.02
	testWait     = 10 * time.Second
	testSound    = "http://cdn/sounds/general/whack"
	testLevel    = 8000 // of a 16-bit sample
)

// newTestAudio is an Audio on a headless mixer: real decoding and playback, no sound card, and no goroutine, so a test
// hands in what arrives itself.
func newTestAudio(t *testing.T) *Audio {
	t.Helper()
	m, err := mix.NewHeadless(testMixFrequency, testMixChannels)
	if err != nil {
		t.Skipf("SDL3_mixer unavailable: %v", err)
	}
	a := newAudio(nil, nil, m)
	if !a.enabled() {
		t.Fatal("a headless mixer must give an enabled Audio")
	}
	t.Cleanup(a.Close)
	return a
}

// tone is a WAV of sec seconds at one level, silent for level 0.
func tone(sec float64, level uint16) []byte {
	pcm := make([]byte, 0, int(sec*testSongRate)*2)
	for range int(sec * testSongRate) {
		pcm = append(pcm, byte(level), byte(level>>8))
	}
	return wavMono16(pcm, testSongRate)
}

// heard reports whether the next blocks, sec seconds of them, have any sound.
func heard(t *testing.T, a *Audio, sec float64) bool {
	t.Helper()
	isHeard := false
	out := make([]float32, int(testBlockSec*testMixFrequency)*testMixChannels)
	for at := 0.0; at < sec; at += testBlockSec {
		if err := a.mixer.Generate(out); err != nil {
			t.Fatal(err)
		}
		for _, v := range out {
			isHeard = isHeard || v != 0
		}
	}
	return isHeard
}

func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(testWait); !done(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}
	}
}

func arrive(a *Audio, base string, data []byte) {
	a.takeIn(assets.AudioAsset{Base: base, Data: data, Type: assets.AssetTypeSFX})
}

func TestASoundPlaysWhenItsFileArrives(t *testing.T) {
	for name, play := range map[string]func(*Audio){
		"shout":  func(a *Audio) { a.PlayShout(testSound) },
		"effect": func(a *Audio) { a.PlaySFX(testSound, 0) },
		"blips":  func(a *Audio) { a.PlayBlips(testSound, []time.Duration{0, time.Second / 5}) },
	} {
		a := newTestAudio(t)
		play(a)
		if heard(t, a, testBlockSec) {
			t.Fatalf("%s: there is sound before the file", name)
		}
		arrive(a, testSound, tone(testBlockSec, testLevel))
		if !heard(t, a, 1) {
			t.Errorf("%s: nothing to hear once the file is there", name)
		}
		if play(a); !heard(t, a, 1) {
			t.Errorf("%s: nothing to hear from the kept file", name)
		}
	}
}

func TestAFileNobodyAskedForIsOnlyKept(t *testing.T) {
	a := newTestAudio(t)
	arrive(a, testSound, tone(testBlockSec, testLevel))
	if !a.HasChunk(testSound) || heard(t, a, testBlockSec) {
		t.Error("want it kept and silent")
	}
}

func TestASoundThatDoesNotComeInTimeIsGivenUp(t *testing.T) {
	a := newTestAudio(t)
	a.PlaySFX(testSound, 0)
	a.expireSounds(time.Now())
	if len(a.coming) != 1 {
		t.Fatal("it was given up at once")
	}
	a.expireSounds(time.Now().Add(soundWait + time.Second))
	if len(a.coming) != 0 {
		t.Fatal("it is still waited for")
	}
	arrive(a, testSound, tone(testBlockSec, testLevel))
	if heard(t, a, testBlockSec) {
		t.Error("it played after that")
	}
}

func TestAFileThatIsNoSoundIsNotKept(t *testing.T) {
	a := newTestAudio(t)
	a.PlaySFX(testSound, 0)
	arrive(a, testSound, []byte("not a sound"))
	if a.HasChunk(testSound) || len(a.coming) != 0 {
		t.Error("it was kept")
	}
}

func TestTheSoundCacheIsCapped(t *testing.T) {
	a := newTestAudio(t)
	for i := range soundCacheMax + 1 {
		arrive(a, fmt.Sprint(testSound, i), tone(testBlockSec, testLevel))
	}
	if len(a.sounds) != soundCacheMax || len(a.soundOrder) != soundCacheMax || a.HasChunk(testSound+"0") {
		t.Errorf("%d sounds kept, the oldest one: %v; want %d without it", len(a.sounds), a.HasChunk(testSound+"0"), soundCacheMax)
	}
}

func TestPingsAndModSoundsPlay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ping.wav")
	if err := os.WriteFile(path, tone(1, testLevel), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newTestAudio(t)
	a.SetVolumes(0, 0, 0) // has no say in alerts
	for name, play := range map[string]func(){
		"ping":     a.PlayAlert,
		"ban":      func() { a.PlayModAction(ModBan, "") },
		"own file": func() { a.PlayModAction(ModKick, path) },
	} {
		play()
		waitUntil(t, name+" is heard", func() bool { return heard(t, a, testBlockSec) })
		waitUntil(t, name+" is over", func() bool { return !heard(t, a, 1) })
	}
}

func TestTheSpeakersVolumeScalesTheBlips(t *testing.T) {
	a := newTestAudio(t)
	arrive(a, testSound, tone(testBlockSec, testLevel))
	a.SetBlipScale(0)
	a.PlayBlips(testSound, []time.Duration{0})
	if heard(t, a, testBlockSec) {
		t.Error("blips of a muted speaker are heard")
	}
	a.SetBlipScale(fullVolumePercent)
	a.PlayBlips(testSound, []time.Duration{0})
	if !heard(t, a, testBlockSec) {
		t.Error("the next speaker's blips are not")
	}
}

// A zero Audio and one without a device take every call.
func TestWithoutADeviceNothingHappens(t *testing.T) {
	for name, a := range map[string]*Audio{"zero": {}, "no device": newAudio(nil, nil, nil)} {
		a.SetVolumes(1, 2, 3)
		a.SetAlertVolume(1)
		a.SetBlipScale(1)
		a.PlayShout(testSound)
		a.PlaySFX(testSound, time.Second).Stop()
		a.PlayBlips(testSound, []time.Duration{0}).Stop()
		a.PlayAlert()
		a.PlayModAction(ModBan, "")
		a.PlayFile("ping.wav")
		a.PlayMusic(testSound, true, 0)
		a.StopMusic()
		if a.MusicPlaying() || a.HasChunk(testSound) || len(a.coming) != 0 {
			t.Errorf("%s: something is waiting or playing", name)
		}
	}
}

// What arrives is taken in while no frame runs.
func TestArrivalsNeedNoFrame(t *testing.T) {
	m, err := mix.NewHeadless(testMixFrequency, testMixChannels)
	if err != nil {
		t.Skipf("SDL3_mixer unavailable: %v", err)
	}
	a := NewAudio(nil, nil, m)
	t.Cleanup(a.Close)
	a.loops.results <- loopMetaResult{url: testSong, meta: loopMeta{found: true}}
	waitUntil(t, "it is taken in", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.loops.meta[testSong].found
	})
}

var _ courtroom.AudioSink = (*Audio)(nil)

func silentSong(sec float64) media.Stream { return media.BytesStream(tone(sec, 0)) }

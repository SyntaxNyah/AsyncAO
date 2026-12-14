package audio

import (
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	testRate     = 48000
	testChannels = 2
	testStep     = 20 * time.Millisecond
	testWait     = 10 * time.Second
	testLevel    = 0.5
	testSlack    = 0.01
)

func testMixer(t *testing.T) *mix.Mixer {
	t.Helper()
	m, err := mix.NewHeadless(testRate, testChannels)
	if err != nil {
		t.Skipf("SDL3_mixer unavailable: %v", err)
	}
	t.Cleanup(m.Close)
	return m
}

// wav is a mono float file at the mixer's rate, so that samples come out as they went in.
func wav(pcm []float32) []byte {
	const (
		formatFloat = 3
		sampleBytes = 4
		headerBytes = 36
		formatBytes = 16
	)
	le := binary.LittleEndian
	b := append([]byte("RIFF"), le.AppendUint32(nil, uint32(headerBytes+len(pcm)*sampleBytes))...)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, formatBytes)
	b = le.AppendUint16(b, formatFloat)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, testRate)
	b = le.AppendUint32(b, testRate*sampleBytes)
	b = le.AppendUint16(b, sampleBytes)
	b = le.AppendUint16(b, sampleBytes*8)
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(len(pcm)*sampleBytes))
	for _, v := range pcm {
		b = le.AppendUint32(b, math.Float32bits(v))
	}
	return b
}

// level is a sound that stays at testLevel for frames.
func level(frames int) []float32 {
	pcm := make([]float32, frames)
	for i := range pcm {
		pcm[i] = testLevel
	}
	return pcm
}

func frames(d time.Duration) int { return int(d * testRate / time.Second) }

func loaded(t *testing.T, pcm []float32) *File {
	t.Helper()
	f := NewFile()
	if err := f.Load(wav(pcm)); err != nil {
		t.Fatal(err)
	}
	return f
}

// mixed is the next d of the mixer's output, its left channel. Longer than soundAhead, it goes at the speed of a sound
// card, as the channels' goroutines expect.
func mixed(t *testing.T, m *mix.Mixer, d time.Duration) []float32 {
	t.Helper()
	var left []float32
	buf := make([]float32, frames(testStep)*testChannels)
	start := time.Now()
	for at := time.Duration(0); at < d; at += testStep {
		if d > soundAhead {
			time.Sleep(time.Until(start.Add(at)))
		}
		if err := m.Generate(buf); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < len(buf); i += testChannels {
			left = append(left, buf[i])
		}
	}
	return left
}

// starts are the frames where out goes from silence to sound.
func starts(out []float32) (at []int) {
	last := float32(0)
	for i, v := range out {
		if v != 0 && last == 0 {
			at = append(at, i)
		}
		last = v
	}
	return at
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < testSlack }

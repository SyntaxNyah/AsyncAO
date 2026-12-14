package audio

import (
	"slices"
	"testing"
)

// readAll reads s in pieces of size samples, which must make no difference.
func readAll(s schedule, size int) (out []float32) {
	buf := make([]float32, size)
	for {
		n := s.read(buf)
		if n == 0 {
			return out
		}
		out = append(out, buf[:n]...)
	}
}

func TestPlaysAddUpWhereTheyOverlap(t *testing.T) {
	sound := &samples{pcm: []float32{1, 2, 3}, rate: testRate, channels: 1}
	want := []float32{0, 1, 2, 4, 2, 3, 0, 0, 1, 2, 3}
	for size := 1; size <= len(want)+1; size++ {
		if got := readAll(schedule{samples: sound, starts: []int64{1, 3, 8}}, size); !slices.Equal(got, want) {
			t.Fatalf("in pieces of %d: %v, want %v", size, got, want)
		}
	}
}

func TestOnlySoManyPlaysRingOut(t *testing.T) {
	const apart, length = 1000, 100_000
	sound := &samples{pcm: level(length), rate: testRate, channels: 1}
	var at []int64
	for i := range int64(overlapMax * 4) {
		at = append(at, i*apart)
	}
	loudest, last := float32(0), float32(0)
	// Up to the last start no play reaches its own end.
	for _, v := range readAll(schedule{samples: sound, starts: at}, decodeFrames)[:at[len(at)-1]] {
		loudest = max(loudest, v)
		if last-v > testLevel/2 {
			t.Fatalf("a play was cut from %v to %v without a fade", last, v)
		}
		last = v
	}
	if loudest > testLevel*(overlapMax+1) {
		t.Fatalf("%v plays sound at once, want at most %d and the one that fades", loudest/testLevel, overlapMax)
	}
}

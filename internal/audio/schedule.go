package audio

import "time"

const (
	// overlapMax is how many plays of one sound ring out over each other, as AO2 has five streams for its blips
	// (aoblipplayer.h).
	overlapMax = 5
	// cutFade ends a play without a click when overlapMax newer ones have begun.
	cutFade = 5 * time.Millisecond
)

// schedule reads as one sound played at each of its starts, which are frames in ascending order, with silence between.
type schedule struct {
	*samples
	starts []int64
	pos    int64
	// first is the first play that has not ended.
	first int
}

// read fills buf and returns how many samples it wrote: 0 once the last play has ended.
func (s *schedule) read(buf []float32) int {
	ch := int64(s.channels)
	n := min(int64(len(buf))/ch, s.starts[len(s.starts)-1]+s.frames()-s.pos)
	if n <= 0 {
		return 0
	}
	out := buf[:n*ch]
	clear(out)
	for i := s.first; i < len(s.starts) && s.starts[i] < s.pos+n; i++ {
		end, isCut := s.endOf(i)
		if end <= s.pos {
			if i == s.first {
				s.first++
			}
			continue
		}
		s.add(out, i, end, isCut)
	}
	s.pos += n
	return len(out)
}

// endOf is the frame play i ends at, and whether that is before the end of the sound.
func (s *schedule) endOf(i int) (end int64, isCut bool) {
	end = s.starts[i] + s.frames()
	if i+overlapMax < len(s.starts) {
		if cut := s.starts[i+overlapMax] + s.frameAt(cutFade); cut < end {
			return cut, true
		}
	}
	return end, false
}

// add mixes play i into out, which begins at pos.
func (s *schedule) add(out []float32, i int, end int64, isCut bool) {
	ch := int64(s.channels)
	fade := s.frameAt(cutFade)
	from, to := max(s.pos, s.starts[i]), min(s.pos+int64(len(out))/ch, end)
	for frame := from; frame < to; frame++ {
		gain := float32(1)
		if left := end - frame; isCut && left < fade {
			gain = float32(left) / float32(fade)
		}
		at, in := (frame-s.pos)*ch, (frame-s.starts[i])*ch
		for c := range ch {
			out[at+c] += s.pcm[in+c] * gain
		}
	}
}

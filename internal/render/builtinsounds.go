package render

import (
	"encoding/binary"
	"math"
)

const msPerSecond = 1000

// ModAction identifies a mod-command feedback sound.
type ModAction int

const (
	ModBan ModAction = iota
	ModKick
	ModMute
)

// builtinAlertWAV synthesizes three two-tone dings; each resets phase and decays to zero, so they don't click.
func builtinAlertWAV() []byte {
	const (
		alertSampleRate = 44100
		alertTotalMs    = 1500   // total length — the user asked for ~1.5 s
		alertDingMs     = 300    // one ding within the trill
		alertGapMs      = 200    // silence between dings (1500 = 3 × (300+200))
		alertFreqLo     = 880.0  // first tone (A5)
		alertFreqHi     = 1320.0 // lift on the ding's second half — the "ping" feel
		alertAmp        = 0.33   // headroom so it isn't jarring
		alertAttack     = 0.05   // fraction of a ding spent ramping in (anti-click)
		alertLiftAt     = 0.5    // fraction of a ding where the tone lifts
	)
	dingN := alertSampleRate * alertDingMs / msPerSecond
	unitN := alertSampleRate * (alertDingMs + alertGapMs) / msPerSecond
	totalN := alertSampleRate * alertTotalMs / msPerSecond
	pcm := make([]byte, 0, totalN*2)
	for i := 0; i < totalN; i++ {
		var v int16
		if pos := i % unitN; pos < dingN { // inside a ding (else the silent gap)
			t := float64(pos) / float64(alertSampleRate) // phase per ding
			prog := float64(pos) / float64(dingN)        // 0..1 through the ding
			freq := alertFreqLo
			if prog >= alertLiftAt {
				freq = alertFreqHi
			}
			env := 1.0 // attack ramp, then linear decay to 0 (no click)
			if prog < alertAttack {
				env = prog / alertAttack
			} else {
				env = 1 - (prog-alertAttack)/(1-alertAttack)
			}
			v = int16(math.Sin(2*math.Pi*freq*t) * alertAmp * env * math.MaxInt16)
		}
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(v))
	}
	return wavMono16(pcm, alertSampleRate)
}

// modSegment is one tone: a sine gliding from freqStart to freqEnd over ms, then gapMs of silence.
type modSegment struct {
	freqStart, freqEnd float64
	ms, gapMs          int
	amp                float64
}

// synthSegments renders a mono WAV; phase accumulates across a glide and envelopes end at zero, so joins don't click.
func synthSegments(segs []modSegment) []byte {
	const sr = 44100
	const attack = 0.06 // fraction of a segment spent ramping in (anti-click)
	const pcmInitialCap = 4096
	pcm := make([]byte, 0, pcmInitialCap)
	phase := 0.0
	for _, s := range segs {
		n := sr * s.ms / msPerSecond
		for i := 0; i < n; i++ {
			prog := float64(i) / float64(n) // 0..1 through the segment
			freq := s.freqStart + (s.freqEnd-s.freqStart)*prog
			env := 1.0
			if prog < attack {
				env = prog / attack
			} else {
				env = 1 - (prog-attack)/(1-attack)
			}
			v := int16(math.Sin(phase) * s.amp * env * math.MaxInt16)
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(v))
			phase += 2 * math.Pi * freq / sr
		}
		for i := 0; i < sr*s.gapMs/msPerSecond; i++ {
			pcm = append(pcm, 0, 0)
		}
	}
	return wavMono16(pcm, sr)
}

// builtinModWAV synthesizes a mod action's sound; ban, kick and mute are distinct so they can be told apart by ear.
//
//nolint:mnd // a named tone table (rule 9)
func builtinModWAV(action ModAction) []byte {
	switch action {
	case ModKick:
		return synthSegments([]modSegment{
			{freqStart: 620, freqEnd: 620, ms: 80, gapMs: 55, amp: 0.38},
			{freqStart: 820, freqEnd: 820, ms: 95, gapMs: 0, amp: 0.38},
		})
	case ModMute:
		return synthSegments([]modSegment{
			{freqStart: 640, freqEnd: 200, ms: 420, gapMs: 0, amp: 0.34},
		})
	default: // ModBan
		return synthSegments([]modSegment{
			{freqStart: 220, freqEnd: 220, ms: 180, gapMs: 60, amp: 0.42},
			{freqStart: 160, freqEnd: 160, ms: 360, gapMs: 0, amp: 0.42},
		})
	}
}

func wavMono16(pcm []byte, sampleRate int) []byte {
	const (
		channels     = 1
		bits         = 16
		pcmFormat    = 1 // WAVE_FORMAT_PCM
		fmtChunk     = 16
		headerSize   = 44
		riffPreamble = 8 // "RIFF" and the size field, not counted in the size
		bitsPerByte  = 8
	)
	byteRate := sampleRate * channels * bits / bitsPerByte
	blockAlign := channels * bits / bitsPerByte
	buf := make([]byte, 0, headerSize+len(pcm))
	put4 := func(s string) { buf = append(buf, s...) }
	put32 := func(v int) { buf = binary.LittleEndian.AppendUint32(buf, uint32(v)) }
	put16 := func(v int) { buf = binary.LittleEndian.AppendUint16(buf, uint16(v)) }
	put4("RIFF")
	put32(headerSize - riffPreamble + len(pcm)) // RIFF chunk size: everything after its size field
	put4("WAVE")
	put4("fmt ")
	put32(fmtChunk)
	put16(pcmFormat)
	put16(channels)
	put32(sampleRate)
	put32(byteRate)
	put16(blockAlign)
	put16(bits)
	put4("data")
	put32(len(pcm))
	return append(buf, pcm...)
}

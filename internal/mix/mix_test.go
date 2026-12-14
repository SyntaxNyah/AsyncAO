package mix

import (
	"encoding/binary"
	"testing"
)

const (
	testRate     = 8000
	testChannels = 1
	// testChunkFrames is how much output one Generate call mixes (50 ms).
	testChunkFrames = 400
)

// silentWAV is a mono 16-bit WAV of the given length.
func silentWAV(t *testing.T, sec float64) []byte {
	t.Helper()
	const (
		bitsPerSample = 16
		bytesPerFrame = bitsPerSample / 8
		pcmFormat     = 1
		fmtChunkSize  = 16
		headerSize    = 44
		riffPreamble  = 8
	)
	dataLen := int(sec*testRate) * bytesPerFrame
	b := make([]byte, 0, headerSize+dataLen)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(headerSize-riffPreamble+dataLen))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, fmtChunkSize)
	b = binary.LittleEndian.AppendUint16(b, pcmFormat)
	b = binary.LittleEndian.AppendUint16(b, testChannels)
	b = binary.LittleEndian.AppendUint32(b, testRate)
	b = binary.LittleEndian.AppendUint32(b, testRate*bytesPerFrame)
	b = binary.LittleEndian.AppendUint16(b, bytesPerFrame)
	b = binary.LittleEndian.AppendUint16(b, bitsPerSample)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(dataLen))
	return append(b, make([]byte, dataLen)...)
}

func headless(t *testing.T) *Mixer {
	t.Helper()
	m, err := NewHeadless(testRate, testChannels)
	if err != nil {
		t.Skipf("SDL3_mixer unavailable: %v", err)
	}
	t.Cleanup(m.Close)
	return m
}

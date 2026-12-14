// Package audio plays sounds and music on SDL3_mixer. Its channels keep their own time: goroutines supply what plays
// next, so nothing the rest of the program does, or fails to do, moves or interrupts a sound. Everything in it may be
// called from any goroutine.
package audio

import (
	"bytes"
	"errors"
	"io"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	// decodeFrames is how much one decode call produces.
	decodeFrames = 8192
	// waitingCap bounds the plays that wait for one file.
	waitingCap = 16
)

var (
	errNoSamples = errors.New("audio: a file without sound")
	errFailed    = errors.New("audio: the file could not be had")
)

// samples is a decoded sound: interleaved float samples.
type samples struct {
	pcm            []float32
	rate, channels int
}

func (s *samples) frames() int64 { return int64(len(s.pcm) / s.channels) }

func (s *samples) frameAt(d time.Duration) int64 {
	return int64(math.Round(d.Seconds() * float64(s.rate)))
}

// File is a sound for a SoundChannel, decoded once and played as often as wanted. It may be played before it is there.
type File struct {
	mu      sync.Mutex
	sound   *samples
	err     error
	waiting []func(*samples)
}

// NewFile is a file still to come: Load or Fail settles it.
func NewFile() *File { return &File{} }

// Load decodes data and starts what waits for it, so call it off the main thread.
func (f *File) Load(data []byte) error {
	sound, err := decode(data)
	f.settle(sound, err)
	return err
}

// Fail gives up on the file: what waits for it will not play.
func (f *File) Fail() { f.settle(nil, errFailed) }

func (f *File) settle(sound *samples, err error) {
	f.mu.Lock()
	if f.sound != nil || f.err != nil {
		f.mu.Unlock()
		return
	}
	f.sound, f.err = sound, err
	waiting := f.waiting
	f.waiting = nil
	f.mu.Unlock()
	if sound == nil {
		return
	}
	for _, begin := range waiting {
		begin(sound)
	}
}

// IsLoaded reports that it can play at once.
func (f *File) IsLoaded() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sound != nil
}

// whenLoaded runs begin now, or when the file is there.
func (f *File) whenLoaded(begin func(*samples)) {
	f.mu.Lock()
	sound := f.sound
	if sound == nil && f.err == nil {
		if len(f.waiting) == waitingCap {
			f.waiting = slices.Delete(f.waiting, 0, 1)
		}
		f.waiting = append(f.waiting, begin)
	}
	f.mu.Unlock()
	if sound != nil {
		begin(sound)
	}
}

// memoryFile is a file in memory, as a mix.Reader.
type memoryFile struct{ *bytes.Reader }

func (f memoryFile) Size() int64 { return f.Reader.Size() }

func decode(data []byte) (*samples, error) {
	dec, err := mix.NewDecoder(memoryFile{bytes.NewReader(data)})
	if err != nil {
		return nil, err
	}
	defer dec.Destroy()
	s := &samples{rate: dec.Rate(), channels: dec.Channels()}
	buf := make([]float32, decodeFrames*s.channels)
	for {
		n, err := dec.Decode(buf)
		s.pcm = append(s.pcm, buf[:n]...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if s.frames() == 0 {
		return nil, errNoSamples
	}
	s.pcm = slices.Clip(s.pcm)
	return s, nil
}

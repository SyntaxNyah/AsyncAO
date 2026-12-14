package audio

import (
	"log"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

// closeWait bounds how long Close waits for a decoder; each ends within moments of its file closing.
const closeWait = time.Second

// Song is one song for a MusicChannel.
type Song struct {
	// Name is what the channel calls it by.
	Name string
	// Source is the file, which may still be downloading; the channel closes it.
	Source media.Stream
	// Loop repeats it, from LoopStart to LoopEnd in seconds. A start past the end of the file is 0, and an end that is
	// not after the start is the end of the file.
	Loop               bool
	LoopStart, LoopEnd float64
	// Start is the second to play from as of the call: what decoding up to there takes is skipped too, so that it keeps
	// step with whatever it follows. Past the end it wraps.
	Start  float64
	FadeIn time.Duration
	// FadeOutLast keeps the song before playing until this one starts and fades it out then; 0 ends it at once.
	FadeOutLast time.Duration
}

// MusicChannel plays one song at a time, fading the last one out under it if wanted. Without a mixer it plays nothing.
type MusicChannel struct {
	mixer *mix.Mixer
	// changed runs on any goroutine when a song starts or ends.
	changed func()
	playing sync.WaitGroup

	mu   sync.Mutex
	gain float32
	// current is the song asked for last; last is the one before, until this one has started and that has faded.
	current, last *playingSong
}

func NewMusicChannel(mixer *mix.Mixer, changed func()) *MusicChannel {
	return &MusicChannel{mixer: mixer, changed: changed, gain: 1}
}

// SetGain sets the volume, heard at once: 0 is silent, 1 unchanged.
func (c *MusicChannel) SetGain(gain float32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gain = gain
	for _, s := range [...]*playingSong{c.current, c.last} {
		if s != nil {
			s.setGain(gain)
		}
	}
}

// Play plays song in place of the one before. If it turns out not to be playable, a last one kept by FadeOutLast goes on.
func (c *MusicChannel) Play(song Song) {
	if c.mixer == nil {
		song.Source.Close()
		return
	}
	track, err := c.mixer.NewTrack()
	if err != nil {
		log.Printf("audio: no track for %q: %v", song.Name, err)
		song.Source.Close()
		return
	}
	c.mu.Lock()
	// A current song that has not started is silent: the one to fade out is still the one before it.
	if c.current != nil && c.last != nil && c.last.isGoingOn() && !c.current.hasStarted() {
		c.current.halt()
		c.current, c.last = c.last, nil
	}
	if c.last != nil {
		c.last.halt()
		c.last = nil
	}
	if song.FadeOutLast > 0 && c.gain > 0 {
		c.last = c.current
	} else if c.current != nil {
		c.current.halt()
	}
	track.SetGain(c.gain)
	s := newPlayingSong(c, song, track)
	c.current = s
	c.mu.Unlock()
	c.playing.Add(1)
	go func() {
		defer c.playing.Done()
		s.run()
	}()
}

// Stop ends the music at once.
func (c *MusicChannel) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, s := range [...]*playingSong{c.current, c.last} {
		if s != nil {
			s.halt()
		}
	}
	c.current, c.last = nil, nil
}

// SetLoop gives the song its loop points, if it is still the current one. They hold from the next time it gets there.
func (c *MusicChannel) SetLoop(name string, start, end float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current != nil && c.current.Name == name {
		c.current.setLoop(start, end)
	}
}

// Current is the name of the song that plays or is about to, "" for none.
func (c *MusicChannel) Current() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current == nil {
		return ""
	}
	return c.current.Name
}

// Position is how far into its file the current song is and how long that is, in seconds; length is 0 until it is known.
func (c *MusicChannel) Position() (pos, length float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current == nil {
		return 0, 0
	}
	return c.current.position()
}

// Close ends the music and waits for its decoders; call it before the mixer closes.
func (c *MusicChannel) Close() {
	c.Stop()
	done := make(chan struct{})
	go func() {
		c.playing.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(closeWait):
		log.Printf("audio: a music decoder didn't stop within %v", closeWait)
	}
}

// started fades out the last song, now that s is heard.
func (c *MusicChannel) started(s *playingSong) {
	c.mu.Lock()
	if c.current == s && c.last != nil {
		c.last.fadeOut(s.FadeOutLast)
	}
	c.mu.Unlock()
	c.changed()
}

// ended forgets s, which has ended or failed.
func (c *MusicChannel) ended(s *playingSong) {
	c.mu.Lock()
	switch s {
	case c.last:
		c.last = nil
	case c.current:
		c.current = nil
		if c.last != nil && c.last.isGoingOn() {
			c.current, c.last = c.last, nil // s never started
		}
	}
	c.mu.Unlock()
	c.changed()
}

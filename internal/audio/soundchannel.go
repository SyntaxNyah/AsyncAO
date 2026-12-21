package audio

import (
	"log"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	// soundAhead is how much of a sound is queued ahead, and so how long its goroutine may be held up unheard.
	soundAhead = 500 * time.Millisecond
	// soundRefill is how often more is queued, and how much at a time.
	soundRefill = soundAhead / 4
	// stopFadeMs ends a sound cut short without a click.
	stopFadeMs = 10
	// onTime is how late a planned play may be noticed and still sound: the time handing it over takes.
	onTime = 20 * time.Millisecond
)

// SoundOptions are what a SoundChannel does when it is full or late.
type SoundOptions struct {
	// Voices is how many sounds play at once.
	Voices int
	// ReplacesOldest makes a new sound end the oldest when every voice is taken; otherwise the new one is dropped.
	ReplacesOldest bool
	// MaxLate is how long after its time a single sound is still worth hearing, for a file that came late. Of a sound
	// with several times, the plays that were missed are left out.
	MaxLate time.Duration
}

// SoundChannel plays short sounds, now or at times given in advance, which are kept to the sample. Without a mixer it
// plays nothing.
type SoundChannel struct {
	mixer   *mix.Mixer
	options SoundOptions

	mu   sync.Mutex
	gain float32
	// playing are the sounds that began and were not freed yet, oldest first.
	playing  []*Playing
	isClosed bool
	// releasing counts the sounds whose track and stream are still to be destroyed once their goroutine is done.
	releasing sync.WaitGroup
}

func NewSoundChannel(mixer *mix.Mixer, options SoundOptions) *SoundChannel {
	return &SoundChannel{mixer: mixer, options: options, gain: 1}
}

// SetGain sets the volume, heard at once: 0 is silent, 1 unchanged.
func (c *SoundChannel) SetGain(gain float32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gain = gain
	for _, p := range c.playing {
		p.track.SetGain(gain)
	}
}

// Play plays file at each of the times, counted from now and ascending, or now when none is given. The plays ring out
// over each other and take one voice together.
func (c *SoundChannel) Play(file *File, at ...time.Duration) *Playing {
	p := &Playing{channel: c, since: time.Now(), at: slices.Clone(at)}
	if len(p.at) == 0 {
		p.at = []time.Duration{0}
	}
	if c.mixer != nil {
		file.whenLoaded(p.begin)
	}
	return p
}

// Close ends every sound; call it before the mixer closes.
func (c *SoundChannel) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range c.playing {
		p.free()
	}
	c.playing = nil
	c.isClosed = true
	c.releasing.Wait()
}

// makeRoom frees the sounds that have ended, and reports whether one more may play.
func (c *SoundChannel) makeRoom() bool {
	c.playing = slices.DeleteFunc(c.playing, func(p *Playing) bool {
		if p.track.Playing() {
			return false
		}
		p.free()
		return true
	})
	if len(c.playing) < c.options.Voices {
		return true
	}
	if !c.options.ReplacesOldest {
		return false
	}
	c.playing[0].free()
	c.playing = slices.Delete(c.playing, 0, 1)
	return true
}

// Playing is one Play of a SoundChannel.
type Playing struct {
	channel *SoundChannel
	at      []time.Duration
	since   time.Time

	// The channel's mutex guards the rest, except for what supply uses.
	isStopped bool
	// isFreed is set when the sound is over; its track and stream are destroyed when its goroutine has ended.
	isFreed bool
	// track is its own: one that played before would let the rest of what it had prepared be heard first. It is nil before
	// the sound begins.
	track    *mix.Track
	schedule schedule
	last     int64 // the frame the last play starts at
	stream   *mix.Stream
	put      atomic.Int64
	stop     chan struct{}
	done     chan struct{}
}

// Stop drops the plays that have not begun. When only the last one is left it plays to its end.
func (p *Playing) Stop() {
	p.channel.mu.Lock()
	defer p.channel.mu.Unlock()
	p.isStopped = true
	if p.track == nil || p.isFreed {
		return
	}
	if played := (p.put.Load() - int64(p.stream.Queued())) / int64(p.schedule.channels); played >= p.last {
		return
	}
	p.endSupply()
	p.track.Stop(stopFadeMs)
}

// begin starts it, now that the file is there.
func (p *Playing) begin(sound *samples) {
	c := p.channel
	c.mu.Lock()
	defer c.mu.Unlock()
	if p.isStopped || c.isClosed {
		return
	}
	p.schedule = schedule{samples: sound, starts: p.starts(sound, time.Since(p.since))}
	if len(p.schedule.starts) == 0 || !c.makeRoom() {
		return
	}
	if err := p.play(); err != nil {
		log.Printf("audio: playing a sound: %v", err)
	}
}

// starts are the frames the plays start at when the first one can be late after it was asked for.
func (p *Playing) starts(sound *samples, late time.Duration) []int64 {
	allowed := onTime
	if len(p.at) == 1 {
		allowed = max(onTime, p.channel.options.MaxLate)
	}
	starts := make([]int64, 0, len(p.at))
	for _, at := range p.at {
		if late-at <= allowed {
			starts = append(starts, sound.frameAt(max(0, at-late)))
		}
	}
	return starts
}

func (p *Playing) play() error {
	c, sound := p.channel, p.schedule.samples
	stream, err := c.mixer.NewStream(sound.rate, sound.channels)
	if err != nil {
		return err
	}
	track, err := c.mixer.NewTrack()
	if err != nil {
		stream.Destroy()
		return err
	}
	p.track, p.stream, p.last = track, stream, p.schedule.starts[len(p.schedule.starts)-1]
	p.stop, p.done = make(chan struct{}), make(chan struct{})
	c.playing = append(c.playing, p) // which frees it, whatever fails from here on
	track.SetGain(c.gain)
	if err := track.SetStream(stream); err != nil {
		close(p.done)
		return err
	}
	buf := make([]float32, sound.frameAt(soundRefill)*int64(sound.channels))
	isAll, err := p.fill(buf)
	if err == nil {
		err = track.PlayStream(0)
	}
	if err != nil || isAll {
		close(p.done)
		return err
	}
	go p.supply(buf)
	return nil
}

// fill queues what is missing to soundAhead; isAll reports that everything is queued.
func (p *Playing) fill(buf []float32) (isAll bool, err error) {
	ahead := int(p.schedule.frameAt(soundAhead)) * p.schedule.channels
	for p.stream.Queued() < ahead {
		n := p.schedule.read(buf)
		if n == 0 {
			p.stream.Flush()
			return true, nil
		}
		if err := p.stream.Put(buf[:n]); err != nil {
			return false, err
		}
		p.put.Add(int64(n)) // after Put, so that Stop never counts what isn't queued as played
	}
	return false, nil
}

func (p *Playing) supply(buf []float32) {
	defer close(p.done)
	tick := time.NewTicker(soundRefill)
	defer tick.Stop()
	for {
		select {
		case <-p.stop:
			return
		case <-tick.C:
		}
		if isAll, err := p.fill(buf); err != nil || isAll {
			return
		}
	}
}

// endSupply tells the goroutine to end; it has at most one fill to finish.
func (p *Playing) endSupply() {
	select {
	case <-p.stop:
	default:
		close(p.stop)
	}
}

// free ends the sound now. The track and stream are destroyed once the goroutine is done with them, which is later when
// it is in the middle of a fill: the caller may be the main thread and does not wait for it.
func (p *Playing) free() {
	p.isFreed = true
	p.endSupply()
	p.track.Stop(0)
	select {
	case <-p.done:
		p.release()
	default:
		p.channel.releasing.Add(1)
		go func() {
			defer p.channel.releasing.Done()
			<-p.done
			p.release()
		}()
	}
}

func (p *Playing) release() {
	_ = p.track.SetStream(nil)
	p.track.Destroy()
	p.stream.Destroy()
}

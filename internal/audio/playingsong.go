package audio

import (
	"errors"
	"io"
	"log"
	"math"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	// songAhead is how many seconds are decoded ahead; it also covers a download's short stalls.
	songAhead = 2
	// songResume is how many must be there before a song starts, or goes on after its download fell behind.
	songResume = 0.5
	// songRest is too little left to start a track for.
	songRest = 0.01
	// songWait is how long the goroutine sleeps while it is far enough ahead.
	songWait = 20 * time.Millisecond
	// passesCap bounds the passes the position is worked out from: only those still queued matter.
	passesCap = 8
)

var (
	errHalted        = errors.New("audio: the song was stopped")
	errFormatChanged = errors.New("audio: a song came back in another format")
)

// songPass is where one pass through the file begins: at sample at of what is put, from second from of the file.
type songPass struct {
	at   int64
	from float64
}

// playingSong is a song on a track of its own. Its goroutine decodes ahead of what plays, opens the file again for each
// loop, so that loops have no gap, and starts the track; nobody has to look after it.
type playingSong struct {
	Song
	channel *MusicChannel
	asked   time.Time
	stop    chan struct{}

	mu    sync.Mutex
	track *mix.Track // nil once freed, as is out
	out   *mix.Stream
	rate  int
	ch    int
	// isOver means the track must not start again: it was stopped or fades out.
	isOver    bool
	isStarted bool
	put       int64
	passes    []songPass
	length    float64
}

func newPlayingSong(c *MusicChannel, song Song, track *mix.Track) *playingSong {
	return &playingSong{Song: song, channel: c, asked: time.Now(), stop: make(chan struct{}), track: track}
}

func (s *playingSong) setGain(gain float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.track != nil {
		s.track.SetGain(gain)
	}
}

func (s *playingSong) setLoop(start, end float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LoopStart, s.LoopEnd = start, end
}

func (s *playingSong) hasStarted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isStarted
}

// isGoingOn reports that it neither ended nor fades out.
func (s *playingSong) isGoingOn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.isOver
}

// halt silences it now; the goroutine frees the rest.
func (s *playingSong) halt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.stop:
		return
	default:
		close(s.stop)
	}
	s.isOver = true
	if s.track != nil {
		s.track.Stop(0)
	}
	s.Source.Close() // ends a read that waits for the download
}

func (s *playingSong) fadeOut(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.isOver {
		return
	}
	s.isOver = true
	if s.track != nil {
		s.track.Stop(int(d / time.Millisecond))
	}
}

func (s *playingSong) position() (pos, length float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.out == nil || len(s.passes) == 0 {
		return s.Start, s.length
	}
	played := s.put - int64(s.out.Queued())
	p := s.passes[0]
	for _, later := range s.passes {
		if later.at <= played {
			p = later
		}
	}
	return p.from + float64(max(0, played-p.at))/float64(s.rate*s.ch), s.length
}

func (s *playingSong) run() {
	err := s.play()
	s.mu.Lock()
	s.isOver = true
	s.track.Stop(0)
	_ = s.track.SetStream(nil)
	s.track.Destroy()
	s.track = nil
	if s.out != nil {
		s.out.Destroy()
		s.out = nil
	}
	s.mu.Unlock()
	s.Source.Close()
	if err != nil && !errors.Is(err, errHalted) {
		log.Printf("audio: music %q failed: %v", s.Name, err)
	}
	s.channel.ended(s)
}

func (s *playingSong) play() error {
	from := s.Start
	for isFirst := true; ; isFirst = false {
		dec, err := s.open(isFirst)
		if err != nil {
			return err
		}
		if isFirst && s.length > 0 {
			from = math.Mod(from, s.length)
		}
		frames, isSilent, err := s.pass(dec, from, isFirst && s.Start > 0)
		dec.Destroy()
		if err != nil {
			return err
		}
		if frames == 0 {
			return errNoSamples
		}
		switch {
		case isSilent && isFirst: // it ended before its start: that wraps, now that the length is known
			from = math.Mod(from+time.Since(s.asked).Seconds(), float64(frames)/float64(s.rate))
		case !s.Loop:
			s.out.Flush()
			return s.playOut()
		case isSilent: // it had no such second to loop to
			from = 0
		default:
			from, _ = s.loopPoints()
		}
	}
}

// open starts reading the file; the first time it learns the format and puts the stream on the track.
func (s *playingSong) open(isFirst bool) (*mix.Decoder, error) {
	dec, err := mix.NewDecoder(s.Source)
	if err != nil {
		return nil, s.haltedOr(err)
	}
	if !isFirst {
		if dec.Rate() != s.rate || dec.Channels() != s.ch {
			dec.Destroy()
			return nil, errFormatChanged
		}
		return dec, nil
	}
	out, err := s.channel.mixer.NewStream(dec.Rate(), dec.Channels())
	if err != nil {
		dec.Destroy()
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out, s.rate, s.ch, s.length = out, dec.Rate(), dec.Channels(), dec.Length()
	if err := s.track.SetStream(out); err != nil {
		dec.Destroy()
		return nil, err
	}
	return dec, nil
}

// haltedOr is err, or errHalted when it only comes from the file being closed.
func (s *playingSong) haltedOr(err error) error {
	select {
	case <-s.stop:
		return errHalted
	default:
		return err
	}
}

// pass plays the file from second from to its end or the loop end. keepsStep skips what decoding up to from takes too.
// frames is how much of the file there was, and isSilent reports that all of it was before from.
func (s *playingSong) pass(dec *mix.Decoder, from float64, keepsStep bool) (frames int64, isSilent bool, err error) {
	buf := make([]float32, decodeFrames*s.ch)
	isSilent = true
	for {
		n, decodeErr := dec.Decode(buf)
		if decodeErr != nil && !errors.Is(decodeErr, io.EOF) {
			return frames, isSilent, s.haltedOr(decodeErr)
		}
		got := int64(n / s.ch)
		begin, end := int64(0), got
		if isSilent {
			skip := from
			if keepsStep {
				skip += time.Since(s.asked).Seconds()
			}
			begin = min(got, max(0, int64(skip*float64(s.rate))-frames))
		}
		loopEnd := int64(0)
		if s.Loop {
			_, sec := s.loopPoints()
			loopEnd = int64(sec * float64(s.rate))
		}
		// One that is already behind is for the next pass.
		isLoopEnd := loopEnd > frames && loopEnd <= frames+got && (!isSilent || begin < loopEnd-frames)
		if isLoopEnd {
			end = loopEnd - frames
		}
		if begin < end {
			if isSilent {
				s.beginPass(float64(frames+begin) / float64(s.rate))
				isSilent = false
			}
			if err := s.putSamples(buf[begin*int64(s.ch) : end*int64(s.ch)]); err != nil {
				return frames, isSilent, err
			}
		} else if s.isSilenced() {
			return frames, isSilent, errHalted
		}
		frames += got
		if isLoopEnd {
			return frames, isSilent, nil
		}
		if errors.Is(decodeErr, io.EOF) {
			s.mu.Lock()
			s.length = float64(frames) / float64(s.rate)
			s.mu.Unlock()
			return frames, isSilent, nil
		}
	}
}

// loopPoints are the points to loop at; an end of 0 is the end of the file. As in DRO (draudiostream.cpp:319-329), one
// bad point leaves the other as it is.
func (s *playingSong) loopPoints() (start, end float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	start, end = s.LoopStart, s.LoopEnd
	if s.length > 0 && start >= s.length {
		start = 0
	}
	if end <= start {
		end = 0
	}
	return start, end
}

func (s *playingSong) beginPass(from float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.passes) == passesCap {
		s.passes = append(s.passes[:0], s.passes[1:]...)
	}
	s.passes = append(s.passes, songPass{at: s.put, from: from})
}

// putSamples queues samples once there is room, and starts the track when enough is queued.
func (s *playingSong) putSamples(samples []float32) error {
	for s.queued() > songAhead {
		if s.isSilenced() {
			return errHalted
		}
		time.Sleep(songWait)
	}
	if s.isSilenced() {
		return errHalted
	}
	s.mu.Lock()
	err := s.out.Put(samples)
	s.put += int64(len(samples))
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if s.queued() < songResume {
		return nil
	}
	return s.start()
}

// playOut plays what is queued to its end.
func (s *playingSong) playOut() error {
	for !s.isSilenced() {
		if s.queued() > songRest {
			if err := s.start(); err != nil {
				return err
			}
		} else if !s.track.Playing() {
			return nil
		}
		time.Sleep(songWait)
	}
	return errHalted
}

// queued is how many seconds are decoded but not yet played.
func (s *playingSong) queued() float64 { return float64(s.out.Queued()) / float64(s.rate*s.ch) }

// isSilenced reports that nothing more will be heard of it: it was halted, or has faded out.
func (s *playingSong) isSilenced() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isOver && !s.track.Playing()
}

// start plays the track if it doesn't: SDL3_mixer ends one that runs dry, when a download falls behind.
func (s *playingSong) start() error {
	s.mu.Lock()
	if s.isOver || s.track.Playing() {
		s.mu.Unlock()
		return nil
	}
	isFirst := !s.isStarted
	fadeIn := 0
	if isFirst {
		s.isStarted = true
		fadeIn = int(s.FadeIn / time.Millisecond)
	}
	err := s.track.PlayStream(fadeIn)
	s.mu.Unlock()
	if err == nil && isFirst {
		s.channel.started(s)
	}
	return err
}

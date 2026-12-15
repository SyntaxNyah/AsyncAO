package render

import (
	"log"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/audio"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

const (
	// musicFadeIn matches AO2's FADE_IN ramp (aomusicplayer.cpp:160).
	musicFadeIn = time.Second
	// musicFadeOut matches AO2's FADE_OUT ramp (aomusicplayer.cpp:141).
	musicFadeOut = 4 * time.Second
	// musicSwapSnapCap is above the tab ceiling, so every parked tab keeps a snapshot; the oldest is evicted on overflow.
	musicSwapSnapCap = 16
)

// songRequest is the music asked for while its file is on the way.
type songRequest struct {
	url  string
	loop bool
	// effects are the MUSIC_EFFECT flags of config.
	effects int
	// startSec is where to play from as of asked; 0 plays from the top.
	startSec float64
	asked    time.Time
}

// PlayMusic streams a track; a no-op if already playing, so a room rebuild doesn't restart it. // AssetType: Music
func (a *Audio) PlayMusic(url string, loop bool, effects int) { a.PlayMusicAt(url, loop, effects, 0) }

// PlayMusicAt is PlayMusic from a given second on, for resuming a tab's song. // AssetType: Music
func (a *Audio) PlayMusicAt(url string, loop bool, effects int, startSec float64) {
	if !a.enabled() {
		return
	}
	a.mu.Lock()
	if url == a.music.Current() {
		a.song = nil // whatever else is on the way came before this
		a.mu.Unlock()
		return
	}
	// The last song plays on during the download.
	a.song = &songRequest{url: url, loop: loop, effects: effects, startSec: startSec, asked: time.Now()}
	a.mu.Unlock()
	a.media.Get(assets.ExactKey(url, assets.AssetTypeMusic), media.Now, 0) // AssetType: Music
}

// StopMusic halts music and cancels any fetch; AO has no stop packet, so this is local.
func (a *Audio) StopMusic() {
	if !a.enabled() {
		return
	}
	a.mu.Lock()
	a.song = nil // it would start on arrival otherwise
	a.mu.Unlock()
	a.music.Stop()
}

// CurrentMusicURL is the live track's URL ("" = none), never one that is still to be fetched.
func (a *Audio) CurrentMusicURL() string {
	if !a.enabled() {
		return ""
	}
	return a.music.Current()
}

// MusicPlaying reports whether there is a live track.
func (a *Audio) MusicPlaying() bool { return a.CurrentMusicURL() != "" }

// MusicPosition is the live track's position and duration in seconds (0, 0 when none).
func (a *Audio) MusicPosition() (posSec, durSec float64) {
	if !a.enabled() {
		return 0, 0
	}
	return a.music.Position()
}

func (a *Audio) takeInSong(url string, file media.Stream) {
	a.mu.Lock()
	song := a.song
	isWanted := a.enabled() && song != nil && song.url == url
	if isWanted {
		a.song = nil
	}
	a.mu.Unlock()
	if !isWanted {
		file.Close()
		if a.enabled() {
			log.Printf("render: late music dropped for %q", url)
		}
		return
	}
	a.startMusic(*song, file)
}

// startMusic plays a song that has arrived, following AO2's effects (aomusicplayer.cpp:24-160).
func (a *Audio) startMusic(r songRequest, file media.Stream) {
	song := audio.Song{Name: r.url, Source: file, Loop: r.loop}
	if r.startSec > 0 {
		song.Start = r.startSec + time.Since(r.asked).Seconds()
	}
	if last := a.music.Current(); last != "" && last != r.url {
		pos, length := a.music.Position()
		if length > 0 {
			a.recordSwapSnap(last, pos, length, time.Now())
		}
		if r.effects&config.MusicFlagSyncPos != 0 {
			song.Start = pos
		}
	}
	if r.effects&config.MusicFlagFadeIn != 0 {
		song.FadeIn = musicFadeIn
	}
	if r.effects&config.MusicFlagFadeOut != 0 {
		song.FadeOutLast = musicFadeOut
	}
	if r.loop {
		a.mu.Lock()
		points := a.loops.of(r.url)
		a.mu.Unlock()
		song.LoopStart, song.LoopEnd = points.StartSec, points.EndSec
	}
	a.music.Play(song)
	if r.loop {
		a.requestLoopPoints(r.url, file)
	}
}

// musicSwapSnap is an outgoing track's position, duration and read time; the resume adds elapsed and wraps.
type musicSwapSnap struct {
	posSec float64
	durSec float64
	at     time.Time
}

// recordSwapSnap stores where the song of url was when another took its place.
func (a *Audio) recordSwapSnap(url string, posSec, durSec float64, at time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.swapSnaps[url]; !exists {
		if len(a.swapOrder) >= musicSwapSnapCap {
			delete(a.swapSnaps, a.swapOrder[0])
			a.swapOrder = a.swapOrder[1:]
		}
		a.swapOrder = append(a.swapOrder, url)
	}
	a.swapSnaps[url] = musicSwapSnap{posSec: posSec, durSec: durSec, at: at}
}

// SwappedOutSnap returns the snapshot for url; ok=false means the resume falls back to the wall-clock estimate.
func (a *Audio) SwappedOutSnap(url string) (posSec, durSec float64, at time.Time, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.swapSnaps[url]
	return s.posSec, s.durSec, s.at, ok
}

package render

import (
	"context"
	"log"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

const (
	// minLoopWindowSec is the shortest loop: a narrower one is a broken sidecar.
	minLoopWindowSec = 1.0

	// loopMetaCacheMaxAge is how long a missing sidecar stays cached (rule 6); new uploads must appear in a session.
	loopMetaCacheMaxAge = 5 * time.Minute

	// loopMetaCacheCap bounds the sidecar cache.
	loopMetaCacheCap = 256

	// loopFetchCap bounds concurrent sidecar fetches; past it a song plays without loop points.
	loopFetchCap = 4
	// loopHeaderBytes is read from a song's start to find its sample rate; it covers an MP3's ID3 tag in front.
	loopHeaderBytes = 256 << 10
)

// loopMeta holds a track's loop points or the fact that none exist, keyed by full music URL (rule 6).
type loopMeta struct {
	points    courtroom.LoopPoints // zero value when none found or fetch/parse failed
	found     bool                 // true = real points; false = conclusively missing
	fetchedAt time.Time            // when this entry was written; drives TTL expiry
}

// loopMetaResult is one finished sidecar fetch.
type loopMetaResult struct {
	url  string
	meta loopMeta
}

// loopPoints are what the songs' sidecar files say, and the fetches of them. Audio.mu guards meta and fetching.
type loopPoints struct {
	// fetch fetches one complete URL.
	fetch    func(ctx context.Context, url string) ([]byte, error)
	meta     map[string]loopMeta
	fetching map[string]struct{}
	results  chan loopMetaResult // holds one for each fetch, so that none waits
}

func newLoopPoints() loopPoints {
	return loopPoints{
		meta:     map[string]loopMeta{},
		fetching: map[string]struct{}{},
		results:  make(chan loopMetaResult, loopFetchCap),
	}
}

// of returns the known points for url that can be played: zero ones loop the whole file.
func (l *loopPoints) of(url string) courtroom.LoopPoints {
	p := l.meta[url].points // found can come without points, for a DRO .ini without loop keys
	if !p.HaveEnd {
		return courtroom.LoopPoints{}
	}
	if window := p.EndSec - p.StartSec; window > 0 && window < minLoopWindowSec {
		log.Printf("render: loop of %q refused: %.2fs to %.2fs is too short", url, p.StartSec, p.EndSec)
		return courtroom.LoopPoints{}
	}
	return p
}

func (l *loopPoints) store(result loopMetaResult) {
	if _, isReplacing := l.meta[result.url]; !isReplacing && len(l.meta) >= loopMetaCacheCap {
		// No order slice, so evict arbitrarily.
		for k := range l.meta {
			delete(l.meta, k)
			break
		}
	}
	l.meta[result.url] = result.meta
}

// requestLoopPoints fetches a looping song's sidecars in the background, unless they are known.
func (a *Audio) requestLoopPoints(url string, song media.Stream) {
	if !courtroom.HasLoopSidecars(url) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if meta, cached := a.loops.meta[url]; cached && time.Since(meta.fetchedAt) <= loopMetaCacheMaxAge {
		return
	}
	if _, isFetching := a.loops.fetching[url]; isFetching || len(a.loops.fetching) >= loopFetchCap {
		return
	}
	a.loops.fetching[url] = struct{}{}
	go func() {
		// The sample rate is in the header; a read of a stream closed meanwhile gives nothing, and 48 kHz is assumed.
		head := make([]byte, loopHeaderBytes)
		n, _ := song.ReadAt(head, 0)
		a.loops.results <- loopMetaResult{url: url, meta: fetchLoopMeta(a.ctx, a.loops.fetch, url, head[:n])}
	}()
}

// takeInLoop keeps a finished fetch and gives its points to the song, if it still plays.
func (a *Audio) takeInLoop(result loopMetaResult) {
	a.mu.Lock()
	delete(a.loops.fetching, result.url)
	a.loops.store(result)
	points := a.loops.of(result.url)
	a.mu.Unlock()
	if a.enabled() {
		a.music.SetLoop(result.url, points.StartSec, points.EndSec)
	}
}

// fetchLoopMeta fetches and parses a track's sidecars, off the render thread.
func fetchLoopMeta(ctx context.Context, fetch func(context.Context, string) ([]byte, error), url string, data []byte) loopMeta {
	// Both sidecar formats convert samples to seconds; Opus or unknown defaults to 48000 (best effort).
	sampleRate, ok := assets.SniffAudioSampleRate(data)
	if !ok {
		log.Printf("render: loop sidecar fetch for %q: sample rate sniff failed, defaulting to 48000 Hz", url)
		sampleRate = 48000
	} else {
		log.Printf("render: loop sidecar fetch for %q: sniffed sample rate = %d Hz", url, sampleRate)
	}

	// DRO .ini first (courtroom.DROLoopManifestURL), case-insensitive; a matching section wins over AO .txt.
	if droURL, ok := courtroom.DROLoopManifestURL(url); ok {
		if relPath, ok := courtroom.MusicRelPath(url); ok {
			droData, err := fetch(ctx, droURL)
			if err == nil && len(droData) > 0 {
				if droMeta, ok := courtroom.ParseDROLoopSidecar(droData, relPath, sampleRate); ok {
					// DRO play_once suppresses arming even when the wire said loop=true.
					if droMeta.PlayOnce {
						return loopMeta{found: true, fetchedAt: time.Now()}
					}
					return loopMeta{points: droMeta.Loop, found: true, fetchedAt: time.Now()}
				}
			}
		}
	}

	// AO .txt: same path with ".txt", reached only when DRO has no matching section.
	txtURL := url + ".txt"
	if data, err := fetch(ctx, txtURL); err == nil && len(data) > 0 {
		if points, ok := courtroom.ParseAOLoopSidecar(data, sampleRate); ok {
			return loopMeta{points: points, found: true, fetchedAt: time.Now()}
		}
	}

	return loopMeta{found: false, fetchedAt: time.Now()}
}

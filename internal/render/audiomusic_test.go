package render

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

const (
	testSong    = "http://cdn/base/sounds/music/song.opus"
	otherSong   = "http://cdn/base/sounds/music/other.opus"
	signedSong  = "https://cdn.example/song.opus?sig=abc"
	testSongSec = 8.0
	testSidecar = "seconds=true\nloop_start=1\nloop_end=3\n"
	testSlack   = 0.1
)

func request(a *Audio, url string, loop bool, effects int) {
	a.song = &songRequest{url: url, loop: loop, effects: effects, asked: time.Now()}
}

func arriveSong(a *Audio, url string, file media.Stream) {
	a.takeIn(assets.AudioAsset{Base: url, Stream: file, Type: assets.AssetTypeMusic})
}

// playSong asks for a song, lets it arrive and waits until its length is known, sec seconds into it.
func playSong(t *testing.T, a *Audio, url string, loop bool, effects int, sec float64) {
	t.Helper()
	request(a, url, loop, effects)
	arriveSong(a, url, silentSong(testSongSec))
	waitUntil(t, url+" is at its second", func() bool {
		pos, length := a.music.Position()
		if pos >= sec && length > 0 {
			return true
		}
		heard(t, a, testBlockSec)
		return false
	})
}

// sidecars answers every fetch with body, once released.
func sidecars(a *Audio, body string) (release func()) {
	gate := make(chan struct{})
	a.loops.fetch = func(ctx context.Context, _ string) ([]byte, error) {
		select {
		case <-gate:
			return []byte(body), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return func() { close(gate) }
}

func TestOnlyTheSongAskedForLastPlays(t *testing.T) {
	a := newTestAudio(t)
	request(a, otherSong, false, 0)
	request(a, testSong, false, 0)
	arriveSong(a, otherSong, silentSong(testSongSec))
	if a.MusicPlaying() {
		t.Fatalf("%q plays, which is no longer wanted", a.CurrentMusicURL())
	}
	arriveSong(a, testSong, silentSong(testSongSec))
	if a.CurrentMusicURL() != testSong {
		t.Fatalf("%q plays, want the song asked for last", a.CurrentMusicURL())
	}
	a.StopMusic()
	if a.MusicPlaying() {
		t.Error("it plays after StopMusic")
	}
}

// Asking for the live song neither fetches nor moves it: a tab that kept it going gets it back where it is.
func TestAskingForTheLiveSongLeavesItAlone(t *testing.T) {
	a := newTestAudio(t)
	playSong(t, a, testSong, false, 0, 1)
	request(a, otherSong, false, 0)
	a.PlayMusicAt(testSong, true, 0, testSongSec/2)
	if pos, _ := a.music.Position(); pos > testSongSec/2 {
		t.Errorf("it was moved to %.1fs", pos)
	}
	if a.song != nil {
		t.Errorf("%q would still take its place", a.song.url)
	}
}

func TestAStoppedRequestDoesNotPlay(t *testing.T) {
	a := newTestAudio(t)
	request(a, testSong, false, 0)
	a.StopMusic()
	arriveSong(a, testSong, silentSong(testSongSec))
	if a.MusicPlaying() {
		t.Error("it played")
	}
}

func TestASongThatIsReplacedRemembersWhereItWas(t *testing.T) {
	const playedSec = 1.0
	a := newTestAudio(t)
	playSong(t, a, testSong, false, 0, playedSec)
	playSong(t, a, otherSong, false, 0, 0)
	pos, length, _, ok := a.SwappedOutSnap(testSong)
	if !ok || math.Abs(pos-playedSec) > testSlack || math.Abs(length-testSongSec) > testSlack {
		t.Errorf("%.2fs of %.2fs (%v), want %.2fs of %.2fs", pos, length, ok, playedSec, testSongSec)
	}
}

func TestSyncPosStartsWhereTheLastSongIs(t *testing.T) {
	const playedSec = 2.0
	a := newTestAudio(t)
	playSong(t, a, testSong, false, 0, playedSec)
	request(a, otherSong, false, config.MusicFlagSyncPos)
	arriveSong(a, otherSong, silentSong(testSongSec))
	if pos, _ := a.music.Position(); pos < playedSec {
		t.Errorf("it starts at %.2fs, want %.2fs", pos, playedSec)
	}
}

// The time the download takes counts too, so a resumed song is where it would be had it played on.
func TestAResumedSongMakesUpForItsDownload(t *testing.T) {
	const start, download = 2.0, time.Second
	a := newTestAudio(t)
	a.song = &songRequest{url: testSong, startSec: start, asked: time.Now().Add(-download)}
	arriveSong(a, testSong, silentSong(testSongSec))
	if pos, _ := a.music.Position(); math.Abs(pos-start-download.Seconds()) > testSlack*2 {
		t.Errorf("it starts at %.2fs, want %.2fs", pos, start+download.Seconds())
	}
}

func TestLoopPointsReachTheSongWhenTheyArrive(t *testing.T) {
	a := newTestAudio(t)
	release := sidecars(a, testSidecar)
	request(a, testSong, true, 0)
	arriveSong(a, testSong, silentSong(testSongSec))
	if a.CurrentMusicURL() != testSong || len(a.loops.fetching) != 1 {
		t.Fatalf("%q plays with %d fetches, want the song at once and one fetch", a.CurrentMusicURL(), len(a.loops.fetching))
	}
	release()
	a.takeInLoop(<-a.loops.results)
	if p := a.loops.of(testSong); p.StartSec != 1 || p.EndSec != 3 {
		t.Fatalf("points %+v", p)
	}
	// The next play needs no fetch, as with an answer that there are none.
	a.StopMusic()
	request(a, testSong, true, 0)
	arriveSong(a, testSong, silentSong(testSongSec))
	if len(a.loops.fetching) != 0 {
		t.Error("known points were fetched again")
	}
}

func TestBrokenLoopPointsAreNotUsed(t *testing.T) {
	l := newLoopPoints()
	for name, test := range map[string]struct{ points, want courtroom.LoopPoints }{
		"fine":       {courtroom.LoopPoints{StartSec: 1, EndSec: 3, HaveEnd: true}, courtroom.LoopPoints{StartSec: 1, EndSec: 3, HaveEnd: true}},
		"no end":     {courtroom.LoopPoints{StartSec: 1}, courtroom.LoopPoints{}},
		"too narrow": {courtroom.LoopPoints{StartSec: 1, EndSec: 1.5, HaveEnd: true}, courtroom.LoopPoints{}},
	} {
		l.store(loopMetaResult{url: testSong, meta: loopMeta{found: true, points: test.points}})
		if got := l.of(testSong); got != test.want {
			t.Errorf("%s: %+v, want %+v", name, got, test.want)
		}
	}
}

func TestSidecarFetchesAreKeptFew(t *testing.T) {
	a := newTestAudio(t)
	sidecars(a, "")
	a.requestLoopPoints(signedSong, silentSong(1)) // a direct link has no sidecar to look for
	if len(a.loops.fetching) != 0 {
		t.Error("a signed link's sidecar was asked for")
	}
	for i := range loopFetchCap + 1 {
		a.requestLoopPoints(fmt.Sprint(testSong, i), silentSong(1))
	}
	if len(a.loops.fetching) != loopFetchCap {
		t.Errorf("%d fetches, want at most %d", len(a.loops.fetching), loopFetchCap)
	}
}

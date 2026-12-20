package assets

import (
	"fmt"
	"image/color"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

const (
	perfSpriteWidth   = 32
	perfSpriteHeight  = 24
	perfGIFFrames     = 3
	perfBurstSprites  = 196
	perfBurstSounds   = 2
	perfBurstImages   = perfBurstSprites + perfSpriteScenery
	perfMessageBurst  = perfBurstSprites + perfBurstSounds + perfSpriteScenery
	perfExpectedBurst = 200
	perfSpritePair    = 2
	perfSpriteScenery = 2
)

func quietPerfLogs(b *testing.B) {
	b.Helper()
	previous := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(previous) })
}

func BenchmarkDecodePNG_32x24(b *testing.B) {
	data := encodePNG(b, perfSpriteWidth, perfSpriteHeight, color.RGBA{R: 0x80, G: 0x40, B: 0x20, A: 0xff})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d, err := DecodeImage(data, true)
		if err != nil {
			b.Fatal(err)
		}
		d.Release()
	}
}

func BenchmarkDecodeGIF_8x8_3f(b *testing.B) {
	quietPerfLogs(b)
	data := encodeGIF(b, perfGIFFrames)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d, err := DecodeImage(data, true)
		if err != nil {
			b.Fatal(err)
		}
		d.Release()
	}
}

func BenchmarkDecoderPNG_32x24(b *testing.B) {
	data := encodePNG(b, perfSpriteWidth, perfSpriteHeight, color.RGBA{R: 0x80, G: 0x40, B: 0x20, A: 0xff})
	decoder := NewDecoder()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decoder.Decode(DecodeRequest{
			URL: "http://example.com/sprite.png", Data: data, Type: AssetTypeCharSprite, PlayAnimations: true,
			OnDone: func(_ string, d *Decoded, err error) {
				if err != nil {
					b.Fatal(err)
				}
				d.Release()
			},
		})
	}
}

func newPerfPipeline(b *testing.B, payload []byte, handler func(http.ResponseWriter, *http.Request, []byte)) (*testRig, *httptest.Server, *atomic.Int64) {
	b.Helper()
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		handler(w, r, payload)
	}))
	b.Cleanup(server.Close)
	rig := newRig(b, network.NewClientNotFoundTTL(0, netproxy.Direct()), false)
	return rig, server, &requests
}

func servePerfPayload(w http.ResponseWriter, _ *http.Request, payload []byte) {
	_, _ = w.Write(payload)
}

func takePerfImage(b *testing.B, rig *testRig) DecodedAsset {
	b.Helper()
	deadline := time.Now().Add(managerWait)
	for {
		if len(rig.pending) > 0 {
			d := rig.pending[0]
			rig.pending = rig.pending[1:]
			if d.Err != nil {
				b.Fatal(d.Err)
			}
			return d
		}
		rig.results.Take(func(d Delivery) {
			if d.final && (d.Asset != nil || d.Err != nil) {
				rig.pending = append(rig.pending, d.DecodedAsset)
			}
			rig.results.Done(d)
		})
		if len(rig.pending) > 0 {
			continue
		}
		if time.Now().After(deadline) {
			b.Fatal("no decoded image delivered")
		}
		runtime.Gosched()
	}
}

func waitPerfDisk(b *testing.B, rig *testRig, url string) {
	b.Helper()
	deadline := time.Now().Add(managerWait)
	for {
		if _, err := os.Stat(rig.disk.Path(url)); err == nil {
			return
		}
		if time.Now().After(deadline) {
			b.Fatal("disk write not adopted")
		}
		time.Sleep(time.Millisecond)
	}
}

func BenchmarkPipelineMemorySprite(b *testing.B) {
	payload := encodePNG(b, perfSpriteWidth, perfSpriteHeight, color.RGBA{G: 0xff, A: 0xff})
	rig, server, requests := newPerfPipeline(b, payload, servePerfPayload)
	key := ChainKey(server.URL+"/characters/phoenix/(a)normal", AssetTypeCharSprite)
	rig.media.Get(key, media.Now, 0, "normal") // AssetType: CharSprite
	warm := takePerfImage(b, rig)
	warm.Asset.Release()
	before := requests.Load()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rig.media.Get(key, media.Now, 0, "normal") // AssetType: CharSprite
		d := takePerfImage(b, rig)
		d.Asset.Release()
	}
	if got := requests.Load(); got != before {
		b.Fatalf("memory hits made %d web requests", got-before)
	}
}

func BenchmarkPipelineDiskSpritePNG(b *testing.B) {
	payload := encodePNG(b, perfSpriteWidth, perfSpriteHeight, color.RGBA{B: 0xff, A: 0xff})
	rig, server, requests := newPerfPipeline(b, payload, servePerfPayload)
	key := ChainKey(server.URL+"/characters/phoenix/(a)normal", AssetTypeCharSprite)
	rig.media.Get(key, media.Now, 0, "normal") // AssetType: CharSprite
	warm := takePerfImage(b, rig)
	url := warm.URL
	warm.Asset.Release()
	waitPerfDisk(b, rig, url)
	rig.t2.Remove(url)
	before := requests.Load()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rig.media.Get(key, media.Now, 0, "normal") // AssetType: CharSprite
		d := takePerfImage(b, rig)
		d.Asset.Release()
		b.StopTimer()
		rig.t2.Remove(d.URL)
		b.StartTimer()
	}
	if got := requests.Load(); got != before {
		b.Fatalf("disk hits made %d web requests", got-before)
	}
}

func BenchmarkPipelineMessageBurst200(b *testing.B) {
	payload := encodePNG(b, perfSpriteWidth, perfSpriteHeight, color.RGBA{R: 0xff, A: 0xff})
	rig, server, _ := newPerfPipeline(b, payload, func(w http.ResponseWriter, r *http.Request, data []byte) {
		if strings.Contains(r.URL.Path, "/bare/") && strings.Contains(r.URL.Path, "/(") {
			http.NotFound(w, r)
			return
		}
		servePerfPayload(w, r, data)
	})
	if perfMessageBurst != perfExpectedBurst {
		b.Fatal("burst constants no longer describe 200 requests")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		root := fmt.Sprintf("%s/burst/%d", server.URL, iteration)
		for i := 0; i < perfBurstSprites; i++ {
			emote := "(a)normal"
			if i%perfSpritePair != 0 {
				emote = "(b)normal"
			}
			spelling := "prefixed"
			if (i/perfSpritePair)%perfSpritePair == 0 {
				spelling = "bare"
			}
			prefix := fmt.Sprintf("%s/%s/%d", root, spelling, i)
			key := ChainKey(prefix+"/"+emote, AssetTypeCharSprite)
			rig.media.Get(key, media.Now, 0, prefix+"/normal") // AssetType: CharSprite
		}
		for i := 0; i < perfSpriteScenery; i++ {
			assetType := AssetTypeBackground
			if i != 0 {
				assetType = AssetTypeDeskOverlay
			}
			key := ChainKey(fmt.Sprintf("%s/scenery/%d", root, i), assetType)
			rig.media.Get(key, media.Now, 0) // AssetType: Background or DeskOverlay
		}
		for i := 0; i < perfBurstSounds; i++ {
			key := ChainKey(fmt.Sprintf("%s/sounds/%d", root, i), AssetTypeSFX)
			rig.media.Get(key, media.Now, 0) // AssetType: SFX
		}
		for range perfBurstImages {
			d := takePerfImage(b, rig)
			d.Asset.Release()
		}
		for range perfBurstSounds {
			select {
			case audio := <-rig.results.Audio():
				if len(audio.Data) == 0 {
					b.Fatal("empty sound delivered")
				}
			case <-time.After(managerWait):
				b.Fatal("sound not delivered")
			}
		}
	}
}

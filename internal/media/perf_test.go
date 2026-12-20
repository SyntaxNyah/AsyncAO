package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

const (
	perfCandidateOrigin  = "https://assets.example.com/"
	perfMusicBytes       = 32 << 10
	perfManifestFormats  = 2
	perfBenchmarkTimeout = 5 * time.Second
)

func BenchmarkCandidateBuild(b *testing.B) {
	key := Key{Place: PlaceServer, Path: perfCandidateOrigin + "characters/phoenix/(a)normal", Class: ClassEmote}
	name := key.Path
	b.Run("DefaultOrder", func(b *testing.B) {
		builder := NewCandidateBuilder()
		builder.Allow(perfCandidateOrigin, nil)
		b.ReportAllocs()
		var sink []File
		for i := 0; i < b.N; i++ {
			sink = builder.Build(key, name)
		}
		if len(sink) == 0 {
			b.Fatal("no candidates")
		}
	})
	b.Run("ManifestOrder", func(b *testing.B) {
		builder := NewCandidateBuilder()
		builder.Allow(perfCandidateOrigin, map[Class][]string{ClassEmote: {".webp", ".png"}})
		b.ReportAllocs()
		var sink []File
		for i := 0; i < b.N; i++ {
			sink = builder.Build(key, name)
		}
		if len(sink) != perfManifestFormats {
			b.Fatalf("got %d candidates", len(sink))
		}
	})
}

func BenchmarkDiskSourceHas(b *testing.B) {
	disk, err := cache.NewDiskCache(b.TempDir(), 0)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(disk.Close)
	source := NewDiskSource(disk)
	source.Adopt(nil)
	const url = File("https://assets.example.com/characters/phoenix/(a)normal.webp")
	b.Run("ScannedEmptyMiss", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if source.Has(url) != No {
				b.Fatal("empty disk index answered yes")
			}
		}
	})
	b.Run("SessionHit", func(b *testing.B) {
		source.Keep(url, []byte("sprite"))
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if source.Has(url) != Yes {
				b.Fatal("session disk entry missed")
			}
		}
	})
}

type perfFetcher func(context.Context, string) ([]byte, error)

func (f perfFetcher) Fetch(ctx context.Context, url string) ([]byte, error) { return f(ctx, url) }

func BenchmarkRemoteSourceAbsent(b *testing.B) {
	source := NewRemoteSource(context.Background(), perfFetcher(func(context.Context, string) ([]byte, error) {
		return nil, network.ErrAssetNotFound
	}), DefaultMissingTTL, time.Now)
	const url = File("https://assets.example.com/missing.webp")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := source.Data(url)
		if !IsAbsent(err) || !errors.Is(err, network.ErrAssetNotFound) {
			b.Fatalf("error = %v", err)
		}
	}
}

func BenchmarkHostOf(b *testing.B) {
	const file = File("https://assets.example.com/characters/phoenix/(a)normal.webp")
	b.ReportAllocs()
	var sink string
	for i := 0; i < b.N; i++ {
		sink = hostOf(file)
	}
	if sink != "assets.example.com" {
		b.Fatalf("host = %q", sink)
	}
}

type perfDownloader struct {
	track   []byte
	dir     string
	adopted chan string
}

func (d *perfDownloader) Fetch(context.Context, string) ([]byte, error) { return d.track, nil }

func (d *perfDownloader) Open(context.Context, string) (io.ReadCloser, int64, error) {
	return io.NopCloser(bytes.NewReader(d.track)), int64(len(d.track)), nil
}

func (d *perfDownloader) ReadRange(context.Context, string, int64, int64) ([]byte, error) {
	return nil, network.ErrNoRanges
}

func (d *perfDownloader) PartialFile() (*os.File, error) {
	return os.CreateTemp(d.dir, "*.tmp")
}

func (d *perfDownloader) Adopt(_, path string) { d.adopted <- path }

func BenchmarkMusicStreamOpenRead(b *testing.B) {
	downloader := &perfDownloader{
		track: bytes.Repeat([]byte("opus-page-bytes!"), perfMusicBytes/len("opus-page-bytes!")),
		dir:   b.TempDir(), adopted: make(chan string, 1),
	}
	source := NewRemoteSource(context.Background(), downloader, DefaultMissingTTL, time.Now)
	buffer := make([]byte, len(downloader.track))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stream, err := source.Open(File("https://assets.example.com/music/" + strconv.Itoa(i) + ".opus"))
		if err != nil {
			b.Fatal(err)
		}
		if _, err := stream.ReadAt(buffer, 0); err != nil {
			b.Fatal(err)
		}
		select {
		case <-downloader.adopted:
		case <-time.After(perfBenchmarkTimeout):
			b.Fatal("download not adopted")
		}
		if err := stream.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func waitPerfAsset(b *testing.B, asset *Asset) {
	b.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), perfBenchmarkTimeout)
	defer cancel()
	if err := asset.Wait(ctx); err != nil {
		b.Fatal(err)
	}
}

func BenchmarkManagerRepeatAsk(b *testing.B) {
	source := newFakeSource("memory")
	source.put("sprite", []byte("sprite-bytes"))
	manager := NewManager(Config{
		Chains:     map[Place]*Chain{PlaceServer: NewChain(Entry{Source: source})},
		Candidates: oneFile,
	})
	b.Cleanup(manager.Close)
	key := Key{Place: PlaceServer, Path: "sprite", Kind: KindRaw, Class: ClassExact}
	asset := manager.Get(key, Now, 0)
	waitPerfAsset(b, asset)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := manager.Get(key, Now, 0); got != asset {
			b.Fatal("repeat ask returned another Asset")
		}
	}
}

func BenchmarkManagerMemoryReload(b *testing.B) {
	source := newFakeSource("memory")
	source.put("sprite", []byte("sprite-bytes"))
	manager := NewManager(Config{
		Chains:     map[Place]*Chain{PlaceServer: NewChain(Entry{Source: source})},
		Candidates: oneFile,
	})
	b.Cleanup(manager.Close)
	key := Key{Place: PlaceServer, Path: "sprite", Kind: KindRaw, Class: ClassExact}
	asset := manager.Get(key, Now, 0)
	waitPerfAsset(b, asset)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager.Forget(key)
		asset = manager.Get(key, Now, 0)
		waitPerfAsset(b, asset)
		if !asset.Ready() {
			b.Fatalf("state = %v", asset.State())
		}
	}
}

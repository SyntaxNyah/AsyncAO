package assets

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync/atomic"

	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

// Fetcher is a byte source: the network client, or a replay archive's folder.
type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// Web is the only way assets leave for the network, so every path respects the offline block. A bundled replay's
// folder answers before it.
type Web struct {
	client Fetcher
	// offline blocks every fetch; caches and folders still read, and nothing is learned as missing.
	offline atomic.Bool
	// archive is set by the interface and read by workers.
	archive atomic.Pointer[LocalFetcher]
	fetched atomic.Int64
}

// NewWeb asks through client, the network client or a fake in tests.
func NewWeb(client Fetcher) *Web { return &Web{client: client} }

// SetOffline opens or closes the network block.
func (w *Web) SetOffline(on bool) { w.offline.Store(on) }

// Offline reports the network block's state, so that one who closes the network for a while can restore it.
func (w *Web) Offline() bool { return w.offline.Load() }

// SetArchive asks folder first during a bundled replay; nil ends that.
func (w *Web) SetArchive(folder *LocalFetcher) { w.archive.Store(folder) }

// Fetched counts the files fetched this session.
func (w *Web) Fetched() int64 { return w.fetched.Load() }

// archiveServes reports whether a bundled replay's folder owns url's origin.
func (w *Web) archiveServes(url string) bool {
	folder := w.archive.Load()
	return folder != nil && strings.HasPrefix(url, folder.BaseURL())
}

// Fetch reads a whole file.
func (w *Web) Fetch(ctx context.Context, url string) ([]byte, error) {
	data, err := w.fetch(ctx, url)
	if err == nil {
		w.fetched.Add(1)
	}
	return data, err
}

func (w *Web) fetch(ctx context.Context, url string) ([]byte, error) {
	// Above the offline check on purpose: archive reads are disk, not network.
	if folder := w.archive.Load(); folder != nil {
		if data, err := folder.Fetch(ctx, url); err == nil && len(data) > 0 {
			return data, nil
		}
	}
	// A local:// URL the folders and the archive could not answer is absent, never a network request.
	if strings.HasPrefix(url, LocalScheme) || w.offline.Load() {
		return nil, network.ErrAssetNotFound
	}
	return w.client.Fetch(ctx, url)
}

// streamer is an HTTP client that hands a body over as it arrives, as *network.Client does.
type streamer interface {
	Open(ctx context.Context, url string) (*network.Body, error)
	ReadRange(ctx context.Context, url string, from, n int64) ([]byte, error)
}

// Open is Fetch for a body read as it arrives; a replay archive or a client that can't stream answers whole.
func (w *Web) Open(ctx context.Context, url string) (io.ReadCloser, int64, error) {
	s, ok := w.client.(streamer)
	if !ok || w.archiveServes(url) || w.offline.Load() || strings.HasPrefix(url, LocalScheme) {
		data, err := w.Fetch(ctx, url)
		if err != nil {
			return nil, 0, err
		}
		return io.NopCloser(bytes.NewReader(data)), int64(len(data)), nil
	}
	body, err := s.Open(ctx, url)
	if err != nil {
		return nil, 0, err
	}
	w.fetched.Add(1)
	return body, body.Size, nil
}

// ReadRange fetches one span when the client can; without it, reads of a track's end wait for its download.
func (w *Web) ReadRange(ctx context.Context, url string, from, n int64) ([]byte, error) {
	if s, ok := w.client.(streamer); ok && !w.offline.Load() {
		return s.ReadRange(ctx, url, from, n)
	}
	return nil, network.ErrNoRanges
}

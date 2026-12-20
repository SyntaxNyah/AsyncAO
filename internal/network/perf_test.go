package network

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
)

const (
	perfWebPayloadBytes     = 4 << 10
	perfSingleflightCallers = 200
)

func newPerfWebServer(b *testing.B, payload []byte) *httptest.Server {
	b.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	b.Cleanup(server.Close)
	return server
}

func BenchmarkFetchWebMiss(b *testing.B) {
	payload := make([]byte, perfWebPayloadBytes)
	server := newPerfWebServer(b, payload)
	client := NewClientNotFoundTTL(0, netproxy.Direct())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		url := server.URL + "/sprite.webp?miss=" + strconv.Itoa(i)
		data, err := client.Fetch(context.Background(), url)
		if err != nil {
			b.Fatal(err)
		}
		if len(data) != len(payload) {
			b.Fatalf("read %d bytes, want %d", len(data), len(payload))
		}
	}
}

func BenchmarkFetchNotFoundWebMiss(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	b.Cleanup(server.Close)
	client := NewClientNotFoundTTL(0, netproxy.Direct())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		url := server.URL + "/missing.webp?miss=" + strconv.Itoa(i)
		if _, err := client.Fetch(context.Background(), url); !errors.Is(err, ErrAssetNotFound) {
			b.Fatalf("error = %v", err)
		}
	}
}

func BenchmarkFetchSingleflight200(b *testing.B) {
	payload := make([]byte, perfWebPayloadBytes)
	server := newPerfWebServer(b, payload)
	client := NewClientNotFoundTTL(0, netproxy.Direct())
	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		url := fmt.Sprintf("%s/sprite.webp?burst=%d", server.URL, iteration)
		var wg sync.WaitGroup
		wg.Add(perfSingleflightCallers)
		errs := make(chan error, perfSingleflightCallers)
		for range perfSingleflightCallers {
			go func() {
				defer wg.Done()
				data, err := client.Fetch(context.Background(), url)
				if err == nil && len(data) != len(payload) {
					err = fmt.Errorf("read %d bytes, want %d", len(data), len(payload))
				}
				errs <- err
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkOpenMusicStream(b *testing.B) {
	payload := make([]byte, perfWebPayloadBytes)
	server := newPerfWebServer(b, payload)
	client := NewClientNotFoundTTL(0, netproxy.Direct())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		url := server.URL + "/music/track.opus?open=" + strconv.Itoa(i)
		body, err := client.Open(context.Background(), url)
		if err != nil {
			b.Fatal(err)
		}
		if err := body.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

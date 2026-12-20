package network

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/netproxy"
)

func TestSingleflightCollapsesConcurrentFetches(t *testing.T) {
	var upstream atomic.Int64
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstream.Add(1)
		<-release // hold every waiter on one in-flight request
		fmt.Fprint(w, "sprite-bytes")
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	const callers = 32
	var wg sync.WaitGroup
	results := make([][]byte, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = c.Fetch(context.Background(), srv.URL+"/characters/phoenix/(a)normal.webp")
		}(i)
	}
	// Give every goroutine time to join the flight, then release the one
	// upstream request.
	time.Sleep(100 * time.Millisecond)
	close(release)
	wg.Wait()

	if got := upstream.Load(); got != 1 {
		t.Errorf("upstream requests = %d, want exactly 1 (singleflight)", got)
	}
	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d error: %v", i, errs[i])
		}
		if string(results[i]) != "sprite-bytes" {
			t.Errorf("caller %d got %q", i, results[i])
		}
	}
}

// TestFetchSendsIdentifiableUserAgent pins the asset-fetch identity: Go's
// default "Go-http-client" UA trips WAF bot filters on real mirrors and
// hides the client from server access logs — every fetch identifies as
// AsyncAO/<version> instead.
func TestFetchSendsIdentifiableUserAgent(t *testing.T) {
	var got atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Get("User-Agent"))
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()
	c := NewClientNotFoundTTL(0, netproxy.Direct())
	if _, err := c.Fetch(context.Background(), srv.URL+"/a.webp"); err != nil {
		t.Fatal(err)
	}
	ua, _ := got.Load().(string)
	if !strings.HasPrefix(ua, "AsyncAO/") {
		t.Errorf("User-Agent = %q, want an AsyncAO/... identity", ua)
	}
}

// TestFetchSendsNoOriginOrReferer pins that asset fetches carry no Origin or Referer
// headers: the Origin override is gone, so only the client's own identity goes out.
func TestFetchSendsNoOriginOrReferer(t *testing.T) {
	headers := make(chan http.Header, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers <- r.Header.Clone()
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()
	c := NewClientNotFoundTTL(0, netproxy.Direct())
	if _, err := c.Fetch(context.Background(), srv.URL+"/a.webp"); err != nil {
		t.Fatal(err)
	}
	h := <-headers
	if o := h.Get("Origin"); o != "" {
		t.Errorf("asset fetch sent Origin %q, want none", o)
	}
	if r := h.Get("Referer"); r != "" {
		t.Errorf("asset fetch sent Referer %q, want none", r)
	}
}

// TestFetchRetriesTransient pins the bounded transient retry (live report: a
// flaky mirror behind Cloudflare answered intermittent 522s and every hiccup
// surfaced as a missing asset): one 5xx followed by a 200 recovers within a
// single Fetch, a definitive 404 never retries, and a persistently sick
// origin stops after exactly transientFetchAttempts tries.
func TestFetchRetriesTransient(t *testing.T) {
	var upstream atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/flaky.webp" && upstream.Add(1) == 1:
			w.WriteHeader(http.StatusBadGateway) // first try: origin hiccup
		case r.URL.Path == "/flaky.webp":
			fmt.Fprint(w, "recovered-bytes")
		case r.URL.Path == "/missing.webp":
			upstream.Add(1)
			http.NotFound(w, r)
		default:
			upstream.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	data, err := c.Fetch(context.Background(), srv.URL+"/flaky.webp")
	if err != nil || string(data) != "recovered-bytes" {
		t.Fatalf("flaky fetch = %q, %v — want recovery on the bounded retry", data, err)
	}
	if got := upstream.Load(); got != 2 {
		t.Errorf("flaky upstream requests = %d, want 2 (one retry)", got)
	}

	upstream.Store(0)
	if _, err := c.Fetch(context.Background(), srv.URL+"/missing.webp"); !errors.Is(err, ErrAssetNotFound) {
		t.Fatalf("missing fetch err = %v, want ErrAssetNotFound", err)
	}
	if got := upstream.Load(); got != 1 {
		t.Errorf("404 upstream requests = %d, want 1 (definitive, no retry)", got)
	}

	upstream.Store(0)
	c2 := NewClientNotFoundTTL(0, netproxy.Direct()) // fresh backoff state: the sick-origin case stands alone
	if _, err := c2.Fetch(context.Background(), srv.URL+"/sick.webp"); err == nil {
		t.Fatal("persistently sick origin must still error")
	}
	if got := upstream.Load(); got != transientFetchAttempts {
		t.Errorf("sick upstream requests = %d, want %d (bounded)", got, transientFetchAttempts)
	}
}

func TestNotFoundCachedWithinTTL(t *testing.T) {
	var upstream atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstream.Add(1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	url := srv.URL + "/characters/edgeworth/(a)missing.webp"

	_, firstErr := c.Fetch(context.Background(), url)
	if !errors.Is(firstErr, ErrAssetNotFound) {
		t.Fatalf("first fetch err = %v, want ErrAssetNotFound", firstErr)
	}
	if got, want := firstErr.Error(), ErrAssetNotFound.Error()+": "+url; got != want {
		t.Fatalf("first fetch message = %q, want %q", got, want)
	}
	for i := 0; i < 10; i++ {
		_, err := c.Fetch(context.Background(), url)
		if !errors.Is(err, ErrAssetNotFound) {
			t.Fatalf("repeat fetch err = %v, want ErrAssetNotFound", err)
		}
		if i == 0 {
			if got, want := err.Error(), ErrAssetNotFound.Error()+": "+url+" (cached)"; got != want {
				t.Fatalf("cached fetch message = %q, want %q", got, want)
			}
		}
	}
	if got := upstream.Load(); got != 1 {
		t.Errorf("upstream requests = %d, want 1 (cached 404 must not re-probe)", got)
	}
	if s := c.Stats(); s.Cached404s != 10 {
		t.Errorf("Cached404s = %d, want 10", s.Cached404s)
	}
}

func TestNotFoundTTLExpires(t *testing.T) {
	var upstream atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstream.Add(1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	const ttl = 50 * time.Millisecond
	c := newClient(DefaultRequestTimeout, ttl, netproxy.Direct())
	url := srv.URL + "/sounds/blips/missing.opus"

	_, _ = c.Fetch(context.Background(), url)
	time.Sleep(4 * ttl)
	_, _ = c.Fetch(context.Background(), url)
	if got := upstream.Load(); got != 2 {
		t.Errorf("upstream requests = %d, want 2 (TTL must expire)", got)
	}
}

func TestForgetNotFoundAllowsImmediateRetry(t *testing.T) {
	var upstream atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstream.Add(1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	url := srv.URL + "/x.webp"
	_, _ = c.Fetch(context.Background(), url)
	c.ForgetNotFound(url)
	_, _ = c.Fetch(context.Background(), url)
	if got := upstream.Load(); got != 2 {
		t.Errorf("upstream requests = %d, want 2 after ForgetNotFound", got)
	}
}

func TestFetchKnownAndUnknownContentLength(t *testing.T) {
	payload := []byte("0123456789abcdef")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/known":
			w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
			w.Write(payload)
		case "/chunked":
			w.(http.Flusher).Flush() // force chunked: no Content-Length
			w.Write(payload)
		}
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	for _, path := range []string{"/known", "/chunked"} {
		got, err := c.Fetch(context.Background(), srv.URL+path)
		if err != nil {
			t.Fatalf("Fetch(%s): %v", path, err)
		}
		if string(got) != string(payload) {
			t.Errorf("Fetch(%s) = %q, want %q", path, got, payload)
		}
	}
}

func TestCallerCancellationDoesNotKillSharedFetch(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		fmt.Fprint(w, "slow-asset")
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	url := srv.URL + "/slow.webp"

	impatient, cancel := context.WithCancel(context.Background())
	impatientErr := make(chan error, 1)
	go func() {
		_, err := c.Fetch(impatient, url)
		impatientErr <- err
	}()

	patientResult := make(chan []byte, 1)
	go func() {
		data, err := c.Fetch(context.Background(), url)
		if err != nil {
			t.Errorf("patient caller failed: %v", err)
		}
		patientResult <- data
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-impatientErr; !errors.Is(err, context.Canceled) {
		t.Errorf("impatient caller err = %v, want context.Canceled", err)
	}

	close(release)
	select {
	case data := <-patientResult:
		if string(data) != "slow-asset" {
			t.Errorf("patient caller got %q", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("patient caller never completed; cancellation killed the shared fetch")
	}
}

func TestHostBackoffAfterFailure(t *testing.T) {
	// Dead listener: connection refused immediately.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := srv.URL
	srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	if _, err := c.Fetch(context.Background(), deadURL+"/a.webp"); err == nil {
		t.Fatal("fetch against dead server succeeded?")
	}
	_, err := c.Fetch(context.Background(), deadURL+"/b.webp")
	if !errors.Is(err, ErrHostBackingOff) {
		t.Errorf("second fetch err = %v, want ErrHostBackingOff", err)
	}
}

func TestBackoffClearsOnSuccess(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			panic(http.ErrAbortHandler) // aborts the connection mid-response
		}
		fmt.Fprint(w, "recovered")
	}))
	defer srv.Close()

	c := NewClientNotFoundTTL(0, netproxy.Direct())
	url := srv.URL + "/x.webp"
	if _, err := c.Fetch(context.Background(), url); err == nil {
		t.Fatal("expected first fetch to fail")
	}

	// Manually clear the window (as time passing would) and recover.
	fail.Store(false)
	c.recordSuccess(hostOf(url))
	data, err := c.Fetch(context.Background(), url)
	if err != nil {
		t.Fatalf("fetch after recovery: %v", err)
	}
	if string(data) != "recovered" {
		t.Errorf("got %q", data)
	}
}

// TestBackoffBurstStaysFirstTier pins #41: a concurrent burst of failures on
// one host (16 workers timing out on a 2s CDN blip) must count as ONE failure,
// not 16 — otherwise the delay formula saturates at backoffMax instantly and
// blanks the whole server's assets for 30s. The loop runs well inside the
// first-tier window (backoffBase = 500ms), so it is deterministic.
func TestBackoffBurstStaysFirstTier(t *testing.T) {
	c := NewClientNotFoundTTL(0, netproxy.Direct())
	const host = "cdn.example.com"
	const burst = 32 // more than the 16 workers, to be sure
	for i := 0; i < burst; i++ {
		c.recordFailure(host)
	}
	b := c.backoffFor(host)
	b.mu.Lock()
	failures := b.failures
	until := b.until
	b.mu.Unlock()
	if failures != 1 {
		t.Errorf("burst of %d failures counted as %d, want 1 (window not collapsing bursts)", burst, failures)
	}
	// The armed window must be the first tier (~backoffBase), nowhere near the
	// saturated cap.
	got := time.Until(until)
	if got > backoffBase+50*time.Millisecond {
		t.Errorf("first-tier window = %v, want ~%v (delay saturated under the burst)", got, backoffBase)
	}
}

// TestBackoffClimbsAcrossWindows checks a genuinely-down host still escalates:
// a failure AFTER the window has elapsed increments the tier.
func TestBackoffClimbsAcrossWindows(t *testing.T) {
	c := NewClientNotFoundTTL(0, netproxy.Direct())
	const host = "down.example.com"
	c.recordFailure(host) // tier 1
	b := c.backoffFor(host)
	// Simulate the first window fully elapsing (as real time would), then fail
	// again — this must be a NEW window at tier 2, not a same-window extend.
	b.mu.Lock()
	b.until = time.Now().Add(-time.Millisecond)
	b.mu.Unlock()
	c.recordFailure(host) // tier 2
	b.mu.Lock()
	failures := b.failures
	b.mu.Unlock()
	if failures != 2 {
		t.Errorf("failure after window elapsed = tier %d, want 2 (host not escalating)", failures)
	}
}

func TestHostOf(t *testing.T) {
	cases := map[string]string{
		"http://example.com/a/b.webp": "example.com",
		"https://example.com:8443/a":  "example.com:8443",
		"http://10.0.0.1:8080/x?q=1":  "10.0.0.1:8080",
		"http://host":                 "host",
		"not-a-url":                   "",
		"https://h.example.org#frag":  "h.example.org",
	}
	for in, want := range cases {
		if got := hostOf(in); got != want {
			t.Errorf("hostOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDNSPreResolveCachesLocalhost(t *testing.T) {
	d := newDNSCache()
	d.preResolve(context.Background(), "localhost")
	addrs, stale, found := d.lookup("localhost")
	if !found || len(addrs) == 0 {
		t.Skip("localhost did not resolve in this environment")
	}
	if stale {
		t.Error("fresh entry reported stale")
	}
}

// TestAdaptiveDeadlineFromHostLatency pins the per-host deadline: 8 x the host's TTFB EWMA, held
// between the 2 s floor and the global request timeout. The sample is chosen so the result sits
// between the floor and the ceiling.
func TestAdaptiveDeadlineFromHostLatency(t *testing.T) {
	c := newClient(DefaultRequestTimeout, NotFoundCacheTTL, netproxy.Direct())
	const host = "assets.example"
	c.observeLatency(host, 500*time.Millisecond)

	if got := c.adaptiveTimeout(host); got != 4*time.Second {
		t.Fatalf("deadline = %v, want 4s (8 x 500ms)", got)
	}
	// A sample too short for the multiple still gets the floor.
	fast := &hostLatency{}
	fast.ewmaNs.Store(int64(time.Millisecond))
	c.hostLat.Store("fast.example", fast)
	if got := c.adaptiveTimeout("fast.example"); got != adaptiveTimeoutFloor {
		t.Errorf("fast-host deadline = %v, want the %v floor", got, adaptiveTimeoutFloor)
	}
	// A sample that would push the deadline past the global cap gets the cap.
	slow := &hostLatency{}
	slow.ewmaNs.Store(int64(10 * time.Second))
	c.hostLat.Store("slow.example", slow)
	if got := c.adaptiveTimeout("slow.example"); got != DefaultRequestTimeout {
		t.Errorf("slow-host deadline = %v, want the %v global cap", got, DefaultRequestTimeout)
	}

	// The global TTFB EWMA (cold-load profiling) folded the sample too.
	if got := c.AvgTTFB(); got != 500*time.Millisecond {
		t.Errorf("AvgTTFB = %v, want the single 500ms sample", got)
	}
}

// TestTransportMusicTimeoutProfile pins the slow-host music timeout profile so a
// future "tuning" can't silently re-tighten it. Catbox.moe-class hosts are slow at
// every phase — TLS handshake, time-to-first-byte, and body transfer — so the
// handshake and header budgets must both match DefaultRequestTimeout, and the body
// budget must be far larger. Fast hosts are still cut by the request context's 2s
// adaptive floor, so these generous ceilings cost them nothing.
func TestTransportMusicTimeoutProfile(t *testing.T) {
	c := NewClientNotFoundTTL(0, netproxy.Direct())
	tr := &http.Transport{TLSClientConfig: &tls.Config{}}
	tuneAssetTransport(tr)
	if tr.TLSHandshakeTimeout != defaultTLSHandshakeTimeout {
		t.Errorf("TLSHandshakeTimeout = %v, want %v", tr.TLSHandshakeTimeout, defaultTLSHandshakeTimeout)
	}
	if tr.ResponseHeaderTimeout != defaultResponseHeaderTimeout {
		t.Errorf("ResponseHeaderTimeout = %v, want %v", tr.ResponseHeaderTimeout, defaultResponseHeaderTimeout)
	}
	if c.bodyBudget != bodyTransferBudget {
		t.Errorf("bodyBudget = %v, want %v", c.bodyBudget, bodyTransferBudget)
	}
	// The handshake and header ceilings must match the request deadline: a
	// handshake/header budget that undercuts it is exactly the catbox bug
	// ("TLS handshake timeout" / "fetching … deadline exceeded").
	if defaultTLSHandshakeTimeout != DefaultRequestTimeout || defaultResponseHeaderTimeout != DefaultRequestTimeout {
		t.Errorf("handshake/header timeouts (%v / %v) must match DefaultRequestTimeout (%v)",
			defaultTLSHandshakeTimeout, defaultResponseHeaderTimeout, DefaultRequestTimeout)
	}
}

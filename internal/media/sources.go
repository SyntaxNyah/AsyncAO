package media

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
)

// DiskSource answers from an index of the cache's file names, so once the index is scanned a miss never touches the
// disk.
type DiskSource struct {
	disk  *cache.DiskCache
	index map[string]struct{} // hashes found by the startup scan
	urls  map[File]struct{}   // full URLs indexed during this session
	// scanned is set by the first Adopt; before it, a file outside the index may still be on disk.
	scanned bool
}

// NewDiskSource starts with an empty index; Adopt fills it from ScanDiskIndex.
func NewDiskSource(disk *cache.DiskCache) *DiskSource {
	return &DiskSource{disk: disk, index: map[string]struct{}{}, urls: map[File]struct{}{}}
}

// ScanDiskIndex lists a cache's entries by walking its folders, so it belongs on a long job.
func ScanDiskIndex(root string) ([]string, error) {
	var keys []string
	err := filepath.WalkDir(root, func(_ string, e fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if !e.IsDir() {
			keys = append(keys, e.Name())
		}
		return nil
	})
	return keys, err
}

// Adopt adds scanned entries to the index, on the Manager's goroutine.
func (s *DiskSource) Adopt(keys []string) {
	for _, k := range keys {
		s.add(k)
	}
	s.scanned = true
}

// Keep queues bytes for the disk writer and indexes them; a dropped write heals through a failed read.
func (s *DiskSource) Keep(f File, data []byte) {
	s.disk.Put(string(f), data)
	s.addURL(f)
}

// Index adds a file the cache got without Keep, such as an adopted download, on the Manager's goroutine.
func (s *DiskSource) Index(f File) { s.addURL(f) }

// room starts both indexes over at their shared cap, which only costs repeat requests.
func (s *DiskSource) room() {
	if len(s.index)+len(s.urls) >= diskIndexCap {
		clear(s.index)
		clear(s.urls)
	}
}

func (s *DiskSource) add(key string) {
	s.room()
	s.index[key] = struct{}{}
}

func (s *DiskSource) addURL(f File) {
	s.room()
	s.urls[f] = struct{}{}
}

// Has answers from the index; until the first scan lands, a file outside it is Unknown, so the disk is asked before
// the web.
func (s *DiskSource) Has(f File) Answer {
	if _, ok := s.urls[f]; ok {
		return Yes
	}
	if !s.scanned {
		return Unknown
	}
	if len(s.index) == 0 {
		return No
	}
	if _, ok := s.index[cache.Key(string(f))]; ok {
		return Yes
	}
	return No
}

// Data reads the file on a Disk worker.
func (s *DiskSource) Data(f File) ([]byte, error) {
	if d, ok := s.disk.Get(string(f)); ok {
		return d, nil
	}
	return nil, ErrAbsent
}

// Open opens the cached file in place on a Disk worker.
func (s *DiskSource) Open(f File) (Stream, error) {
	st, err := FileStream(s.disk.Path(string(f)))
	if err != nil || st.Size() == 0 {
		if st != nil {
			st.Close()
		}
		return nil, ErrAbsent
	}
	return st, nil
}

// Observe drops an entry whose read failed, so a stale index heals itself.
func (s *DiskSource) Observe(f File, _ []byte, err error) {
	if err != nil {
		delete(s.urls, f)
		if len(s.index) > 0 {
			delete(s.index, cache.Key(string(f)))
		}
	}
}

// Size reports the indexed entries.
func (s *DiskSource) Size() Contents {
	entries := len(s.index) + len(s.urls)
	if len(s.index) > 0 {
		for f := range s.urls {
			if _, ok := s.index[cache.Key(string(f))]; ok {
				entries-- // a startup-scanned file indexed again this session is still one file
			}
		}
	}
	return Contents{Name: "disk", Entries: entries}
}

// Fetcher is what a RemoteSource needs from an HTTP client.
type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

const (
	// HostStartWorkers is what a host gets until it answers, so its first request tests it.
	HostStartWorkers = 1
	// HostAnsweredWorkers is what a host gets once it has answered at all; it matches the HTTP client's connection limit.
	HostAnsweredWorkers = 16
	// remoteIndexCap bounds each table; past it the table starts over, which only costs repeat requests.
	remoteIndexCap = 1 << 20
	// diskIndexCap bounds the scanned and session disk indexes together; eviction only heals through a failed read.
	diskIndexCap = 1 << 20
)

// RemoteSource is the remote index and the query behind it: a table of files known to exist and known to be missing.
type RemoteSource struct {
	fetch      Fetcher
	ctx        context.Context
	clock      func() time.Time
	missingTTL time.Duration
	exists     map[File]struct{}
	missing    map[File]time.Time
	answered   map[string]bool
	// listed, walks and refused are character mapping's (charmap.go): folders by decoded URL, character walks by
	// decoded root, and hosts that answered a folder with no listing this session.
	listed  map[string]*listedFolder
	walks   map[string]*walk
	refused map[string]bool
	// slots bounds the downloads running at once, MaxDownloads.
	slots chan struct{}
}

// NewRemoteSource asks through fetch.
func NewRemoteSource(ctx context.Context, fetch Fetcher, missingTTL time.Duration, clock func() time.Time) *RemoteSource {
	return &RemoteSource{fetch: fetch, ctx: ctx, clock: clock, missingTTL: missingTTL,
		exists: map[File]struct{}{}, missing: map[File]time.Time{}, answered: map[string]bool{},
		listed: map[string]*listedFolder{}, walks: map[string]*walk{}, refused: map[string]bool{},
		slots: make(chan struct{}, MaxDownloads)}
}

// Has answers from the tables and the character maps; a file neither proves is Unknown, and only that costs a request.
func (s *RemoteSource) Has(f File) Answer {
	if _, ok := s.exists[f]; ok {
		return Yes
	}
	if at, ok := s.missing[f]; ok {
		if s.clock().Sub(at) < s.missingTTL {
			return No
		}
		delete(s.missing, f)
	}
	if s.mapAbsent(f) {
		return No
	}
	return Unknown
}

// Data asks the host on a Network worker.
func (s *RemoteSource) Data(f File) ([]byte, error) {
	data, err := s.fetch.Fetch(s.ctx, string(f))
	if errors.Is(err, network.ErrAssetNotFound) {
		return nil, wrapAbsent(err)
	}
	return data, err
}

// Open downloads the file as it arrives when the fetcher can, and reads it whole otherwise.
func (s *RemoteSource) Open(f File) (Stream, error) {
	if d, ok := s.fetch.(Downloader); ok {
		return s.openDownload(d, f)
	}
	return wholeStream(s.Data(f))
}

// Observe records the answer in the tables and what it says about the host.
func (s *RemoteSource) Observe(f File, _ []byte, err error) {
	host := hostOf(f)
	switch {
	case err == nil:
		if len(s.exists) >= remoteIndexCap {
			s.exists = map[File]struct{}{}
		}
		s.exists[f] = struct{}{}
		delete(s.missing, f)
		s.answered[host] = true
	case IsAbsent(err):
		if len(s.missing) >= remoteIndexCap {
			s.missing = map[File]time.Time{}
		}
		s.missing[f] = s.clock()
		delete(s.exists, f)
		s.answered[host] = true
	case errors.Is(err, network.ErrUnexpectedStatus):
		// It affects that file only, but the host did answer.
		s.answered[host] = true
	default:
		s.answered[host] = false
	}
}

// ForgetMissing drops known-missing answers and the character maps under prefix, so they are asked about again.
func (s *RemoteSource) ForgetMissing(prefix string) {
	s.forgetMaps(folderKey(prefix))
	for f := range s.missing {
		if strings.HasPrefix(string(f), prefix) {
			delete(s.missing, f)
		}
	}
}

// Confirm records that a host answered something else, normally extensions.json at join.
func (s *RemoteSource) Confirm(host string) { s.answered[host] = true }

// Host returns the host a file lives on.
func (s *RemoteSource) Host(f File) string { return hostOf(f) }

// Limit returns how many workers a host may use now.
func (s *RemoteSource) Limit(host string) int {
	if s.answered[host] {
		return HostAnsweredWorkers
	}
	return HostStartWorkers
}

// Size reports both tables.
func (s *RemoteSource) Size() Contents {
	return Contents{Name: "remote index", Entries: len(s.exists) + len(s.missing)}
}

func hostOf(f File) string {
	raw := string(f)
	rest, ok := strings.CutPrefix(raw, "https://")
	if !ok {
		rest, ok = strings.CutPrefix(raw, "http://")
	}
	if !ok {
		return parseHost(raw)
	}
	authority := rest
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		authority = rest[:end]
	}
	if !plainHost(authority) {
		return parseHost(raw)
	}
	return authority
}

// plainHost keeps the common HTTP asset URL on the allocation-free path; unusual or invalid authorities use net/url.
func plainHost(host string) bool {
	if host == "" {
		return false
	}
	for i := 0; i < len(host); i++ {
		c := host[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			continue
		}
		switch c {
		case '.', ':', '-', '_', '[', ']':
			continue
		}
		return false
	}
	return true
}

func parseHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

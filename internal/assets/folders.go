package assets

// The player's folders and .zip packs, as the media chain's source between the disk cache and the web.

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

// folderBadCap bounds the folder files set aside after a decode failure (hard rule 4).
const folderBadCap = 256

// Folders is the player's folders and .zip packs. It is media.Folders with the files whose decode failed set aside, so
// the server's copy is fetched instead.
type Folders struct {
	*media.Folders
	bad      quarantine
	served   atomic.Int64
	setAside atomic.Int64
}

// NewFolders has nothing mounted yet.
func NewFolders() *Folders { return &Folders{Folders: media.NewFolders(time.Now)} }

// Data serves a file unless its decode failed.
func (f *Folders) Data(file media.File) ([]byte, error) {
	if f.bad.has(string(file)) {
		return nil, media.ErrAbsent
	}
	b, err := f.Folders.Data(file)
	if err == nil {
		f.served.Add(1)
	}
	return b, err
}

// Open is Data for a music track, opened where it lies.
func (f *Folders) Open(file media.File) (media.Stream, error) {
	if f.bad.has(string(file)) {
		return nil, media.ErrAbsent
	}
	st, err := f.Folders.Open(file)
	if err == nil {
		f.served.Add(1)
	}
	return st, err
}

// Set mounts folders and .zip packs, in order, for their local:// origin and for each server asset origin given, when
// they layer over streaming. It reads nothing, so it is safe on the render thread. True means the folders changed and
// may now hold what was missing, so the caller asks again with ForgetMissing.
func (f *Folders) Set(mounts, serverOrigins []string) bool {
	before := f.Mounts()
	var origins []string
	if len(mounts) > 0 {
		origins = append([]string{LocalOriginFor(mounts)}, serverOrigins...)
	}
	f.Mount(mounts, origins)
	if slices.Equal(before, f.Mounts()) {
		return false
	}
	f.bad.reset() // the files set aside belonged to the old folders
	return true
}

// ChangedURLs lists the files read from the folders whose copy on disk changed or went away since, releasing any set
// aside after a failed decode so the new copy is tried. It stats every file read, so call it off the render thread.
func (f *Folders) ChangedURLs() []string {
	changed := f.Changed()
	urls := make([]string, 0, len(changed))
	for _, file := range changed {
		f.bad.forget(string(file))
		urls = append(urls, string(file))
	}
	return urls
}

// SetAside stops serving a file whose decode failed, so the server's copy is fetched; false means it is not a folder
// file or is already set aside, and the caller must then record nothing.
func (f *Folders) SetAside(url string) bool {
	if _, ok := f.RelOf(url); !ok || !f.bad.mark(url) {
		return false
	}
	f.setAside.Add(1)
	return true
}

// Served counts the files answered from the folders this session.
func (f *Folders) Served() int64 { return f.served.Load() }

// Unreadable counts the files set aside this session.
func (f *Folders) Unreadable() int64 { return f.setAside.Load() }

// ForgetMissing asks again for every missing asset, as when the player's folders may hold them by now. The web's 404
// memory stays (hard rule 6).
func ForgetMissing(m *media.Manager) {
	m.ForgetIf(func(a *media.Asset) bool { return a.State() == media.Missing })
}

// quarantine is the bounded set of folder files whose decode failed, written by render, read by workers.
type quarantine struct {
	n   atomic.Int64
	mu  sync.Mutex
	set map[string]struct{}
	// ring records insertion order for oldest-first eviction.
	ring [folderBadCap]string
	seq  int
}

// has is the hot path: an empty quarantine costs one atomic load, with no lock or allocation.
func (q *quarantine) has(url string) bool {
	if q.n.Load() == 0 {
		return false
	}
	q.mu.Lock()
	_, bad := q.set[url]
	q.mu.Unlock()
	return bad
}

// mark inserts, evicting the oldest at the cap; true only on a new insert, so callers log once per file.
func (q *quarantine) mark(url string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.set == nil {
		q.set = make(map[string]struct{})
	}
	if _, dup := q.set[url]; dup {
		return false
	}
	if len(q.set) >= folderBadCap {
		if old := q.ring[q.seq%folderBadCap]; old != "" {
			delete(q.set, old)
		}
	}
	q.set[url] = struct{}{}
	q.ring[q.seq%folderBadCap] = url
	q.seq++
	q.n.Store(int64(len(q.set)))
	return true
}

func (q *quarantine) reset() {
	q.mu.Lock()
	defer q.mu.Unlock()
	clear(q.set)
	q.ring = [folderBadCap]string{}
	q.seq = 0
	q.n.Store(0)
}

// forget takes one file out, so its next read is tried again; its ring slot empties when overwritten.
func (q *quarantine) forget(url string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.set, url)
	q.n.Store(int64(len(q.set)))
}

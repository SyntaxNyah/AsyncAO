package assets

import (
	"os"
	"strings"
	"sync/atomic"

	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

// Cache is the files already downloaded: in memory, on disk, and the rooms' scenery pinned in memory.
type Cache struct {
	memory *cache.ByteBudgetLRU[string, []byte]
	disk   *cache.DiskCache
	// index says which files disk holds; the media goroutine's.
	index *media.DiskSource
	pin   *sceneryPin
	// media is set by start before anything is asked.
	media      *media.Manager
	memoryHits atomic.Int64
	diskHits   atomic.Int64
}

// NewCache keeps files in memory and on disk.
func NewCache(memory *cache.ByteBudgetLRU[string, []byte], disk *cache.DiskCache) *Cache {
	return &Cache{memory: memory, disk: disk, index: media.NewDiskSource(disk), pin: newSceneryPin()}
}

// start reads which files the disk cache holds on worker; until it lands, a cached file is fetched again, which is
// only slower.
func (c *Cache) start(m *media.Manager, worker *media.Pool) {
	c.media = m
	m.Run(worker, media.Later, func() any {
		keys, _ := media.ScanDiskIndex(c.disk.Root())
		return keys
	}, func(v any) { c.index.Adopt(v.([]string)) })
}

// MemoryHits counts the files answered from memory this session.
func (c *Cache) MemoryHits() int64 { return c.memoryHits.Load() }

// DiskHits counts the files answered from disk this session.
func (c *Cache) DiskHits() int64 { return c.diskHits.Load() }

// PinScenery keeps the files under folder, a room's background folder, in memory until another room's replaces it.
func (c *Cache) PinScenery(folder string) {
	if c == nil || folder == "" {
		return
	}
	c.pin.pin(folder)
}

// Purge drops a corrupt file so the next ask fetches it again; url is the full URL it came from.
func (c *Cache) Purge(url string) {
	if url == "" {
		return
	}
	c.memory.Remove(url)
	if !skipDisk(url) {
		c.disk.Delete(url)
	}
}

// remember keeps a file's bytes in memory.
func (c *Cache) remember(url string, data []byte) {
	c.memory.Add(url, data, int64(len(data)))
	c.pin.keep(url, data)
}

// skipDisk reports whether url bypasses the disk cache: local:// URLs are already on disk.
func skipDisk(url string) bool { return strings.HasPrefix(url, LocalScheme) }

// memorySource is Cache's memory, with the pinned scenery in front.
type memorySource struct{ c *Cache }

func (s memorySource) Has(f media.File) media.Answer {
	if s.c.pin.has(string(f)) || s.c.memory.Contains(string(f)) {
		return media.Yes
	}
	return media.No
}

func (s memorySource) Data(f media.File) ([]byte, error) {
	if d, ok := s.c.pin.get(string(f)); ok {
		return d, nil
	}
	if d, ok := s.c.memory.Get(string(f)); ok {
		s.c.memoryHits.Add(1)
		s.c.pin.keep(string(f), d)
		return d, nil
	}
	return nil, media.ErrAbsent
}

func (s memorySource) Size() media.Contents {
	return media.Contents{Name: "memory", Entries: s.c.memory.Len()}
}

// diskSource is Cache's disk; what it reads is kept in memory, and local:// files are already on disk, so it never
// holds them.
type diskSource struct {
	*media.DiskSource
	c *Cache
}

func (s diskSource) Has(f media.File) media.Answer {
	if skipDisk(string(f)) {
		return media.No
	}
	return s.DiskSource.Has(f)
}

func (s diskSource) Observe(f media.File, data []byte, err error) {
	s.DiskSource.Observe(f, data, err)
	if err != nil {
		return
	}
	s.c.diskHits.Add(1)
	if len(data) > 0 { // a track opened as a stream brings no bytes
		s.c.remember(string(f), data)
	}
}

// remoteSource keeps what it fetches, and records nothing offline, where every answer is a pretend 404. A local://
// file is never on the web; only a replay archive's own origin is asked here, as its folder answers through Web.
type remoteSource struct {
	*media.RemoteSource
	web *Web
	c   *Cache
}

func (s remoteSource) Has(f media.File) media.Answer {
	if skipDisk(string(f)) && !s.web.archiveServes(string(f)) {
		return media.No
	}
	return s.RemoteSource.Has(f)
}

func (s remoteSource) Observe(f media.File, data []byte, err error) {
	if s.web.Offline() {
		return
	}
	s.RemoteSource.Observe(f, data, err)
	if err == nil && len(data) > 0 { // a download keeps itself, through Adopt
		s.c.remember(string(f), data)
		if !skipDisk(string(f)) {
			s.c.index.Keep(f, data)
		}
	}
}

// downloader is Web keeping what it downloads in the disk cache.
type downloader struct {
	*Web
	c *Cache
}

var _ media.Downloader = downloader{}

// PartialFile is where a download arrives.
func (d downloader) PartialFile() (*os.File, error) { return d.c.disk.PartialFile() }

// Adopt gives a finished download to the disk cache.
func (d downloader) Adopt(url, path string) {
	if skipDisk(url) {
		_ = os.Remove(path)
		return
	}
	d.c.disk.Adopt(url, path)
	d.c.media.Call(func() { d.c.index.Index(media.File(url)) })
}

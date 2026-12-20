package theme

import (
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
)

// WatchInterval is how often the theme worker checks modification times.
const WatchInterval = time.Second

// fileVersion is the part of a file's identity a reload compares.
type fileVersion struct {
	ModUnix int64
	Size    int64
}

// Watcher compares a theme folder's modification times on the theme worker.
// Construction does no disk I/O; Poll does it only when called and enabled.
type Watcher struct {
	dir      string
	interval time.Duration
	enabled  func() bool
	versions map[string]fileVersion
	next     time.Time
}

// NewWatcher starts from the versions read by LoadPackage. A nil package takes
// its baseline on the first enabled poll.
func NewWatcher(pkg *Package, dir string, interval time.Duration, enabled func() bool) *Watcher {
	if interval <= 0 {
		interval = WatchInterval
	}
	w := &Watcher{dir: dir, interval: interval, enabled: enabled}
	if pkg != nil {
		w.versions = pkg.versions
	}
	return w
}

// Poll reports whether the folder changed since the last poll. Disabled
// watchers neither stat files nor advance their baseline.
func (w *Watcher) Poll(now time.Time) (bool, error) {
	if w == nil || w.enabled == nil || !w.enabled() || now.Before(w.next) {
		return false, nil
	}
	w.next = now.Add(w.interval)
	versions, err := snapshotfileVersions(w.dir)
	if err != nil {
		return false, err
	}
	if w.versions == nil {
		w.versions = versions
		return false, nil
	}
	changed := !maps.Equal(w.versions, versions)
	w.versions = versions
	return changed, nil
}

func snapshotfileVersions(dir string) (map[string]fileVersion, error) {
	versions := make(map[string]fileVersion, maxThemeFiles)
	err := safepath.WalkFiles(dir, safepath.MaxDepth, func(rel string) bool {
		if len(versions) >= maxThemeFiles {
			return false
		}
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || !info.Mode().IsRegular() {
			return true
		}
		versions[rel] = fileVersion{ModUnix: info.ModTime().UnixNano(), Size: info.Size()}
		return true
	})
	return versions, err
}

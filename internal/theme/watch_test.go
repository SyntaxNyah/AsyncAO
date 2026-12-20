package theme

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

const (
	watchTestInterval = 10 * time.Millisecond
	watchTestStep     = 2 * time.Second
)

func TestWatcherReloadsOnlyAfterAChange(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "")))
	pkg, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	var enabled atomic.Bool
	enabled.Store(true)
	watcher := NewWatcher(pkg, dir, watchTestInterval, enabled.Load)
	now := time.Now()
	if changed, err := watcher.Poll(now); err != nil || changed {
		t.Fatalf("unchanged poll = %v, %v", changed, err)
	}
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "<div>changed</div>")))
	changeTime := time.Now().Add(watchTestStep)
	if err := os.Chtimes(filepath.Join(dir, LayoutFileName), changeTime, changeTime); err != nil {
		t.Fatal(err)
	}
	if changed, err := watcher.Poll(now.Add(watchTestInterval)); err != nil || !changed {
		t.Fatalf("changed poll = %v, %v", changed, err)
	}
	if changed, err := watcher.Poll(now.Add(2 * watchTestInterval)); err != nil || changed {
		t.Fatalf("second unchanged poll = %v, %v", changed, err)
	}
}

func TestWatchOffNoPolling(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "")))
	pkg, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	var enabled atomic.Bool
	watcher := NewWatcher(pkg, dir, watchTestInterval, enabled.Load)
	now := time.Now()
	writeThemeFile(t, dir, LayoutFileName, []byte(packageLayout("", "<div>while off</div>")))
	changeTime := time.Now().Add(watchTestStep)
	if err := os.Chtimes(filepath.Join(dir, LayoutFileName), changeTime, changeTime); err != nil {
		t.Fatal(err)
	}
	if changed, err := watcher.Poll(now.Add(watchTestInterval)); err != nil || changed {
		t.Fatalf("disabled poll = %v, %v", changed, err)
	}
	enabled.Store(true)
	if changed, err := watcher.Poll(now.Add(2 * watchTestInterval)); err != nil || !changed {
		t.Fatalf("first enabled poll lost the change = %v, %v", changed, err)
	}
}

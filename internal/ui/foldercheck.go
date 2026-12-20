package ui

// Each folder in the Asset source list is scanned once, off the render thread, so its row can show what it holds or
// that it isn't a base. One scan runs at a time, and results are kept only for folders still listed (hard rule 4).

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
)

// checkFolders lands a finished scan, forgets folders no longer listed and starts the next missing scan.
func (a *App) checkFolders(mounts, auto []string) {
	listed := func(path string) bool { return slices.Contains(mounts, path) || slices.Contains(auto, path) }
	if res, err, ok := settings.folderScanRes.Take(); ok && err == nil {
		settings.folderScanRunning = false
		delete(settings.folderScanStale, res.path)
		if listed(res.path) {
			settings.folderScans[res.path] = res
		}
	}
	for path := range settings.folderScans {
		if !listed(path) {
			delete(settings.folderScans, path)
		}
	}
	for path := range settings.folderOpen {
		if !listed(path) {
			delete(settings.folderOpen, path)
		}
	}
	for path := range settings.folderScanStale {
		if !listed(path) {
			delete(settings.folderScanStale, path)
		}
	}
	if !settings.folderScanRunning {
		if path, ok := firstUnscanned(mounts, auto); ok {
			settings.folderScanRunning = settings.folderScanRes.Start("asset folder scan", func(context.Context) (baseScan, error) {
				return scanBaseFolder(path), nil
			})
		}
	}
}

// firstUnscanned is the first listed folder with no report or one marked stale.
func firstUnscanned(mounts, auto []string) (string, bool) {
	for _, list := range [][]string{mounts, auto} {
		for _, path := range list {
			if _, ok := settings.folderScans[path]; !ok || settings.folderScanStale[path] {
				return path, true
			}
		}
	}
	return "", false
}

// forgetFolderScans drops every report, so each folder shows as unchecked until scanned again.
func forgetFolderScans() {
	clear(settings.folderScans)
	clear(settings.folderScanStale)
}

// staleFolderScans makes every listed folder scan again, keeping its old report on screen until the new one lands.
func staleFolderScans() {
	for path := range settings.folderScans {
		settings.folderScanStale[path] = true
	}
}

// replaceMount swaps the mount at i for path, keeping its place in the search order.
func (a *App) replaceMount(i int, path string) {
	_, mounts := a.d.Prefs.LocalAssets()
	if i < 0 || i >= len(mounts) {
		return
	}
	next := slices.Clone(mounts)
	next[i] = path
	a.saveMounts(next)
}

// resolveDroppedMount turns a drop on the Assets tab into a folder off-thread, as a stat on a network share must not
// stall the frame. A dropped file means its folder, except a .zip, which is a pack itself.
func (a *App) resolveDroppedMount(path string) {
	settings.mountDropRes.Start("dropped asset folder", func(context.Context) (string, error) {
		if !strings.EqualFold(filepath.Ext(path), ".zip") && !isDir(path) {
			path = filepath.Dir(path)
		}
		return path, nil
	})
}

// pollMountDrop adds a resolved drop to the list.
func (a *App) pollMountDrop() {
	if path, err, ok := settings.mountDropRes.Take(); ok && err == nil {
		_, mounts := a.d.Prefs.LocalAssets()
		if msg, _ := a.addSource("", path, mounts); msg != "" {
			settings.statusLine = msg
		}
	}
}

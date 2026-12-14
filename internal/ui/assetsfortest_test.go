package ui

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
)

// addAssets gives a the whole asset pipeline over source, as main builds it, with mounts as the player's folders.
func addAssets(t testing.TB, a *App, source assets.Fetcher, mounts ...string) {
	t.Helper()
	var err error
	a.d.Memory, err = cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.d.Disk, err = cache.NewDiskCache(filepath.Join(t.TempDir(), "assets"), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.d.Disk.Close)
	a.d.Decoder, a.d.Folders = assets.NewDecoder(), assets.NewFolders()
	a.d.Folders.Set(mounts, nil)
	a.d.Manager = assets.NewManager(assets.ManagerDeps{
		Prefs:   a.d.Prefs,
		T2:      a.d.Memory,
		Disk:    a.d.Disk,
		Source:  source,
		Decoder: a.d.Decoder,
		Folders: a.d.Folders,
	})
	t.Cleanup(a.d.Manager.CloseMedia)
}

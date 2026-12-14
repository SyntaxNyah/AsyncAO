// Package assetstest builds the asset pipeline for tests, as cmd/asyncao does for the client.
package assetstest

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
)

// Pipeline is every part of the asset pipeline.
type Pipeline struct {
	Memory  *cache.ByteBudgetLRU[string, []byte]
	Disk    *cache.DiskCache
	Decoder *assets.Decoder
	Folders *assets.Folders
	Web     *assets.Web
	Hosts   *assets.Hosts
	Manager *assets.Manager
}

// New builds a pipeline whose web is source and whose player's folders are mounts; nil prefs makes new ones.
func New(tb testing.TB, prefs *config.AssetPreferences, source assets.Fetcher, mounts ...string) *Pipeline {
	tb.Helper()
	if prefs == nil {
		var err error
		if prefs, err = config.New(filepath.Join(tb.TempDir(), config.PrefsFileName)); err != nil {
			tb.Fatal(err)
		}
		tb.Cleanup(func() { _ = prefs.Close() })
	}
	memory, err := cache.NewByteBudgetLRU[string, []byte](cache.DefaultMaxEntries, cache.DefaultT2BudgetBytes, nil)
	if err != nil {
		tb.Fatal(err)
	}
	disk, err := cache.NewDiskCache(filepath.Join(tb.TempDir(), "assets"), 0)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(disk.Close)
	p := &Pipeline{Memory: memory, Disk: disk, Decoder: assets.NewDecoder(), Folders: assets.NewFolders(), Web: assets.NewWeb(source)}
	p.Folders.Set(mounts, nil)
	p.Hosts = assets.NewHosts(p.Web, "")
	p.Manager = assets.NewManager(assets.ManagerDeps{
		Prefs: prefs, T2: memory, Disk: disk, Web: p.Web, Hosts: p.Hosts, Decoder: p.Decoder, Folders: p.Folders,
	})
	tb.Cleanup(p.Manager.CloseMedia)
	return p
}

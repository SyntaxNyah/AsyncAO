// Package assetstest builds the asset pipeline for tests, as cmd/asyncao does for the client.
package assetstest

import (
	"path/filepath"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/cache"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

// Pipeline is every part of the asset pipeline.
type Pipeline struct {
	Memory  *cache.ByteBudgetLRU[string, []byte]
	Disk    *cache.DiskCache
	Decoder *assets.Decoder
	Folders *assets.Folders
	Web     *assets.Web
	Hosts   *assets.Hosts
	Cache   *assets.Cache
	Results *assets.Results
	Media   *media.Manager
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
	p.Cache = assets.NewCache(memory, disk)
	p.Results = assets.NewResults(nil)
	var stop func()
	p.Media, stop = assets.NewMedia(assets.Parts{
		Prefs: prefs, Cache: p.Cache, Folders: p.Folders, Web: p.Web, Hosts: p.Hosts, Decoder: p.Decoder, Results: p.Results,
	})
	tb.Cleanup(stop)
	return p
}

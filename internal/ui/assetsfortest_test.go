package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/assets/assetstest"
)

// addAssets gives a the whole asset pipeline over source, with mounts as the player's folders.
func addAssets(t testing.TB, a *App, source assets.Fetcher, mounts ...string) {
	t.Helper()
	p := assetstest.New(t, a.d.Prefs, source, mounts...)
	a.d.Memory, a.d.Disk, a.d.Decoder, a.d.Folders = p.Memory, p.Disk, p.Decoder, p.Folders
	a.d.Web, a.d.Hosts, a.d.Cache, a.d.Results, a.d.Media = p.Web, p.Hosts, p.Cache, p.Results, p.Media
}

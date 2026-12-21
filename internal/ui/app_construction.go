package ui

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// AppOptions controls the shared App construction without changing the asset pipeline's dependencies.
type AppOptions struct {
	// ThemeDir is the selected theme folder, or empty for the embedded package.
	ThemeDir string
	// ThemePackage is the package loaded at startup, handed to the markup service, which owns it from then on.
	ThemePackage *theme.Package
	// Offline prevents startup server list and connection work.
	Offline bool
	// Now replaces the frame clock when non-nil, for deterministic captures.
	Now func() time.Time
}

// NewAppWithMarkup builds the font database, theme images and markup worker that every markup-capable App needs.
// The returned cleanup closes them in the same order as the client's shutdown.
func NewAppWithMarkup(ctx *uikit.Ctx, d Deps, options AppOptions) (*App, func()) {
	fontDatabase := uikit.NewFontDatabase()
	themeImages := uikit.NewTextureImages(d.Store, d.Media)
	markup := NewMarkupServices(ctx, fontDatabase, d.Store, themeImages, options.ThemePackage, options.ThemeDir,
		d.Prefs.Load().TexBudgetMiB(), d.Prefs.Load().PreferAnimated, func() bool {
			return d.Prefs.Load().WatchThemeFilesOn()
		})
	d.FontDatabase = fontDatabase
	d.ThemeImages = themeImages
	d.Markup = markup
	d.offline = options.Offline
	d.now = options.Now
	app := NewApp(ctx, d)
	return app, func() {
		if app.chatboxSkins != nil {
			app.chatboxSkins.close()
		}
		if app.effectsMgr != nil {
			app.effectsMgr.close()
		}
		markup.Close()
		app.CloseFontDatabase()
		app.CloseToolWindows()
	}
}

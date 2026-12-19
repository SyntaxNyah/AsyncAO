package ui

// Binds a theme face's Qt row pitch (read by internal/theme, applied by internal/render) to the pixel em it is drawn
// at.

import (
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// faceEmPx is the pixel em a fontSet opens its faces at for (pct, devPct).
// It must mirror Fonts.buildSet (fonts.go), floor included: the Qt pitch is right only at the size the glyphs were rasterised.
func faceEmPx(pct, devPct int) int32 {
	if devPct <= 0 {
		devPct = uikit.DefaultScalePct
	}
	size := uikit.UIFontSize * pct * devPct / (uikit.DefaultScalePct * uikit.DefaultScalePct)
	if size < 1 {
		size = 1
	}
	return int32(size)
}

// themeRowPitchDevice is el's Qt row pitch in device pixels, because the raster uses the device-scaled face.
// When a line routes to a fallback face the pitch stays the theme's, as Qt uses the widget's metrics;
// UseRowPitch only raises the advance, so the worst case is slightly more leading.
func (a *App) themeRowPitchDevice(el uikit.ThemeFontElem, pct int) int32 {
	return a.ctx.Fonts.ThemeFaceRowPitch(a.themeFonts.e[el].faceIdx(), faceEmPx(pct, int(a.ctx.Scale.TextDevPct())))
}

// themeRowPitchLogical is the same in logical pixels, for the animated per-glyph path, which stays on the logical face.
func (a *App) themeRowPitchLogical(el uikit.ThemeFontElem, pct int) int32 {
	return a.ctx.Fonts.ThemeFaceRowPitch(a.themeFonts.e[el].faceIdx(), faceEmPx(pct, uikit.DefaultScalePct))
}

// messageRowPitchLogical is a chatbox message's row advance in logical pixels: SDL_ttf line spacing raised to AO2's Qt
// pitch. It matches render.UseRowPitch's max(), so the geometry around the raster cannot under-grow the panel.
func (a *App) messageRowPitchLogical(pct int, f *ttf.Font) int32 {
	h := render.FontLineSpacing(f)
	if q := a.themeRowPitchLogical(uikit.ElemMessage, pct); q > h {
		return q
	}
	return h
}

package ui

// Mayo, the AsyncAO mascot and app icon (art by hlenbchan). The 512x512 art is embedded once and used for the SDL
// window icon (SetWindowIcon) and the README.

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/png"
)

//go:embed assets/mayo.png
var mayoPNG []byte

// SetWindowIcon (mascot_icon.go) is a no-op on Windows because the exe embeds a multi-resolution
// .ico (cmd/asyncao/rsrc_windows.syso) that one large SDL surface would override with a poor downscale.

// decodeMayoRGBA decodes the embedded mascot into a tightly-packed RGBA image
// (image.RGBA byte order == SDL ABGR8888). ok=false on any decode failure, so
// every caller degrades to "no image" instead of crashing.
func decodeMayoRGBA() (*image.RGBA, bool) {
	img, err := png.Decode(bytes.NewReader(mayoPNG))
	if err != nil {
		return nil, false
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba, true
	}
	b := img.Bounds()
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, img, b.Min, draw.Src)
	return rgba, true
}

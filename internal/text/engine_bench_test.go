package text

import (
	"fmt"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"golang.org/x/image/font/gofont/goregular"
)

func labels() []string {
	words := []string{"Settings", "Connect", "Server list", "Character select", "Disconnect", "Volume", "Music", "Effects", "About AsyncAO", "Version 2.1.1", "Theme", "Fonts"}
	out := make([]string, 77)
	for i := range out {
		out[i] = fmt.Sprintf("%s %d", words[i%len(words)], i)
	}
	return out
}

const labelSize = 16

func BenchmarkEngineCustomWarmDraw(b *testing.B) {
	ren := newCanvas(b)
	s, ref := realSystem(b)
	var runs []*Run
	for _, l := range labels() {
		runs = append(runs, s.Shape(l, Style{Font: ref, Size: labelSize}))
	}
	for _, r := range runs {
		s.Draw(ren, r, 0, 0, Paint{Color: white})
	}
	b.ResetTimer()
	for range b.N {
		for i, r := range runs {
			s.Draw(ren, r, 0, int32(i%10)*20, Paint{Color: white})
		}
	}
}

func BenchmarkEngineLabelTextureWarmDraw(b *testing.B) {
	ren := newCanvas(b)
	if err := ttf.Init(); err != nil {
		b.Skip(err)
	}
	rw, _ := sdl.RWFromMem(goregular.TTF)
	f, _ := ttf.OpenFontRW(rw, 1, labelSize)
	var texs []*sdl.Texture
	var rects []sdl.Rect
	for _, l := range labels() {
		surf, _ := f.RenderUTF8Blended(l, white)
		t, _ := ren.CreateTextureFromSurface(surf)
		_ = t.SetBlendMode(sdl.BLENDMODE_BLEND)
		texs = append(texs, t)
		rects = append(rects, sdl.Rect{W: surf.W, H: surf.H})
		surf.Free()
	}
	b.ResetTimer()
	for range b.N {
		for i, t := range texs {
			r := rects[i]
			r.Y = int32(i%10) * 20
			_ = ren.Copy(t, nil, &r)
		}
	}
}

package uikit

import (
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/mainwait"
	"github.com/SyntaxNyah/AsyncAO/internal/metrics"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/text"
)

// Ctx holds the kit's parts and renderer.
type Ctx struct {
	Ren        *sdl.Renderer
	Frame      *Frame
	Scale      *Scale
	Window     *Window
	Fonts      *Fonts
	Draw       *Draw
	Text       *Text
	Input      *Input
	Layers     *Layers
	Focus      *Focus
	Tips       *Tips
	Fields     *Fields
	Dropdowns  *Dropdowns
	Widgets    *Widgets
	Scrolls    *Scrolls
	FrameSteps metrics.FrameSteps
	// Waits records the main thread's waits on other goroutines that overran their bound.
	Waits         *mainwait.Meter
	ReducedMotion bool
}

// Destroy frees cached textures and fonts.
func (c *Ctx) Destroy() {
	if c.Draw != nil && c.Draw.effects != nil {
		c.Draw.effects.Purge()
	}
	for i, cur := range c.Window.cursors {
		cur.Destroy()
		c.Window.cursors[i] = nil
	}
	c.Text.PurgeCache()
	for _, s := range []*fontSet{&c.Fonts.chatSet, &c.Fonts.logSet, &c.Fonts.listSet, &c.Fonts.chromeSet} {
		for _, f := range s.fonts {
			if f != c.Fonts.font && f != nil {
				c.Fonts.closeFont(f)
			}
		}
		s.fonts = nil
	}
	// Device-scaled sets share c.Fonts.fontDev for their non-shared faces.
	for _, s := range []*fontSet{&c.Fonts.chatSetDev, &c.Fonts.logSetDev, &c.Fonts.listSetDev, &c.Fonts.chromeSetDev} {
		for _, f := range s.fonts {
			if f != c.Fonts.fontDev && f != nil {
				c.Fonts.closeFont(f)
			}
		}
		s.fonts = nil
	}
	c.Fonts.dropThemeElemSets() // per-element theme sets (#39), same close-guards
	// Device chrome faces close only when not sharing the logical faces (at 100% they share).
	if c.Fonts.fontDev != nil && c.Fonts.fontDev != c.Fonts.font {
		c.Fonts.closeFont(c.Fonts.fontDev)
	}
	if c.Fonts.fontBigDev != nil && c.Fonts.fontBigDev != c.Fonts.fontBig {
		c.Fonts.closeFont(c.Fonts.fontBigDev)
	}
	if c.Fonts.font != nil {
		c.Fonts.closeFont(c.Fonts.font)
	}
	if c.Fonts.fontBig != nil {
		c.Fonts.closeFont(c.Fonts.fontBig)
	}
	for _, face := range c.Fonts.emojiFonts {
		c.Fonts.closeFont(face)
	}
	clear(c.Fonts.emojiFonts)
	for face := range c.Fonts.faceFonts {
		c.Fonts.ForgetFace(face)
	}
}

// NewCtx loads the embedded Go font and prepares the kit. tabRank orders the fields Tab cycles through; nil keeps
// draw order. sys holds the font bytes and measures; the caller closes it after the Ctx.
func NewCtx(ren *sdl.Renderer, tabRank func(id WidgetID) int, sys *text.System) (*Ctx, error) {
	font, err := loadEmbeddedFont(UIFontSize)
	if err != nil {
		return nil, err
	}
	fontBig, err := loadEmbeddedFont(UIFontSizeBig)
	if err != nil {
		font.Close()
		return nil, err
	}
	c := NewBareCtx(ren, tabRank)
	c.Fonts.sys = sys
	c.Fonts.registerEmbeddedFace(font, UIFontSize)
	c.Fonts.registerEmbeddedFace(fontBig, UIFontSizeBig)
	c.Fonts.font, c.Fonts.fontBig = font, fontBig
	// At 100% the device faces share the logical ones; Scale.SetTextDev rebuilds them when the UI scale changes.
	c.Fonts.fontDev, c.Fonts.fontBigDev = font, fontBig
	return c, nil
}

// NewBareCtx prepares the parts without loading fonts, for headless users.
func NewBareCtx(ren *sdl.Renderer, tabRank func(id WidgetID) int) *Ctx {
	dr := newDraw(ren)
	fc := newFocus()
	fc.tabRank = tabRank
	sc := newScale()
	sc.textDevPct, sc.devScale = DefaultScalePct, 1.0
	fo := newFonts(sc)
	tx := newText(ren, dr, fo, sc)
	in := newInput(dr, fc, sc)
	wn := newWindow(in)
	ly := newLayers(in, ren, sc)
	dd := newDropdowns(ren, dr, fo, in, ly, sc, tx)
	tp := newTips(dr, in, tx)
	var ctx *Ctx
	scrolls := newScrolls(time.Now, func() bool { return ctx.ReducedMotion })
	wg := newWidgets(dr, fo, in, tx, tp, wn, scrolls)
	fl := newFields(ren, dr, fc, fo, in, sc, tx, wg, wn)
	fr := newFrame(dd, fl, fc, fo, in, ly, tp, wn)
	sc.fonts = fo     // cycle break
	sc.text = tx      // cycle break
	fo.text = tx      // cycle break
	in.window = wn    // cycle break
	in.layers = ly    // cycle break
	in.dropdowns = dd // cycle break
	fc.fields = fl    // cycle break
	fc.layers = ly    // cycle break
	ly.focus = fc     // cycle break
	in.frame = fr     // cycle break: the parts read the one draw-pass lifetime from Frame
	ly.frame = fr     // cycle break
	dd.frame = fr     // cycle break
	ctx = &Ctx{Ren: ren, Frame: fr, Scale: sc, Window: wn, Fonts: fo, Draw: dr, Text: tx, Input: in, Layers: ly, Focus: fc, Tips: tp, Fields: fl, Dropdowns: dd, Widgets: wg, Scrolls: scrolls, Waits: mainwait.New()}
	return ctx
}

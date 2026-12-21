package ui

import (
	"errors"
	"log"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

type chatboxDocumentStatus uint8

const (
	chatboxDocumentLoading chatboxDocumentStatus = iota
	chatboxDocumentReady
	chatboxDocumentMissing
	chatboxDocumentBroken
)

type chatboxContentKind uint8

const (
	chatboxContentShowname chatboxContentKind = iota
	chatboxContentMessage
	chatboxContentCharIcon
	chatboxContentEvidence
)

const (
	chatVariableFill = iota
	chatVariableBorder
	chatVariableSize
	chatVariableNameColor
	chatVariableMessageColor
	chatVariableNameFamily
	chatVariableMessageFamily
	chatVariableNameSize
	chatVariableMessageSize
	chatVariableNameWeight
	chatVariableMessageWeight
	chatVariableCount
)

const (
	chatboxDefaultFontFamily  = "Arial"
	chatboxDefaultLineHeight  = 1.25
	chatboxDefaultSizeDivisor = 4
	chatboxPercentBase        = 100
	chatboxDefaultColorR      = 16
	chatboxDefaultColorG      = 16
	chatboxDefaultColorB      = 24
	chatboxFullAlpha          = 255
	chatboxBoldWeight         = 700
	chatboxRegularWeight      = 400
)

type chatboxDocument struct {
	app            *App
	paintedAt      time.Time // lastFrameDrawn of the frame that last painted it
	key            string
	label          string
	status         chatboxDocumentStatus
	skin           *theme.Skin
	bindings       *uikit.Bindings
	screen         *uikit.ScreenInstance
	template       *uikit.ScreenTemplate
	compileOnly    bool
	painter        *uikit.Painter
	fonts          *chatboxFontSource
	viewport       *render.Viewport
	sc             *scene.Scene
	spec           chatboxSpec
	cb             *render.ChatboxBoxes
	staticAttrs    []theme.Attr
	staticClass    []string
	attrs          []theme.Attr
	classes        []string
	variables      [chatVariableCount]uikit.DocumentVariable
	values         [chatVariableCount][]style.Value
	charIconKey    string
	evidenceKey    string
	iconSpeaker    string
	iconOrigin     string
	evidenceImage  string
	evidenceOrigin string
	lastClasses    []string
	lastSide       string
	lastPair       bool
	stateValid     bool
	reported       bool
}

func newChatboxDocument(app *App, key string) *chatboxDocument {
	d := &chatboxDocument{app: app, key: key, label: "chatbox", status: chatboxDocumentLoading}
	bindings, err := uikit.NewBindings([]uikit.Binding{
		uikit.Element(uikit.GoElementSpec{Tag: "showname", New: func() uikit.GoElement {
			return &chatboxContentElement{document: d, kind: chatboxContentShowname}
		}}),
		uikit.Element(uikit.GoElementSpec{Tag: "message", New: func() uikit.GoElement {
			return &chatboxContentElement{document: d, kind: chatboxContentMessage}
		}}),
		uikit.Element(uikit.GoElementSpec{Tag: "char-icon", New: func() uikit.GoElement {
			return &chatboxContentElement{document: d, kind: chatboxContentCharIcon}
		}}),
		uikit.Element(uikit.GoElementSpec{Tag: "evidence", New: func() uikit.GoElement {
			return &chatboxContentElement{document: d, kind: chatboxContentEvidence}
		}}),
	})
	if err != nil {
		d.fail(err)
	} else {
		d.bindings = bindings
	}
	d.initVariables()
	return d
}

func (d *chatboxDocument) fail(err error) {
	d.status = chatboxDocumentBroken
	if !d.reported {
		d.reported = true
		log.Printf("ui: %s %s: %v", d.label, d.key, err)
	}
}

func (d *chatboxDocument) compiled(template *uikit.ScreenTemplate, problems []theme.Problem) {
	if chatboxProblemsFail(problems) {
		d.fail(errors.New("document has load problems"))
		log.Printf("ui: %s %s: %v", d.label, d.key, problems)
		return
	}
	if template == nil || d.app.d.Markup == nil {
		d.fail(errors.New("document did not compile"))
		return
	}
	d.template = template
	if d.compileOnly {
		d.status = chatboxDocumentReady
		return
	}
	d.fonts = newChatboxFontSource(d.app.d.Markup, d.skin.Fonts)
	d.screen = uikit.NewScreenInstance(template, d.bindings, nil, d.fonts)
	d.painter = uikit.NewPainter(d.app.ctx, d.app.d.ThemeImages, d.fonts)
	d.staticAttrs = d.staticAttrs[:0]
	d.staticClass = d.staticClass[:0]
	for _, attr := range d.skin.Root.Attrs {
		switch attr.Name {
		case "side", "pair", "class":
			if attr.Name == "class" {
				d.staticClass = append(d.staticClass, strings.Fields(attr.Value)...)
			}
			continue
		}
		d.staticAttrs = append(d.staticAttrs, attr)
	}
	d.status = chatboxDocumentReady
}

func (d *chatboxDocument) close() {
	if d.fonts != nil {
		d.fonts.close()
		d.fonts = nil
	}
}

func chatboxProblemsFail(problems []theme.Problem) bool {
	for _, problem := range problems {
		if problem.Kind == theme.ProblemError {
			return true
		}
	}
	return false
}

func (d *chatboxDocument) begin(viewport *render.Viewport, sc *scene.Scene, spec chatboxSpec, cb *render.ChatboxBoxes) {
	d.viewport, d.sc, d.spec, d.cb = viewport, sc, spec, cb
	d.classes = append(d.classes[:0], d.staticClass...)
	d.appendStateClasses(sc)
	if !d.stateValid || !slices.Equal(d.classes, d.lastClasses) || d.lastSide != sc.Position || d.lastPair != sc.PairActive {
		d.attrs = append(d.attrs[:0], d.staticAttrs...)
		if classes := strings.Join(d.classes, " "); classes != "" {
			d.attrs = append(d.attrs, theme.Attr{Name: "class", Value: classes})
		}
		if sc.Position != "" {
			d.attrs = append(d.attrs, theme.Attr{Name: "side", Value: sc.Position})
		}
		if sc.PairActive {
			d.attrs = append(d.attrs, theme.Attr{Name: "pair", Value: "true"})
		}
		d.screen.SetRootState(d.attrs, d.classes)
		d.lastClasses = slices.Clone(d.classes)
		d.lastSide, d.lastPair, d.stateValid = sc.Position, sc.PairActive, true
	}
	d.updateVariables(sc)
	origin := d.app.activeState().urls.Origin()
	if d.iconSpeaker != sc.Speaker.Name || d.iconOrigin != origin {
		d.iconSpeaker, d.iconOrigin = sc.Speaker.Name, origin
		d.charIconKey = ""
		if sc.Speaker.Name != "" {
			d.charIconKey = d.app.activeState().urls.CharIcon(sc.Speaker.Name)
		}
	}
	evidenceImage := ""
	if screen := d.app.activeScreen(); screen != nil {
		evidenceImage = screen.evShowImg
	}
	if d.evidenceImage != evidenceImage || d.evidenceOrigin != origin {
		d.evidenceImage, d.evidenceOrigin = evidenceImage, origin
		d.evidenceKey = ""
		if evidenceImage != "" {
			d.evidenceKey = d.app.evidURL(evidenceImage)
		}
	}
	rect := layout.Rect{X: float32(spec.vp.X), Y: float32(spec.vp.Y), W: float32(spec.vp.W), H: float32(spec.vp.H)}
	d.screen.BeginFrame(d.app.ctx, rect, d.app.animationNow())
	prefs := d.app.d.Prefs.Load()
	cb.ReduceMotion = prefs.ReduceMotionOn || prefs.DisableEffects
	cb.Selection = render.ChatSelection{}
	cb.Document = d
	if d.screen.Preparing(d.app.ctx) {
		d.app.NoteAnimating()
	}
}

func (d *chatboxDocument) appendStateClasses(sc *scene.Scene) {
	total := utf8.RuneCountInString(sc.MessageText)
	if sc.MessageText != "" && sc.VisibleRunes < total {
		d.classes = append(d.classes, "typing")
	}
	if total > 0 && sc.VisibleRunes >= total {
		d.classes = append(d.classes, "done")
	}
	if sc.MessageText == "" && sc.ShownameText == "" {
		d.classes = append(d.classes, "idle")
	}
	if strings.TrimSpace(sc.ShownameText) == "" {
		d.classes = append(d.classes, "no-showname")
	}
}

func (d *chatboxDocument) PaintChatbox() {
	d.paintedAt = d.app.lastFrameDrawn
	if d.status == chatboxDocumentReady {
		d.screen.Paint(d.painter)
	}
}

func (d *chatboxDocument) rootRect() (sdl.Rect, bool) {
	if d.status != chatboxDocumentReady {
		return sdl.Rect{}, false
	}
	return d.screen.RootRect()
}

// isActive reports whether the last drawn frame painted the document; only an active document may wake frames.
func (d *chatboxDocument) isActive() bool {
	return !d.paintedAt.IsZero() && d.paintedAt.Equal(d.app.lastFrameDrawn)
}

func (d *chatboxDocument) nextDue(now time.Time) (time.Time, bool) {
	if d.status != chatboxDocumentReady {
		return time.Time{}, false
	}
	if d.viewport != nil && d.viewport.Animated() != nil && d.viewport.Animated().Animates(d.cb.ReduceMotion) {
		return now, true
	}
	return d.screen.NextDue(now)
}

func (d *chatboxDocument) initVariables() {
	names := [chatVariableCount]string{
		"--chatbox-fill", "--chatbox-border", "--chatbox-size",
		"--chatbox-name-color", "--chatbox-message-color",
		"--chatbox-name-family", "--chatbox-message-family",
		"--chatbox-name-size", "--chatbox-message-size",
		"--chatbox-name-weight", "--chatbox-message-weight",
	}
	for index, name := range names {
		d.variables[index].Name = name
		d.values[index] = make([]style.Value, 1)
		d.variables[index].Values = d.values[index]
	}
}

func (d *chatboxDocument) updateVariables(sc *scene.Scene) {
	prefs := d.app.d.Prefs.Load()
	fill := d.app.partPanelOr(partChatbox, sdl.Color{R: chatboxDefaultColorR, G: chatboxDefaultColorG, B: chatboxDefaultColorB, A: chatboxFullAlpha})
	fill.A = uint8(chatboxFullAlpha * prefs.ChatboxOpacity / uikit.DefaultScalePct)
	if prefs.ChatboxTint && sc.ShownameText != "" {
		fill = chatboxTintFor(sc.ShownameText, fill)
	}
	d.setColor(chatVariableFill, fill)
	d.setColor(chatVariableBorder, uikit.ColAccent)
	boxPct := d.app.boxPct
	if boxPct <= 0 {
		boxPct = uikit.DefaultScalePct
	}
	d.setLength(chatVariableSize, style.Length{Value: float32(boxPct) / chatboxDefaultSizeDivisor, Unit: style.Percent})
	nameColor := uikit.ColAccent
	if prefs.NameColors {
		nameColor = nameColorForDocument(sc.ShownameText, prefs.NameSat, prefs.NameVal)
	}
	d.setColor(chatVariableNameColor, nameColor)
	d.setColor(chatVariableMessageColor, render.TextColor(sc.TextColor))
	d.setString(chatVariableNameFamily, chatboxDefaultFontFamily)
	d.setString(chatVariableMessageFamily, chatboxDefaultFontFamily)
	d.setNumber(chatVariableNameSize, markupDefaultFontSize)
	d.setNumber(chatVariableMessageSize, float32(markupDefaultFontSize*d.app.messagePct())/uikit.DefaultScalePct)
	nameWeight := float32(chatboxRegularWeight)
	if prefs.BoldNamesOn() {
		nameWeight = chatboxBoldWeight
	}
	d.setNumber(chatVariableNameWeight, nameWeight)
	d.setNumber(chatVariableMessageWeight, chatboxRegularWeight)
	d.screen.SetRootVariables(d.variables[:])
}

func nameColorForDocument(text string, saturation, value int) sdl.Color {
	return nameColor(text, float64(saturation)/uikit.DefaultScalePct, float64(value)/uikit.DefaultScalePct)
}

func (d *chatboxDocument) setColor(index int, color sdl.Color) {
	d.values[index][0] = style.Value{Kind: style.ValueColor, Color: style.Color{R: color.R, G: color.G, B: color.B, A: color.A}}
}

func (d *chatboxDocument) setLength(index int, length style.Length) {
	d.values[index][0] = style.Value{Kind: style.ValueLength, Length: length}
}

func (d *chatboxDocument) setString(index int, text string) {
	d.values[index][0] = style.Value{Kind: style.ValueString, Text: text}
}

func (d *chatboxDocument) setNumber(index int, number float32) {
	d.values[index][0] = style.Value{Kind: style.ValueNumber, Number: number}
}

type chatboxContentElement struct {
	document *chatboxDocument
	kind     chatboxContentKind
}

func (e *chatboxContentElement) Measure(attrs uikit.ElementAttrs, avail layout.Rect) (float32, float32) {
	d := e.document
	if d.sc == nil || d.app.d.Markup == nil {
		return 0, 0
	}
	switch e.kind {
	case chatboxContentShowname:
		return d.app.d.Markup.Measure(attrs.Font, d.sc.ShownameText, -1)
	case chatboxContentMessage:
		wrap := float32(-1)
		if avail.W > 0 {
			wrap = avail.W
		}
		return d.app.d.Markup.Measure(attrs.Font, d.sc.MessageText, wrap)
	case chatboxContentCharIcon:
		return d.measureImage(d.charIconKey)
	case chatboxContentEvidence:
		return d.measureImage(d.evidenceKey)
	default:
		return 0, 0
	}
}

func (d *chatboxDocument) measureImage(key string) (float32, float32) {
	if key == "" || d.app.d.Store == nil {
		return 0, 0
	}
	page, ok := d.app.d.Store.Get(key)
	if !ok || page == nil {
		return 0, 0
	}
	return float32(page.W), float32(page.H)
}

func (e *chatboxContentElement) Draw(c *uikit.Ctx, r sdl.FRect, attrs uikit.ElementAttrs) {
	switch e.kind {
	case chatboxContentShowname, chatboxContentMessage:
		e.document.drawText(c, r, attrs, e.kind)
	case chatboxContentCharIcon:
		e.document.drawImage(c, r, attrs, e.document.charIconKey, assets.AssetTypeCharIcon, false)
	case chatboxContentEvidence:
		e.document.drawImage(c, r, attrs, e.document.evidenceKey, assets.AssetTypeMisc, true)
	}
}

func (e *chatboxContentElement) Input(*uikit.ElementInput, sdl.FRect, uikit.ElementAttrs) bool {
	return false
}

func (e *chatboxContentElement) NextDue(time.Time) (time.Time, bool) {
	return time.Time{}, false
}

func (d *chatboxDocument) drawText(c *uikit.Ctx, r sdl.FRect, attrs uikit.ElementAttrs, kind chatboxContentKind) {
	scale := float32(c.Scale.TextDevPct()) / uikit.DefaultScalePct
	if scale <= 0 {
		scale = 1
	}
	rect := sdl.Rect{
		X: int32(math.Round(float64(r.X) / float64(scale))), Y: int32(math.Round(float64(r.Y) / float64(scale))),
		W: int32(math.Round(float64(r.X+r.W)/float64(scale))) - int32(math.Round(float64(r.X)/float64(scale))),
		H: int32(math.Round(float64(r.Y+r.H)/float64(scale))) - int32(math.Round(float64(r.Y)/float64(scale))),
	}
	textStyle := d.textStyle(attrs)
	pct, fitH := uikit.DefaultScalePct, int32(0)
	if d.spec.exportPct > 0 {
		pct, fitH = d.spec.exportPct, d.spec.vp.H
	}
	box := render.ChatboxBox{Rect: rect, Clip: rect, VAlign: render.VAlignCenter, Opacity: attrs.Opacity, OpacitySet: true}
	switch kind {
	case chatboxContentShowname:
		d.app.ensureShowname(d.viewport, nil, nil, d.sc.ShownameText, documentSDLColor(attrs.Color), attrs.Font.Weight >= chatboxBoldWeight, textStyle)
		box.Kind = render.ChatboxShowname
		box.Align = documentTextAlign(attrs.TextAlign)
	case chatboxContentMessage:
		d.app.ensureChatRaster(d.sc, rect.W, true, pct, fitH, textStyle)
		box.Kind = render.ChatboxMessage
		box.ScrollY = chatCrawlOffset(d.viewport.Raster(), d.sc.VisibleRunes, rect.H)
		if d.spec.exportPct == 0 {
			box.ScrollY = d.app.chatCrawlFollow(box.ScrollY)
		}
		if d.spec.exportPct == 0 {
			d.app.chatZoomWheel(rect)
			d.app.handleChatSelect(rect, box.ScrollY, d.sc)
			d.cb.Selection = render.ChatSelection{On: d.app.chatSelActive, Lo: d.app.chatSelA, Hi: d.app.chatSelB, Color: d.app.highlightFill()}
		}
	}
	d.cb.ScalePct = c.Scale.TextDevPct()
	x, y := c.Ren.GetScale()
	_ = c.Ren.SetScale(1, 1)
	d.viewport.DrawChatboxPart(c.Ren, d.sc, d.cb, &box)
	_ = c.Ren.SetScale(x, y)
}

func (d *chatboxDocument) textStyle(attrs uikit.ElementAttrs) chatTextStyle {
	lineHeight := documentLineHeight(attrs)
	devicePct := d.app.ctx.Scale.TextDevPct()
	return chatTextStyle{
		markup: d.app.d.Markup, fontKey: attrs.Font, color: documentSDLColor(attrs.Color),
		rowPitchLogical: int32(lineHeight), rowPitchDevice: int32(math.Round(float64(lineHeight * float32(devicePct) / uikit.DefaultScalePct))),
	}
}

func documentLineHeight(attrs uikit.ElementAttrs) float32 {
	length := attrs.LineHeight
	value := length.Value
	switch length.Unit {
	case style.UnitNumber, style.Em:
		return value * attrs.Font.Size
	case style.Percent:
		return value / chatboxPercentBase * attrs.Font.Size
	case style.Cqh, style.Vh:
		return value / chatboxPercentBase * attrs.ViewportH
	case style.Cqw, style.Vw:
		return value / chatboxPercentBase * attrs.ViewportW
	case style.Px:
		if value > 0 {
			return value
		}
	}
	if attrs.Font.Size > 0 {
		return attrs.Font.Size * chatboxDefaultLineHeight
	}
	return markupDefaultFontSize * chatboxDefaultLineHeight
}

func documentSDLColor(color style.Color) sdl.Color {
	return sdl.Color{R: color.R, G: color.G, B: color.B, A: color.A}
}

func documentTextAlign(align style.TextAlign) render.TextAlign {
	switch align {
	case style.TextAlignCenter:
		return render.AlignCenter
	case style.TextAlignRight:
		return render.AlignRight
	default:
		return render.AlignLeft
	}
}

func (d *chatboxDocument) drawImage(c *uikit.Ctx, r sdl.FRect, attrs uikit.ElementAttrs, key string, assetType assets.AssetType, exact bool) {
	if key == "" || d.app.d.Store == nil {
		return
	}
	page, ok := d.app.d.Store.Get(key)
	if !ok || page == nil || len(page.Frames) == 0 {
		if d.app.d.Media != nil {
			mediaKey := assets.ChainKey(key, assetType)
			if exact {
				mediaKey = assets.ExactKey(key, assetType)
			}
			d.app.d.Media.Get(mediaKey, media.Now, 0) // AssetType: from the content element
		}
		return
	}
	rect := sdl.Rect{X: int32(math.Round(float64(r.X))), Y: int32(math.Round(float64(r.Y))),
		W: int32(math.Round(float64(r.X+r.W))) - int32(math.Round(float64(r.X))),
		H: int32(math.Round(float64(r.Y+r.H))) - int32(math.Round(float64(r.Y)))}
	texture := page.Frames[0]
	var previous sdl.TextureState
	texture.State(&previous)
	_ = texture.SetAlphaMod(uint8(float32(previous.A) * attrs.Opacity))
	x, y := c.Ren.GetScale()
	_ = c.Ren.SetScale(1, 1)
	_ = c.Ren.Copy(texture, nil, &rect)
	_ = c.Ren.SetScale(x, y)
	_ = texture.SetColorMod(previous.R, previous.G, previous.B)
	_ = texture.SetAlphaMod(previous.A)
}

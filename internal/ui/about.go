package ui

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

// The built-in About page: who made AsyncAO and the original developers it builds on.
const (
	aboutRepoURL     = "https://github.com/SyntaxNyah/AsyncAO"
	aboutAO2URL      = "https://github.com/AttorneyOnline/AO2-Client"
	aboutWebAOURL    = "https://github.com/AttorneyOnline/webAO"
	aboutAOSDLURL    = "https://github.com/AttorneyOnline/AO-SDL"
	aboutAOSiteURL   = "https://aceattorneyonline.com"
	aboutArtistURL   = "https://www.instagram.com/hlenbchan2"
	aboutDROURL      = "https://github.com/Killing-Fever-Online/DRO-Client"
	aboutKFOURL      = "https://github.com/Killing-Fever-Online/KFO-Client"
	aboutSDLMixerURL = "https://github.com/libsdl-org/SDL_mixer"

	aboutLinkGroupCount   = 6
	maxAboutPrepareFrames = 120
	aboutOpenWait         = 2 * time.Second
	aboutListVersion      = 1
	aboutMotionQuantum    = time.Second / 60
	motionFloatPrecision  = 3
	motionFloatBits       = 64

	mayoWiggleDur    = 520 * time.Millisecond
	mayoWiggleDeg    = 7.0
	mayoWiggleCycles = 1.5
	mayoTurnFactor   = 2
	mayoFullTurn     = mayoTurnFactor * math.Pi
	mayoCaptionDur   = 1100 * time.Millisecond
	mayoCaptionRise  = 34.0
	mayoCaptionStart = 4.0
	mayoAngleZero    = "0deg"
	mayoRiseZero     = "0px"
	mayoOpacityFull  = "1"
	mayoOpacityEmpty = "0"
	mayoTooltipEmpty = "Pet Mayo!"
	mayoImagePath    = "images/mayo.png"
	mayoPortraitID   = "mayo"
	aboutScrollID    = "about-scroll"
	aboutReadingID   = "reading-column"
	aboutBackID      = "back"
	aboutFirstLinkID = "link-asyncao"
)

type aboutLink struct {
	label string
	url   string
}

// aboutLinkData is immutable: each inner slice is one of the six markup repeat models.
var aboutLinkData = [aboutLinkGroupCount][]aboutLink{
	{
		{"AsyncAO — source & pull requests (AGPL-3.0)", aboutRepoURL},
	},
	{
		{"AO2-Client — the original client (GPLv3)", aboutAO2URL},
		{"DRO-Client — the Danganronpa client (loop-point .ini convention)", aboutDROURL},
		{"KFO-Client — Killing Fever Online's client (music/loop conventions)", aboutKFOURL},
		{"webAO — AO in the browser (asset URL conventions)", aboutWebAOURL},
		{"AO-SDL — an SDL2 AO client (thread-model reference)", aboutAOSDLURL},
		{"aceattorneyonline.com — the AO community", aboutAOSiteURL},
	},
	{
		{"hlenbchan — Mayo mascot & app icon artist (Instagram)", aboutArtistURL},
	},
	{
		{"coder/websocket — WebSocket client (ISC)", "https://github.com/coder/websocket"},
		{"golang.org/x/image — image scaling & codecs (BSD-3)", "https://pkg.go.dev/golang.org/x/image"},
		{"golang.org/x/sync — concurrency primitives (BSD-3)", "https://pkg.go.dev/golang.org/x/sync"},
		{"golang.org/x/text — text encoding (BSD-3)", "https://pkg.go.dev/golang.org/x/text"},
		{"cespare/xxhash — fast hashing for cache keys (MIT)", "https://github.com/cespare/xxhash"},
		{"hashicorp/golang-lru — LRU caches (MPL-2.0)", "https://github.com/hashicorp/golang-lru"},
		{"AO-Underground/aolib (go/v2) — AO2 wire protocol codec, FantaCode + JSON (MIT)", "https://github.com/AO-Underground/aolib"},
		{"santhosh-tekuri/jsonschema (v6) — JSON Schema validation (Apache-2.0)", "https://github.com/santhosh-tekuri/jsonschema"},
	},
	{
		{"SDL3 and SDL3_ttf — windowing, rendering, text & audio (zlib)", "https://www.libsdl.org"},
		{"SDL3_mixer — music & sound mixing (zlib)", aboutSDLMixerURL},
		{"libwebp — WebP image codec (BSD)", "https://chromium.googlesource.com/webm/libwebp"},
		{"libavif — AVIF image codec (BSD)", "https://github.com/AOMediaCodec/libavif"},
		{"dav1d / libaom — AV1 decoders (BSD)", "https://code.videolan.org/videolan/dav1d"},
		{"FreeType — font rasterizer (FreeType License)", "https://freetype.org"},
		{"HarfBuzz — text shaping (MIT)", "https://harfbuzz.github.io"},
		{"Opus / Ogg — audio codecs (BSD, Xiph.Org)", "https://xiph.org"},
		{"libpng / zlib — PNG & deflate (libpng / zlib licences)", "https://www.libpng.org"},
	},
	{
		{"OpenDyslexic — the dyslexia-friendly font (SIL OFL 1.1)", "https://opendyslexic.org"},
	},
}

var aboutLinkBindingNames = [aboutLinkGroupCount]string{"asyncao", "ao", "art", "go", "native", "font"}

const (
	aboutLinkURL uikit.Field = iota
	aboutLinkLabel
)

type aboutLinkList struct {
	rows []aboutLink
}

func (l *aboutLinkList) Len() int        { return len(l.rows) }
func (l *aboutLinkList) Version() uint64 { return aboutListVersion }
func (l *aboutLinkList) Value(row int, field uikit.Field) uikit.Value {
	if row < 0 || row >= len(l.rows) {
		return uikit.Value{}
	}
	switch field {
	case aboutLinkURL:
		return uikit.String(l.rows[row].url)
	case aboutLinkLabel:
		return uikit.String(l.rows[row].label)
	default:
		return uikit.Value{}
	}
}

type aboutMotionTables struct {
	angles    []string
	rises     []string
	opacities []string
}

type aboutFeature struct {
	app              *App
	version          string
	graphics         string
	hasGraphics      bool
	pets             int
	petAt            render.PresentedTime
	tooltip          string
	mayoAngle        string
	caption          string
	captionVisible   bool
	captionRise      string
	captionOpacity   string
	motionActive     bool
	motion           aboutMotionTables
	links            [aboutLinkGroupCount]aboutLinkList
	bindings         *uikit.Bindings
	template         *uikit.ScreenTemplate
	screen           *uikit.ScreenInstance
	painter          *uikit.Painter
	measurer         layout.TextMeasurer
	mascot           *mascotElement
	portraitRect     sdl.Rect
	ready            bool
	prepared         bool
	preparedViewport layout.Rect
	prepareFrames    int
	opening          bool
	openedAt         render.PresentedTime
	openURL          func(string) error
}

// makeAboutMotionTables precomputes CSS values so animation frames only swap strings, never format them.
func makeAboutMotionTables() aboutMotionTables {
	wiggleCount := int(mayoWiggleDur/aboutMotionQuantum) + 1
	captionCount := int(mayoCaptionDur/aboutMotionQuantum) + 1
	tables := aboutMotionTables{
		angles:    make([]string, wiggleCount),
		rises:     make([]string, captionCount),
		opacities: make([]string, captionCount),
	}
	for index := range tables.angles {
		progress := float64(index) * float64(aboutMotionQuantum) / float64(mayoWiggleDur)
		if progress > 1 {
			progress = 1
		}
		angle := mayoWiggleDeg * (1 - progress) * math.Sin(progress*mayoFullTurn*mayoWiggleCycles)
		tables.angles[index] = strconv.FormatFloat(angle, 'f', motionFloatPrecision, motionFloatBits) + "deg"
	}
	for index := range tables.rises {
		progress := float64(index) * float64(aboutMotionQuantum) / float64(mayoCaptionDur)
		if progress > 1 {
			progress = 1
		}
		rise := mayoCaptionStart - mayoCaptionRise*progress
		tables.rises[index] = strconv.FormatFloat(rise, 'f', motionFloatPrecision, motionFloatBits) + "px"
		tables.opacities[index] = strconv.FormatFloat(1-progress, 'f', motionFloatPrecision, motionFloatBits)
	}
	return tables
}

func (a *App) openAbout() {
	if a.Screen() == ScreenAbout || a.about.prepared {
		a.about.opening = false
		a.navigation.Go(ScreenAbout)
		return
	}
	if a.about.opening {
		return
	}
	a.about.opening = true
	a.about.openedAt = a.animationNow()
	a.Scheduler.Invalidate(reasonDamage)
}

func (f *aboutFeature) init(a *App, openURL func(string) error) {
	f.app = a
	f.openURL = openURL
	if f.openURL == nil {
		f.openURL = a.d.Desktop.OpenURL
	}
	f.version = protocol.Version
	f.graphics = a.d.GraphicsName
	f.hasGraphics = f.graphics != ""
	f.tooltip = mayoTooltipEmpty
	f.mayoAngle = mayoAngleZero
	f.captionRise = mayoRiseZero
	f.captionOpacity = mayoOpacityFull
	for index := range f.links {
		f.links[index].rows = aboutLinkData[index]
	}
	var images uikit.ImageSource
	if a.d.ThemeImages != nil {
		images = a.d.ThemeImages
	}
	themeName := ""
	if a.d.ThemePackage != nil {
		themeName = a.d.ThemePackage.Name
	}
	f.mascot = newMascotElement(a, images, themeName, a.animationNow)
	var fonts uikit.FontSource
	if a.d.Markup != nil {
		fonts = a.d.Markup
		f.measurer = a.d.Markup
	}
	f.painter = uikit.NewPainter(a.ctx, images, fonts)
	registry, err := uikit.NewBindings(f.makeBindings())
	if err != nil {
		log.Printf("ui: About bindings: %v", err)
		return
	}
	f.bindings = registry
	if a.d.ThemePackage == nil || a.d.Markup == nil {
		return
	}
	a.d.Markup.CompileScreen("about", registry, f.compiled)
}

// compiled installs the worker's immutable template on the game thread. Until this runs, About has no screen to draw.
func (f *aboutFeature) compiled(template *uikit.ScreenTemplate, problems []theme.Problem) {
	if len(problems) != 0 {
		log.Printf("ui: About theme: %v", problems)
		return
	}
	if template == nil || f.measurer == nil {
		return
	}
	if f.template == template && f.screen != nil {
		f.resetPreparation()
		return
	}
	f.template = template
	started := time.Now()
	f.screen = uikit.NewScreenInstance(template, f.bindings, f.navigate, f.measurer)
	if f.app != nil && f.app.ctx != nil {
		f.app.ctx.FrameSteps.ScreenCompile += time.Since(started)
	}
	f.resetPreparation()
}

func (f *aboutFeature) resetPreparation() {
	f.ready = false
	f.prepared = false
	f.preparedViewport = layout.Rect{}
	f.prepareFrames = 0
	f.opening = false
}

func (f *aboutFeature) makeBindings() []uikit.Binding {
	bindings := []uikit.Binding{
		uikit.TextValue("about.version", &f.version),
		uikit.TextValue("about.graphics", &f.graphics),
		uikit.BoolValue("about.has_graphics", &f.hasGraphics),
		uikit.TextFunc("about.mayo_tooltip", func() string { return f.tooltip }),
		uikit.IntValue("about.pet_count", &f.pets),
		uikit.TextValue("about.mayo_angle", &f.mayoAngle),
		uikit.TextValue("about.caption", &f.caption),
		uikit.BoolValue("about.caption_visible", &f.captionVisible),
		uikit.TextValue("about.caption_rise", &f.captionRise),
		uikit.TextValue("about.caption_opacity", &f.captionOpacity),
		uikit.Action("about.open", f.open, 1),
		uikit.Action("about.pet_mayo", func([]uikit.Value) { f.petMayo() }, 0),
		uikit.Element(uikit.GoElementSpec{Tag: "mascot", New: func() uikit.GoElement { return f.mascot }}),
	}
	for index, name := range aboutLinkBindingNames {
		bindings = append(bindings, uikit.List("about.links."+name, &f.links[index], "url", "label"))
	}
	return bindings
}

func (f *aboutFeature) open(args []uikit.Value) {
	if len(args) == 0 || args[0].Text == "" {
		return
	}
	url := args[0].Text
	if err := f.openURL(url); err != nil {
		log.Printf("ui: opening %s: %v", url, err)
	}
}

func (f *aboutFeature) navigate(name string) {
	if name == "back" {
		f.leave()
	}
}

func (f *aboutFeature) leave() {
	if f.mascot != nil {
		f.mascot.clear()
	}
	if f.app != nil {
		f.app.navigation.Back()
	}
}

func (f *aboutFeature) petMayo() {
	f.pets++
	var now render.PresentedTime
	if f.app != nil {
		now = f.app.animationNow()
	}
	f.petAt = now
	f.caption = mayoPetFlavor(f.pets)
	f.tooltip = mayoTooltip(f.pets)
	f.updateMotion(now)
	if f.mascot != nil {
		f.mascot.spawn(f.portraitRect)
	}
}

func mayoTooltip(count int) string {
	if count == 0 {
		return mayoTooltipEmpty
	}
	return fmt.Sprintf("Pet Mayo!  (petted %d)", count)
}

func aboutMotionIndex(elapsed time.Duration, length int) int {
	if elapsed <= 0 {
		return 0
	}
	index := int(elapsed / aboutMotionQuantum)
	if index >= length {
		return length - 1
	}
	return index
}

func (f *aboutFeature) updateMotion(now render.PresentedTime) {
	f.motionActive = false
	if f.petAt.IsZero() {
		f.mayoAngle = mayoAngleZero
		f.captionVisible = false
		f.captionRise = mayoRiseZero
		f.captionOpacity = mayoOpacityFull
		return
	}
	if f.motion.angles == nil {
		f.motion = makeAboutMotionTables() // Most players never pet Mayo, so the sine tables wait for the first pet.
	}
	elapsed := now.Sub(f.petAt)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed < mayoWiggleDur {
		f.mayoAngle = f.motion.angles[aboutMotionIndex(elapsed, len(f.motion.angles))]
		f.motionActive = true
	} else {
		f.mayoAngle = mayoAngleZero
	}
	if elapsed < mayoCaptionDur {
		index := aboutMotionIndex(elapsed, len(f.motion.rises))
		f.captionVisible = true
		f.captionRise = f.motion.rises[index]
		f.captionOpacity = f.motion.opacities[index]
		f.motionActive = true
	} else {
		f.captionVisible = false
		f.captionRise = mayoRiseZero
		f.captionOpacity = mayoOpacityEmpty
	}
}

func (f *aboutFeature) begin(viewport layout.Rect, now render.PresentedTime) {
	if f.screen == nil {
		return
	}
	f.updateMotion(now)
	f.screen.BeginFrame(f.app.ctx, viewport, now)
	f.ready = true
	if rect, ok := f.screen.RectForID(mayoPortraitID); ok {
		f.portraitRect = rect
	}
}

func (f *aboutFeature) viewport(w, h int32) layout.Rect {
	top := f.app.topChromeH()
	return layout.Rect{Y: float32(top), W: float32(w), H: float32(max(0, h-top))}
}

func (f *aboutFeature) prepare(w, h int32, now render.PresentedTime) {
	if f.app == nil {
		return
	}
	viewport := f.viewport(w, h)
	if f.prepared && f.preparedViewport == viewport {
		return
	}
	f.prepareFrames++
	f.preparedViewport = viewport
	if f.screen != nil {
		f.prepared = f.screen.Prepare(f.app.ctx, f.painter, viewport, now)
	}
	if f.prepared || f.prepareFrames >= maxAboutPrepareFrames && !f.opening {
		return
	}
	f.app.NoteAnimating()
}

func (f *aboutFeature) draw(w, h int32) {
	if f.screen == nil {
		return
	}
	viewport := f.viewport(w, h)
	f.begin(viewport, f.app.animationNow())
	f.screen.Paint(f.painter)
	f.preparedViewport = viewport
	f.prepared = !f.screen.Preparing(f.app.ctx) && f.painter.Missing == 0
	if f.motionActive || f.mascot.ready || !f.prepared {
		f.app.NoteAnimating()
	}
}

func (f *aboutFeature) nextDue(now time.Time) (time.Time, bool) {
	if f.screen == nil || !f.ready {
		return time.Time{}, false
	}
	if f.motionActive {
		return now, true
	}
	return f.screen.NextDue(now)
}

// mayoPetFlavor is the caption for the Nth pet: a milestone fires at its exact count, others show the running count.
func mayoPetFlavor(n int) string {
	for _, milestone := range mayoMilestones {
		if n == milestone.count {
			return milestone.caption
		}
	}
	return fmt.Sprintf("*pet pet*  (%d)", n)
}

type mayoMilestone struct {
	count   int
	caption string
}

//nolint:mnd // The count field gives each milestone table row its meaning.
var mayoMilestones = [...]mayoMilestone{
	{1, "You petted Mayo!"},
	{5, "Mayo wags happily (5)"},
	{10, "Mayo is delighted! (10)"},
	{15, "Mayo leans into it (15)"},
	{20, "Mayo does a happy spin (20)"},
	{25, "Mayo purrs contentedly (25)"},
	{30, "Mayo shares her burger (30)"},
	{40, "Mayo channels a spirit (40)"},
	{50, "Mayo loves you! (50)"},
	{69, "Nice. Mayo approves (69)"},
	{75, "Mayo is your best friend now (75)"},
	{100, "Mayo has ascended! (100)"},
	{125, "Mayo can't stop giggling (125)"},
	{150, "Mayo demands more burgers (150)"},
	{200, "OBJECTION! ...to you stopping (200)"},
	{250, "Mayo is basically a cat now (250)"},
	{300, "Mayo is overwhelmed with joy (300)"},
	{400, "Steel Samurai marathon! (400)"},
	{500, "Mayo: certified gopher (500)"},
	{666, "Mayo channels something spooky (666)"},
	{750, "...are your fingers okay? (750)"},
	{1000, "Mayo eternal. You win. (1000)"},
}

// openBrowser opens a web address; a failure only logs, as no click depends on it.
func (a *App) openBrowser(url string) {
	if err := a.d.Desktop.OpenURL(url); err != nil {
		log.Printf("ui: opening %s: %v", url, err)
	}
}

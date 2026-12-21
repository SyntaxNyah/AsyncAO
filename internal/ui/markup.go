package ui

import (
	"fmt"
	"log"
	"maps"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/safepath"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	markupFontRequestCap     = 256
	markupFontResultCap      = 64
	markupFontCacheCap       = 256
	markupFontFaceSourceCap  = 16
	markupImageResultCap     = 4
	markupImageCap           = render.ThemeMediaCap
	markupScreenRequestCap   = 8
	markupScreenResultCap    = 8
	markupReloadResultCap    = 1
	markupReloadRequestCap   = 1
	markupPollScreenCap      = 4
	markupPollReloadCap      = 4
	markupPollFontCap        = 16
	markupPollImageCap       = 2
	markupRasterRequestCap   = 8192
	markupRasterWorkerCount  = 2
	markupEffectResultCap    = 64
	markupTextResultCap      = 64
	markupScreenCacheCap     = 8
	markupDefaultFontSize    = 16
	markupMaxFontSize        = 512
	markupMaxDeviceFontSize  = 4096
	markupMaxTextLines       = 4096
	markupMinFontPixels      = 1
	markupMinWrapWidth       = 1
	markupBoldWeight         = 700
	markupPercent            = 100
	markupFallbackLineHeight = 1.25
	markupUserCSSFile        = "user.css"
)

// MarkupServices resolves markup fonts and theme images on one worker and lands them on the render thread.
type MarkupServices struct {
	ctx         *uikit.Ctx
	db          *uikit.FontDatabase
	store       *render.TextureStore
	images      *uikit.TextureImages
	pkg         *theme.Package // render thread; workerPkg is the worker's separate pointer.
	workerPkg   *theme.Package
	dir         string
	animated    bool
	watcher     *theme.Watcher
	watchTicker *time.Ticker
	watchTicks  <-chan time.Time

	requests       chan style.FontKey
	fontResults    chan markupFontResult
	imageResults   chan markupImageResult
	screenRequests chan markupScreenRequest
	screenResults  chan markupScreenResult
	installs       chan markupInstall
	reloadResults  chan markupReloadResult
	rasterRequests chan markupRasterRequest
	effectResults  chan uikit.EffectResult
	textResults    chan uikit.TextResult
	done           chan struct{}
	workerDone     chan struct{}
	rasterWorkers  sync.WaitGroup
	closeOnce      sync.Once
	closed         bool
	changed        atomic.Bool

	screens          map[string]markupScreenRequest // worker only.
	workerGeneration uint64
	generation       uint64 // render thread.
	reloadSerial     uint64 // worker only.
	landedReload     uint64 // render thread.
	reportLines      []string
	reportDirty      bool

	pending   map[style.FontKey]bool
	fonts     map[style.FontKey]*markupFont
	fontOrder []style.FontKey
	devicePct int32

	screenCache map[markupScreenKey]*uikit.ScreenTemplate
	screenOrder []markupScreenKey

	imageBytes   map[string]int64
	imageTotal   int64
	imageByteCap int64
	imageItemCap int64
}

type markupFontResult struct {
	key        style.FontKey
	data       []byte
	generation uint64
}

type markupImageResult struct {
	path       string
	dec        *assets.Decoded
	generation uint64
}

type markupScreenRequest struct {
	name     string
	root     *theme.Node
	sheets   []*theme.Sheet
	bindings *uikit.Bindings
	ready    func(*uikit.ScreenTemplate, []theme.Problem)
}

type markupScreenKey struct {
	name     string
	bindings *uikit.Bindings
}

type markupScreenResult struct {
	request    markupScreenRequest
	template   *uikit.ScreenTemplate
	problems   []theme.Problem
	generation uint64
}

type markupReloadResult struct {
	serial uint64
	report []theme.Problem
}

// markupInstall hands the worker the package the render thread just installed.
type markupInstall struct {
	pkg        *theme.Package
	generation uint64
}

type markupRasterKind uint8

const (
	markupRasterEffect markupRasterKind = iota
	markupRasterText
)

type markupRasterRequest struct {
	kind   markupRasterKind
	effect uikit.EffectRequest
	text   uikit.TextRequest
}

type markupFont struct {
	data    []byte
	logical *ttf.Font
	device  *ttf.Font
}

var _ uikit.FontSource = (*MarkupServices)(nil)
var _ layout.TextMeasurer = (*MarkupServices)(nil)
var _ uikit.ImageMeasurer = (*MarkupServices)(nil)
var _ uikit.RasterWorker = (*MarkupServices)(nil)

// NewMarkupServices starts the single theme worker. Registration, font reads, image decodes and reloads never run on its caller.
func NewMarkupServices(ctx *uikit.Ctx, db *uikit.FontDatabase, store *render.TextureStore, images *uikit.TextureImages, pkg *theme.Package, dir string, texBudgetMiB int, animated bool, watchEnabled func() bool) *MarkupServices {
	s := &MarkupServices{
		ctx: ctx, db: db, store: store, images: images, pkg: pkg, workerPkg: pkg, dir: dir, animated: animated,
		requests:       make(chan style.FontKey, markupFontRequestCap),
		fontResults:    make(chan markupFontResult, markupFontResultCap),
		imageResults:   make(chan markupImageResult, markupImageResultCap),
		screenRequests: make(chan markupScreenRequest, markupScreenRequestCap),
		screenResults:  make(chan markupScreenResult, markupScreenResultCap),
		installs:       make(chan markupInstall, markupReloadRequestCap),
		reloadResults:  make(chan markupReloadResult, markupReloadResultCap),
		rasterRequests: make(chan markupRasterRequest, markupRasterRequestCap),
		effectResults:  make(chan uikit.EffectResult, markupEffectResultCap),
		textResults:    make(chan uikit.TextResult, markupTextResultCap),
		done:           make(chan struct{}),
		workerDone:     make(chan struct{}),
		pending:        make(map[style.FontKey]bool, markupFontRequestCap),
		fonts:          make(map[style.FontKey]*markupFont, markupFontCacheCap),
		screens:        make(map[string]markupScreenRequest, markupScreenRequestCap),
		screenCache:    make(map[markupScreenKey]*uikit.ScreenTemplate, markupScreenCacheCap),
		devicePct:      markupPercent,
		imageBytes:     make(map[string]int64, markupImageCap),
		imageByteCap:   render.ThemeMediaByteCap(texBudgetMiB),
		imageItemCap:   render.ThemeMediaItemByteCap(texBudgetMiB),
	}
	if dir != "" {
		s.watcher = theme.NewWatcher(pkg, dir, theme.WatchInterval, watchEnabled)
		s.watchTicker = time.NewTicker(theme.WatchInterval)
		s.watchTicks = s.watchTicker.C
	}
	s.setReport(theme.BuildReport(pkg, nil))
	if ctx != nil && ctx.Scale != nil {
		s.devicePct = ctx.Scale.TextDevPct()
	}
	if ctx != nil {
		ctx.SetRasterWorker(s)
	}
	go s.run()
	for range markupRasterWorkerCount - 1 {
		s.rasterWorkers.Add(1)
		go s.runRasterWorker()
	}
	return s
}

// runRasterWorker owns one locked thread and its own font faces. SDL_ttf calls therefore stay on the thread that
// opened each face, while the bounded pool prepares independent labels and effects in parallel.
func (s *MarkupServices) runRasterWorker() {
	defer s.rasterWorkers.Done()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rasterizer := uikit.NewTextRasterizer()
	defer rasterizer.Close()
	for {
		select {
		case <-s.done:
			return
		case request := <-s.rasterRequests:
			s.raster(request, rasterizer)
		}
	}
}

func (s *MarkupServices) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(s.workerDone)
	rasterizer := uikit.NewTextRasterizer()
	defer rasterizer.Close()
	s.sendReload(markupReloadResult{report: s.makeReport(s.workerPkg, nil)})
	if s.workerPkg != nil && s.db != nil {
		s.registerThemeFonts()
	}
	images := markupThemeImagePaths(s.workerPkg)
	for {
		select {
		case <-s.watchTicks:
			s.pollWatch()
		default:
		}
		select {
		case install := <-s.installs:
			s.install(install, &images)
			continue
		default:
		}
		// Compilation is the worker's first priority: a screen must not wait behind a theme's image backlog.
		select {
		case request := <-s.screenRequests:
			s.compileScreen(request)
			continue
		default:
		}
		select {
		case key := <-s.requests:
			s.resolveFont(key)
			continue
		default:
		}
		select {
		case request := <-s.rasterRequests:
			s.raster(request, rasterizer)
			continue
		default:
		}
		if len(images) > 0 {
			file := images[0]
			images = images[1:]
			s.decodeThemeImage(file)
			continue
		}
		select {
		case <-s.done:
			return
		case <-s.watchTicks:
			s.pollWatch()
		case install := <-s.installs:
			s.install(install, &images)
		case request := <-s.screenRequests:
			s.compileScreen(request)
		case key := <-s.requests:
			s.resolveFont(key)
		case request := <-s.rasterRequests:
			s.raster(request, rasterizer)
		}
	}
}

// LoadPackage reads the theme folder and its problem report; safe from any goroutine, and the only package loader.
// A failed load returns a nil package, so the last good one stays installed.
func (s *MarkupServices) LoadPackage() (*theme.Package, []theme.Problem) {
	var pkg *theme.Package
	var err error
	if s.dir == "" {
		pkg, err = theme.LoadDefaultPackage()
	} else {
		pkg, err = theme.LoadPackage(s.dir)
	}
	if err == nil && pkg == nil {
		err = fmt.Errorf("theme: loader returned an empty package")
	}
	report := s.makeReport(pkg, err)
	if err != nil {
		pkg = nil
	}
	return pkg, report
}

// Install lands a loaded generation on the render thread: the package is visible to every reader at once, and the
// worker follows. A nil package only replaces the report.
func (s *MarkupServices) Install(pkg *theme.Package, report []theme.Problem) {
	if s == nil || s.closed {
		return
	}
	s.setReport(report)
	s.reportDirty = true
	if pkg == nil {
		return
	}
	s.installPackage(pkg, s.generation+1)
	install := markupInstall{pkg: pkg, generation: s.generation}
	for {
		select {
		case s.installs <- install:
			return
		default:
		}
		select {
		case <-s.installs:
		default:
		}
	}
}

// TakeChanged reports, once, that the watcher saw the theme folder change; the caller then reloads.
func (s *MarkupServices) TakeChanged() bool {
	return s != nil && s.changed.Swap(false)
}

func (s *MarkupServices) pollWatch() {
	if s.watcher == nil {
		return
	}
	changed, err := s.watcher.Poll(time.Now())
	if err != nil {
		s.reloadSerial++
		s.sendReload(markupReloadResult{serial: s.reloadSerial, report: s.makeReport(s.workerPkg, err)})
		return
	}
	if changed {
		s.changed.Store(true)
		uikit.PushWake()
	}
}

func (s *MarkupServices) install(install markupInstall, images *[]string) {
	s.workerPkg = install.pkg
	s.workerGeneration = install.generation
	clear(s.screenCache)
	s.screenOrder = nil
	if s.db != nil && s.dir != "" {
		s.registerThemeFonts()
	}
	*images = markupThemeImagePaths(s.workerPkg)
	for _, request := range s.screens {
		s.compileScreen(request)
	}
}

func (s *MarkupServices) makeReport(pkg *theme.Package, loadErr error) []theme.Problem {
	var userCSS []byte
	if pkg != nil {
		root := config.UserThemesDir()
		if root != "" {
			file := filepath.Join(root, pkg.Name, markupUserCSSFile)
			data, err := os.ReadFile(file)
			if err == nil {
				userCSS = data
			} else if !os.IsNotExist(err) && loadErr == nil {
				loadErr = err
			}
		}
	}
	report := theme.BuildReport(pkg, userCSS)
	if loadErr != nil {
		pos := theme.Pos{Line: 1, Col: 1}
		if pkg != nil && pkg.Layout != nil {
			pos = pkg.Layout.Pos
		}
		report = append(report, theme.Problem{Pos: pos, Msg: loadErr.Error(), Kind: theme.ProblemError})
	}
	return report
}

func (s *MarkupServices) sendReload(result markupReloadResult) {
	select {
	case s.reloadResults <- result:
		uikit.PushWake()
	case <-s.done:
	}
}

func (s *MarkupServices) setReport(problems []theme.Problem) {
	lines := make([]string, 0, len(problems)+1)
	if len(problems) == 0 {
		lines = append(lines, "No theme problems found.")
	}
	for _, problem := range problems {
		kind := "notice"
		if problem.Kind == theme.ProblemError {
			kind = "error"
		}
		location := problem.Pos.File
		if problem.Pos.Line != 0 {
			location = fmt.Sprintf("%s:%d:%d", location, problem.Pos.Line, problem.Pos.Col)
		}
		if location == "" {
			lines = append(lines, kind+": "+problem.Msg)
		} else {
			lines = append(lines, location+": "+kind+": "+problem.Msg)
		}
	}
	s.reportLines = lines
}

// TakeReport returns a completed reload's report once, or nil when no reload report is waiting.
func (s *MarkupServices) TakeReport() []string {
	if s == nil || !s.reportDirty {
		return nil
	}
	s.reportDirty = false
	return s.reportLines
}

// CompileScreen queues compilation on the theme worker and runs ready from Poll on the game thread without blocking on a full queue.
func (s *MarkupServices) CompileScreen(name string, bindings *uikit.Bindings, ready func(*uikit.ScreenTemplate, []theme.Problem)) {
	if s == nil || s.closed || ready == nil {
		return
	}
	request := markupScreenRequest{name: name, bindings: bindings, ready: ready}
	select {
	case s.screenRequests <- request:
	default:
		log.Printf("ui: markup screen queue full: %s", name)
	}
}

// CompileFragment queues one self-contained document on the theme worker.
func (s *MarkupServices) CompileFragment(root *theme.Node, sheets []*theme.Sheet, bindings *uikit.Bindings, ready func(*uikit.ScreenTemplate, []theme.Problem)) {
	if s == nil || s.closed || ready == nil {
		return
	}
	request := markupScreenRequest{root: root, sheets: sheets, bindings: bindings, ready: ready}
	select {
	case s.screenRequests <- request:
	default:
		log.Printf("ui: markup document queue full")
	}
}

func (s *MarkupServices) compileScreen(request markupScreenRequest) {
	var template *uikit.ScreenTemplate
	var problems []theme.Problem
	if request.root != nil {
		template, problems = uikit.CompileFragment(s.workerPkg, request.root, request.sheets, request.bindings)
	} else {
		if len(s.screens) < markupScreenRequestCap || s.screens[request.name].ready != nil {
			s.screens[request.name] = request
		}
		key := markupScreenKey{name: request.name, bindings: request.bindings}
		var cached bool
		template, cached = s.screenCache[key]
		if !cached {
			template, problems = uikit.CompileScreen(s.workerPkg, request.name, request.bindings)
			if template != nil && len(problems) == 0 {
				if len(s.screenOrder) >= markupScreenCacheCap {
					delete(s.screenCache, s.screenOrder[0])
					s.screenOrder = s.screenOrder[1:]
				}
				s.screenCache[key] = template
				s.screenOrder = append(s.screenOrder, key)
			}
		}
	}
	select {
	case s.screenResults <- markupScreenResult{request: request, template: template, problems: problems, generation: s.workerGeneration}:
		uikit.PushWake()
	case <-s.done:
	}
}

// QueueEffect adds one effect job without blocking the render thread.
func (s *MarkupServices) QueueEffect(request uikit.EffectRequest) bool {
	return s.queueRaster(markupRasterRequest{kind: markupRasterEffect, effect: request})
}

// TakeEffect returns one finished effect buffer, if any.
func (s *MarkupServices) TakeEffect() (uikit.EffectResult, bool) {
	if s == nil {
		return uikit.EffectResult{}, false
	}
	select {
	case result := <-s.effectResults:
		return result, true
	default:
		return uikit.EffectResult{}, false
	}
}

// QueueText adds one label job without blocking the render thread.
func (s *MarkupServices) QueueText(request uikit.TextRequest) bool {
	return s.queueRaster(markupRasterRequest{kind: markupRasterText, text: request})
}

// TakeText returns one finished label buffer, if any.
func (s *MarkupServices) TakeText() (uikit.TextResult, bool) {
	if s == nil {
		return uikit.TextResult{}, false
	}
	select {
	case result := <-s.textResults:
		return result, true
	default:
		return uikit.TextResult{}, false
	}
}

func (s *MarkupServices) queueRaster(request markupRasterRequest) bool {
	if s == nil || s.closed {
		return false
	}
	select {
	case s.rasterRequests <- request:
		return true
	default:
		return false
	}
}

func (s *MarkupServices) raster(request markupRasterRequest, rasterizer *uikit.TextRasterizer) {
	if request.kind == markupRasterEffect {
		result := uikit.RasterEffect(request.effect)
		select {
		case s.effectResults <- result:
			uikit.PushWake()
		case <-s.done:
			result.Release()
		}
		return
	}
	result := rasterizer.RasterText(request.text)
	select {
	case s.textResults <- result:
		uikit.PushWake()
	case <-s.done:
		result.Release()
	}
}

func (s *MarkupServices) registerThemeFonts() {
	if s.dir != "" {
		s.db.AddFolder(s.dir)
	}
	for _, sheet := range s.workerPkg.Sheets {
		s.registerFontSheet(sheet, "")
	}
	if s.workerPkg.Chatbox != nil {
		for _, sheet := range s.workerPkg.Chatbox.Sheets {
			s.registerFontSheet(sheet, "chatbox/")
		}
	}
}

func (s *MarkupServices) registerFontSheet(sheet *theme.Sheet, prefix string) {
	for _, face := range sheet.FontFaces {
		family := ""
		sources := make([]string, 0, markupFontFaceSourceCap)
		for _, decl := range face.Decls {
			switch decl.Prop {
			case "font-family":
				if len(decl.Value) > 0 {
					family = strings.Trim(strings.TrimSpace(decl.Value[len(decl.Value)-1].Text), `"'`)
				}
			case "src":
				sources = markupFontSources(decl.Value, sources)
			}
		}
		if family == "" {
			continue
		}
		for _, file := range sources {
			s.db.AddFont(family, filepath.Join(s.dir, filepath.FromSlash(prefix+file)))
		}
	}
}

func markupFontSources(tokens []theme.Token, out []string) []string {
	for i := 0; i+1 < len(tokens) && len(out) < markupFontFaceSourceCap; i++ {
		if tokens[i].Kind != theme.TokenFunction || !strings.EqualFold(tokens[i].Text, "url(") {
			continue
		}
		if file, ok := markupPackagePath(tokens[i+1].Text); ok {
			out = append(out, file)
		}
		i++
	}
	return out
}

func markupPackagePath(raw string) (string, bool) {
	ref := strings.Trim(strings.TrimSpace(raw), `"'`)
	if ref == "" || strings.Contains(ref, "{") {
		return "", false
	}
	u, err := url.Parse(ref)
	if err != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "/") {
		return "", false
	}
	file := path.Clean(u.Path)
	if file == "." || safepath.UnsafeRel(file) || safepath.TooDeep(file, safepath.MaxDepth) {
		return "", false
	}
	return file, true
}

func markupThemeImagePaths(pkg *theme.Package) []string {
	if pkg == nil {
		return nil
	}
	paths := make([]string, 0, min(len(pkg.Files), markupImageCap))
	for _, file := range slices.Sorted(maps.Keys(pkg.Files)) {
		data := pkg.Files[file]
		if len(data) > themeMediaFileByteCap || !assets.Sniff(data).IsImage() {
			continue
		}
		paths = append(paths, file)
		if len(paths) >= markupImageCap {
			break
		}
	}
	return paths
}

func (s *MarkupServices) decodeThemeImage(file string) {
	data := s.workerPkg.Files[file]
	dec, err := assets.DecodeImage(data, s.animated)
	if err != nil {
		return
	}
	dec = downscaleThemeMedia(dec)
	select {
	case s.imageResults <- markupImageResult{path: file, dec: dec, generation: s.workerGeneration}:
		uikit.PushWake()
	case <-s.done:
		dec.Release()
	}
}

func (s *MarkupServices) resolveFont(key style.FontKey) {
	result := markupFontResult{key: key, generation: s.workerGeneration}
	if s.db != nil && strings.TrimSpace(key.Family) != "" {
		var folders []string
		if s.dir != "" {
			folders = append(folders, s.dir)
		}
		if face, ok := s.db.Find(key.Family, "", folders...); ok {
			result.data, _ = s.db.Load(face)
		}
	}
	select {
	case s.fontResults <- result:
		uikit.PushWake()
	case <-s.done:
	}
}

// Face returns a ready face, or the kit's face while the worker resolves the requested family. Render thread.
func (s *MarkupServices) Face(font style.FontKey, text string) *ttf.Font {
	if s == nil {
		return nil
	}
	if entry, ok := s.fonts[font]; ok {
		if entry.logical != nil {
			return entry.logical
		}
		return s.fallbackFace(text)
	}
	if !s.closed && !s.pending[font] && len(s.pending) < markupFontRequestCap {
		select {
		case s.requests <- font:
			s.pending[font] = true
		default:
		}
	}
	return s.fallbackFace(text)
}

func (s *MarkupServices) fallbackFace(text string) *ttf.Font {
	if s.ctx == nil || s.ctx.Fonts == nil {
		return nil
	}
	return s.ctx.Fonts.ChromeFaceFor(text)
}

// Measure measures through the kit's memoized text pipeline. Render thread.
func (s *MarkupServices) Measure(font style.FontKey, text string, wrapW float32) (float32, float32) {
	return measureMarkupText(s, s.ctx, font, text, wrapW)
}

type markupTextSource interface {
	uikit.FontSource
	LineHeight(style.FontKey) float32
}

func measureMarkupText(source markupTextSource, ctx *uikit.Ctx, font style.FontKey, text string, wrapW float32) (float32, float32) {
	face := source.Face(font, text)
	lineHeight := source.LineHeight(font)
	if face == nil || text == "" || ctx == nil || ctx.Text == nil {
		return 0, lineHeight
	}
	bold := font.Weight >= markupBoldWeight
	measure := func(value string) int32 {
		return ctx.Text.DrawnWidth(face, value, bold)
	}
	if wrapW < 0 {
		return float32(measure(text)), lineHeight
	}
	maxWidth := int32(markupMinWrapWidth)
	if wrapW >= float32(math.MaxInt32) {
		maxWidth = math.MaxInt32
	} else if wrapW > markupMinWrapWidth {
		maxWidth = int32(wrapW)
	}
	lines := render.WrapMeasured(measure, text, maxWidth, markupMaxTextLines)
	width := int32(0)
	for _, line := range lines {
		width = max(width, measure(line))
	}
	return float32(width), lineHeight * float32(len(lines))
}

// MinContent returns the widest word through the same measurement cache as Measure. Render thread.
func (s *MarkupServices) MinContent(font style.FontKey, text string) float32 {
	return minContentMarkupText(s, s.ctx, font, text)
}

func minContentMarkupText(source markupTextSource, ctx *uikit.Ctx, font style.FontKey, text string) float32 {
	face := source.Face(font, text)
	if face == nil || ctx == nil || ctx.Text == nil {
		return 0
	}
	bold := font.Weight >= markupBoldWeight
	widest := int32(0)
	for _, word := range strings.Fields(text) {
		width := ctx.Text.DrawnWidth(face, word, bold)
		widest = max(widest, width)
	}
	return float32(widest)
}

// GlyphSize returns the ready face's actual glyph bounds for CSS font units.
func (s *MarkupServices) GlyphSize(font style.FontKey, text string) (float32, float32, bool) {
	face := s.Face(font, text)
	if face == nil {
		return 0, 0, false
	}
	width, height, err := face.SizeUTF8(text)
	return float32(width), float32(height), err == nil && width > 0 && height > 0
}

// LineHeight returns the ready face's height, or a size-based height while it loads. Render thread.
func (s *MarkupServices) LineHeight(font style.FontKey) float32 {
	if s != nil {
		_ = s.Face(font, "")
		if entry, ok := s.fonts[font]; ok && entry.logical != nil {
			return float32(entry.logical.Height())
		}
	}
	size := font.Size
	if size <= 0 {
		size = markupDefaultFontSize
	}
	return size * markupFallbackLineHeight
}

// MeasureImage returns a resident image's intrinsic size, or zero while it is unavailable.
func (s *MarkupServices) MeasureImage(key string) (float32, float32) {
	if s == nil || s.store == nil {
		return 0, 0
	}
	page, ok := s.store.Get(key)
	if !ok || page == nil {
		return 0, 0
	}
	return float32(page.W), float32(page.H)
}

// Poll opens finished fonts and uploads finished images on the render thread.
func (s *MarkupServices) Poll() {
	if s == nil || s.closed {
		return
	}
	s.pollReload()
	s.rebuildDeviceFaces()
	s.pollScreens()
	fonts := 0
	for fonts < markupPollFontCap {
		select {
		case result := <-s.fontResults:
			s.installFont(result)
			fonts++
		default:
			goto fontsDone
		}
	}
fontsDone:
	if fonts == markupPollFontCap {
		uikit.PushWake()
	}
	images := 0
	for images < markupPollImageCap {
		select {
		case result := <-s.imageResults:
			s.installImage(result)
			images++
		default:
			return
		}
	}
	if images == markupPollImageCap {
		uikit.PushWake()
	}
}

func (s *MarkupServices) pollReload() {
	for count := 0; count < markupPollReloadCap; count++ {
		select {
		case result := <-s.reloadResults:
			if result.serial < s.landedReload {
				continue
			}
			s.landedReload = result.serial
			s.setReport(result.report)
			if result.serial != 0 {
				s.reportDirty = true
			}
		default:
			return
		}
	}
	uikit.PushWake()
}

// Package is the generation every consumer reads; render thread only, and nil on a nil service.
func (s *MarkupServices) Package() *theme.Package {
	if s == nil {
		return nil
	}
	return s.pkg
}

func (s *MarkupServices) installPackage(pkg *theme.Package, generation uint64) {
	if s.store != nil && s.pkg != nil {
		for file := range s.imageBytes {
			s.store.Remove(uikit.ThemeImageKey(s.pkg.Name, file))
		}
	}
	clear(s.imageBytes)
	s.imageTotal = 0
	for key := range s.fonts {
		s.removeFont(key)
	}
	clear(s.pending)
	s.fontOrder = nil
	s.pkg = pkg
	s.generation = generation
	if s.images != nil {
		s.images.ImageArrived()
	}
	uikit.PushWake()
}

func (s *MarkupServices) pollScreens() {
	for count := 0; count < markupPollScreenCap; count++ {
		select {
		case result := <-s.screenResults:
			if result.generation == s.generation {
				result.request.ready(result.template, result.problems)
			}
		default:
			return
		}
	}
	uikit.PushWake()
}

func (s *MarkupServices) installFont(result markupFontResult) {
	if result.generation != s.generation {
		return
	}
	delete(s.pending, result.key)
	if _, exists := s.fonts[result.key]; exists {
		return
	}
	if len(s.fonts) >= markupFontCacheCap && len(s.fontOrder) > 0 {
		s.removeFont(s.fontOrder[0])
		s.fontOrder = s.fontOrder[1:]
	}
	entry := &markupFont{data: result.data}
	if len(result.data) > 0 {
		logical, err := openMarkupFont(s, result.data, markupFontPixelSize(result.key.Size, markupPercent, markupMaxFontSize), result.key.Style != style.FontStyleNormal)
		if err == nil {
			entry.logical = logical
		}
	}
	s.fonts[result.key] = entry
	s.fontOrder = append(s.fontOrder, result.key)
	if entry.logical == nil {
		return
	}
	if s.ctx != nil && s.ctx.Fonts != nil {
		s.ctx.Fonts.FaceChanged()
	}
	s.refreshDeviceFace(entry, result.key)
	uikit.PushWake()
}

func (s *MarkupServices) installImage(result markupImageResult) {
	if result.dec == nil {
		return
	}
	dec := result.dec
	if result.generation != s.generation {
		dec.Release()
		return
	}
	if s.store == nil || s.pkg == nil {
		dec.Release()
		return
	}
	previous := s.imageBytes[result.path]
	incoming := dec.PixelBytes()
	overCount := previous == 0 && len(s.imageBytes) >= markupImageCap
	if incoming > s.imageItemCap || overCount || s.imageTotal-previous+incoming > s.imageByteCap {
		dec.Release()
		return
	}
	key := uikit.ThemeImageKey(s.pkg.Name, result.path)
	if err := s.store.UploadPinned(key, dec); err != nil {
		return
	}
	s.imageTotal += incoming - previous
	s.imageBytes[result.path] = incoming
	if s.images != nil {
		s.images.ImageArrived()
	}
}

func openMarkupFont(s *MarkupServices, data []byte, size int, italic bool) (*ttf.Font, error) {
	var face *ttf.Font
	var err error
	if s.ctx != nil && s.ctx.Fonts != nil {
		face, err = s.ctx.Fonts.OpenFont(data, size)
	} else {
		var rw *sdl.RWops
		rw, err = sdl.RWFromMem(data)
		if err == nil {
			face, err = ttf.OpenFontRW(rw, 1, size)
		}
	}
	if err != nil {
		return nil, err
	}
	if italic {
		face.SetStyle(ttf.STYLE_ITALIC)
	}
	return face, nil
}

func (s *MarkupServices) closeFont(face *ttf.Font) {
	if face == nil {
		return
	}
	if s.ctx != nil && s.ctx.Fonts != nil {
		s.ctx.Fonts.ClearFontData(face)
	}
	face.Close()
}

func markupFontPixelSize(size float32, pct int32, limit int) int {
	if size <= 0 {
		size = markupDefaultFontSize
	}
	if pct <= 0 {
		pct = markupPercent
	}
	pixels := size * float32(pct) / markupPercent
	if pixels <= markupMinFontPixels {
		return markupMinFontPixels
	}
	if pixels >= float32(limit) {
		return limit
	}
	return int(math.Round(float64(pixels)))
}

func (s *MarkupServices) rebuildDeviceFaces() {
	if s.ctx == nil || s.ctx.Scale == nil || s.ctx.Fonts == nil || s.ctx.Text == nil {
		return
	}
	pct := s.ctx.Scale.TextDevPct()
	if pct == s.devicePct {
		return
	}
	s.devicePct = pct
	s.ctx.Text.PurgeCache()
	for key, entry := range s.fonts {
		s.refreshDeviceFace(entry, key)
	}
	uikit.PushWake()
}

func (s *MarkupServices) refreshDeviceFace(entry *markupFont, key style.FontKey) {
	if s.ctx == nil || s.ctx.Fonts == nil || entry.logical == nil {
		return
	}
	s.ctx.Fonts.ClearDeviceFace(entry.logical)
	if entry.device != nil {
		s.closeFont(entry.device)
		entry.device = nil
	}
	if s.devicePct <= 0 || s.devicePct == markupPercent {
		return
	}
	device, err := openMarkupFont(s, entry.data, markupFontPixelSize(key.Size, s.devicePct, markupMaxDeviceFontSize), key.Style != style.FontStyleNormal)
	if err == nil {
		entry.device = device
		s.ctx.Fonts.SetDeviceFace(entry.logical, device)
	}
}

func (s *MarkupServices) removeFont(key style.FontKey) {
	entry := s.fonts[key]
	if entry == nil {
		return
	}
	if s.ctx != nil && s.ctx.Text != nil {
		s.ctx.Text.PurgeCache()
	}
	if s.ctx != nil && s.ctx.Fonts != nil {
		s.ctx.Fonts.ClearDeviceFace(entry.logical)
	}
	if entry.device != nil {
		s.closeFont(entry.device)
	}
	if entry.logical != nil {
		s.closeFont(entry.logical)
	}
	delete(s.fonts, key)
	delete(s.pending, key)
}

// Close stops the worker, releases undelivered images and closes every cached face. Render thread.
func (s *MarkupServices) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		s.closed = true
		if s.watchTicker != nil {
			s.watchTicker.Stop()
		}
		close(s.done)
		<-s.workerDone
		s.rasterWorkers.Wait()
		for {
			select {
			case <-s.fontResults:
			default:
				goto fontsDrained
			}
		}
	fontsDrained:
		for {
			select {
			case result := <-s.imageResults:
				if result.dec != nil {
					result.dec.Release()
				}
			default:
				goto imagesDrained
			}
		}
	imagesDrained:
		for {
			select {
			case result := <-s.effectResults:
				result.Release()
			default:
				goto effectsDrained
			}
		}
	effectsDrained:
		for {
			select {
			case result := <-s.textResults:
				result.Release()
			default:
				goto textDrained
			}
		}
	textDrained:
		for key := range s.fonts {
			s.removeFont(key)
		}
		clear(s.pending)
		clear(s.imageBytes)
		clear(s.screenCache)
		s.screenOrder = nil
		s.fontOrder = nil
		s.imageTotal = 0
	})
}

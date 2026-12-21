package ui

import (
	"bytes"
	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/ttf"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	aboutTestWait             = 10 * time.Second
	aboutTestPollGap          = time.Millisecond
	aboutTestViewportW        = 900
	aboutTestViewportH        = 5000
	aboutTestScrollViewportH  = 400
	aboutTestWheelCount       = 100
	aboutTestAllocRuns        = 20
	aboutTestMotionStep       = 100 * time.Millisecond
	aboutTestRoamerW          = 800
	aboutTestRoamerH          = 600
	aboutTestRoamerX          = 100
	aboutTestRoamerY          = 100
	aboutTestRoamerPortraitW  = 200
	aboutTestRoamerPortraitH  = 200
	aboutTestOrdinaryPet      = 3
	aboutTestAfterMilestone   = 51
	aboutTestRoamerSpawnCount = maxRoamingMayos + 1
	aboutTestTitleID          = "about-title"
	aboutTestHeroID           = "about-hero"
	aboutTestPageTop          = 32
	aboutTestWideW            = 1200
	aboutTestHugeW            = 1920
	aboutTestNarrowW          = 300
	aboutTestTinyW            = 180
	aboutTestFontSize         = 12
)

type aboutTestFixture struct {
	t        testing.TB
	app      *App
	feature  *aboutFeature
	ctx      *uikit.Ctx
	viewport layout.Rect
	now      time.Time
	opened   []string
}

func newAboutTestFixture(t testing.TB) *aboutTestFixture {
	t.Helper()
	ren, cleanup := newCaptureHarness(t)
	t.Cleanup(cleanup)
	ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
	if err != nil {
		t.Skipf("kit unavailable: %v", err)
	}
	t.Cleanup(ctx.Destroy)
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		t.Fatalf("load default theme: %v", err)
	}
	store, err := render.NewTextureStoreBudget(ren, 0)
	if err != nil {
		t.Fatalf("texture store: %v", err)
	}
	images := uikit.NewTextureImages(store, nil)
	services, db := newMarkupTestServices(t, ctx, pkg, "", store, images)
	app := newTestApp(t, bareTestApp, &App{ctx: ctx, d: Deps{
		GraphicsName: "test", FontDatabase: db, ThemeImages: images, Markup: services,
	}})
	app.navigation.Go(ScreenAbout)
	fixture := &aboutTestFixture{
		t: t, app: app, feature: &app.about, ctx: ctx, now: time.Unix(0, 0),
		viewport: layout.Rect{W: aboutTestViewportW, H: aboutTestViewportH},
	}
	app.frameNow = fixture.now
	fixture.feature.init(app, func(url string) error {
		fixture.opened = append(fixture.opened, url)
		return nil
	})
	if fixture.feature.screen != nil {
		t.Fatal("About compiled on the game thread instead of waiting for the worker")
	}
	deadline := time.Now().Add(aboutTestWait)
	for {
		services.Poll()
		_, imageReady := store.Get(uikit.ThemeImageKey(pkg.Name, mayoImagePath))
		if fixture.feature.screen != nil && imageReady {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("About template or Mayo image did not arrive from the markup worker")
		}
		time.Sleep(aboutTestPollGap)
	}
	fixture.begin()
	return fixture
}

func (f *aboutTestFixture) begin() {
	f.app.frameNow = f.now
	f.feature.begin(f.viewport, render.PresentedTime(f.now))
}

func (f *aboutTestFixture) click(id string) {
	f.ctx.Frame.Begin(0)
	f.begin()
	rect, ok := f.feature.screen.RectForID(id)
	if !ok {
		f.t.Fatalf("About element not found: %s", id)
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	f.app.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	f.app.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONDOWN, Button: sdl.BUTTON_LEFT, X: x, Y: y})
	f.app.HandleEvent(&sdl.MouseButtonEvent{Type: sdl.MOUSEBUTTONUP, Button: sdl.BUTTON_LEFT, X: x, Y: y})
}

func (f *aboutTestFixture) wheel(id string, ticks int32) {
	f.ctx.Frame.Begin(0)
	f.begin()
	rect, ok := f.feature.screen.RectForID(id)
	if !ok {
		f.t.Fatalf("About scroll element not found: %s", id)
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	f.app.HandleEvent(&sdl.MouseMotionEvent{Type: sdl.MOUSEMOTION, X: x, Y: y})
	f.app.HandleEvent(&sdl.MouseWheelEvent{Type: sdl.MOUSEWHEEL, Y: ticks})
	f.now = f.now.Add(uikit.SmoothScrollDuration)
	f.begin()
}

func (f *aboutTestFixture) escape() {
	f.ctx.Frame.Begin(0)
	f.begin()
	f.app.HandleEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_ESCAPE}})
}

func (f *aboutTestFixture) paint() {
	f.feature.screen.Paint(f.feature.painter)
}

type aboutRecordingFontSource struct {
	services *MarkupServices
	texts    []string
}

func (s *aboutRecordingFontSource) Face(font style.FontKey, text string) *ttf.Font {
	s.texts = append(s.texts, text)
	return s.services.Face(font, text)
}

func TestAboutPaintKeepsASCIIHyphen(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fonts := &aboutRecordingFontSource{services: fixture.app.d.Markup}
	fixture.feature.painter = uikit.NewPainter(fixture.ctx, nil, fonts)
	fixture.paint()
	var painted strings.Builder
	for _, text := range fonts.texts {
		painted.WriteString(text)
		painted.WriteByte('\n')
	}
	for _, want := range []string{"2.11.0-asyncao", "zero-allocation", "Discord-free", "AGPL-v3-compatible"} {
		if !strings.Contains(painted.String(), want) {
			t.Errorf("About painter did not receive %q", want)
		}
	}
	for _, unwanted := range []string{"2.11.0–asyncao", "zero–allocation", "Discord–free", "AGPL–v3-compatible", "Settings –>"} {
		if strings.Contains(painted.String(), unwanted) {
			t.Errorf("About painter received corrupted text %q", unwanted)
		}
	}
}

func aboutPainterPixels(t *testing.T, fixture *aboutTestFixture, key style.FontKey, text string) []byte {
	t.Helper()
	list := uikit.DrawList{
		Ops: []uikit.DrawOp{{Kind: uikit.DrawText, Rect: layout.Rect{
			X: markupTestTextX, Y: markupTestTextY, W: markupTestTextW, H: markupTestTextH,
		}, Color: style.Color{R: 0xff, G: 0xff, B: 0xff, A: 0xff}}},
		Texts: []uikit.PaintText{{Text: text, Font: key}},
	}
	painter := uikit.NewPainter(fixture.ctx, nil, fixture.app.d.Markup)
	return paintMarkupTextWhenReady(t, fixture.ctx, painter, &list)
}

func TestAboutPainterMatchesOldLabelHyphen(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.app.d.FontDatabase.AddFolder("fonts")
	fixture.ctx.Scale.SetUI(uikit.DefaultScalePct)
	fixture.ctx.Scale.SetTextDev(uikit.DefaultScalePct)
	key := style.FontKey{Family: "OpenDyslexic", Size: aboutTestFontSize}
	if _, ok := fixture.app.d.FontDatabase.Find("OpenDyslexic", ""); !ok {
		t.Fatal("OpenDyslexic fixture font is unavailable")
	}
	waitMarkupFace(t, fixture.ctx, fixture.app.d.Markup, key, "-")
	hyphen := aboutPainterPixels(t, fixture, key, "-")
	enDash := aboutPainterPixels(t, fixture, key, "–")
	if bytes.Equal(hyphen, enDash) {
		t.Fatal("markup painter rasterized hyphen and en dash identically")
	}
	face := fixture.app.d.Markup.Face(key, "-")
	_ = fixture.ctx.Ren.SetDrawColor(0, 0, 0, 0)
	_ = fixture.ctx.Ren.Clear()
	fixture.ctx.Text.LabelClippedFont(face, markupTestTextX, markupTestTextY, markupTestTextW, "-", sdl.Color{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, false)
	oldLabel := make([]byte, markupTestWindowW*markupTestWindowH*markupTestBytesPerPixel)
	rect := sdl.Rect{W: markupTestWindowW, H: markupTestWindowH}
	if err := fixture.ctx.Ren.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&oldLabel[0]), markupTestWindowW*markupTestBytesPerPixel); err != nil {
		t.Fatalf("ReadPixels: %v", err)
	}
	if !bytes.Equal(hyphen, oldLabel) {
		t.Fatal("markup painter and old label path rasterized the same hyphen differently")
	}
}

func TestAboutTemplateArrivesFromWorker(t *testing.T) {
	fixture := newAboutTestFixture(t)
	if fixture.feature.template == nil || fixture.feature.screen == nil {
		t.Fatal("About has no worker-delivered template and screen instance")
	}
	fixture.begin()
	if _, ok := fixture.feature.screen.RectForID(aboutTestTitleID); !ok {
		t.Fatal("About did not lay out after its template arrived")
	}
	fixture.paint()
}

func TestMayoPetFlavor(t *testing.T) {
	for _, milestone := range mayoMilestones {
		if got := mayoPetFlavor(milestone.count); got != milestone.caption {
			t.Errorf("mayoPetFlavor(%d) = %q, want %q", milestone.count, got, milestone.caption)
		}
	}
	for _, count := range []int{aboutTestOrdinaryPet, aboutTestAfterMilestone} {
		want := "*pet pet*  (" + strconv.Itoa(count) + ")"
		if got := mayoPetFlavor(count); got != want {
			t.Errorf("mayoPetFlavor(%d) = %q, want %q", count, got, want)
		}
	}
}

func TestAboutReadingColumnClamps(t *testing.T) {
	fixture := newAboutTestFixture(t)
	pkg := fixture.app.d.Markup.Package()
	contentCap := aboutThemePixels(t, pkg, "--content-max-width")
	pagePadding := aboutThemePixels(t, pkg, "--page-padding-inline")
	compactPadding := aboutThemePixels(t, pkg, "--space-2")
	tests := []struct {
		name    string
		width   float32
		padding int32
	}{
		{name: "wide", width: aboutTestWideW, padding: pagePadding},
		{name: "huge", width: aboutTestHugeW, padding: pagePadding},
		{name: "narrow", width: aboutTestNarrowW, padding: compactPadding},
		{name: "tiny", width: aboutTestTinyW, padding: compactPadding},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fixture.viewport.W = tc.width
			fixture.begin()
			rect, ok := fixture.feature.screen.RectForID(aboutReadingID)
			if !ok {
				t.Fatal("reading column missing")
			}
			right := int32(tc.width) - rect.X - rect.W
			if rect.W <= 0 || rect.W > contentCap {
				t.Errorf("column width = %d, want 1..%d from --content-max-width", rect.W, contentCap)
			}
			if rect.X < tc.padding || right < tc.padding {
				t.Errorf("column margins = %d/%d, want at least %d on both sides", rect.X, right, tc.padding)
			}
			// A visible classic scrollbar takes its lane from the right side of the content box.
			if delta := rect.X - right; delta == -uikit.ScrollBarW {
				right -= uikit.ScrollBarW
			}
			if delta := rect.X - right; delta > 1 || delta < -1 {
				t.Errorf("column margins = %d/%d, want centred within 1px after the scrollbar lane", rect.X, right)
			}
		})
	}
}

func aboutThemePixels(t testing.TB, pkg *theme.Package, property string) int32 {
	t.Helper()
	for _, sheet := range pkg.Sheets {
		for _, rule := range sheet.Rules {
			for _, decl := range rule.Decls {
				if decl.Prop != property {
					continue
				}
				if len(decl.Value) != 1 || decl.Value[0].Kind != theme.TokenNumber || !strings.HasSuffix(decl.Value[0].Text, "px") {
					t.Fatalf("theme token %s = %v, want one px value", property, decl.Value)
				}
				value, err := strconv.Atoi(strings.TrimSuffix(decl.Value[0].Text, "px"))
				if err != nil {
					t.Fatalf("theme token %s: %v", property, err)
				}
				return int32(value)
			}
		}
	}
	t.Fatalf("theme token %s not found", property)
	return 0
}

func TestAboutHeroHasPageTopSpacing(t *testing.T) {
	fixture := newAboutTestFixture(t)
	scroll, ok := fixture.feature.screen.RectForID(aboutScrollID)
	if !ok {
		t.Fatal("About scroll area missing")
	}
	hero, ok := fixture.feature.screen.RectForID(aboutTestHeroID)
	if !ok {
		t.Fatal("About hero missing")
	}
	if gap := hero.Y - scroll.Y; gap != aboutTestPageTop {
		t.Fatalf("gap above hero = %d, want %d", gap, aboutTestPageTop)
	}
}

func TestAboutWheelScrollsAndClamps(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.now = fixture.now.Add(time.Second) // Let the entrance motion finish before measuring wheel deltas.
	fixture.viewport.H = aboutTestScrollViewportH
	fixture.begin()
	before, ok := fixture.feature.screen.RectForID(aboutTestTitleID)
	if !ok {
		t.Fatal("About title missing")
	}
	fixture.wheel(aboutScrollID, -1)
	after, _ := fixture.feature.screen.RectForID(aboutTestTitleID)
	if want := before.Y - uikit.ScrollStepPx; after.Y != want {
		t.Fatalf("wheel moved title to %d, want %d (before %d)", after.Y, want, before.Y)
	}
	for index := 0; index < aboutTestWheelCount; index++ {
		fixture.wheel(aboutScrollID, -1)
	}
	clamped, _ := fixture.feature.screen.RectForID(aboutTestTitleID)
	fixture.wheel(aboutScrollID, -1)
	still, _ := fixture.feature.screen.RectForID(aboutTestTitleID)
	if still.Y != clamped.Y {
		t.Fatalf("wheel passed the bottom clamp: %d then %d", clamped.Y, still.Y)
	}
}

func TestAboutBackReturnsAndClearsRoamers(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.click(mayoPortraitID)
	if len(fixture.feature.mascot.roamers) == 0 {
		t.Fatal("pet did not spawn a roamer")
	}
	fixture.click(aboutBackID)
	if got := fixture.app.Screen(); got != ScreenLobby {
		t.Fatalf("Back screen = %v, want lobby", got)
	}
	if len(fixture.feature.mascot.roamers) != 0 {
		t.Fatal("Back left roamers active")
	}
}

func TestAboutEscapeReturnsAndClearsRoamers(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.click(mayoPortraitID)
	fixture.escape()
	if got := fixture.app.Screen(); got != ScreenLobby {
		t.Fatalf("Escape screen = %v, want lobby", got)
	}
	if len(fixture.feature.mascot.roamers) != 0 {
		t.Fatal("Escape left roamers active")
	}
}

func TestAboutLinkClickOpensURL(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.click(aboutFirstLinkID)
	if len(fixture.opened) != 1 || fixture.opened[0] != aboutRepoURL {
		t.Fatalf("opened URLs = %v, want %q", fixture.opened, aboutRepoURL)
	}
}

func TestAboutMayoClickPetsAndAnimates(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.click(mayoPortraitID)
	if fixture.feature.pets != 1 || len(fixture.feature.mascot.roamers) != 1 {
		t.Fatalf("pets = %d, roamers = %d", fixture.feature.pets, len(fixture.feature.mascot.roamers))
	}
	if !fixture.feature.captionVisible || fixture.feature.caption != "You petted Mayo!" {
		t.Fatalf("caption = %q, visible %v", fixture.feature.caption, fixture.feature.captionVisible)
	}
	if !strings.Contains(fixture.feature.tooltip, "1") {
		t.Fatalf("tooltip does not show the pet count: %q", fixture.feature.tooltip)
	}
	fixture.now = fixture.now.Add(aboutTestMotionStep)
	fixture.begin()
	if fixture.feature.mayoAngle == mayoAngleZero {
		t.Fatal("Mayo wiggle did not advance")
	}
	if due, ok := fixture.feature.nextDue(fixture.now); !ok || !due.Equal(fixture.now) {
		t.Fatalf("active About next due = %v, %v", due, ok)
	}
	fixture.paint()
	if _, ok := fixture.feature.mascot.NextDue(fixture.now); !ok {
		t.Fatal("drawn roamer did not request its next frame")
	}
}

func TestAboutRoamersStayInsideAndAreCapped(t *testing.T) {
	fixture := newAboutTestFixture(t)
	mascot := fixture.feature.mascot
	mascot.clear()
	from := sdl.Rect{X: aboutTestRoamerX, Y: aboutTestRoamerY, W: aboutTestRoamerPortraitW, H: aboutTestRoamerPortraitH}
	for index := 0; index < aboutTestRoamerSpawnCount; index++ {
		mascot.spawn(from)
	}
	if len(mascot.roamers) != maxRoamingMayos {
		t.Fatalf("roamer cap = %d, want %d", len(mascot.roamers), maxRoamingMayos)
	}
	box := sdl.FRect{W: aboutTestRoamerW, H: aboutTestRoamerH}
	mascot.roamers[0].x = -aboutTestRoamerX
	mascot.roamers[0].y = -aboutTestRoamerY
	mascot.advance(box, render.PresentedTime(fixture.now.Add(time.Second)), 1)
	size := mascotRoamerSize(mascotBox(box, 1))
	for index, roamer := range mascot.roamers {
		if roamer.x < 0 || roamer.y < 0 || roamer.x+size > aboutTestRoamerW || roamer.y+size > aboutTestRoamerH {
			t.Errorf("roamer %d outside box: %+v, size %v", index, roamer, size)
		}
	}
}

func TestAboutPaintAllocsWarm(t *testing.T) {
	fixture := newAboutTestFixture(t)
	fixture.paint()
	allocs := testing.AllocsPerRun(aboutTestAllocRuns, func() {
		fixture.begin()
		fixture.paint()
	})
	if allocs != 0 {
		t.Fatalf("warm About BeginFrame+Paint allocated %v times", allocs)
	}
}

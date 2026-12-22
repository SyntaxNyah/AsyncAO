package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/network"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	chatboxTestViewportW = 640
	chatboxTestViewportH = 480
	chatboxTestRootY     = 360
	chatboxTestRootH     = 120
	chatboxWarmFrames    = 10
)

type chatboxRuntimeFixture struct {
	app      *App
	services *MarkupServices
	pane     *pane
	doc      *chatboxDocument
	cleanup  func()
}

func newChatboxRuntimeFixture(t testing.TB) *chatboxRuntimeFixture {
	t.Helper()
	app, cleanup := stageSettledCourtroom(t)
	pkg, err := theme.LoadDefaultPackage()
	if err != nil {
		cleanup()
		t.Fatalf("LoadDefaultPackage: %v", err)
	}
	images := uikit.NewTextureImages(app.d.Store, app.d.Media)
	services, _ := newMarkupTestServices(t, app.ctx, pkg, "", app.d.Store, images)
	app.d.ThemeImages = images
	app.d.Markup = services
	pane := app.drawingPane()
	doc := app.skins().defaultDocument(pane)
	deadline := time.Now().Add(markupTestWait)
	for doc.status != chatboxDocumentReady {
		services.Poll()
		app.chatboxSkins.poll()
		if doc.status == chatboxDocumentBroken {
			cleanup()
			t.Fatal("default chatbox document is broken")
		}
		if time.Now().After(deadline) {
			cleanup()
			t.Fatalf("default chatbox status = %v, want ready", doc.status)
		}
		time.Sleep(markupTestPollGap)
	}
	combinedCleanup := func() {
		app.chatboxSkins.close()
		cleanup()
	}
	return &chatboxRuntimeFixture{app: app, services: services, pane: pane, doc: doc, cleanup: combinedCleanup}
}

func TestDefaultChatboxDocumentDraws(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	sc := &app.activeState().room.Scene
	vp := sdl.Rect{W: chatboxTestViewportW, H: chatboxTestViewportH}
	app.drawChatbox(sc, chatboxSpec{vp: vp})
	if app.mainDrawingPane().chatbox.Document != fixture.doc {
		t.Fatal("the viewport did not draw the default document")
	}
	rect, ok := fixture.doc.rootRect()
	if !ok {
		t.Fatal("default document has no root rectangle")
	}
	want := sdl.Rect{X: 0, Y: chatboxTestRootY, W: chatboxTestViewportW, H: chatboxTestRootH}
	if rect != want {
		t.Errorf("default chatbox rect = %+v, want %+v", rect, want)
	}
}

func TestChatboxDocumentSteadyFrameAllocs(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	sc := &app.activeState().room.Scene
	spec := chatboxSpec{vp: sdl.Rect{W: chatboxTestViewportW, H: chatboxTestViewportH}}
	for range chatboxWarmFrames {
		fixture.services.Poll()
		app.chatboxSkins.poll()
		app.drawChatbox(sc, spec)
		time.Sleep(markupTestPollGap)
	}
	if fixture.doc.status != chatboxDocumentReady || app.mainDrawingPane().chatbox.Document != fixture.doc {
		t.Fatal("the document stopped drawing before the allocation run")
	}
	generation := app.d.Store.Generation()
	if allocs := testing.AllocsPerRun(markupTestAllocRuns, func() { app.drawChatbox(sc, spec) }); allocs != 0 {
		t.Errorf("steady document frame allocated %.2f times", allocs)
	}
	if after := app.d.Store.Generation(); after != generation {
		t.Errorf("steady document frame changed texture generation from %d to %d", generation, after)
	}
}

type fakeRawFiles struct {
	files    map[string]assets.Found
	requests []string
}

func (f *fakeRawFiles) read(_ context.Context, _ *media.Manager, url string) (assets.Found, error) {
	f.requests = append(f.requests, url)
	if found, ok := f.files[url]; ok {
		return found, nil
	}
	return assets.Found{}, fs.ErrNotExist
}

func TestSkinLookupNewFormatBeatsMisc(t *testing.T) {
	const origin = "https://server/"
	urls := courtroom.NewURLBuilder(origin)
	newURL := urls.ChatboxDocument("butterfly", "chatbox.html")
	fake := &fakeRawFiles{files: map[string]assets.Found{
		newURL: {URL: newURL, Data: []byte(`<chatbox><message></message></chatbox>`)},
		urls.MiscChatboxDocument("butterfly", "chat.png"): {URL: "https://server/misc/butterfly/chat.png", Data: []byte("legacy")},
	}}
	load, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "butterfly", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	if load.skin.Legacy || len(load.skin.Root.Kids) != 1 || load.skin.Root.Kids[0].Tag != "message" {
		t.Fatalf("lookup chose the wrong skin: %+v", load.skin)
	}
	for _, request := range fake.requests {
		if strings.Contains(request, "/misc/") {
			t.Errorf("new format hit but misc was probed: %s", request)
		}
	}
}

func TestSkinLookupFallsBackToLegacy(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	designURL := urls.MiscChatboxDocument("butterfly", "courtroom_design.ini")
	chatURL := urls.MiscChatboxDocument("butterfly", "chat.png")
	shoutURL := urls.MiscChatboxDocument("butterfly", "objection.png")
	fake := &fakeRawFiles{files: map[string]assets.Found{
		designURL: {URL: designURL, Data: []byte("ao2_chatbox = 0, 114, 256, 78\n")},
		chatURL:   {URL: chatURL, Data: []byte("chat")},
		shoutURL:  {URL: shoutURL, Data: []byte("shout")},
	}}
	load, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "butterfly", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	if !load.skin.Legacy {
		t.Fatal("missing new format did not fall back to the legacy reader")
	}
	if len(load.skin.Shouts) != 1 || load.skin.Shouts[0].Src != shoutURL {
		t.Errorf("legacy shout URL = %+v, want %q", load.skin.Shouts, shoutURL)
	}
}

func TestSkinLookupKeepsPlayerFolderURL(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	requested := urls.ChatboxDocument("butterfly", "chatbox.html")
	pixelRequested := urls.ChatboxDocument("butterfly", "pixel.png")
	const local = "local://mount/chatboxes/butterfly/chatbox.html"
	const localPixel = "local://mount/chatboxes/butterfly/pixel.png"
	fake := &fakeRawFiles{files: map[string]assets.Found{
		requested:      {URL: local, Data: []byte(`<chatbox><img src="pixel.png"></chatbox>`), FromPack: true},
		pixelRequested: {URL: localPixel, Data: []byte("pixel"), FromPack: true},
	}}
	load, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "butterfly", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	image := load.skin.Root.Kids[0]
	if len(image.Attrs) != 1 || image.Attrs[0].Value != localPixel {
		t.Errorf("resolved image = %+v, want player folder %q", image.Attrs, localPixel)
	}
}

func TestBrokenSkinDrawsNoSkin(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	requested := urls.ChatboxDocument("broken", "chatbox.html")
	fake := &fakeRawFiles{files: map[string]assets.Found{
		requested: {URL: requested, Data: []byte(`<chatbox>`)},
	}}
	load, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "broken", fake.read)
	if err != nil {
		t.Fatal(err)
	}
	doc := newChatboxDocument(&App{}, "broken")
	doc.assign(load, nil)
	if doc.status != chatboxDocumentBroken {
		t.Fatalf("broken skin status = %v, want broken", doc.status)
	}
	if !chatboxProblemsFail(load.problems) {
		t.Fatal("broken skin produced no error")
	}
}

func TestMissingSkinIsRemembered(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	fake := &fakeRawFiles{files: map[string]assets.Found{}}
	_, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "missing", fake.read)
	if !errors.Is(err, errChatboxNotFound) {
		t.Fatalf("missing skin error = %v", err)
	}
}

func TestDefaultChatboxNextDueReturnsWithoutAnimation(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	sc := &app.activeState().room.Scene
	app.drawChatbox(sc, chatboxSpec{vp: sdl.Rect{W: chatboxTestViewportW, H: chatboxTestViewportH}})
	now := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		app.chatboxSkins.nextDue(now)
	}()
	select {
	case <-done:
	case <-time.After(markupTestWait):
		t.Fatal("chatbox nextDue did not return")
	}
}

func TestChatboxDocumentActiveOnlyInItsFrame(t *testing.T) {
	fixture := newChatboxRuntimeFixture(t)
	defer fixture.cleanup()
	app := fixture.app
	sc := &app.activeState().room.Scene
	app.lastFrameDrawn = time.Unix(1, 0)
	if fixture.doc.isActive() {
		t.Fatal("document is active before it was painted")
	}
	app.drawChatbox(sc, chatboxSpec{vp: sdl.Rect{W: chatboxTestViewportW, H: chatboxTestViewportH}})
	if !fixture.doc.isActive() {
		t.Error("document is not active in the frame that painted it")
	}
	app.lastFrameDrawn = time.Unix(2, 0)
	if fixture.doc.isActive() {
		t.Error("document stays active in a frame that did not paint it")
	}
}

// A server answers an absent optional file with the media system's not-found error, which is not a skin problem.
func TestSkinWithOnlyAChatImageIsNotBroken(t *testing.T) {
	urls := courtroom.NewURLBuilder("https://server/")
	chatURL := urls.MiscChatboxDocument("yttd", "chat.webp")
	read := func(_ context.Context, _ *media.Manager, url string) (assets.Found, error) {
		if url == chatURL {
			return assets.Found{URL: url, Data: []byte("chat")}, nil
		}
		return assets.Found{}, fmt.Errorf("%w: %s", network.ErrAssetNotFound, url)
	}
	load, err := readNamedChatbox(context.Background(), new(media.Manager), urls, "yttd", read)
	if err != nil {
		t.Fatal(err)
	}
	if chatboxProblemsFail(load.problems) {
		t.Fatalf("absent optional files broke the skin: %v", load.problems)
	}
}

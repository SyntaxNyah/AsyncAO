package ui

import (
	"image"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestExportChatboxMatchesLive lays out the same scene's chatbox live and in a GIF frame of the same size: both draw
// the speaker's chat skin at the same place, with the name and message where the live chatbox puts them.
func TestExportChatboxMatchesLive(t *testing.T) {
	a, cleanup := stageSettledCourtroom(t)
	defer cleanup()
	const skinKey, side = "test://misc/skin/chat", 8
	dec := &assets.Decoded{
		Frames: []*image.RGBA{image.NewRGBA(image.Rect(0, 0, side, side))},
		Delays: []time.Duration{0},
		Width:  side, Height: side,
	}
	if err := a.d.Store.Upload(skinKey, dec); err != nil {
		t.Fatalf("upload skin: %v", err)
	}
	sc := &a.activeState().room.Scene
	sc.ChatSkinBase = skinKey
	const w, h = 640, 480
	vp := sdl.Rect{W: w, H: h}

	a.drawChatbox(sc, chatboxSpec{vp: vp})
	live := append([]render.ChatboxBox(nil), a.mainDrawingPane().chatbox.Boxes...)

	j := &gifExportJob{chatPct: a.messagePct()}
	defer a.releaseExportGraph(j)
	a.drawExportChatbox(j, sc, chatboxSpec{vp: vp})
	export := a.exportGraphPane(j).chatbox.Boxes

	if len(live) == 0 || live[0].Kind != render.ChatboxImage {
		t.Fatalf("the live chatbox drew %+v, want the chat skin first", live)
	}
	if len(export) != len(live) {
		t.Fatalf("export drew %d boxes, live %d", len(export), len(live))
	}
	for i := range live {
		lb, eb := live[i], export[i]
		if lb.Kind != eb.Kind || lb.Rect != eb.Rect || lb.Image != eb.Image {
			t.Errorf("box %d: export %+v, live %+v", i, eb, lb)
		}
	}
}

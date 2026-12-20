package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/render"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// TestExportChatboxMatchesLive lays out the same scene live and in a GIF frame of the same size.
func TestExportChatboxMatchesLive(t *testing.T) {
	a, cleanup := stageSettledCourtroom(t)
	defer cleanup()
	sc := &a.activeState().room.Scene
	sc.ChatSkinName = ""
	const w, h = 640, 480
	vp := sdl.Rect{W: w, H: h}

	a.drawChatbox(sc, chatboxSpec{vp: vp})
	livePane := a.mainDrawingPane()
	live := append([]render.ChatboxBox(nil), livePane.chatbox.Boxes...)
	liveDocument, liveIsDocument := livePane.chatbox.Document.(*chatboxDocument)

	j := &gifExportJob{chatPct: a.messagePct()}
	defer a.releaseExportGraph(j)
	a.drawExportChatbox(j, sc, chatboxSpec{vp: vp})
	exportPane := a.exportGraphPane(j)
	export := exportPane.chatbox.Boxes
	exportDocument, exportIsDocument := exportPane.chatbox.Document.(*chatboxDocument)
	if liveIsDocument != exportIsDocument {
		t.Fatalf("live document = %v, export document = %v", liveIsDocument, exportIsDocument)
	}
	if liveIsDocument {
		liveRect, liveOK := liveDocument.rootRect()
		exportRect, exportOK := exportDocument.rootRect()
		if liveOK != exportOK || liveRect != exportRect {
			t.Errorf("export root = %+v, %v; live %+v, %v", exportRect, exportOK, liveRect, liveOK)
		}
		return
	}
	if len(live) == 0 {
		t.Fatal("the live chatbox drew no text boxes")
	}
	if len(export) != len(live) {
		t.Fatalf("export drew %d boxes, live %d", len(export), len(live))
	}
	for index := range live {
		lb, eb := live[index], export[index]
		if lb.Kind != eb.Kind || lb.Rect != eb.Rect {
			t.Errorf("box %d: export %+v, live %+v", index, eb, lb)
		}
	}
}

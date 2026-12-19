package ui

import (
	"image"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
)

// chatSkinBenchBase is the texture key the benchmark's character chatbox art is resident under.
const chatSkinBenchBase = "bench://misc/skin/chat"

// BenchmarkViewportChatbox is a settled courtroom frame whose speaker has a char.ini chatbox skin.
func BenchmarkViewportChatbox(b *testing.B) {
	a, cleanup := stageSettledCourtroom(b)
	defer cleanup()
	const skinSide = 8
	dec := &assets.Decoded{
		Frames: []*image.RGBA{image.NewRGBA(image.Rect(0, 0, skinSide, skinSide))},
		Delays: []time.Duration{0},
		Width:  skinSide, Height: skinSide,
	}
	if err := a.d.Store.Upload(chatSkinBenchBase, dec); err != nil {
		b.Fatalf("upload skin: %v", err)
	}
	a.activeState().room.Scene.ChatSkinBase = chatSkinBenchBase
	const w, h = 1280, 720
	const settleFrames = 8
	for i := 0; i < settleFrames; i++ {
		a.drawCourtroom(w, h)
	}
	if !a.frameChatDrawn {
		b.Fatal("the settled frame drew no chatbox")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.drawCourtroom(w, h)
	}
}

package ui

import "testing"

// BenchmarkViewportChatbox is a settled courtroom frame with the default chatbox document.
func BenchmarkViewportChatbox(b *testing.B) {
	a, cleanup := stageSettledCourtroom(b)
	defer cleanup()
	a.activeState().room.Scene.ChatSkinName = ""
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

package ui

import (
	"strconv"
	"testing"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	chatboxBenchWideW = 1280
	chatboxBenchWideH = 720
	chatboxBenchFullW = 1920
	chatboxBenchFullH = 1080
)

func BenchmarkChatboxDocumentOpen(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		fixture := newChatboxRuntimeFixture(b)
		fixture.cleanup()
	}
}

func BenchmarkChatboxDocumentSteady(b *testing.B) {
	for _, size := range []sdl.Rect{{W: chatboxBenchWideW, H: chatboxBenchWideH}, {W: chatboxBenchFullW, H: chatboxBenchFullH}} {
		b.Run(sizeString(size), func(b *testing.B) {
			fixture := newChatboxRuntimeFixture(b)
			defer fixture.cleanup()
			app := fixture.app
			sc := &app.activeState().room.Scene
			spec := chatboxSpec{vp: size}
			for range chatboxWarmFrames {
				fixture.services.Poll()
				app.chatboxSkins.poll()
				app.drawChatbox(sc, spec)
			}
			generation := app.d.Store.Generation()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				app.drawChatbox(sc, spec)
			}
			if after := app.d.Store.Generation(); after != generation {
				b.Fatalf("steady frames changed texture generation from %d to %d", generation, after)
			}
		})
	}
}

func BenchmarkChatboxDocumentTyping(b *testing.B) {
	fixture := newChatboxRuntimeFixture(b)
	defer fixture.cleanup()
	app := fixture.app
	sc := &app.activeState().room.Scene
	spec := chatboxSpec{vp: sdl.Rect{W: chatboxBenchWideW, H: chatboxBenchWideH}}
	total := utf8.RuneCountInString(sc.MessageText)
	for range chatboxWarmFrames {
		fixture.services.Poll()
		app.chatboxSkins.poll()
		app.drawChatbox(sc, spec)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for index := range b.N {
		sc.VisibleRunes = index % total
		app.drawChatbox(sc, spec)
	}
}

func sizeString(rect sdl.Rect) string {
	return strconv.Itoa(int(rect.W)) + "x" + strconv.Itoa(int(rect.H))
}

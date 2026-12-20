package ui

import (
	"os"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

func TestLocalSkinFontOpensFromMemory(t *testing.T) {
	ctx := drawnCtx(t, nil)
	services, _ := newMarkupTestServices(t, ctx, nil, "", nil, nil)
	data, err := os.ReadFile("fonts/OpenDyslexic-Regular.otf")
	if err != nil {
		t.Fatal(err)
	}
	const family = "Skin Test"
	source := newChatboxFontSource(services, []theme.SkinFont{{Family: family, Style: "normal", Weight: markupRegularWeight, Data: data}})
	defer source.close()
	key := style.FontKey{Family: family, Size: markupTestFontSize, Weight: markupRegularWeight}
	const text = "Memory font"
	face := source.Face(key, text)
	if face == nil || face == services.Face(key, text) {
		t.Fatal("local skin font fell back instead of opening its memory bytes")
	}
	width, height := source.Measure(key, text, -1)
	if width <= 0 || height <= 0 {
		t.Fatalf("memory font metrics = %v x %v", width, height)
	}
}

const markupRegularWeight = 400

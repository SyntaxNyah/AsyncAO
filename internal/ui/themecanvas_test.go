package ui

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
)

const canvasGoldenFile = "testdata/canvas_golden.txt"

// canvasHash is a digest of a canvas area and its window boxes, in key order.
func canvasHash(area layout.PixelRect, boxes map[string]layout.PixelRect) uint64 {
	keys := make([]string, 0, len(boxes))
	for k := range boxes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := fnv.New64a()
	fmt.Fprintf(h, "%+v", area)
	for _, k := range keys {
		fmt.Fprintf(h, "|%s=%+v", k, boxes[k])
	}
	return h.Sum64()
}

func canvasBoxes(cv *layout.Canvas) map[string]layout.PixelRect {
	out := map[string]layout.PixelRect{}
	for k, r := range cv.Boxes() {
		out[k] = r
	}
	return out
}

func readCanvasGolden(t *testing.T) map[string][2]uint64 {
	t.Helper()
	f, err := os.Open(canvasGoldenFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string][2]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var name string
		var g [2]uint64
		if _, err := fmt.Sscanf(strings.TrimSpace(sc.Text()), "%s %d %d", &name, &g[0], &g[1]); err != nil {
			t.Fatalf("golden line %q: %v", sc.Text(), err)
		}
		out[name] = g
	}
	return out
}

// TestThemeCanvasKeepsAO2Positions pins the window rectangles of the courtroom and character select canvases for a
// stock-shaped theme and the AceAttorney2x fixture, across fit modes, window sizes and chrome bands. The digests were
// recorded from the rectangle caches the canvas replaced, so AO2 positions stay pixel-identical.
func TestThemeCanvasKeepsAO2Positions(t *testing.T) {
	golden := readCanvasGolden(t)
	ace := loadAceAttorney2x(t)
	stock := map[string]theme.Rect{
		"courtroom": {W: 714, H: 579}, "viewport": {X: 1, Y: 1, W: 256, H: 192}, "ao2_chatbox": {X: 0, Y: 114, W: 256, H: 78},
		"showname": {X: 3, Y: 1, W: 77, H: 20}, "ooc_chat_message": {X: 3, Y: 450, W: 301, H: 17},
		"evidence_button": {X: 11037, Y: 5, W: 30, H: 30},
	}
	aceRects := map[string]theme.Rect{}
	for _, key := range themeLayoutKeys {
		if r, ok := ace.ElementRect(key); ok {
			aceRects[key] = r
		}
	}
	applyAO2DefaultRects(aceRects)
	applyAO2DefaultRects(stock)
	checked := 0
	for name, rects := range map[string]map[string]theme.Rect{"stock": stock, "ace": aceRects} {
		for _, fit := range []int{config.ThemeFitNative, config.ThemeFitLetterbox, config.ThemeFitStretch, config.ThemeFitCrop, config.ThemeFitCustom} {
			for _, win := range [][2]int32{{640, 480}, {1152, 864}, {1920, 1080}, {800, 1200}, {3000, 500}, {714, 579}, {1001, 777}} {
				for _, top := range []int32{0, 28} {
					key := fmt.Sprintf("%s/fit%d/%dx%d/top%d", name, fit, win[0], win[1], top)
					want, ok := golden[key]
					if !ok {
						t.Fatalf("no recorded digest for %s", key)
					}
					a := newTestApp(t, fullTestApp, nil)
					a.themeRects = rects
					a.d.Prefs.SetThemeFit(fit)
					if fit == config.ThemeFitCustom {
						a.d.Prefs.SetThemeFitPan(7, -9)
					}
					court := a.themeLayoutIn(win[0], win[1], top)
					boxes := canvasBoxes(&court.Canvas)
					delete(boxes, themeTabBarKey)
					if got := canvasHash(court.Area, boxes); got != want[0] {
						t.Errorf("%s: courtroom boxes changed", key)
					}
					a.charSelDesign = readCharSelectDesign(ace)
					cs := a.charSelectLayoutIn(win[0], win[1], top)
					if got := canvasHash(cs.Area, canvasBoxes(cs)); got != want[1] {
						t.Errorf("%s: char select boxes changed", key)
					}
					checked++
				}
			}
		}
	}
	if checked != len(golden) {
		t.Errorf("checked %d cases, %d recorded", checked, len(golden))
	}
}

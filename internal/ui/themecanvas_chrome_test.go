package ui

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/text/texttest"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const chromeGoldenFile = "testdata/canvas_chrome_golden.txt"

var chromeWindows = [][3]int32{{714, 700, 0}, {1152, 864, 0}, {800, 600, 28}, {1920, 1080, 28}}

// chromeScenarios lays out the tab strip (docked and parked, one tab and three) and the pane hosts of a sidecar theme
// at several window sizes, and reports each result as one line.
func chromeScenarios(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, parked := range []bool{false, true} {
		for _, tabs := range []int{1, 3} {
			ren, cleanup := newCaptureHarness(t)
			ctx, err := uikit.NewCtx(ren, nil, texttest.New(t))
			if err != nil {
				cleanup()
				t.Skipf("Ctx unavailable: %v", err)
			}
			a := stageTabbarlessCourtroom(t, stripEditTheme)
			a.ctx = ctx
			a.uiScalePct = 100
			for len(a.tabs) < tabs {
				a.tabs = append(a.tabs, &courtTab{state: a.activeState()})
			}
			a.tabBarSeeded = !parked
			for _, win := range chromeWindows {
				a.invalidateThemeCanvases()
				lay := a.themeLayoutIn(win[0], win[1], win[2])
				r, ok := lay.Rect(themeTabBarKey)
				out[fmt.Sprintf("strip/parked=%v/tabs=%d/%dx%d/top%d", parked, tabs, win[0], win[1], win[2])] =
					fmt.Sprintf("%v %+v", ok, r)
			}
			cleanup()
		}
	}
	a, _, cleanup := stageThemedWithSidecar(t, "w3_panes.ini")
	defer cleanup()
	for _, win := range chromeWindows {
		a.invalidateThemeCanvases()
		lay := a.themeLayoutIn(win[0], win[1], win[2])
		out[fmt.Sprintf("panes/%dx%d/top%d", win[0], win[1], win[2])] = fmt.Sprint(canvasHash(lay.Area, canvasBoxes(&lay.Canvas)))
	}
	return out
}

func TestThemeCanvasKeepsStripAndPaneBoxes(t *testing.T) {
	got := chromeScenarios(t)
	raw, err := os.ReadFile(chromeGoldenFile)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		k, v, _ := strings.Cut(line, "|")
		want[k] = v
	}
	if len(want) != len(got) {
		t.Errorf("%d recorded cases, %d run", len(want), len(got))
	}
	for k, v := range got {
		if want[k] != v {
			t.Errorf("%s: got %s, want %s", k, v, want[k])
		}
	}
}

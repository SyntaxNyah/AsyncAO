package layout_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/layout"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testAllocRuns          = 100
	testViewportWidth      = 400
	testViewportHigh       = 100
	testChildHeight        = 20
	testScrollOffset       = 20
	testScrollContent      = 100
	testCalcPercent        = 50
	testCalcPixels         = 10
	testCalcWantWidth      = 210
	testFlexWidth          = 50
	testAlignEndY          = 80
	testFontWeight         = 400
	testReverseWidth       = 300
	testReverseFirstX      = 250
	testReverseSecondX     = 150
	testBottomSide         = 2
	testAbsoluteBottom     = 10
	testAbsoluteWantY      = 50
	testAbsoluteTextHeight = 40
	testGridTrackSize      = 50
	testTranslateInitial   = 10
	testTranslateChanged   = 20
)

func testComputed() style.Computed {
	computed := style.Computed{
		Width:  style.Length{Unit: style.Auto},
		Height: style.Length{Unit: style.Auto},
		MinW:   style.Length{Unit: style.Px},
		MinH:   style.Length{Unit: style.Px},
		MaxW:   style.Length{Unit: style.Auto},
		MaxH:   style.Length{Unit: style.Auto},
		Font: style.FontKey{
			Family: "sans-serif", Size: testFontSize, Weight: testFontWeight,
		},
		Flex: style.FlexStyle{
			Shrink: 1, Basis: style.Length{Unit: style.Auto},
			Align: style.AlignStretch, AlignSelf: style.AlignAuto,
		},
		LineHeight: style.Length{Unit: style.Auto},
		Grid: style.GridStyle{
			AutoRows: style.Length{Unit: style.Auto}, AutoColumns: style.Length{Unit: style.Auto},
		},
		Opacity: 1,
		Scale:   [2]float32{1, 1},
	}
	for side := 0; side < testBoxSides; side++ {
		computed.Margin[side] = style.Length{Unit: style.Px}
		computed.Padding[side] = style.Length{Unit: style.Px}
		computed.Border[side] = style.Length{Unit: style.Px}
		computed.Inset[side] = style.Length{Unit: style.Auto}
	}
	return computed
}

const testBoxSides = 4

func TestLayoutAllocsSteady(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayFlex
	styles[2].Flex.Grow = 1
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1], Text: "hello world", Spans: []layout.TextSpan{{Start: 0, End: 5, Style: &styles[2]}}},
		{Style: &styles[2]},
	}}
	viewport := layout.Rect{W: testViewportWidth, H: testViewportHigh}
	layout.Layout(&tree, viewport, testMeasurer{}, nil)
	allocs := testing.AllocsPerRun(testAllocRuns, func() {
		viewport.W = testFlexWidth
		layout.Layout(&tree, viewport, testMeasurer{}, nil)
		viewport.W = testViewportWidth
		layout.Layout(&tree, viewport, testMeasurer{}, nil)
	})
	if allocs != 0 {
		t.Fatalf("warm relayout allocated %v times per call", allocs)
	}
}

func TestLayoutCopyRestylesSharedBoxes(t *testing.T) {
	computed := testComputed()
	computed.Translate[0] = style.Length{Value: testTranslateInitial, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{{Style: &computed}}}
	viewport := layout.Rect{W: testViewportWidth, H: testViewportHigh}
	layout.Layout(&tree, viewport, testMeasurer{}, nil)
	copied := tree
	computed.Translate[0].Value = testTranslateChanged
	layout.Layout(&copied, viewport, testMeasurer{}, nil)
	if got := copied.Boxes[0].Translate.X; got != testTranslateChanged {
		t.Fatalf("copied tree translate X = %v, want %v", got, testTranslateChanged)
	}
}

func TestScrollOffsetsChildrenAndReportsContentSize(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed()}
	styles[0].Overflow = style.OverflowScroll
	styles[1].Height = style.Length{Value: testScrollContent, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1}},
		{Style: &styles[1]},
	}}
	scroll := make([]layout.Point, len(tree.Boxes))
	scroll[0].Y = testScrollOffset
	layout.Layout(&tree, layout.Rect{W: testViewportWidth, H: testViewportHigh}, testMeasurer{}, scroll)
	if got := tree.Boxes[1].Out.Y; got != -testScrollOffset {
		t.Errorf("scrolled child Y = %v, want %v", got, -testScrollOffset)
	}
	if got := tree.Boxes[0].ScrollSize.Y; got != testScrollContent {
		t.Errorf("scroll content height = %v, want %v", got, testScrollContent)
	}
}

func TestLayoutResolvesMixedUnitCalc(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed()}
	calc := style.Calc{
		Op:    style.CalcAdd,
		Left:  style.Length{Value: testCalcPercent, Unit: style.Percent},
		Right: style.Length{Value: testCalcPixels, Unit: style.Px},
	}
	styles[1].Width = style.Length{Calc: &calc}
	styles[1].Height = style.Length{Value: testChildHeight, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1}},
		{Style: &styles[1]},
	}}
	layout.Layout(&tree, layout.Rect{W: testViewportWidth, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.W; got != testCalcWantWidth {
		t.Errorf("calc width = %v, want %v", got, testCalcWantWidth)
	}
}

func TestAlignSelfOverridesContainerAlignment(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayFlex
	styles[0].Flex.Align = style.AlignStart
	for index := 1; index < len(styles); index++ {
		styles[index].Width = style.Length{Value: testFlexWidth, Unit: style.Px}
		styles[index].Height = style.Length{Value: testChildHeight, Unit: style.Px}
	}
	styles[1].Flex.AlignSelf = style.AlignEnd
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1]},
		{Style: &styles[2]},
	}}
	layout.Layout(&tree, layout.Rect{W: testViewportWidth, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.Y; got != testAlignEndY {
		t.Errorf("align-self:end Y = %v, want %v", got, testAlignEndY)
	}
	if got := tree.Boxes[2].Out.Y; got != 0 {
		t.Errorf("align-self:auto Y = %v, want container start", got)
	}
}

func TestFlexRowReverseStartsAtRight(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayFlex
	styles[0].Flex.Direction = style.FlexRowReverse
	styles[1].Width = style.Length{Value: testFlexWidth, Unit: style.Px}
	styles[2].Width = style.Length{Value: testViewportHigh, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1]},
		{Style: &styles[2]},
	}}
	layout.Layout(&tree, layout.Rect{W: testReverseWidth, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.X; got != testReverseFirstX {
		t.Errorf("first reverse item X = %v, want %v", got, testReverseFirstX)
	}
	if got := tree.Boxes[2].Out.X; got != testReverseSecondX {
		t.Errorf("second reverse item X = %v, want %v", got, testReverseSecondX)
	}
}

func TestAbsoluteBottomUsesWrappedHeight(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed()}
	styles[1].Position = style.PositionAbsolute
	styles[1].Width = style.Length{Value: testFlexWidth, Unit: style.Px}
	styles[1].Inset[testBottomSide] = style.Length{Value: testAbsoluteBottom, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1}},
		{Style: &styles[1], Text: "hello world"},
	}}
	layout.Layout(&tree, layout.Rect{W: testViewportWidth, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.H; got != testAbsoluteTextHeight {
		t.Errorf("absolute paragraph height = %v, want %v", got, testAbsoluteTextHeight)
	}
	if got := tree.Boxes[1].Out.Y; got != testAbsoluteWantY {
		t.Errorf("absolute paragraph Y = %v, want %v", got, testAbsoluteWantY)
	}
}

func TestGridRowsIncludeMinHeightWhenMeasuringGaps(t *testing.T) {
	const (
		minHeight = 40
		rowGap    = 10
		wantRowY  = 50
	)
	styles := []style.Computed{testComputed(), testComputed(), testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayGrid
	track := style.Track{
		Min: style.Length{Value: testGridTrackSize, Unit: style.Px},
		Max: style.Length{Value: testGridTrackSize, Unit: style.Px}, Count: 1,
	}
	styles[0].Grid.Columns = []style.Track{track, track}
	styles[0].Flex.Gap = [2]style.Length{{Value: rowGap, Unit: style.Px}, {Value: rowGap, Unit: style.Px}}
	texts := []string{"x", "x", "x\nx\nx", "x\nx\nx"}
	for index := 1; index < len(styles); index++ {
		styles[index].MinH = style.Length{Value: minHeight, Unit: style.Px}
	}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2, 3, 4}},
		{Style: &styles[1], Text: texts[0]},
		{Style: &styles[2], Text: texts[1]},
		{Style: &styles[3], Text: texts[2]},
		{Style: &styles[4], Text: texts[3]},
	}}
	layout.Layout(&tree, layout.Rect{W: testViewportHigh, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.H; got != minHeight {
		t.Errorf("short grid item height = %v, want min-height %v", got, minHeight)
	}
	if got := tree.Boxes[3].Out.Y; got != wantRowY {
		t.Errorf("second grid row Y = %v, want %v (row height plus gap)", got, wantRowY)
	}
}

func TestGridAlignItemsAndSelfAreStableAcrossRelayout(t *testing.T) {
	const (
		itemSize    = 20
		rowHeight   = 100
		wantEndY    = 80
		wantCenterY = 40
	)
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayGrid
	styles[0].Flex.Align = style.AlignEnd
	column := style.Track{
		Min: style.Length{Value: testGridTrackSize, Unit: style.Px},
		Max: style.Length{Value: testGridTrackSize, Unit: style.Px}, Count: 1,
	}
	row := style.Track{
		Min: style.Length{Value: rowHeight, Unit: style.Px},
		Max: style.Length{Value: rowHeight, Unit: style.Px}, Count: 1,
	}
	styles[0].Grid.Columns = []style.Track{column, column}
	styles[0].Grid.Rows = []style.Track{row}
	for index := 1; index < len(styles); index++ {
		styles[index].Width = style.Length{Value: itemSize, Unit: style.Px}
		styles[index].Height = style.Length{Value: itemSize, Unit: style.Px}
	}
	styles[2].Flex.AlignSelf = style.AlignCenter
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1], Revision: 1},
		{Style: &styles[2], Revision: 1},
	}}
	viewport := layout.Rect{W: testViewportHigh, H: rowHeight}
	for pass := 0; pass < 2; pass++ {
		layout.Layout(&tree, viewport, testMeasurer{}, nil)
		if got := tree.Boxes[1].Out.Y; got != wantEndY {
			t.Errorf("pass %d align-items:end Y = %v, want %v", pass+1, got, wantEndY)
		}
		if got := tree.Boxes[2].Out.Y; got != wantCenterY {
			t.Errorf("pass %d align-self:center Y = %v, want %v", pass+1, got, wantCenterY)
		}
	}
}

func TestGridPercentWidthDoesNotInflateFractionTrack(t *testing.T) {
	const (
		trackMinimum   = 50
		fullWidth      = 100
		gridWidth      = 200
		wantTrackWidth = 100
	)
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayGrid
	track := style.Track{
		Min: style.Length{Value: trackMinimum, Unit: style.Px},
		Max: style.Length{Value: 1, Unit: style.Fr}, Count: 1,
	}
	styles[0].Grid.Columns = []style.Track{track, track}
	for index := 1; index < len(styles); index++ {
		styles[index].Width = style.Length{Value: fullWidth, Unit: style.Percent}
	}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1], Text: "x"},
		{Style: &styles[2], Text: "x"},
	}}
	layout.Layout(&tree, layout.Rect{W: gridWidth, H: testViewportHigh}, testMeasurer{}, nil)
	for index := 1; index < len(tree.Boxes); index++ {
		if got := tree.Boxes[index].Out.W; got != wantTrackWidth {
			t.Errorf("item %d width = %v, want grid area %v", index, got, wantTrackWidth)
		}
	}
	if got := tree.Boxes[2].Out.X; got != wantTrackWidth {
		t.Errorf("second item X = %v, want second track at %v", got, wantTrackWidth)
	}
}

func TestDescendantRevisionInvalidatesCleanRoot(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed()}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1}, Revision: 1},
		{Style: &styles[1], Text: "a", Revision: 1},
	}}
	viewport := layout.Rect{W: testViewportWidth, H: testViewportHigh}
	layout.Layout(&tree, viewport, testMeasurer{}, nil)
	tree.Boxes[1].Text = "b"
	tree.Boxes[1].Revision++
	layout.Layout(&tree, viewport, testMeasurer{}, nil)
	if got := tree.Boxes[1].Lines[0].Text; got != "b" {
		t.Fatalf("descendant text = %q, want b", got)
	}
}

func TestIntrinsicCacheTracksViewport(t *testing.T) {
	const (
		narrowViewport  = 400
		wideViewport    = 2000
		clampMinimum    = 50
		clampMaximum    = 200
		viewportPercent = 10
	)
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayFlex
	styles[0].Flex.Direction = style.FlexRow
	styles[0].Flex.Align = style.AlignStart
	calc := style.Calc{
		Op:    style.CalcClamp,
		Left:  style.Length{Value: clampMinimum, Unit: style.Px},
		Right: style.Length{Value: clampMaximum, Unit: style.Px},
		Third: style.Length{Value: viewportPercent, Unit: style.Vw},
	}
	styles[2].Width = style.Length{Calc: &calc}
	styles[2].Height = style.Length{Value: testChildHeight, Unit: style.Px}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1}, Revision: 1},
		{Style: &styles[1], Kids: []int32{2}, Revision: 1},
		{Style: &styles[2], Revision: 1},
	}}
	layout.Layout(&tree, layout.Rect{W: narrowViewport, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.W; got != clampMinimum {
		t.Fatalf("narrow intrinsic width = %v, want %v", got, clampMinimum)
	}
	layout.Layout(&tree, layout.Rect{W: wideViewport, H: testViewportHigh}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.W; got != clampMaximum {
		t.Fatalf("wide intrinsic width = %v, want %v", got, clampMaximum)
	}
}

func TestGridAutoPlacementAvoidsLaterExplicitItem(t *testing.T) {
	styles := []style.Computed{testComputed(), testComputed(), testComputed()}
	styles[0].Display = style.DisplayGrid
	track := style.Track{
		Min: style.Length{Value: testGridTrackSize, Unit: style.Px},
		Max: style.Length{Value: testGridTrackSize, Unit: style.Px}, Count: 1,
	}
	styles[0].Grid.Columns = []style.Track{track, track}
	styles[0].Grid.AutoRows = style.Length{Value: testGridTrackSize, Unit: style.Px}
	styles[2].Grid.Area = []style.Value{
		{Kind: style.ValueNumber, Number: 1},
		{Kind: style.ValueKeyword, Text: "/"},
		{Kind: style.ValueNumber, Number: 1},
	}
	tree := layout.Tree{Boxes: []layout.Box{
		{Style: &styles[0], Kids: []int32{1, 2}},
		{Style: &styles[1]},
		{Style: &styles[2]},
	}}
	layout.Layout(&tree, layout.Rect{W: testViewportHigh, H: testGridTrackSize}, testMeasurer{}, nil)
	if got := tree.Boxes[1].Out.X; got != testGridTrackSize {
		t.Errorf("auto item X = %v, want second track at %v", got, testGridTrackSize)
	}
	if got := tree.Boxes[2].Out.X; got != 0 {
		t.Errorf("explicit item X = %v, want first track", got)
	}
}

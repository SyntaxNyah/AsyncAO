package style_test

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit/style"
)

const (
	testFontSize     = 20
	testEmPadding    = 40
	testLeftSide     = 3
	testCalcLeft     = 10
	testCalcExpected = 15
	testMinExpected  = 10
	testMaxExpected  = 20
	testAlphaHalf    = 128
	testPercent      = 100
	testCalcOffset   = 2
	testValueCount   = 3
	testLastValue    = 2
	testTimeValue    = 120
)

func TestValueColors(t *testing.T) {
	sheet := mustCompile(t, `.a {
		color: #abc;
		background-color: #12345678;
		caret-color: rgb(1, 2, 3);
		accent-color: rgba(4, 5, 6, 0.5);
		border-color: rebeccapurple;
	}`)
	var vars style.Vars
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, &vars)
	// Expected values are the named CSS colour cases above.
	wantColor := style.Color{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	wantBackground := style.Color{R: 0x12, G: 0x34, B: 0x56, A: 0x78}
	wantCaret := style.Color{R: 1, G: 2, B: 3, A: 0xff}
	wantAccent := style.Color{R: 4, G: 5, B: 6, A: testAlphaHalf}
	wantBorder := style.Color{R: 0x66, G: 0x33, B: 0x99, A: 0xff}
	if got.Color != wantColor || got.Background.Color != wantBackground || got.CaretColor != wantCaret || got.AccentColor != wantAccent || got.BorderColor != wantBorder {
		t.Fatalf("colours = %+v %+v %+v %+v %+v", got.Color, got.Background.Color, got.CaretColor, got.AccentColor, got.BorderColor)
	}
}

func TestValueLengthFunctions(t *testing.T) {
	sheet := mustCompile(t, `.a {
		width: calc(10px + 5px);
		height: min(10px, 20px);
		min-width: max(10px, 20px);
		padding-left: clamp(10px, 20px, 100px);
		margin-top: calc(100% - 2px);
	}`)
	var vars style.Vars
	got := resolveTestNode(sheet, style.NodeInfo{Tag: "div", Classes: []string{"a"}}, nil, &vars)
	if got.Width.Unit != style.Px || got.Width.Value != testCalcExpected {
		t.Errorf("calc width = %+v, want 15px", got.Width)
	}
	if got.Height.Value != testMinExpected || got.MinW.Value != testMaxExpected {
		t.Errorf("min/max = %+v %+v", got.Height, got.MinW)
	}
	if got.Padding[testLeftSide].Value != testMaxExpected {
		t.Errorf("clamp padding = %+v, want 20px", got.Padding[testLeftSide])
	}
	calculation := got.Margin[0].Calc
	if calculation == nil || calculation.Op != style.CalcSubtract ||
		calculation.Left.Unit != style.Percent || calculation.Left.Value != testPercent ||
		calculation.Right.Unit != style.Px || calculation.Right.Value != testCalcOffset {
		t.Errorf("mixed calc = %+v, want 100%% - 2px preserved for layout", got.Margin[0])
	}
}

func TestTimeCustomProperty(t *testing.T) {
	sheet := mustCompile(t, `:root { --fast: 120ms; --slow: 1s; }`)
	node := style.NodeInfo{Tag: "html", Root: true}
	var vars style.Vars
	resolveTestNode(sheet, node, nil, &vars)
	fast, ok := vars.Lookup("--fast")
	if !ok || len(fast) != 1 || fast[0].Kind != style.ValueTime || fast[0].Number != testTimeValue || fast[0].Text != "ms" {
		t.Fatalf("Lookup(--fast) = %+v, %v", fast, ok)
	}
	slow, ok := vars.Lookup("--slow")
	if !ok || len(slow) != 1 || slow[0].Kind != style.ValueTime || slow[0].Text != "s" {
		t.Fatalf("Lookup(--slow) = %+v, %v", slow, ok)
	}
}

func TestCustomPropertyLookupSubstitutesVar(t *testing.T) {
	sheet := mustCompile(t, `:root {
		--pair: 10px solid red; --alias: var(--pair);
		--list: var(--missing, "Open Sans", sans-serif);
	}`)
	node := style.NodeInfo{Tag: "html", Root: true}
	var vars style.Vars
	resolveTestNode(sheet, node, nil, &vars)
	values, ok := vars.Lookup("--alias")
	if !ok || len(values) != testValueCount {
		t.Fatalf("Lookup(--alias) = %v, %v; want three values", values, ok)
	}
	if values[0].Kind != style.ValueLength || values[0].Length.Value != testCalcLeft ||
		values[1].Text != "solid" || values[testLastValue].Color != (style.Color{R: 0xff, A: 0xff}) {
		t.Fatalf("Lookup(--alias) = %+v", values)
	}
	list, ok := vars.Lookup("--list")
	if !ok || len(list) != testValueCount || list[0].Text != "Open Sans" || list[1].Text != "," || list[testLastValue].Text != "sans-serif" {
		t.Fatalf("Lookup(--list) = %+v, %v", list, ok)
	}
}

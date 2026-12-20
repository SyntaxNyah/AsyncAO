package uikit

import (
	"slices"
	"testing"
)

const layerOrderAllocRuns = 100

func TestFloatingLayerOrderAndAllocs(t *testing.T) {
	c := NewBareCtx(nil, nil)
	first, second, third := ID("float-first"), ID("float-second"), ID("float-third")
	c.Layers.Open(first, LayerFloating, CloseOpts{})
	c.Layers.Open(second, LayerFloating, CloseOpts{})
	c.Layers.Open(third, LayerFloating, CloseOpts{})
	c.Layers.Raise(first)

	read := func(reverse bool) []WidgetID {
		it := c.Layers.Floating()
		if reverse {
			it = c.Layers.FloatingReverse()
		}
		var ids []WidgetID
		for {
			id, _, ok := it.Next()
			if !ok {
				return ids
			}
			ids = append(ids, id)
		}
	}
	if got, want := read(false), []WidgetID{second, third, first}; !slices.Equal(got, want) {
		t.Fatalf("forward order = %v, want %v", got, want)
	}
	if got, want := read(true), []WidgetID{first, third, second}; !slices.Equal(got, want) {
		t.Fatalf("reverse order = %v, want %v", got, want)
	}
	c.Layers.Close(third)
	if got, want := read(false), []WidgetID{second, first}; !slices.Equal(got, want) {
		t.Fatalf("order after close = %v, want %v", got, want)
	}
	if n := testing.AllocsPerRun(layerOrderAllocRuns, func() {
		it := c.Layers.Floating()
		for {
			_, _, ok := it.Next()
			if !ok {
				break
			}
		}
	}); n != 0 {
		t.Fatalf("floating iteration allocated %v per pass, want 0", n)
	}
}

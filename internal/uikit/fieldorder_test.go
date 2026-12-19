package uikit

import "testing"

// TestBeginDrawPublishesTheDrawnFieldOrder pins the seam the claim stands on. The
// two lists are a double buffer: fieldSeq is what THIS pass is building,
// drawnFieldSeq is what is on screen, and every pre-screen reader needs the second
// one. A "tidy-up" that collapsed them back into one list would restore the dead
// claim, so this fails the moment Frame.BeginDraw stops publishing.
func TestBeginDrawPublishesTheDrawnFieldOrder(t *testing.T) {
	c := NewBareCtx(nil, nil)
	c.Frame.BeginDraw()
	c.Focus.fieldSeq = append(c.Focus.fieldSeq, ID("showname"), testFieldID) // two TextFields painted
	c.Frame.BeginDraw()                                                      // the next pass opens

	if len(c.Focus.fieldSeq) != 0 {
		t.Fatalf("the new pass started with %d fields already registered — Tab order would double up", len(c.Focus.fieldSeq))
	}
	if !c.Fields.DrewLastFrame(testFieldID) || !c.Fields.DrewLastFrame(ID("showname")) {
		t.Fatal("the fields painted last pass are not reported as on screen — every pre-screen reader is blind")
	}
	if c.Fields.DrewLastFrame(ID("areasearch")) {
		t.Error("a field that never drew is reported as on screen")
	}
	// A pass that draws no field publishes an empty list: "on screen" must mean the
	// last pass, not the last pass that happened to have fields.
	c.Frame.BeginDraw()
	if c.Fields.DrewLastFrame(testFieldID) {
		t.Error("a field-less pass still reports the IC box on screen — a hidden IC bar would take focus it cannot show")
	}
	// The swap allocates nothing: it runs at the top of every drawn frame, inside
	// the whole-screen zero-alloc budget.
	if n := testing.AllocsPerRun(beginDrawAllocRuns, c.Frame.BeginDraw); n != 0 {
		t.Errorf("BeginDraw allocated %v per call — the publish must be a swap, never a copy", n)
	}
}

// beginDrawAllocRuns is the sample count for the swap's alloc gate. Small: the
// operation is two assignments, and AllocsPerRun already discards a warm-up run.
const beginDrawAllocRuns = 50

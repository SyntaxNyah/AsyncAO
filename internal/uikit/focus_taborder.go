package uikit

// TabRankNone is the rank of a field outside the ranked block; it keeps draw order.
const TabRankNone = -1

// tabChainSpanCap bounds the field window the reorder may rewrite and sizes its stack scratch, keeping it
// allocation-free. The widest real frame spans 6 fields; past the cap, draw order stands.
const tabChainSpanCap = 16

// orderTabChain rewrites seq in place so its ranked fields form one block in rank order, starting where the first was;
// unranked fields between them slide just after the block. Draw order breaks ties. Idempotent, because Frame.Begin may
// cycle several times against the same field order.
func orderTabChain(seq []WidgetID, rank func(id WidgetID) int) {
	if rank == nil {
		return
	}
	first, last, n := -1, -1, 0
	for i, id := range seq {
		if rank(id) == TabRankNone {
			continue
		}
		if first < 0 {
			first = i
		}
		last, n = i, n+1
	}
	if n < 2 {
		return // 0 or 1 ranked field on screen: there is no order to impose
	}
	span := last - first + 1
	if span > tabChainSpanCap {
		return // past the named cap: leave draw order exactly as it was
	}
	var win [tabChainSpanCap]WidgetID
	var ranks [tabChainSpanCap]int
	w := 0
	for i := first; i <= last; i++ { // insertion sort, stable: draw order within a rank
		r := rank(seq[i])
		if r == TabRankNone {
			continue
		}
		at := w
		for at > 0 && ranks[at-1] > r {
			win[at], ranks[at] = win[at-1], ranks[at-1]
			at--
		}
		win[at], ranks[at] = seq[i], r
		w++
	}
	for i := first; i <= last; i++ { // then the interleaved unranked fields
		if rank(seq[i]) == TabRankNone {
			win[w] = seq[i]
			w++
		}
	}
	copy(seq[first:last+1], win[:w])
}

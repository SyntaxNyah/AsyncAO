package ui

// Inline AO markup, made reachable without memorising the code language. The chatbox already renders these codes
// (typewriter.go); this is the input side: buttons that insert the code at the caret.

// insertICInline inserts code into the IC message at the caret, keeping focus and advancing the caret past the
// inserted runes. If the IC field isn't focused it appends.
func (a *App) insertICInline(code string) {
	if next, ok := a.ctx.Fields.InsertAtCaret(icFieldID, a.draftRef().IC, code); ok {
		a.draftRef().IC = next
		return
	}
	a.draftRef().IC += code
	a.ctx.Focus.Request(icFieldID)
}

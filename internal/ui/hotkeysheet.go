package ui

import (
	"sort"

	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// Key cheat-sheet: every shortcut including the user's own bindings (remaps, macros, character and showname keys).
// Opened with F1 or Extras > Hotkeys. Rows are cached once per open (hotkeyCheatEntries), not built per frame.

// hkEntry is one cheat-sheet row; custom marks a user-created or remapped binding, drawn brighter.
type hkEntry struct {
	key    string
	label  string
	custom bool
	header bool // a section header row (label only)
	// action is the keyActions id this row rebinds, or "" for rows bound elsewhere (fixed keys, layout gestures,
	// macro / character / showname sections). Non-empty makes the row clickable.
	action string
}

// hotkeyCheatEntries gathers every binding in display order; map-derived sections are sorted so the list is stable.
// Allocates; called once per open.
func (a *App) hotkeyCheatEntries() []hkEntry {
	out := make([]hkEntry, 0, len(keyActions)+24)

	out = append(out, hkEntry{label: "Shortcuts", header: true})
	for _, def := range keyActions {
		chord := a.actionChord(def.id)
		defaultChord := uikit.ParseChord(def.def, uikit.Chord{Ctrl: true})
		// action carries the id so the sheet can rebind the row; only this section gets one.
		out = append(out, hkEntry{
			key:    chord.String(),
			label:  def.label,
			custom: !chordEqual(chord, defaultChord),
			action: def.id,
		})
	}
	for _, fx := range [...]struct{ key, label string }{
		{"F1", "show / hide this list"},
		{"F3", "performance HUD"},
		{"F8", "Debug panel (diagnostics)"},
		{"Esc", "close menus"},
		{"Ctrl+wheel", "resize text · zoom the stage"},
	} {
		out = append(out, hkEntry{key: fx.key, label: fx.label})
	}

	// Layout editor gestures.
	out = append(out, hkEntry{label: "Layout editor", header: true})
	for _, e := range [...]struct{ key, label string }{
		{"drag", "move a box · grab an edge to resize"},
		{"Alt+drag", "always move (for small buttons that would otherwise resize)"},
		{"Shift+drag", "pixel-precise (bypass the grid snap)"},
		{"right-click", "reset a box to default · redock a torn panel"},
		{"Ctrl+Z / Ctrl+Y", "undo / redo a layout change"},
	} {
		out = append(out, hkEntry{key: e.key, label: e.label})
	}

	// Your macros (custom-made; a macro may be saved without a key bound).
	if macros := a.d.Prefs.Load().Macros(); len(macros) > 0 {
		out = append(out, hkEntry{label: "Your macros", header: true})
		for _, m := range macros {
			// These user key maps default to Alt; bareBindChord resolves their saved names through Chord.
			out = append(out, hkEntry{key: bareBindLabel(m.Key), label: m.Name, custom: true})
		}
	}

	// The user-bound key namespaces fire on ALT+<key> (bareBindChord, qol.go) since plain letters go to the IC input.
	out = appendKeyMapSection(out, "Showname keys", a.shownameKeys, "Showname: ")
	out = appendKeyMapSection(out, "IC phrases", a.icPhraseKeys, "IC: ")
	return out
}

// appendKeyMapSection adds a header + one sorted row per (key→name) binding,
// prefixing the name with prefix. No-op (no header either) when the map is empty.
func appendKeyMapSection(out []hkEntry, header string, binds map[string]string, prefix string) []hkEntry {
	if len(binds) == 0 {
		return out
	}
	keys := make([]string, 0, len(binds))
	for k := range binds {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out = append(out, hkEntry{label: header, header: true})
	for _, k := range keys {
		out = append(out, hkEntry{key: bareBindLabel(k), label: prefix + binds[k], custom: true})
	}
	return out
}

// bareBindLabel / bareBindChordPrefix live in bindlabel.go, where every bind surface can use them.

var hotkeyLayerID = floatID{layer: floatHotkeys}.widgetID()

// cachedHotkeyEntries returns the sheet rows, rebuilding them whenever the preferences snapshot changes.
func (a *App) cachedHotkeyEntries() []hkEntry {
	prefs := a.d.Prefs.Load()
	if a.hkCache == nil || a.hkCachePrefs != prefs {
		a.hkCache = a.hotkeyCheatEntries()
		a.hkCachePrefs = prefs
	}
	return a.hkCache
}

// openHotkeyCheatSheet shows the sheet and rebuilds its rows; the F1 toggle rebuilds the same way.
func (a *App) openHotkeyCheatSheet() {
	a.hkCache = nil
	a.cachedHotkeyEntries()
	a.ctx.Layers.Open(hotkeyLayerID, uikit.LayerFloating, uikit.CloseOpts{Escape: true})
}

func (a *App) closeHotkeyCheatSheet() {
	a.ctx.Layers.Close(hotkeyLayerID)
	a.hkCache = nil
	a.hkCachePrefs = nil
}

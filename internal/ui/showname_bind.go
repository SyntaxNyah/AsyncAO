package ui

import "strings"

// Showname keybinds: bind a key to a saved showname preset and press it in the courtroom to swap to it, the
// per-preset companion to Ctrl+H (random) and Ctrl+B (cycle). Global, persisted, armed from Settings → General.

// refreshShownameKeys re-reads the global showname binds into the per-frame lookup caches (startup and bind edits
// only).
func (a *App) refreshShownameKeys() {
	a.shownameKeys = a.d.Prefs.Load().ShownameKeyBinds()
	if len(a.shownameKeys) == 0 {
		a.shownameKeysRev = nil
		return
	}
	a.shownameKeysRev = make(map[string]string, len(a.shownameKeys))
	for k, sn := range a.shownameKeys {
		a.shownameKeysRev[strings.ToLower(sn)] = k
	}
}

// shownameKeyFor reports the key bound to a showname ("" = none), for the Settings preset-list badge.
func (a *App) shownameKeyFor(showname string) string {
	return a.shownameKeysRev[strings.ToLower(showname)]
}

// handleShownameKeys applies a bound showname on its saved Alt chord in the courtroom. Returns true when it consumed
// the chord, so the character/emote keybinds don't also fire.
func (a *App) handleShownameKeys() bool {
	chord, ok := a.bareBindChord()
	if !ok {
		return false
	}
	sn, ok := lookupUserBind(a.shownameKeys, chord)
	if !ok {
		return false
	}
	a.ctx.Input.TakeChord()
	a.draftRef().Showname = sn // the in-courtroom override effectiveShowname reads
	a.toast.Show(clampLine("Showname → "+sn), a.wallNow())
	return true
}

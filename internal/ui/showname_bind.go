package ui

import (
	"fmt"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Showname keybinds: bind a key to a saved showname preset and press it in the courtroom to swap to it, the
// per-preset companion to Ctrl+H (random) and Ctrl+B (cycle). Global, persisted, armed from Settings → General.

// refreshShownameKeys re-reads the global showname binds into the per-frame lookup caches (startup and bind edits
// only).
func (a *App) refreshShownameKeys() {
	a.activeScreen().shownameKeys = a.d.Prefs.Load().ShownameKeyBinds()
	if len(a.activeScreen().shownameKeys) == 0 {
		a.activeScreen().shownameKeysRev = nil
		return
	}
	a.activeScreen().shownameKeysRev = make(map[string]string, len(a.activeScreen().shownameKeys))
	for k, sn := range a.activeScreen().shownameKeys {
		a.activeScreen().shownameKeysRev[strings.ToLower(sn)] = k
	}
}

// shownameKeyFor reports the key bound to a showname ("" = none), for the Settings preset-list badge.
func (a *App) shownameKeyFor(showname string) string {
	return a.activeScreen().shownameKeysRev[strings.ToLower(showname)]
}

// pollShownameBind completes an armed Settings key-capture: the next plain keypress binds key to the chosen
// showname; Esc cancels. Runs every frame from the main poll loop, so it captures even while Settings is up.
func (a *App) pollShownameBind() {
	if a.activeScreen().shownameBindFor == "" {
		return
	}
	c := a.ctx
	if c.escPressed {
		a.activeScreen().shownameBindFor = ""
		return
	}
	if c.keyPressed == 0 {
		return
	}
	key := strings.ToLower(sdl.GetKeyName(c.keyPressed))
	a.d.Prefs.SetShownameKeyBind(key, a.activeScreen().shownameBindFor)
	a.pushDebug(fmt.Sprintf("key %q now sets showname %q", key, a.activeScreen().shownameBindFor))
	a.activeScreen().shownameBindFor = ""
	a.refreshShownameKeys()
}

// handleShownameKeys applies a bound showname on Alt+<bound key> in the courtroom, through the shared bareBindKey
// check (qol.go) that every plain-key namespace uses, so typing the same letter can't swap it. Returns true when it
// consumed the key, so the character/emote keybinds don't also fire.
func (a *App) handleShownameKeys() bool {
	k := a.bareBindKey()
	if k == 0 {
		return false
	}
	sn, ok := a.activeScreen().shownameKeys[strings.ToLower(sdl.GetKeyName(k))]
	if !ok {
		return false
	}
	a.draftRef().Showname = sn // the in-courtroom override effectiveShowname reads
	a.warnLine = clampLine("Showname → " + sn)
	a.warnAt = a.now()
	return true
}

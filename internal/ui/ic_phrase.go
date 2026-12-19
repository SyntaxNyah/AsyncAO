package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// IC quick-phrases bind a key to a canned IC line. You press the bare letter to bind but it fires as Alt+<key>, which
// is why rows print bareBindLabel rather than the raw letter.

// refreshICPhraseKeys re-reads the binds into the lookup cache, on connect and bind edits only.
func (a *App) refreshICPhraseKeys() {
	a.icPhraseKeys = a.d.Prefs.Load().ICPhraseBinds()
}

// handleICPhraseKeys sends the phrase bound to Alt+<key>, returning true when it consumed the key so character and
// emote binds don't also fire.
func (a *App) handleICPhraseKeys() bool {
	k := a.bareBindKey()
	if k == 0 {
		return false
	}
	phrase, ok := a.icPhraseKeys[strings.ToLower(sdl.GetKeyName(k))]
	if !ok || a.activeState().sess == nil {
		return false
	}
	a.sendICPhrase(phrase)
	return true
}

// sendICPhrase sends a line through the normal IC path, restoring the draft afterwards.
// The phrase is the pending-echo snapshot, so its echo can't clear the restored draft.
func (a *App) sendICPhrase(phrase string) {
	if a.activeState().sess == nil || a.activeState().sess.MyCharID < 0 || strings.TrimSpace(phrase) == "" {
		return
	}
	draft := a.draftRef().IC
	a.draftRef().IC = phrase
	a.sendIC()
	a.draftRef().IC = draft
}

// pollICPhraseBind completes an armed key capture; it runs every frame so it works while Settings is up.
func (a *App) pollICPhraseBind() {
	if a.icPhraseBindFor == "" {
		return
	}
	c := a.ctx
	if c.Input.Key() == 0 {
		return
	}
	key := strings.ToLower(sdl.GetKeyName(c.Input.Key()))
	a.d.Prefs.SetICPhraseKey(key, a.icPhraseBindFor)
	a.pushDebug(fmt.Sprintf("key %q now sends IC: %q", key, a.icPhraseBindFor))
	a.icPhraseBindFor = ""
	a.refreshICPhraseKeys()
}

// drawICPhraseSettings draws the quick-phrase list and editor in Settings and returns the next y.
func (a *App) drawICPhraseSettings(y, w int32) int32 {
	c := a.ctx
	pad := a.formX
	_ = w // laid out by formX/formW; w param kept for the call signature
	binds := a.d.Prefs.Load().ICPhraseBinds()
	c.Text.Label(pad, y+4, fmt.Sprintf("IC quick-phrases (%d) — a bound key makes your CHARACTER say the line in IC:", len(binds)), uikit.ColText)
	y += 26

	keys := make([]string, 0, len(binds))
	for k := range binds {
		keys = append(keys, k)
	}
	sort.Strings(keys) // stable display order
	for _, k := range keys {
		c.Text.LabelClipped(pad+12, y+3, a.formW-90, clampLine(fmt.Sprintf("[%s]  %s", bareBindLabel(k), binds[k])), uikit.ColTextDim)
		if c.Widgets.Button(uikit.ID("App.drawICPhraseSettings/✕"), sdl.Rect{X: a.formX + a.formW - 56, Y: y, W: 50, H: 22}, "✕") {
			a.d.Prefs.SetICPhraseKey(k, "") // empty clears the bind
			a.refreshICPhraseKeys()
		}
		y += 24
	}

	settings.icPhrase, _ = c.Fields.TextField(uikit.ID("icphrase"), sdl.Rect{X: pad, Y: y, W: a.formW - 130, H: fieldH}, settings.icPhrase, "what your character says, e.g. Happy Pride Month")
	keyLabel := "Bind key"
	if a.icPhraseBindFor != "" {
		keyLabel = "press..."
	}
	if c.Widgets.Button(uikit.ID("App.drawICPhraseSettings").With(keyLabel), sdl.Rect{X: a.formX + a.formW - 124, Y: y, W: 118, H: btnH}, keyLabel) {
		if p := strings.TrimSpace(settings.icPhrase); p != "" {
			a.icPhraseBindFor = p // arm: pollICPhraseBind binds the next key to this line
			a.ctx.Focus.Blur()
			settings.icPhrase = ""
			settings.statusLine = "Press a key to bind that IC phrase (Esc cancels)."
		}
	}
	y += 30
	// An Alt chord is never text, so the phrase fires even while a text box has focus.
	c.Text.Label(pad, y, "Fires on "+bareBindChordPrefix+"<key>, even while you are typing, as your character with your current emote. A /command phrase runs the command.", uikit.ColTextDim)
	return y + 24
}

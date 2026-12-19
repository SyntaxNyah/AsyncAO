package ui

import "github.com/SyntaxNyah/AsyncAO/internal/uikit"

// Tab order for the chat fields. AO2-Client never calls setTabOrder, so its chain is Qt's widget construction order
// (courtroom.cpp, lines 187-219): showname, IC, OOC, OOC name, music search. Draw order differs.
// Ranked by role, not id, because a role's id varies by layout. A role with nothing drawn has no place in the chain,
// since focusing an undrawn field would swallow keystrokes.
const (
	tabRankShowname = iota // AO2 ui_ic_chat_name
	tabRankIC              // AO2 ui_ic_chat_message
	tabRankOOC             // AO2 ui_ooc_chat_message
	tabRankOOCName         // AO2 ui_ooc_chat_name
)

// The chat fields.
var (
	icFieldID         = uikit.ID("ic")           // the IC message box in both layouts
	pinnedICFieldID   = uikit.ID("ic-split")     // the pinned server's IC box
	shownameFieldID   = uikit.ID("icshownameov") // classic drawICInputRow / themed drawCourtroomThemed
	oocFieldID        = uikit.ID("ooc")          // Legacy bottom bar / themed OOC input
	oocBoxFieldID     = uikit.ID("oocmsg")       // the default OOC box
	oocNameFieldID    = uikit.ID("oocname")      // themed OOC name
	oocBoxNameFieldID = uikit.ID("oocname2")     // the default OOC box's name
)

// ChatTabRank maps a field id to its AO2 chat-chain role, or TabRankNone.
func ChatTabRank(id uikit.WidgetID) int {
	switch id {
	case shownameFieldID:
		return tabRankShowname
	case icFieldID:
		return tabRankIC
	case oocBoxFieldID, oocFieldID:
		return tabRankOOC
	case oocBoxNameFieldID, oocNameFieldID:
		return tabRankOOCName
	}
	return uikit.TabRankNone
}

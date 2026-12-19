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

// ChatTabRank maps a field id to its AO2 chat-chain role, or TabRankNone.
func ChatTabRank(id string) int {
	switch id {
	case "icshownameov": // classic drawICInputRow / themed drawCourtroomThemed
		return tabRankShowname
	case icFieldID: // "ic" — the IC message box in both layouts
		return tabRankIC
	case "oocmsg", "ooc": // default OOC box / Legacy bottom bar / themed OOC input
		return tabRankOOC
	case "oocname2", "oocname": // default OOC box / themed OOC name
		return tabRankOOCName
	}
	return uikit.TabRankNone
}

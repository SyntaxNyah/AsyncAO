package ui

import "github.com/SyntaxNyah/AsyncAO/internal/tab"

// sessionCarry is the one-shot snapshot of the chat logs a resumed session should see again.
type sessionCarry struct {
	logs tab.Logs
}

// snapshotSessionCarry copies the log fields into the carry, keyed by a.activeState().serverKey (the dialled address, not the name).
// Called only when coming back: the disconnect dialog's Reconnect and an involuntary drop about to retry.
// A second call overwrites; the contents are already capped by icLogCap/oocLineCap.
func (a *App) snapshotSessionCarry() {
	a.pendingSessionCarry = &sessionCarry{logs: a.logs().Snapshot()}
	a.pendingSessionCarryKey = a.activeState().serverKey
}

// applySessionCarryIfPending applies the carry only if wsURL matches its server, so one server's log can never appear
// under another, and always clears it. Called after a successful dial, so a failed retry does not use up the carry.
func (a *App) applySessionCarryIfPending(wsURL string) {
	carry, key := a.pendingSessionCarry, a.pendingSessionCarryKey
	a.pendingSessionCarry, a.pendingSessionCarryKey = nil, "" // one-shot: consumed either way
	if carry == nil || wsURL == "" || wsURL != key {
		return // no pending carry, or it belongs to a DIFFERENT server: the fresh session's empty log stands
	}
	a.logs().Restore(carry.logs)
}

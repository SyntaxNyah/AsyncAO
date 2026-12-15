package ui

import (
	"strings"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/connection"
)

// fireAutoConnect dials the last server once on launch; autoConnectPending is armed in NewApp only with no tab restore.
func (a *App) fireAutoConnect() {
	if !a.autoConnectPending {
		return
	}
	a.autoConnectPending = false
	if a.activeState().sess != nil || a.lastConnURL != "" {
		return // a tab restore (or anything) already started connecting
	}
	if name, url := a.d.Prefs.Load().LastServer(); url != "" {
		a.Connect(name, url)
	}
}

// quickConnect dials the saved last server now (the quick-connect keybind).
func (a *App) quickConnect() {
	if a.activeState().sess != nil {
		a.warnLine = "Already connected — Disconnect first."
		a.warnAt = time.Now()
		return
	}
	name, url := a.d.Prefs.Load().LastServer()
	if url == "" {
		a.warnLine = "No saved server yet — connect to one first."
		a.warnAt = time.Now()
		return
	}
	a.warnLine = "Connecting to " + name + "…"
	a.warnAt = time.Now()
	a.Connect(name, url)
}

// shouldAutoReconnect is true only for a genuine transport drop. A user-initiated close never reconnects, and neither
// does a kick or ban (matched by the EventDisconnect reason prefixes): reconnecting after a ban reads as ban evasion.
func shouldAutoReconnect(reason string, deliberate bool) bool {
	if deliberate {
		return false
	}
	if reason == connection.ErrFirstPlayerLeft.Error() { // we closed that tab ourselves
		return false
	}
	switch {
	case strings.HasPrefix(reason, "Banned"):
		return connection.ShouldAutoReconnect(connection.Banned)
	case strings.HasPrefix(reason, "Kicked"):
		return connection.ShouldAutoReconnect(connection.Kicked)
	default:
		return connection.ShouldAutoReconnect(connection.Dropped)
	}
}

// applyAutoReconnectPref updates the open connections when the settings checkbox changes, so the setting applies to
// sessions already connected as well as future ones.
func (a *App) applyAutoReconnectPref(on bool) {
	a.forEachConnection(func(c *connection.Connection) { c.SetAutoReconnect(on) })
}

package ui

import (
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/tabs"
)

// App is the tabs.AlertSink: one packet's collapsed alerts are played here after routing.
var _ tabs.AlertSink = (*App)(nil)

// Alert plays the UI effect for one collapsed alert kind. Friend alerts were removed upstream, so any unknown or
// friend kind is a no-op. Alerts name the server and the tab's character; a mod-call alert from a
// background-only connection plays the alert sound and window flash here (the active tab's screen half handles its own).
func (a *App) Alert(kind tabs.AlertKind, server, character, text string) {
	switch kind {
	case tabs.AlertCallword:
		a.playCallwordAlert(false, server, character, text)
	case tabs.AlertMention:
		a.playCallwordAlert(true, server, character, text)
	case tabs.AlertModcall:
		if a.alertModcallAudible {
			a.playThemeSFXAt(a.alertURLs, "mod_call")
			a.ctx.FlashWindow()
		}
		a.signalModcall(server, character, text)
	}
}

// SaveModcallClip saves one mod call's recent IC context using the UI clip writer.
func (a *App) SaveModcallClip(server, character, notice string, clip []string) {
	a.autoClipModcall(server, clip, notice)
}

// deliverAlertsForState delivers a single tab's collected alerts, naming its server and character.
func (a *App) deliverAlertsForState(s *sessionState, alerts *tab.Alerts) {
	if s == nil {
		return
	}
	server := s.serverName
	if server == "" && s.conn != nil {
		server = s.conn.Name()
	}
	a.alertModcallAudible = s.conn == nil || s.conn != a.activeState().conn
	a.alertURLs = s.urls
	tabs.DeliverAlerts(a, server, sessionCharName(s), alerts)
	a.alertModcallAudible = false
}

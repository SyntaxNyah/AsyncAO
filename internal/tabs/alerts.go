package tabs

import (
	"slices"

	"github.com/SyntaxNyah/AsyncAO/internal/tab"
)

// AlertKind is what one alert delivered through AlertSink is about.
type AlertKind uint8

const (
	// AlertCallword is a configured callword hit: the sink receives the tab character and the matched word.
	AlertCallword AlertKind = iota
	// AlertMention is a callword hit on the player's own name: the sink receives the tab character and the matched name.
	AlertMention
	// AlertModcall is a server mod call: the sink receives the tab character and the notice.
	AlertModcall
)

// AlertSink receives the side effects of one packet's collapsed alerts, implemented by ui.
type AlertSink interface {
	// Alert plays the sound, notification and window flash for one kind of alert.
	Alert(kind AlertKind, server, character, text string)
	// SaveModcallClip saves one mod call's recent IC context; clip is the sink's own copy for this call.
	SaveModcallClip(server, character, notice string, clip []string)
}

// DeliverAlerts delivers the alerts one packet recorded across the tabs it reached, once per kind, skipping a nil
// sink or nil alerts. server is the connection's server name and character is the first receiving tab's character.
func DeliverAlerts(sink AlertSink, server, character string, alerts *tab.Alerts) {
	if sink == nil || alerts == nil || alerts.Empty() {
		return
	}
	if c, ok := alerts.Callword(); ok {
		kind := AlertCallword
		if c.Mention {
			kind = AlertMention
		}
		sink.Alert(kind, server, character, c.Word)
	}
	if m, ok := alerts.Modcall(); ok {
		sink.Alert(AlertModcall, server, character, m.Notice)
		if m.SaveClip {
			sink.SaveModcallClip(server, character, m.Notice, slices.Clone(m.Clip))
		}
	}
}

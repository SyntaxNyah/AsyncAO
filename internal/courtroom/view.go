package courtroom

import "github.com/SyntaxNyah/AsyncAO/internal/protocol"

// View is how much of a room the player gets: a room lives as long as its tab, and the tab decides what it shows.
type View int

const (
	// ViewAudible is the room on screen with its sounds: the active tab.
	ViewAudible View = iota
	// ViewSilent runs every message in full and plays no sound: the pinned window.
	ViewSilent
	// ViewHidden stages nothing and asks for no art: a tab in the background. It keeps the latest message and
	// background and stages them settled when the room is shown again.
	ViewHidden
)

// hiddenScene is what a hidden room keeps to stage when it is shown again.
type hiddenScene struct {
	msg     *protocol.ChatMessage
	hasBg   bool
	bg, pos string
	wipe    bool
}

// SetView changes what the room shows. Leaving the audible view stops the sounds still to come; hiding the room
// finishes its message settled and drops the queue; showing a hidden room stages what arrived while it was hidden.
func (c *Courtroom) SetView(v View) {
	if v == c.view {
		return
	}
	was := c.view
	c.view = v
	if v == ViewAudible {
		c.audio = c.audible
	} else {
		c.Silence()
		c.audio = NopAudio{}
	}
	switch {
	case v == ViewHidden:
		c.settleForHiding()
	case was == ViewHidden:
		c.stageHidden()
	}
}

// View is what the room shows now.
func (c *Courtroom) View() View { return c.view }

// SetURLs points the room at a new asset origin, as when the player changes where assets come from.
func (c *Courtroom) SetURLs(urls URLBuilder) {
	c.urls = urls
	c.design, c.designBg, c.designURL, c.designRead = nil, "", "", false // the design is read again from the new origin
}

// settleForHiding leaves the room at rest: the playing message finished, nothing queued, no one-off effect running.
func (c *Courtroom) settleForHiding() {
	c.queue = c.queue[:0]
	c.SkipToIdle()
	c.Scene.FlashLeft, c.Scene.ShakeLeft = 0, 0
	c.frameTriggers = frameTriggerTable{}
	c.hidden = hiddenScene{}
}

// stageHidden stages, settled, the background and message that arrived while the room was hidden.
func (c *Courtroom) stageHidden() {
	h := c.hidden
	c.hidden = hiddenScene{}
	if h.hasBg {
		c.setBackground(h.bg, h.pos, h.wipe)
	}
	if h.msg != nil {
		c.RestoreMessage(h.msg)
	}
}

// keepHidden records an event for a hidden room and reports whether it did; a hidden room handles nothing else.
func (c *Courtroom) keepHidden(ev Event) bool {
	if c.view != ViewHidden {
		return false
	}
	switch ev.Kind {
	case EventMessage:
		if ev.Message != nil {
			c.hidden.msg = ev.Message
		}
	case EventBackground:
		// A wipe stays owed even when a later background in the same absence does not wipe.
		c.hidden.hasBg, c.hidden.bg, c.hidden.pos = true, ev.Text, ev.Name
		c.hidden.wipe = c.hidden.wipe || ev.Wipe
		if ev.Wipe {
			c.hidden.msg = nil // a wiping background clears the stage, as setBackground does for a shown room
		}
	default:
		return false // music and the rest run as usual; a hidden room's sounds go nowhere
	}
	return true
}

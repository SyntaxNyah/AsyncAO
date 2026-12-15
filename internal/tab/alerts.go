package tab

import "github.com/SyntaxNyah/AsyncAO/internal/helper/text"

// Caps on the text one packet's alerts carry.
const (
	// AlertTextCap bounds one alert's own text: a speaker name, a message, a matched word or a notice.
	AlertTextCap = 256
	// ModcallClipLineCap is how many recent IC lines a mod call clip keeps, the newest ones.
	ModcallClipLineCap = 60
	// ModcallClipLineTextCap bounds one clip line.
	ModcallClipLineTextCap = 512
)

// CallwordAlert is the callword alert one packet asked for: the word that matched and whether it matched the player's
// own name instead of a callword entry.
type CallwordAlert struct {
	Word    string
	Mention bool
}

// ModcallAlert is the mod call one packet asked for: the notice the server sent, the recent IC context clip (oldest
// line first) and whether the clip should be saved.
type ModcallAlert struct {
	Notice   string
	SaveClip bool
	Clip     []string
}

// Alerts is one packet's alert requests, gathered from every tab the packet reaches so the tab set plays and saves them
// once per packet instead of once per tab. The first tab that records a kind wins; later tabs asking for the same kind
// are refused and cannot overwrite what was recorded. The zero value holds no request, and Clear reuses one value for
// the next packet. The clip returned by Modcall aliases that reuse buffer, so read it before the next packet.
type Alerts struct {
	callword    CallwordAlert
	modcall     ModcallAlert
	clip        []string
	hasCallword bool
	hasModcall  bool
}

// Clear drops every request the previous packet recorded, keeping the clip buffer for reuse.
func (a *Alerts) Clear() {
	a.callword = CallwordAlert{}
	a.modcall = ModcallAlert{}
	a.clip = a.clip[:0]
	a.hasCallword, a.hasModcall = false, false
}

// Empty reports whether the packet recorded no alert at all.
func (a *Alerts) Empty() bool {
	return !a.hasCallword && !a.hasModcall
}

// Callword returns the recorded callword alert and whether there is one.
func (a *Alerts) Callword() (CallwordAlert, bool) { return a.callword, a.hasCallword }

// Modcall returns the recorded mod call alert and whether there is one.
func (a *Alerts) Modcall() (ModcallAlert, bool) { return a.modcall, a.hasModcall }

// RecordCallword records the callword alert unless the packet already has one, clipping the matched word, and reports
// whether it was recorded.
func (a *Alerts) RecordCallword(c CallwordAlert) bool {
	if a.hasCallword {
		return false
	}
	a.callword = CallwordAlert{Word: text.Truncate(c.Word, AlertTextCap), Mention: c.Mention}
	a.hasCallword = true
	return true
}

// RecordModcall records the mod call alert unless the packet already has one, keeping the newest lines of the clip
// within the caps, and reports whether it was recorded.
func (a *Alerts) RecordModcall(m ModcallAlert) bool {
	if a.hasModcall {
		return false
	}
	a.clip = appendModcallClip(a.clip[:0], m.Clip)
	a.modcall = ModcallAlert{
		Notice:   text.Truncate(m.Notice, AlertTextCap),
		SaveClip: m.SaveClip,
		Clip:     a.clip,
	}
	a.hasModcall = true
	return true
}

// appendModcallClip appends the newest ModcallClipLineCap lines of clip to dst, each cut to ModcallClipLineTextCap
// runes, so the recorded clip stays bounded and owns no reference to the caller's log.
func appendModcallClip(dst, clip []string) []string {
	if len(clip) > ModcallClipLineCap {
		clip = clip[len(clip)-ModcallClipLineCap:]
	}
	for _, line := range clip {
		dst = append(dst, text.Truncate(line, ModcallClipLineTextCap))
	}
	return dst
}

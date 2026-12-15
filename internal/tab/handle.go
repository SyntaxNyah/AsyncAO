package tab

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/text"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

const (
	icStampLayout     = "15:04"
	icLineCap         = 1024
	oocLineCap        = 16384
	mentionMinRunes   = 2
	musicLogColor     = 0
	musicNoName       = "Someone"
	disconnectPref    = "SERVER: disconnected: "
	speakerHeadSepLen = 2 // len(": ")
)

// Handle applies one server packet to the tab: it reduces the packet through Session, then logs, counts unread
// (when !onScreen), updates tab state, writes alert requests into out and feeds the tab's room.
func (t *Tab) Handle(p protocol.Packet, onScreen bool, out *Alerts) {
	if t.Conn != nil {
		t.Status = t.Conn.Status()
	}
	if t.Session == nil {
		return
	}
	for _, ev := range t.Session.HandlePacket(p) {
		if t.handleEvent(ev, onScreen, out) && t.Room != nil {
			t.Room.HandleEvent(ev)
		}
	}
}

// handleEvent applies one session event and reports whether it goes on to the tab's room.
func (t *Tab) handleEvent(ev courtroom.Event, onScreen bool, out *Alerts) bool {
	switch ev.Kind {
	case courtroom.EventMessage:
		return t.handleMessage(ev.Message, onScreen, out)
	case courtroom.EventOOC:
		return t.handleOOC(ev, onScreen, out)
	case courtroom.EventModcall:
		t.logTabLine("[MOD CALL] "+ev.Text, onScreen)
		if out != nil {
			out.RecordModcall(ModcallAlert{Notice: ev.Text, SaveClip: t.Rules.AutoClipModcall, Clip: t.icClip()})
		}
	case courtroom.EventBackground:
		if t.memory != nil {
			if addr := t.serverAddress(); addr != "" {
				t.memory.RememberServerBackground(addr, ev.Text)
			}
		}
	case courtroom.EventSetPos:
		t.Draft.Side = ev.Text
	case courtroom.EventMusic:
		t.logMusic(ev)
	case courtroom.EventPlayersUpdated, courtroom.EventAreasUpdated:
		t.updateArea()
	case courtroom.EventReady:
		t.handleReady(onScreen)
	case courtroom.EventAuth:
		switch {
		case ev.Int >= 1:
			t.logTabLine("CLIENT: Logged in as a moderator.", onScreen)
		case ev.Int == 0:
			t.logTabLine("CLIENT: Login unsuccessful.", onScreen)
		default:
			t.logTabLine("CLIENT: You were logged out.", onScreen)
		}
	case courtroom.EventCase:
		t.logTabLine("[CASE] "+ev.Text, onScreen)
	case courtroom.EventNotice:
		t.logTabLine("[SERVER] "+ev.Text, onScreen)
	case courtroom.EventMuted:
		if ev.Int == 1 {
			t.logTabLine("[SERVER] You have been muted — you can't speak in-character.", onScreen)
		} else {
			t.logTabLine("[SERVER] You have been unmuted.", onScreen)
		}
	case courtroom.EventDisconnect:
		if !onScreen {
			t.appendOOC(disconnectPref+ev.Text, "", false)
		}
	}
	return true
}

// handleReady handles a ready handshake: the reconnected line and character re-pick, and the remembered origin and
// visit time for the server address.
func (t *Tab) handleReady(onScreen bool) {
	if t.ReconnectPending {
		t.ReconnectPending = false
		t.logTabLine("Reconnected to "+t.serverName()+".", onScreen)
		if t.Session != nil && t.Draft.Char != "" {
			for i := range t.Session.Chars {
				if t.Session.Chars[i].Name == t.Draft.Char {
					t.Session.PickCharacter(i)
					break
				}
			}
		}
	}
	if t.memory == nil {
		return
	}
	addr := t.serverAddress()
	if addr == "" {
		return
	}
	if t.Session != nil && t.Session.AssetURL != "" {
		t.memory.RememberServerOrigin(addr, t.Session.AssetURL)
	}
	t.memory.RememberServerVisit(addr, t.serverName(), t.nowTime())
}

// handleMessage logs an IC message, counts unread when off screen, writes its transcript line and alert requests and
// reports whether it goes on to the room.
func (t *Tab) handleMessage(m *protocol.ChatMessage, onScreen bool, out *Alerts) bool {
	if m == nil {
		return true
	}
	// Our own message echoed back: the server accepted it, so clear the sent line from the draft box.
	if t.Session != nil && m.CharID == t.Session.MyCharID {
		t.Draft.NoteICEcho()
	}
	rawSpeaker := alertSpeaker(m)
	if t.Rules.ignored(rawSpeaker) {
		return false
	}
	force := t.Rules.ForceCharNames
	speaker := courtroom.DisplayName(m, force, nil)
	body, styles := icBodyStyled(m)
	head := speaker + ": "
	line := capLogLine(head+body, speaker)
	entry := ICLine{
		Text:          line,
		Color:         m.TextColor,
		Speaker:       speaker,
		Stamp:         t.stamp(),
		Styles:        styles,
		BodyRuneStart: utf8.RuneCountInString(head),
	}
	if t.Logs.AppendICCapped(entry, ICLogCap) {
		t.Logs.SetLastICPosSpeech(icPos(m), onScreen)
	}
	if !onScreen {
		t.Logs.AddUnread()
	}
	if out != nil && m.Message != "" {
		names := t.mentionNames()
		if cw, ok := matchCallword(m.Message, names, isSelfName(m.CharName, names), t.Rules); ok {
			out.RecordCallword(cw)
		}
	}
	if t.Rules.DetailedLog && t.transcript != nil {
		t.transcript.WriteIC(m)
	}
	return true
}

// handleOOC logs an OOC line, routes incoming PMs, counts unread per the OOC alert rule, writes transcript lines and
// callword requests and reports whether it goes on to the room.
func (t *Tab) handleOOC(ev courtroom.Event, onScreen bool, out *Alerts) bool {
	if t.Rules.ignored(ev.Name) {
		return false
	}
	if _, sender, ok := courtroom.ParsePMSender(ev.Name); ok {
		t.routeIncomingPM(sender, ev.Text)
	}
	t.appendOOC(ev.Name+": "+ev.Text, ev.Name, ev.FromServer)
	if !onScreen && t.Rules.NotifyOnOOC {
		t.Logs.AddUnread()
	}
	if sender, msg, ok := parseIncomingPM(ev.Text); ok {
		t.Logs.AppendPM(t.pmThreadKey(sender), PMLine{FromMe: false, Text: msg, At: t.nowTime()})
	}
	if out != nil && t.Rules.CallwordsOOC && !looksLikeAreaList(ev.Text) {
		names := t.mentionNames()
		if cw, ok := matchCallword(ev.Text, names, isSelfName(ev.Name, names), t.Rules); ok {
			out.RecordCallword(cw)
		}
	}
	return true
}

// routeIncomingPM files a received PM into its thread when the body is a direct message.
func (t *Tab) routeIncomingPM(sender, body string) {
	m, clean, ok := courtroom.DecodeMessageFrame(body)
	if ok && m.Kind != courtroom.MsgDM {
		return // group control frames are not DM lines
	}
	clean = strings.TrimSpace(courtroom.StripSpriteStyle(clean))
	if clean == "" {
		return
	}
	t.Logs.AppendPM(t.pmThreadKey(sender), PMLine{FromMe: false, Text: clean, At: t.nowTime()})
}

// logTabLine appends a system line to the OOC log and counts it unread when the tab is behind the screen.
func (t *Tab) logTabLine(line string, onScreen bool) {
	t.appendOOC(line, "", false)
	if !onScreen {
		t.Logs.AddUnread()
	}
}

// appendOOC appends one OOC log line and its transcript line.
func (t *Tab) appendOOC(line, speaker string, fromServer bool) {
	line = capLogLine(line, speaker)
	t.Logs.AppendOOC(OOCLine{Text: line, Speaker: speaker, FromServer: fromServer})
	if t.Rules.DetailedLog && t.transcript != nil {
		t.transcript.WriteOOC(line)
	}
}

// logMusic logs an MC song change in the IC log like webAO and AO2-Client's handle_song.
func (t *Tab) logMusic(ev courtroom.Event) {
	if t.Session == nil {
		return
	}
	cid := ev.Int
	if cid < 0 || cid >= len(t.Session.Chars) {
		return
	}
	action, song, ok := courtroom.MusicAction(ev.Text)
	if !ok {
		return
	}
	name := ev.Name
	if name == "" {
		name = t.Session.Chars[cid].Name
	}
	if name == "" {
		name = musicNoName
	}
	line := name + " " + action
	if song != "" {
		disp := song
		if t.Rules.ShowSongURL && ev.Text != "" {
			disp = ev.Text
		}
		line += ": " + disp
	}
	t.Logs.AppendICCapped(ICLine{Text: line, Color: musicLogColor, Stamp: t.stamp()}, ICLogCap)
}

// updateArea follows the player's area from the live roster, switching the per-area log when that rule is on.
func (t *Tab) updateArea() {
	if t.Session == nil {
		return
	}
	id, ok := t.Session.PlayerArea(t.Session.PlayerID)
	if !ok || id < 0 || id >= len(t.Session.Areas) {
		return
	}
	area := t.Session.Areas[id]
	if area == t.Area {
		return
	}
	old := t.Area
	if old == "" {
		old = t.Logs.Area()
	}
	t.Area = area
	if t.Rules.PerAreaScroll {
		t.Logs.SwitchAreaFrom(old, area)
	}
}

// icClip returns the recent IC log lines, newest last, bounded by ModcallClipLineCap.
func (t *Tab) icClip() []string {
	log := t.Logs.IC()
	if len(log) == 0 {
		return nil
	}
	start := len(log) - ModcallClipLineCap
	if start < 0 {
		start = 0
	}
	out := make([]string, 0, len(log)-start)
	for _, e := range log[start:] {
		out = append(out, e.Text)
	}
	return out
}

// icBodyStyled returns an IC message's display body and inline-colour runs.
func icBodyStyled(m *protocol.ChatMessage) (string, []scene.StyleRun) {
	raw := courtroom.StripSpriteStyle(m.Message)
	tw := courtroom.NewTypewriter()
	tw.Start(raw)
	styles := tw.Styles()
	if len(styles) == 1 && styles[0].Color == courtroom.ColorDefault && !styles[0].Bold && !styles[0].Italic {
		return tw.Text(), nil
	}
	return tw.Text(), styles
}

// alertSpeaker is the name an ignore filter matches: showname else character.
func alertSpeaker(m *protocol.ChatMessage) string {
	name := strings.TrimSpace(m.Showname)
	if name == "" {
		name = strings.TrimSpace(m.CharName)
	}
	return name
}

// icPos is an IC message's normalized wire side.
func icPos(m *protocol.ChatMessage) string {
	if m == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m.Side))
}

// mentionNames returns the names that count as this tab's player: effective showname and character.
func (t *Tab) mentionNames() []string {
	return []string{t.Draft.EffectiveShowname(t.Rules.Showname), t.sessionCharName()}
}

// sessionCharName returns the character this tab is playing, or "" when none is selected.
func (t *Tab) sessionCharName() string {
	if t.Session == nil || t.Session.MyCharID < 0 || t.Session.MyCharID >= len(t.Session.Chars) {
		return ""
	}
	return t.Session.Chars[t.Session.MyCharID].Name
}

// ignored reports whether name is ignored on this tab's server.
func (r AlertRules) ignored(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, n := range r.Ignored {
		if strings.EqualFold(strings.TrimSpace(n), name) {
			return true
		}
	}
	return false
}

// matchCallword returns the callword or self-name mention that fires on raw, if any.
func matchCallword(raw string, names []string, mine bool, rules AlertRules) (CallwordAlert, bool) {
	if raw == "" {
		return CallwordAlert{}, false
	}
	lower := strings.ToLower(raw)
	for _, w := range rules.Callwords {
		if callwordHit(lower, w) {
			return CallwordAlert{Word: w}, true
		}
	}
	if mine || !rules.MentionSelf {
		return CallwordAlert{}, false
	}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if utf8.RuneCountInString(n) < mentionMinRunes {
			continue
		}
		if containsWord(lower, strings.ToLower(n)) {
			return CallwordAlert{Word: n, Mention: true}, true
		}
	}
	return CallwordAlert{}, false
}

// isSelfName reports whether name is, case-insensitively, one of selfNames.
func isSelfName(name string, selfNames []string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, n := range selfNames {
		if strings.EqualFold(name, strings.TrimSpace(n)) {
			return true
		}
	}
	return false
}

// callwordHit reports whether one callword fires in lower: whole word, or prefix with a trailing '*'.
func callwordHit(lower, word string) bool {
	if stem, ok := strings.CutSuffix(word, "*"); ok {
		return stem != "" && containsWordPrefix(lower, stem)
	}
	return containsWord(lower, word)
}

// containsWord reports whether needle occurs in haystack as a whole word; both must already be lowercased.
func containsWord(haystack, needle string) bool {
	if needle == "" {
		return false
	}
	for from := 0; from <= len(haystack)-len(needle); {
		i := strings.Index(haystack[from:], needle)
		if i < 0 {
			return false
		}
		i += from
		if wordBoundary(haystack, i) && wordBoundary(haystack, i+len(needle)) {
			return true
		}
		from = i + 1
	}
	return false
}

// containsWordPrefix reports whether needle occurs at a word start; lowercased inputs.
func containsWordPrefix(haystack, needle string) bool {
	if needle == "" {
		return false
	}
	for from := 0; from <= len(haystack)-len(needle); {
		i := strings.Index(haystack[from:], needle)
		if i < 0 {
			return false
		}
		i += from
		if wordBoundary(haystack, i) {
			return true
		}
		from = i + 1
	}
	return false
}

// wordBoundary reports whether byte offset i in s is a word edge.
func wordBoundary(s string, i int) bool {
	if i <= 0 || i >= len(s) {
		return true
	}
	before, _ := utf8.DecodeLastRuneInString(s[:i])
	after, _ := utf8.DecodeRuneInString(s[i:])
	return !isWordRune(before) || !isWordRune(after)
}

// isWordRune classifies letters and digits as inside a word.
func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// looksLikeAreaList reports whether an OOC payload is a /getarea reply, so it never fires your own callword.
func looksLikeAreaList(s string) bool {
	t := strings.ToLower(strings.TrimSpace(s))
	if strings.Contains(t, "players online") ||
		strings.HasPrefix(t, "showname:") || strings.HasPrefix(t, "ooc:") || strings.HasPrefix(t, "ipid:") {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		if j := strings.IndexByte(s[i+1:], ']'); j >= 1 {
			if _, err := strconv.Atoi(strings.TrimSpace(s[i+1 : i+1+j])); err == nil {
				return true
			}
		}
	}
	return false
}

// parseIncomingPM extracts sender and message from a "PM from <sender>: <message>" OOC line.
func parseIncomingPM(s string) (sender, msg string, ok bool) {
	const prefix = "pm from "
	t := strings.TrimSpace(s)
	if len(t) < len(prefix) || !strings.EqualFold(t[:len(prefix)], prefix) {
		return "", "", false
	}
	rest := t[len(prefix):]
	idx := strings.Index(rest, ": ")
	if idx <= 0 {
		return "", "", false
	}
	sender, msg = rest[:idx], rest[idx+2:]
	if p := strings.Index(sender, " ("); p > 0 {
		sender = sender[:p]
	}
	sender, msg = strings.TrimSpace(sender), strings.TrimSpace(msg)
	if sender == "" || msg == "" {
		return "", "", false
	}
	return sender, msg, true
}

// pmThreadKey canonicalises a PM partner to a lowercased thread key.
func (t *Tab) pmThreadKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// capLogLine strips the body sidechannel and caps the line at icLineCap runes.
func capLogLine(s, speaker string) string {
	s = stripDisplayTail(s, speaker)
	if len(s) <= icLineCap {
		return s
	}
	if utf8.RuneCountInString(s) <= icLineCap {
		return s
	}
	return text.Truncate(s, icLineCap) + "…"
}

// speakerHeadLen returns the byte length of the "<speaker>: " head, 0 if none.
func speakerHeadLen(line, speaker string) int {
	if speaker == "" {
		return 0
	}
	i := strings.Index(line, speaker)
	if i < 0 {
		return 0
	}
	head := i + len(speaker)
	if strings.HasPrefix(line[head:], ": ") {
		head += speakerHeadSepLen
	}
	return head
}

// stripDisplayTail drops the zero-width sidechannel from a line's body and leaves the speaker head byte-identical.
func stripDisplayTail(line, speaker string) string {
	head := speakerHeadLen(line, speaker)
	if head == 0 {
		return courtroom.StripSpriteStyle(line)
	}
	return line[:head] + courtroom.StripSpriteStyle(line[head:])
}

// serverAddress is the server address used as the ServerMemory key.
func (t *Tab) serverAddress() string {
	if t.Conn != nil {
		if addr := t.Conn.Address(); addr != "" {
			return addr
		}
	}
	return t.Address
}

// serverName is the server's display name.
func (t *Tab) serverName() string {
	if t.Name != "" {
		return t.Name
	}
	if t.Conn != nil {
		return t.Conn.Name()
	}
	return ""
}

// nowTime is the tab's clock, defaulting to the wall clock.
func (t *Tab) nowTime() time.Time {
	if t.now != nil {
		return t.now()
	}
	return time.Now()
}

// stamp formats an IC log line's arrival time.
func (t *Tab) stamp() string { return t.nowTime().Format(icStampLayout) }

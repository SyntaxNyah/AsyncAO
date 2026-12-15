package tab

import (
	"slices"
	"time"
	"unicode"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// Caps on the logs, matching the client's scrollback limits.
const (
	// ICLogCap sizes the IC scrollback.
	ICLogCap = 1024
	// OOCLogCap sizes the OOC log.
	OOCLogCap = ICLogCap
	// PMThreadCap bounds how many private-message conversations one tab keeps.
	PMThreadCap = 32
	// PMThreadLineCap bounds one private-message conversation's stored lines.
	PMThreadLineCap = 100
	// AreaLogCap bounds how many visited areas keep their own IC scrollback; the oldest visit is evicted first.
	AreaLogCap = 64
)

// ICLine is one stored IC log line: the composed text, its wire text colour, the speaker it is attributed to,
// its style runs and its speech state.
type ICLine struct {
	Text          string
	Color         int
	Speaker       string
	Pos           string
	URL           string
	Stamp         string
	Friend        bool
	FriendColor   int32
	Speech        bool
	SpeechExtra   int
	Styles        []scene.StyleRun
	BodyRuneStart int
}

// OOCLine is one stored OOC log line with its speaker and whether the server sent it.
type OOCLine struct {
	Text       string
	Speaker    string
	FromServer bool
}

// PMLine is one line of a private-message conversation.
type PMLine struct {
	FromMe bool
	Text   string
	At     time.Time
}

// Logs owns one tab's chat history: the IC log, the OOC log, the private-message threads, the per-area IC scrollback
// and the unread count. The zero value is an empty log.
type Logs struct {
	ic         []ICLine
	icSeq      uint64
	icReadMark int
	ooc        []OOCLine
	oocSeq     uint64
	pms        map[string][]PMLine
	pmSeq      uint64
	area       string
	areas      map[string][]ICLine
	areaOrder  []string
	unread     int
}

// IC returns the current IC log, oldest first; the caller must not modify it.
func (l *Logs) IC() []ICLine { return l.ic }

// ICSeq returns the counter that bumps on every IC log mutation, for draw caches to key on.
func (l *Logs) ICSeq() uint64 { return l.icSeq }

// AppendIC appends one IC line, dropping the oldest past ICLogCap, and bumps the IC sequence.
func (l *Logs) AppendIC(line ICLine) { l.appendIC(line, ICLogCap) }

// AppendICCapped appends one IC line with a scrollback cap (0 = uncapped), folding a repeated blank message from
// the same speaker into the previous line; it reports whether a new line was added.
func (l *Logs) AppendICCapped(line ICLine, cap int) bool {
	if n := len(l.ic); n > 0 {
		last := &l.ic[n-1]
		if line.Speaker == last.Speaker && blankBody(line.Text, line.BodyRuneStart) && blankBody(last.Text, last.BodyRuneStart) {
			last.SpeechExtra++
			return false
		}
	}
	l.appendIC(line, cap)
	return true
}

// appendIC appends line, trims the oldest past cap (0 = uncapped), shifts the read mark and bumps the IC sequence.
func (l *Logs) appendIC(line ICLine, cap int) {
	before := len(l.ic)
	l.ic = append(l.ic, line)
	if cap > 0 && len(l.ic) > cap {
		copy(l.ic, l.ic[len(l.ic)-cap:])
		l.ic = l.ic[:cap]
	}
	l.shiftReadMark(before + 1 - len(l.ic))
	l.icSeq++
}

// blankBody reports whether the body at bodyRuneStart has no visible text.
func blankBody(line string, bodyRuneStart int) bool {
	if bodyRuneStart <= 0 {
		return false
	}
	n := 0
	for _, r := range line {
		if n >= bodyRuneStart && !unicode.IsSpace(r) {
			return false
		}
		n++
	}
	return n >= bodyRuneStart
}

// SetLastICPosSpeech stamps the newest IC line with its speaker position and whether it is a spoken message.
func (l *Logs) SetLastICPosSpeech(pos string, speech bool) {
	if n := len(l.ic); n > 0 {
		l.ic[n-1].Pos, l.ic[n-1].Speech = pos, speech
	}
}

// ICReadMark returns the IC entry count at the last MarkICRead.
func (l *Logs) ICReadMark() int { return l.icReadMark }

// MarkICRead marks the whole IC log as seen, so NewIC is 0.
func (l *Logs) MarkICRead() {
	l.icReadMark = len(l.ic)
}

// NewIC returns the IC lines appended since the last MarkICRead, the "N new" pill count.
func (l *Logs) NewIC() int {
	if n := len(l.ic) - l.icReadMark; n > 0 {
		return n
	}
	return 0
}

// shiftReadMark moves the read mark down by dropped evicted lines and keeps it inside the log.
func (l *Logs) shiftReadMark(dropped int) {
	l.icReadMark -= dropped
	if l.icReadMark < 0 {
		l.icReadMark = 0
	}
	if l.icReadMark > len(l.ic) {
		l.icReadMark = len(l.ic)
	}
}

// OOC returns the OOC log, oldest first; the caller must not modify it.
func (l *Logs) OOC() []OOCLine { return l.ooc }

// OOCSeq returns the counter that bumps on every OOC log mutation, for draw caches to key on.
func (l *Logs) OOCSeq() uint64 { return l.oocSeq }

// AppendOOC appends one OOC line, dropping the oldest past OOCLogCap, and bumps the OOC sequence.
func (l *Logs) AppendOOC(line OOCLine) {
	l.ooc = appendBounded(l.ooc, line, OOCLogCap)
	l.oocSeq++
}

// PM returns the partner's thread, oldest line first; the caller must not modify it.
func (l *Logs) PM(partner string) []PMLine { return l.pms[partner] }

// PMThreads returns the partners with a private-message thread, in map order.
func (l *Logs) PMThreads() []string {
	out := make([]string, 0, len(l.pms))
	for partner := range l.pms {
		out = append(out, partner)
	}
	return out
}

// PMSeq returns the counter that bumps on every private-message thread mutation, for draw caches to key on.
func (l *Logs) PMSeq() uint64 { return l.pmSeq }

// AppendPM appends one line to the partner's thread; blank keys or texts are dropped, a new partner past PMThreadCap
// is dropped, and a thread keeps only its newest PMThreadLineCap lines.
func (l *Logs) AppendPM(partner string, line PMLine) {
	if partner == "" || line.Text == "" {
		return
	}
	if l.pms == nil {
		l.pms = make(map[string][]PMLine)
	}
	thread, ok := l.pms[partner]
	if !ok && len(l.pms) >= PMThreadCap {
		return
	}
	l.pms[partner] = appendBounded(thread, line, PMThreadLineCap)
	l.pmSeq++
}

// Area returns the area whose IC scrollback is loaded.
func (l *Logs) Area() string { return l.area }

// SwitchArea stores the current IC log under the area being left and loads to's, bumping the IC sequence and marking
// the loaded log read; past AreaLogCap visited areas the oldest visit is evicted.
func (l *Logs) SwitchArea(to string) { l.SwitchAreaFrom(l.area, to) }

// SwitchAreaFrom is SwitchArea with an explicit area being left.
func (l *Logs) SwitchAreaFrom(from, to string) {
	if to == from {
		return
	}
	if l.areas == nil {
		l.areas = make(map[string][]ICLine)
	}
	if !slices.Contains(l.areaOrder, from) {
		l.areaOrder = append(l.areaOrder, from)
	}
	l.areas[from] = l.ic
	// The destination is about to be loaded, so it is never an eviction candidate.
	l.areaOrder = slices.DeleteFunc(l.areaOrder, func(name string) bool { return name == to })
	for len(l.areas) > AreaLogCap {
		oldest := l.areaOrder[0]
		l.areaOrder = l.areaOrder[1:]
		delete(l.areas, oldest)
	}
	l.area = to
	l.ic = l.areas[to]
	l.icSeq++
	l.icReadMark = len(l.ic)
}

// Snapshot copies the chat logs and their counters for carrying across a reconnect; private-message threads and the
// unread count stay with the tab.
func (l *Logs) Snapshot() Logs {
	return Logs{
		ic: l.ic, icSeq: l.icSeq, icReadMark: l.icReadMark,
		ooc: l.ooc, oocSeq: l.oocSeq,
		areas: l.areas, areaOrder: l.areaOrder,
	}
}

// Restore replaces the chat logs and their counters from a Snapshot, leaving private messages and unread untouched.
func (l *Logs) Restore(snapshot Logs) {
	l.ic, l.icSeq, l.icReadMark = snapshot.ic, snapshot.icSeq, snapshot.icReadMark
	l.ooc, l.oocSeq = snapshot.ooc, snapshot.oocSeq
	l.area, l.areas, l.areaOrder = snapshot.area, snapshot.areas, snapshot.areaOrder
}

// Unread returns the background message count shown on the tab chip.
func (l *Logs) Unread() int { return l.unread }

// AddUnread counts one background message for the tab chip.
func (l *Logs) AddUnread() { l.unread++ }

// ClearUnread resets the tab chip badge, called when the tab comes on screen.
func (l *Logs) ClearUnread() { l.unread = 0 }

// appendBounded appends v to list and drops the oldest elements past n.
func appendBounded[T any](list []T, v T, n int) []T {
	list = append(list, v)
	if len(list) > n {
		copy(list, list[len(list)-n:])
		list = list[:n]
	}
	return list
}

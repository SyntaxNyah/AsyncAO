package tab

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

func TestLogsICAppendSeq(t *testing.T) {
	var l Logs
	if got := len(l.IC()); got != 0 {
		t.Fatalf("empty log has %d IC lines, want 0", got)
	}
	if got := l.ICSeq(); got != 0 {
		t.Fatalf("empty log seq = %d, want 0", got)
	}
	lines := []ICLine{
		{Text: "Phoenix: Hold it!", Color: 2, Speaker: "Phoenix", Pos: "def", URL: "https://example.test", Stamp: "12:00", Speech: true, SpeechExtra: 1, Styles: []scene.StyleRun{{Len: 4, Color: 1}}, BodyRuneStart: 9},
		{Text: "Maya: Huh?", Color: 4, Speaker: "Maya", Pos: "wit"},
		{Text: "Evidence added", Color: 0},
	}
	for i, want := range lines {
		l.AppendIC(want)
		if got := l.ICSeq(); got != uint64(i+1) {
			t.Fatalf("after append %d seq = %d, want %d", i, got, i+1)
		}
	}
	got := l.IC()
	if len(got) != len(lines) {
		t.Fatalf("IC len = %d, want %d", len(got), len(lines))
	}
	for i := range lines {
		if !reflect.DeepEqual(got[i], lines[i]) {
			t.Errorf("IC[%d] = %+v, want %+v", i, got[i], lines[i])
		}
	}
}

func TestLogsICCap(t *testing.T) {
	const extra = 5
	var l Logs
	total := ICLogCap + extra
	for i := 0; i < total; i++ {
		l.AppendIC(ICLine{Text: fmt.Sprintf("line %d", i)})
	}
	got := l.IC()
	if len(got) != ICLogCap {
		t.Fatalf("IC len = %d, want cap %d", len(got), ICLogCap)
	}
	if want := fmt.Sprintf("line %d", extra); got[0].Text != want {
		t.Errorf("oldest kept = %q, want %q (oldest dropped)", got[0].Text, want)
	}
	if want := fmt.Sprintf("line %d", total-1); got[len(got)-1].Text != want {
		t.Errorf("newest = %q, want %q", got[len(got)-1].Text, want)
	}
	if seq := l.ICSeq(); seq != uint64(total) {
		t.Errorf("seq = %d, want %d, every append bumps it even at the cap", seq, total)
	}
}

func TestLogsUnread(t *testing.T) {
	var l Logs
	if got := l.Unread(); got != 0 {
		t.Fatalf("fresh log unread = %d, want 0", got)
	}
	const counted = 2
	for i := 0; i < counted; i++ {
		l.AddUnread()
	}
	if got := l.Unread(); got != counted {
		t.Errorf("unread = %d, want %d", got, counted)
	}
	l.ClearUnread()
	if got := l.Unread(); got != 0 {
		t.Errorf("after ClearUnread unread = %d, want 0", got)
	}
	l.AddUnread()
	if got := l.Unread(); got != 1 {
		t.Errorf("unread after one new message = %d, want 1", got)
	}
}

func TestLogsReadMark(t *testing.T) {
	var l Logs
	if got := l.NewIC(); got != 0 {
		t.Fatalf("empty log new IC = %d, want 0", got)
	}
	const beforeMark = 3
	for i := 0; i < beforeMark; i++ {
		l.AppendIC(ICLine{Text: fmt.Sprintf("seen %d", i)})
	}
	if got := l.NewIC(); got != beforeMark {
		t.Fatalf("new IC = %d, want %d", got, beforeMark)
	}
	l.MarkICRead()
	if got := l.NewIC(); got != 0 {
		t.Fatalf("right after MarkICRead new IC = %d, want 0", got)
	}
	const afterMark = 2
	for i := 0; i < afterMark; i++ {
		l.AppendIC(ICLine{Text: fmt.Sprintf("fresh %d", i)})
	}
	if got := l.NewIC(); got != afterMark {
		t.Errorf("new IC = %d, want %d", got, afterMark)
	}
}

func TestLogsReadMarkUnderEviction(t *testing.T) {
	const evicted = 4
	t.Run("mark at the newest line", func(t *testing.T) {
		var l Logs
		for i := 0; i < ICLogCap; i++ {
			l.AppendIC(ICLine{Text: "old"})
		}
		l.MarkICRead()
		for i := 0; i < evicted; i++ {
			l.AppendIC(ICLine{Text: "new"})
		}
		if got := l.NewIC(); got != evicted {
			t.Errorf("new IC = %d, want %d", got, evicted)
		}
	})
	t.Run("mark inside the log moves down with the dropped lines", func(t *testing.T) {
		const preMark = 10
		var l Logs
		for i := 0; i < preMark; i++ {
			l.AppendIC(ICLine{Text: "old"})
		}
		l.MarkICRead()
		for i := 0; i < ICLogCap-preMark; i++ {
			l.AppendIC(ICLine{Text: "fill"})
		}
		if got, want := l.NewIC(), ICLogCap-preMark; got != want {
			t.Fatalf("new IC before eviction = %d, want %d", got, want)
		}
		for i := 0; i < evicted; i++ {
			l.AppendIC(ICLine{Text: "new"})
		}
		if got, want := l.NewIC(), ICLogCap-preMark+evicted; got != want {
			t.Errorf("new IC after eviction = %d, want %d", got, want)
		}
	})
}

func TestLogsOOCAppendSeq(t *testing.T) {
	var l Logs
	lines := []OOCLine{
		{Text: "mod: welcome", Speaker: "mod"},
		{Text: "Server: maintenance soon", Speaker: "Server", FromServer: true},
		{Text: "system notice", FromServer: true},
	}
	for i, want := range lines {
		l.AppendOOC(want)
		if got := l.OOCSeq(); got != uint64(i+1) {
			t.Fatalf("after append %d seq = %d, want %d", i, got, i+1)
		}
	}
	got := l.OOC()
	if len(got) != len(lines) {
		t.Fatalf("OOC len = %d, want %d", len(got), len(lines))
	}
	for i := range lines {
		if got[i] != lines[i] {
			t.Errorf("OOC[%d] = %+v, want %+v", i, got[i], lines[i])
		}
	}
}

func TestLogsOOCCap(t *testing.T) {
	const (
		extra      = 3
		flagStride = 2
	)
	var l Logs
	total := OOCLogCap + extra
	for i := 0; i < total; i++ {
		l.AppendOOC(OOCLine{
			Text:       fmt.Sprintf("ooc %d", i),
			Speaker:    fmt.Sprintf("sp%d", i),
			FromServer: i%flagStride == 1,
		})
	}
	got := l.OOC()
	if len(got) != OOCLogCap {
		t.Fatalf("OOC len = %d, want cap %d", len(got), OOCLogCap)
	}
	first := OOCLine{Text: fmt.Sprintf("ooc %d", extra), Speaker: fmt.Sprintf("sp%d", extra), FromServer: extra%flagStride == 1}
	if got[0] != first {
		t.Errorf("oldest kept = %+v, want %+v (speaker and server flag stay with their line)", got[0], first)
	}
	last := OOCLine{Text: fmt.Sprintf("ooc %d", total-1), Speaker: fmt.Sprintf("sp%d", total-1), FromServer: (total-1)%flagStride == 1}
	if got[len(got)-1] != last {
		t.Errorf("newest = %+v, want %+v", got[len(got)-1], last)
	}
	if seq := l.OOCSeq(); seq != uint64(total) {
		t.Errorf("OOC seq = %d, want %d", seq, total)
	}
}

func TestLogsPMThreadLineCap(t *testing.T) {
	const (
		partner    = "phoenix"
		extra      = 7
		flagStride = 2
	)
	var l Logs
	total := PMThreadLineCap + extra
	for i := 0; i < total; i++ {
		l.AppendPM(partner, PMLine{
			FromMe: i%flagStride == 0,
			Text:   fmt.Sprintf("pm %d", i),
			At:     time.Unix(0, int64(i)),
		})
	}
	got := l.PM(partner)
	if len(got) != PMThreadLineCap {
		t.Fatalf("thread len = %d, want cap %d", len(got), PMThreadLineCap)
	}
	if want := fmt.Sprintf("pm %d", extra); got[0].Text != want {
		t.Errorf("oldest kept = %q, want %q", got[0].Text, want)
	}
	if wantFromMe := extra%flagStride == 0; got[0].FromMe != wantFromMe {
		t.Errorf("oldest kept fromMe = %v, want %v", got[0].FromMe, wantFromMe)
	}
	last := got[len(got)-1]
	if want := fmt.Sprintf("pm %d", total-1); last.Text != want {
		t.Errorf("newest = %q, want %q", last.Text, want)
	}
	if want := time.Unix(0, int64(total-1)); !last.At.Equal(want) {
		t.Errorf("newest at = %v, want %v", last.At, want)
	}
	if seq := l.PMSeq(); seq != uint64(total) {
		t.Errorf("PM seq = %d, want %d", seq, total)
	}
}

func TestLogsPMThreadCap(t *testing.T) {
	var l Logs
	if got := l.PM("nobody"); len(got) != 0 {
		t.Fatalf("unknown partner has %d lines, want 0", len(got))
	}
	for i := 0; i < PMThreadCap; i++ {
		l.AppendPM(fmt.Sprintf("partner%d", i), PMLine{Text: "hi"})
	}
	// An existing thread still grows once the thread cap is reached.
	l.AppendPM("partner0", PMLine{Text: "again"})
	if got := l.PM("partner0"); len(got) != 2 || got[0].Text != "hi" || got[1].Text != "again" {
		t.Errorf("existing thread = %+v, want hi then again", got)
	}
	// A new partner past the cap is dropped, keeping the map bounded.
	l.AppendPM("latecomer", PMLine{Text: "hello"})
	if got := l.PM("latecomer"); len(got) != 0 {
		t.Errorf("new partner past the cap has %d lines, want 0", len(got))
	}
	// A blank key or text never creates or extends a thread.
	l.AppendPM("", PMLine{Text: "orphan"})
	l.AppendPM("partner1", PMLine{Text: ""})
	if got := l.PM("partner1"); len(got) != 1 {
		t.Errorf("thread after blank text has %d lines, want 1", len(got))
	}
	if got := l.PM(""); len(got) != 0 {
		t.Errorf("blank key stored %d lines, want 0", len(got))
	}
}

func TestLogsAreaSwitchStoresAndRestores(t *testing.T) {
	const (
		startLine = "start: lobby welcome"
		lobbyLine = "Phoenix: Lobby line"
		courtLine = "Maya: Court line"
		lobby     = "Lobby"
		court     = "Courtroom"
	)
	var l Logs
	l.AppendIC(ICLine{Text: startLine, Speaker: "start", Color: 1})
	l.MarkICRead()
	l.SwitchArea(lobby)
	if got := l.Area(); got != lobby {
		t.Fatalf("area = %q, want %q", got, lobby)
	}
	if got := len(l.IC()); got != 0 {
		t.Fatalf("unvisited area has %d IC lines, want 0", got)
	}
	if got := l.NewIC(); got != 0 {
		t.Errorf("unvisited area new IC = %d, want 0", got)
	}
	const lobbyLines = 2
	for i := 0; i < lobbyLines; i++ {
		l.AppendIC(ICLine{Text: lobbyLine, Speaker: "Phoenix", Color: 2})
	}
	l.SwitchArea(court)
	if got := l.NewIC(); got != 0 {
		t.Errorf("after leaving, new IC = %d, want 0", got)
	}
	l.AppendIC(ICLine{Text: courtLine, Speaker: "Maya", Color: 3})
	seq := l.ICSeq()
	// Returning restores the area's own log and marks it read.
	l.SwitchArea(lobby)
	if got := l.ICSeq(); got != seq+1 {
		t.Errorf("seq after switch = %d, want %d", got, seq+1)
	}
	got := l.IC()
	if len(got) != lobbyLines {
		t.Fatalf("restored lobby log has %d lines, want %d", len(got), lobbyLines)
	}
	for i := range got {
		if got[i].Text != lobbyLine || got[i].Speaker != "Phoenix" || got[i].Color != 2 {
			t.Errorf("restored line %d = %+v, want %q speaker Phoenix colour 2", i, got[i], lobbyLine)
		}
	}
	if got := l.NewIC(); got != 0 {
		t.Errorf("restored log new IC = %d, want 0, switching marks it read", got)
	}
	// The area we started in kept its line under its empty name.
	l.SwitchArea("")
	got = l.IC()
	if len(got) != 1 || got[0].Text != startLine || got[0].Speaker != "start" || got[0].Color != 1 {
		t.Errorf("restored start log = %+v, want one %q line", got, startLine)
	}
	// Switching to the area already loaded changes nothing.
	seq = l.ICSeq()
	l.SwitchArea("")
	if l.ICSeq() != seq || len(l.IC()) != 1 {
		t.Errorf("same-area switch mutated: seq %d -> %d, len %d", seq, l.ICSeq(), len(l.IC()))
	}
}

func TestLogsICCappedFoldsBlankMessages(t *testing.T) {
	const speaker = "Phoenix"
	start := len("Phoenix: ")
	var l Logs
	first := ICLine{Text: "Phoenix:   ", Speaker: speaker, BodyRuneStart: start, Speech: true}
	if !l.AppendICCapped(first, ICLogCap) {
		t.Fatal("first blank message must be appended")
	}
	seq := l.ICSeq()
	if l.AppendICCapped(ICLine{Text: "Phoenix:  ", Speaker: speaker, BodyRuneStart: start, Speech: true}, ICLogCap) {
		t.Fatal("repeated blank message must fold into the previous line")
	}
	if got := l.ICSeq(); got != seq {
		t.Errorf("folded append bumped seq %d -> %d", seq, got)
	}
	if got := l.IC(); len(got) != 1 || got[0].SpeechExtra != 1 {
		t.Fatalf("folded log = %+v, want one line with SpeechExtra 1", got)
	}
	if !l.AppendICCapped(ICLine{Text: "Phoenix: hello", Speaker: speaker, BodyRuneStart: start}, ICLogCap) {
		t.Fatal("a non-blank message must append")
	}
	if got := l.IC(); len(got) != 2 || got[1].Text != "Phoenix: hello" {
		t.Errorf("non-blank log = %+v, want appended message", got)
	}
}

func TestLogsICCappedCaps(t *testing.T) {
	const smallCap = 3
	var l Logs
	var lastSeq uint64
	for i := 0; i < smallCap+2; i++ {
		l.AppendICCapped(ICLine{Text: fmt.Sprintf("line %d", i)}, smallCap)
		lastSeq = l.ICSeq()
	}
	got := l.IC()
	if len(got) != smallCap {
		t.Fatalf("capped len = %d, want %d", len(got), smallCap)
	}
	if got[0].Text != "line 2" || got[len(got)-1].Text != "line 4" {
		t.Errorf("capped log = %+v, want lines 2..4", got)
	}
	if lastSeq != smallCap+2 {
		t.Errorf("seq = %d, want %d", lastSeq, smallCap+2)
	}
	var unlimited Logs
	for i := 0; i < ICLogCap+2; i++ {
		unlimited.AppendICCapped(ICLine{Text: fmt.Sprintf("line %d", i)}, 0)
	}
	if got := len(unlimited.IC()); got != ICLogCap+2 {
		t.Errorf("uncapped len = %d, want %d", got, ICLogCap+2)
	}
}

func TestLogsSetLastICPosSpeech(t *testing.T) {
	var l Logs
	l.SetLastICPosSpeech("def", true)
	if len(l.IC()) != 0 {
		t.Fatal("stamping an empty log did nothing")
	}
	l.AppendIC(ICLine{Text: "Phoenix: hold it", Speaker: "Phoenix"})
	l.SetLastICPosSpeech("def", true)
	got := l.IC()[0]
	if got.Pos != "def" || !got.Speech {
		t.Errorf("stamped line = %+v, want pos def and speech true", got)
	}
	l.AppendIC(ICLine{Text: "Evidence added"})
	l.SetLastICPosSpeech("pro", false)
	if l.IC()[0].Pos != "def" || !l.IC()[0].Speech {
		t.Error("stamping must only touch the newest line")
	}
	if got := l.IC()[1]; got.Pos != "pro" || got.Speech {
		t.Errorf("second stamped line = %+v, want pos pro and speech false", got)
	}
}

func TestLogsICReadMarkAccessor(t *testing.T) {
	var l Logs
	l.AppendIC(ICLine{Text: "one"})
	if got := l.ICReadMark(); got != 0 {
		t.Errorf("fresh mark = %d, want 0", got)
	}
	l.MarkICRead()
	if got := l.ICReadMark(); got != 1 {
		t.Errorf("mark = %d, want 1", got)
	}
}

func TestLogsPMThreads(t *testing.T) {
	var l Logs
	l.AppendPM("maya", PMLine{Text: "hi"})
	l.AppendPM("phoenix", PMLine{Text: "hello"})
	got := l.PMThreads()
	sort.Strings(got)
	want := []string{"maya", "phoenix"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PMThreads = %v, want %v", got, want)
	}
}

func TestLogsSwitchAreaFrom(t *testing.T) {
	var l Logs
	l.AppendIC(ICLine{Text: "lobby line"})
	l.SwitchAreaFrom("Lobby", "Court")
	if got := l.IC(); len(got) != 0 {
		t.Fatalf("fresh area has %d lines, want 0", len(got))
	}
	l.AppendIC(ICLine{Text: "court line"})
	l.SwitchAreaFrom("Court", "Lobby")
	got := l.IC()
	if len(got) != 1 || got[0].Text != "lobby line" {
		t.Errorf("restored lobby log = %+v, want lobby line", got)
	}
}

func TestLogsSnapshotRestore(t *testing.T) {
	var a Logs
	a.AppendIC(ICLine{Text: "ic line"})
	a.MarkICRead()
	a.AppendIC(ICLine{Text: "new line"})
	a.AppendOOC(OOCLine{Text: "ooc line", Speaker: "mod", FromServer: true})
	a.AppendPM("maya", PMLine{Text: "pm line"})
	a.AddUnread()
	a.SwitchArea("Court")
	a.AppendIC(ICLine{Text: "court line"})
	snap := a.Snapshot()

	var b Logs
	b.AppendPM("maya", PMLine{Text: "kept thread"})
	b.AddUnread()
	b.Restore(snap)
	if got := b.IC(); len(got) != 1 || got[0].Text != "court line" {
		t.Errorf("restored IC = %+v, want court line", got)
	}
	if b.ICSeq() != a.ICSeq() {
		t.Errorf("restored seq = %d, want %d", b.ICSeq(), a.ICSeq())
	}
	if got, want := b.NewIC(), a.NewIC(); got != want {
		t.Errorf("restored unread IC = %d, want %d", got, want)
	}
	if got := b.OOC(); len(got) != 1 || got[0].Text != "ooc line" || !got[0].FromServer {
		t.Errorf("restored OOC = %+v, want the snapshot line", got)
	}
	if got := b.PM("maya"); len(got) != 1 || got[0].Text != "kept thread" {
		t.Errorf("restore touched PM threads: %+v", got)
	}
	if b.Unread() != 1 {
		t.Errorf("restore touched unread = %d, want 1", b.Unread())
	}
	b.SwitchAreaFrom("Court", "")
	if got := b.IC(); len(got) != 2 || got[0].Text != "ic line" {
		t.Errorf("restored default area log = %+v, want the two saved lines", got)
	}
}

func TestLogsAreaEviction(t *testing.T) {
	const extra = 5
	areaName := func(i int) string { return fmt.Sprintf("area%03d", i) }
	var l Logs
	total := AreaLogCap + extra
	for i := 0; i < total; i++ {
		name := areaName(i)
		l.SwitchArea(name)
		l.AppendIC(ICLine{Text: name, Speaker: name})
	}
	// The oldest visit fell out of the cache, so re-entering it starts empty.
	l.SwitchArea(areaName(0))
	if got := len(l.IC()); got != 0 {
		t.Errorf("evicted area has %d IC lines, want 0", got)
	}
	// The area that was loaded when the loop ended kept its line.
	recent := areaName(total - 1)
	l.SwitchArea(recent)
	got := l.IC()
	if len(got) != 1 || got[0].Text != recent || got[0].Speaker != recent {
		t.Errorf("recent area log = %+v, want one %q line", got, recent)
	}
}

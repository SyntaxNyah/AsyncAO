package tab

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAlertsZeroValue(t *testing.T) {
	var a Alerts
	if !a.Empty() {
		t.Fatalf("zero value is not empty")
	}
	if got, ok := a.Callword(); ok || got != (CallwordAlert{}) {
		t.Errorf("zero value callword = %+v, %v, want none", got, ok)
	}
	if got, ok := a.Modcall(); ok || got.Notice != "" || got.SaveClip || len(got.Clip) != 0 {
		t.Errorf("zero value modcall = %+v, %v, want none", got, ok)
	}
}

func TestAlertsCallword(t *testing.T) {
	const word = "objection"
	t.Run("callword entry", func(t *testing.T) {
		var a Alerts
		want := CallwordAlert{Word: word}
		if !a.RecordCallword(want) {
			t.Fatalf("first callword alert was refused")
		}
		if got, ok := a.Callword(); !ok || got != want {
			t.Fatalf("callword = %+v, %v, want %+v, true", got, ok, want)
		}
	})
	t.Run("own name mention", func(t *testing.T) {
		const name = "Phoenix"
		var a Alerts
		want := CallwordAlert{Word: name, Mention: true}
		if !a.RecordCallword(want) {
			t.Fatalf("first callword alert was refused")
		}
		if got, ok := a.Callword(); !ok || got != want {
			t.Fatalf("callword = %+v, %v, want %+v, true", got, ok, want)
		}
	})
}

func TestAlertsModcall(t *testing.T) {
	clip := []string{"Phoenix: Hold it!", "Maya: Huh?"}
	t.Run("clip saved", func(t *testing.T) {
		var a Alerts
		want := ModcallAlert{Notice: "spam in the lobby", SaveClip: true, Clip: clip}
		if !a.RecordModcall(want) {
			t.Fatalf("first mod call was refused")
		}
		if a.Empty() {
			t.Errorf("after recording a mod call the packet reports empty")
		}
		got, ok := a.Modcall()
		if !ok || got.Notice != want.Notice || got.SaveClip != want.SaveClip {
			t.Fatalf("modcall = %+v, %v, want notice %q save %v", got, ok, want.Notice, want.SaveClip)
		}
		if len(got.Clip) != len(clip) {
			t.Fatalf("clip has %d lines, want %d", len(got.Clip), len(clip))
		}
		for i := range clip {
			if got.Clip[i] != clip[i] {
				t.Errorf("clip[%d] = %q, want %q", i, got.Clip[i], clip[i])
			}
		}
	})
	t.Run("clip not saved", func(t *testing.T) {
		var a Alerts
		if !a.RecordModcall(ModcallAlert{Notice: "spam", SaveClip: false, Clip: clip}) {
			t.Fatalf("first mod call was refused")
		}
		got, ok := a.Modcall()
		if !ok || got.SaveClip {
			t.Fatalf("modcall save flag = %v, want false", got.SaveClip)
		}
	})
}

func TestAlertsNoDuplicateOverwrite(t *testing.T) {
	const (
		first  = "first"
		second = "second"
	)
	var a Alerts
	if !a.RecordCallword(CallwordAlert{Word: first}) {
		t.Fatalf("first callword alert was refused")
	}
	if a.RecordCallword(CallwordAlert{Word: second, Mention: true}) {
		t.Errorf("a second callword alert in one packet was accepted")
	}
	if got, _ := a.Callword(); got.Word != first || got.Mention {
		t.Errorf("callword = %+v, want the first packet's %q kept", got, first)
	}

	if !a.RecordModcall(ModcallAlert{Notice: first, SaveClip: true, Clip: []string{first}}) {
		t.Fatalf("first mod call was refused")
	}
	if a.RecordModcall(ModcallAlert{Notice: second, SaveClip: false, Clip: []string{second}}) {
		t.Errorf("a second mod call in one packet was accepted")
	}
	got, _ := a.Modcall()
	if got.Notice != first || !got.SaveClip || len(got.Clip) != 1 || got.Clip[0] != first {
		t.Errorf("modcall = %+v, want the first packet's notice, save flag and clip kept", got)
	}
}

func TestAlertsClearAndReuse(t *testing.T) {
	const (
		first  = "first packet"
		second = "second packet"
	)
	var a Alerts
	a.RecordCallword(CallwordAlert{Word: first})
	a.RecordModcall(ModcallAlert{Notice: first, SaveClip: true, Clip: []string{first, first}})
	a.Clear()
	if !a.Empty() {
		t.Fatalf("after Clear the packet is not empty")
	}
	if _, ok := a.Callword(); ok {
		t.Errorf("callword survived Clear")
	}
	if got, ok := a.Modcall(); ok || got.Notice != "" || got.SaveClip || len(got.Clip) != 0 {
		t.Errorf("modcall survived Clear: %+v, %v", got, ok)
	}
	// The cleared value records a whole new packet, with no line left over from the previous clip.
	if !a.RecordCallword(CallwordAlert{Word: second, Mention: true}) {
		t.Fatalf("callword alert after Clear was refused")
	}
	if !a.RecordModcall(ModcallAlert{Notice: second, SaveClip: false, Clip: []string{second}}) {
		t.Fatalf("mod call after Clear was refused")
	}
	if got, _ := a.Callword(); got.Word != second || !got.Mention {
		t.Errorf("callword after reuse = %+v, want %q mention", got, second)
	}
	got, _ := a.Modcall()
	if got.Notice != second || got.SaveClip || len(got.Clip) != 1 || got.Clip[0] != second {
		t.Errorf("modcall after reuse = %+v, want one %q clip line", got, second)
	}
	// The clip lives in the reused Alerts value, not in the slice the caller handed in.
	clip := []string{"kept"}
	a.Clear()
	a.RecordModcall(ModcallAlert{Notice: second, SaveClip: true, Clip: clip})
	clip[0] = "changed"
	if got, _ := a.Modcall(); len(got.Clip) != 1 || got.Clip[0] != "kept" {
		t.Errorf("clip = %v, want the recorded %q unaffected by the caller's slice", got.Clip, "kept")
	}
}

func TestAlertsTextBounded(t *testing.T) {
	const extra = 7
	long := strings.Repeat("a", AlertTextCap+extra)
	t.Run("callword", func(t *testing.T) {
		var a Alerts
		a.RecordCallword(CallwordAlert{Word: long})
		got, _ := a.Callword()
		if n := utf8.RuneCountInString(got.Word); n != AlertTextCap {
			t.Errorf("matched word runes = %d, want %d", n, AlertTextCap)
		}
	})
	t.Run("modcall notice", func(t *testing.T) {
		var a Alerts
		a.RecordModcall(ModcallAlert{Notice: long, SaveClip: true})
		got, _ := a.Modcall()
		if n := utf8.RuneCountInString(got.Notice); n != AlertTextCap {
			t.Errorf("notice runes = %d, want %d", n, AlertTextCap)
		}
	})
	t.Run("multibyte text is cut on a rune boundary", func(t *testing.T) {
		var a Alerts
		a.RecordCallword(CallwordAlert{Word: strings.Repeat("é", AlertTextCap+extra)})
		got, _ := a.Callword()
		if !utf8.ValidString(got.Word) {
			t.Fatalf("matched word %q is not valid UTF-8", got.Word)
		}
		if n := utf8.RuneCountInString(got.Word); n != AlertTextCap {
			t.Errorf("matched word runes = %d, want %d", n, AlertTextCap)
		}
	})
}

func TestAlertsClipBounded(t *testing.T) {
	const extra = 5
	lineOf := func(i int) string { return fmt.Sprintf("line %d", i) }
	t.Run("keeps the newest lines", func(t *testing.T) {
		total := ModcallClipLineCap + extra
		clip := make([]string, 0, total)
		for i := 0; i < total; i++ {
			clip = append(clip, lineOf(i))
		}
		var a Alerts
		a.RecordModcall(ModcallAlert{Notice: "notice", SaveClip: true, Clip: clip})
		got, _ := a.Modcall()
		if len(got.Clip) != ModcallClipLineCap {
			t.Fatalf("clip has %d lines, want cap %d", len(got.Clip), ModcallClipLineCap)
		}
		if want := lineOf(extra); got.Clip[0] != want {
			t.Errorf("oldest kept = %q, want %q (the oldest lines dropped)", got.Clip[0], want)
		}
		if want := lineOf(total - 1); got.Clip[len(got.Clip)-1] != want {
			t.Errorf("newest = %q, want %q", got.Clip[len(got.Clip)-1], want)
		}
	})
	t.Run("one long line is cut", func(t *testing.T) {
		long := strings.Repeat("b", ModcallClipLineTextCap+extra)
		var a Alerts
		a.RecordModcall(ModcallAlert{Notice: "notice", SaveClip: true, Clip: []string{"short", long}})
		got, _ := a.Modcall()
		const lines = 2
		if len(got.Clip) != lines {
			t.Fatalf("clip has %d lines, want %d", len(got.Clip), lines)
		}
		if got.Clip[0] != "short" {
			t.Errorf("clip[0] = %q, want %q", got.Clip[0], "short")
		}
		if n := utf8.RuneCountInString(got.Clip[1]); n != ModcallClipLineTextCap {
			t.Errorf("long line runes = %d, want %d", n, ModcallClipLineTextCap)
		}
	})
	t.Run("empty clip stays empty", func(t *testing.T) {
		var a Alerts
		a.RecordModcall(ModcallAlert{Notice: "notice", SaveClip: true})
		got, ok := a.Modcall()
		if !ok || len(got.Clip) != 0 {
			t.Errorf("modcall = %+v, %v, want no clip lines", got, ok)
		}
	})
}

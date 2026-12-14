package courtroom

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	// crawl40 is AO2's text_crawl default, and config.DefaultTextCrawlMs.
	crawl40 = 40 * time.Millisecond
	// frame60 is a 60 Hz frame, which is no multiple of the crawl.
	frame60 = 16667 * time.Microsecond
)

// revealTimes are when tw reveals each character still to come, to the precision of step.
func revealTimes(tw Typewriter, step time.Duration) (at []time.Duration) {
	for now := time.Duration(0); !tw.Done(); now += step {
		dt := step
		if now == 0 {
			dt = 0 // what is due at once
		}
		for range tw.Update(dt) {
			at = append(at, now)
		}
	}
	return at
}

// blippedRunes are the indexes of the characters the blips fall on.
func blippedRunes(t *testing.T, tw Typewriter) (runes []int) {
	t.Helper()
	const step = time.Millisecond
	reveals := revealTimes(tw, step)
	for _, at := range tw.AppendBlips(nil) {
		i := slices.Index(reveals, at)
		if i < 0 {
			t.Fatalf("a blip at %v, when no character appears (%v)", at, reveals)
		}
		for i+1 < len(reveals) && reveals[i+1] == at {
			i++ // of characters that appear together the last one counts: those without a delay are silent
		}
		runes = append(runes, i)
	}
	return runes
}

// The blips are handed over ahead and the text follows in steps; each blip has to fall on its character.
func TestBlipsFallOnTheirCharactersLikeAO2(t *testing.T) {
	for _, test := range []struct {
		text   string
		spaces bool // blank_blip
		want   []int
		why    string
	}{
		{"abc", false, []int{0, 2}, "blip_ticker starts at 0, so the first character blips"},
		{"ab cd ef gh", false, []int{0, 3, 6, 9}, "a due space is silent and waits for a letter (courtroom.cpp:4540-4548)"},
		{"ab cd ef gh", true, []int{0, 2, 4, 6, 8, 10}, "with blank_blip the spaces sound too"},
		{"a b c d", false, []int{0, 2, 4, 6}, "a space that is not due still counts (:4549-4555)"},
		{"a\\nbcd", false, []int{0, 3}, "a line break is a formatting_char: it neither sounds nor counts (:4479)"},
		{"a\\nbcd", true, []int{0, 3}, "blank_blip does not reach a formatting_char (:4544)"},
	} {
		tw := NewTypewriter()
		tw.Interval = crawl40
		tw.BlipOnSpaces = test.spaces
		tw.Start(test.text)
		if got := blippedRunes(t, tw); !slices.Equal(got, test.want) {
			t.Errorf("%q, blank_blip %v: blips on %v, want %v: %s", test.text, test.spaces, got, test.want, test.why)
		}
	}
}

// Asked in the middle of a message, the blips go on as they were planned.
func TestTheRestOfTheBlipsIsTheSameFromAnywhere(t *testing.T) {
	tw := NewTypewriter()
	tw.Interval = crawl40
	tw.Start("the {{quick}} brown \\p300fox jumps}}} over{{{ the lazy dog")
	all := tw.AppendBlips(nil)
	for now := frame60; !tw.Done(); now += frame60 {
		tw.Update(frame60)
		var want []time.Duration
		for _, at := range all {
			if at > now {
				want = append(want, at-now)
			}
		}
		if got := tw.AppendBlips(nil); !slices.Equal(got, want) {
			t.Fatalf("after %v: %v, want %v", now, got, want)
		}
	}
}

// The text follows time, not how often it is asked: exports step at 8 to 24 a second, the client at any rate.
func TestTheCrawlIsTheSameForAnyStep(t *testing.T) {
	const window = 4 * time.Second
	want := int(window / crawl40)
	for _, step := range []time.Duration{frame60, time.Second / 8, time.Second / 12, crawl40, 5 * time.Millisecond, window} {
		tw := NewTypewriter()
		tw.Interval = crawl40
		tw.Start(strings.Repeat("a", 2*want))
		revealed := 0
		for range int(window / step) {
			revealed += tw.Update(step)
		}
		slack := int(step/crawl40) + 1
		if step == window {
			slack = 1
		}
		if revealed < want-slack || revealed > want+1 {
			t.Errorf("step %v: %d characters in %v, want %d", step, revealed, window, want)
		}
	}
}

func TestTheSpeedPreferenceDrivesTextAndBlips(t *testing.T) {
	for _, crawl := range []time.Duration{5 * time.Millisecond, crawl40, 100 * time.Millisecond} {
		const letters = 20
		tw := NewTypewriter()
		tw.Interval = crawl
		tw.Start(strings.Repeat("a", letters))
		blips := tw.AppendBlips(nil)
		if len(blips) != letters/DefaultBlipRate {
			t.Fatalf("crawl %v: %d blips, want %d", crawl, len(blips), letters/DefaultBlipRate)
		}
		for i := 1; i < len(blips); i++ {
			if gap := blips[i] - blips[i-1]; gap != DefaultBlipRate*crawl {
				t.Errorf("crawl %v: blips %v apart, want %v", crawl, gap, DefaultBlipRate*crawl)
			}
		}
	}
}

// The delays of chat_tick (courtroom.cpp:4491-4606), worked out by hand at a crawl of 40 ms.
func TestLettersAppearWhenTheyDoInAO2(t *testing.T) {
	ms := func(at ...time.Duration) []time.Duration {
		for i := range at {
			at[i] *= time.Millisecond
		}
		return at
	}
	for _, test := range []struct {
		text string
		want []time.Duration
		why  string
	}{
		{"abc", ms(0, 40, 80), "the first letter at once (start(0), :4260)"},
		{"a.b", ms(0, 40, 160), "three delays after punctuation"},
		{"a?!b", ms(0, 40, 160, 280), "after each one"},
		{"a{.b", ms(0, 40, 175), "50 times 3 is more than 40 times 2.25 times 1.5, which is 135"},
		{"}a.b", ms(0, 26, 104), "0.65 at the first faster speed, which still pauses"},
		{"}}a.b", ms(0, 10, 20), "no pause at the second"},
		{"a\\p300b", ms(0, 340), "\\p waits on top of the letter's delay"},
		{"a\\nb", ms(0, 40, 40), "a line break has no delay of its own"},
	} {
		tw := NewTypewriter()
		tw.Interval = crawl40
		tw.Start(test.text)
		if got := revealTimes(tw, time.Millisecond); !slices.Equal(got, test.want) {
			t.Errorf("%q: %v, want %v: %s", test.text, got, test.want, test.why)
		}
	}
}

func TestTheFirstLetterShowsWithTheFirstBlip(t *testing.T) {
	room, audio := typingRoom(t)
	if room.Scene.VisibleRunes != 1 || audio.blips[0].at[0] != 0 {
		t.Errorf("%d letters shown, first blip after %v; want one at once", room.Scene.VisibleRunes, audio.blips[0].at[0])
	}
}

package ui

// Gates for the zero-width sidechannel's DISPLAY boundary.
//
// AsyncAO transmits sprite styles and text effects as an invisible
// run of zero-width runes appended to an IC/OOC body (courtroom/spritestyle.go).
// The receiver deliberately keeps msg.Message literal so a recording replays the
// same marker, and hands the chatbox a separately-decoded clean lane
// (Courtroom.currentText). Every OTHER surface that turns a wire body into text a
// human reads needed its own copy of that strip and did not have one, so the codec
// runes reached the log — where they counted against the line cap, rode into the
// clipboard and the URL scan, and walked the row's font pick off the primary face
// so an occasional line drew in a stray family.
//
// The rule these gates hold: STRIP wherever a wire body becomes a DISPLAY string,
// KEEP it wherever it stays a wire record (demofile.go, replay.go, makerSave).
//
// The codec alphabet is read by running the real encoder, so a rune it starts
// emitting is checked against the strip and the font predicate at once.

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

// codecRunes is every rune the real encoder emits, gathered by running
// courtroom.EncodeStyleMarker over a spread of field values. The payload packs three
// bits per rune, so the spread varies the low-order colour and percent bytes.
func codecRunes(t *testing.T) []rune {
	t.Helper()
	const byteValues = 256
	const octalDigits = 8
	const glitchModes = 4
	seen := map[rune]bool{}
	for v := range byteValues {
		for _, s := range []scene.SpriteStyle{
			{Tint: true, R: uint8(v), G: uint8(byteValues - 1 - v), B: uint8(v * 3), Opacity: uint8(v), Rotation: uint8(v)},
			{Glow: true, Grayscale: true, Brightness: uint8(v), Scale: uint8(v), Restyle: uint8(v % octalDigits)},
			{Outline: true, OutlineR: uint8(v), OutlineG: uint8(byteValues - 1 - v), Glitch: true, GlitchMode: uint8(v % glitchModes)},
		} {
			for _, r := range courtroom.EncodeStyleMarker(s) {
				seen[r] = true
			}
		}
	}
	runes := slices.Sorted(maps.Keys(seen))
	if len(runes) < codecAlphabetSize {
		t.Fatalf("the spread produced %d distinct runes, want at least the sentinel plus %d data symbols", len(runes), octalDigits)
	}
	return runes
}

// codecAlphabetSize is the sentinel plus the eight octal data symbols.
const codecAlphabetSize = 9

// containsAnyRune returns the first codec rune present in s, or -1.
func containsAnyRune(s string, runes []rune) rune {
	for _, r := range runes {
		if strings.ContainsRune(s, r) {
			return r
		}
	}
	return -1
}

// TestDisplayLanesStripTheZeroWidthSidechannel drives the REAL encoder and the REAL
// display formatters: a style marker built by courtroom.SpriteStyle.EncodeMarker is
// appended to an ordinary body, and every line a human reads must come back with the
// visible text byte-for-byte and not one codec rune.
//
// This is the behavioural half. It cannot reach the App methods (pushOOC, pmAppend,
// routeBackgroundEvent), which is what TestEveryDisplayLaneStripsTheSidechannel is for.
func TestDisplayLanesStripTheZeroWidthSidechannel(t *testing.T) {
	runes := codecRunes(t)

	// A real, Active style — the send-on-change encoder returns "" for an inactive one,
	// so an inactive style would make this whole test pass vacuously.
	style := scene.SpriteStyle{Tint: true, R: 200, G: 40, B: 40, Opacity: 60, Rotation: 12}
	marker := courtroom.EncodeStyleMarker(style)
	if marker == "" {
		t.Fatal("EncodeMarker returned nothing for an active style — the fixture carries no sidechannel")
	}
	if containsAnyRune(marker, runes) < 0 {
		t.Fatal("the encoded marker holds none of the codec runes")
	}

	// Deliberately awkward visible text: an ampersand (the wire's escaped character), a
	// URL (the log's link scan reads the stripped line) and non-ASCII, so "survives
	// byte-for-byte" means something.
	const body = "Objection & proof — see https://example.test/x ⵜ"
	m := &protocol.ChatMessage{
		CharName: "Phoenix",
		Showname: "Nick",
		Message:  body + marker,
	}

	// icLogEntry is the formatter the LIVE IC log actually calls (app.go, the
	// EventMessage branch).
	plainLine, plainSpeaker, _, _ := icLogEntry(m, false, nil)
	if plainSpeaker != "Nick" {
		t.Errorf("icLogEntry speaker = %q, want %q — the speaker field is the real identity", plainSpeaker, "Nick")
	}

	styledBody, _ := icBodyStyled(m)
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"icBodyStyled", styledBody, body},
		{"icLogEntry", plainLine, "Nick: " + body},
		// capLogLine is the chokepoint every STORED icEntry.text passes through
		// (pushIC for the active tab, routeBackgroundEvent for a parked one). Driven
		// with a line that was never formatted, which is what an unremembered future
		// write site looks like.
		{"capLogLine", capLogLine("Nick: "+body+marker, "Nick"), "Nick: " + body},
		{"detailedLogLine", detailedLogLine(time.Date(2026, 9, 8, 12, 0, 0, 0, time.UTC), m), "[2026-09-08 12:00:00] Nick (Phoenix): " + body},
	}
	for _, tc := range cases {
		if r := containsAnyRune(tc.got, runes); r >= 0 {
			t.Errorf("%s: U+%04X survived into a display string: %q", tc.name, r, tc.got)
		}
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}

	// A message with no marker must come back untouched — the strip is a no-op on the
	// overwhelmingly common line, not a reformatter.
	plain := &protocol.ChatMessage{CharName: "Phoenix", Showname: "Nick", Message: body}
	if got, _ := icBodyStyled(plain); got != body {
		t.Errorf("icBodyStyled mangled an unmarked message: %q, want %q", got, body)
	}
}

// TestTheStripTakesTheBodyAndNeverTheName pins the half of the rule that is easy to
// get backwards, and that the first cut of this fix DID get backwards.
//
// StripSpriteStyle is gated on the U+2060 sentinel but then deletes the whole nine-rune
// alphabet, three of which (U+200B/200C/200D) are ordinary text — a ZWJ is what holds an
// emoji cluster together. So it does not distribute over concatenation: run over a
// composed "<name>: <body>", one speaker's BODY marker supplies the gate and the
// deletion then eats codec-alphabet runes out of the NAME. Two things broke at once:
// the name came apart on screen, and the stored speaker stopped being a substring of
// the line it is stored parallel to, so Ctx.logRowSplit's strings.Index missed and the
// bold + tinted name span silently vanished for every line that player sent.
//
// The substring property is the one to assert, because it is what logRowSplit actually
// requires — of both logs, through both of their seams.
func TestTheStripTakesTheBodyAndNeverTheName(t *testing.T) {
	runes := codecRunes(t)
	// A showname holding a ZWJ emoji cluster. U+200D is in the codec alphabet, so a
	// whole-line strip breaks the flag into two glyphs.
	const name = "Nick \U0001F3F3️‍\U0001F308"
	marker := courtroom.EncodeStyleMarker(scene.SpriteStyle{Tint: true, R: 200, G: 40, B: 40})
	if marker == "" {
		t.Fatal("EncodeMarker returned nothing for an active style — nothing would be under test")
	}
	if containsAnyRune(name, runes) < 0 {
		t.Fatal("the fixture name holds no codec-alphabet rune — this test would pass for the wrong reason")
	}

	const body = "hello there"
	for _, tc := range []struct {
		lane string
		got  string
	}{
		{"capLogLine", capLogLine(name+": "+body+marker, name)},
		{"stripDisplayTail", stripDisplayTail(name+": "+body+marker, name)},
	} {
		want := name + ": " + body
		if tc.got != want {
			t.Errorf("%s = %q, want %q — the speaker head must survive byte-for-byte", tc.lane, tc.got, want)
		}
		if !strings.Contains(tc.got, name) {
			t.Errorf("%s ate the speaker out of its own line: logRowSplit's strings.Index would miss and the name tint would go dead", tc.lane)
		}
		if r := containsAnyRune(strings.TrimPrefix(tc.got, name), runes); r >= 0 {
			t.Errorf("%s left U+%04X in the BODY — the marker was not stripped", tc.lane, r)
		}
	}

	// A system line has no name to protect, so the whole line is body.
	if got := capLogLine(body+marker, ""); got != body {
		t.Errorf("capLogLine(system line) = %q, want %q", got, body)
	}
}

// TestStoredLinkComesFromTheStoredText pins pushIC's ordering. extractURLs splits on
// strings.Fields and no codec rune is whitespace, so a trailing marker FUSES onto the
// last token: a message ending in a link used to store a url with invisible runes baked
// into it, and that string is what the tooltip shows and what openBrowser is handed.
func TestStoredLinkComesFromTheStoredText(t *testing.T) {
	runes := codecRunes(t)
	marker := courtroom.EncodeStyleMarker(scene.SpriteStyle{Tint: true, R: 9, G: 9, B: 9})
	const url = "https://example.test/x"

	a := newTestApp(t, bareTestApp, nil)
	a.pushIC(a.activeState(), "Nick: see "+url+marker, 0, "Nick")
	if len(a.logs().IC()) != 1 {
		t.Fatalf("pushIC stored %d entries, want 1", len(a.logs().IC()))
	}
	e := a.logs().IC()[0]
	if e.URL != url {
		t.Errorf("ICLine.URL = %q, want %q — it is scanned off the line BEFORE the strip", e.URL, url)
	}
	if r := containsAnyRune(e.URL, runes); r >= 0 {
		t.Errorf("ICLine.URL carries U+%04X — openBrowser would be handed it", r)
	}
	if !strings.Contains(e.Text, url) {
		t.Errorf("ICLine.Text = %q does not contain the url the entry offers", e.Text)
	}
}

// TestTheZeroWidthCodecNeverMovesTheChatFace spans the two packages: the codec picks its runes because they pass an AO
// server, the kit draws them as nothing, and only this test makes the two sets agree. A codec rune the kit counts as
// visible would drag a style-change message off the chat face onto a stray font.
func TestTheZeroWidthCodecNeverMovesTheChatFace(t *testing.T) {
	c := drawnCtx(t, nil)
	c.Fonts.SetChain([]string{dyslexiaFontName}, [][]byte{openDyslexicOTF}) // a chain face first, the embedded one after
	plain := c.Fonts.ChatFor(uikit.DefaultScalePct, "abc")
	keepsFace := func(text string) bool { return c.Fonts.ChatFor(uikit.DefaultScalePct, text) == plain }
	for _, r := range codecRunes(t) {
		if !keepsFace("abc" + string(r)) {
			t.Errorf("codec rune U+%04X moves the chat face", r)
		}
	}
	for _, s := range []scene.SpriteStyle{
		{Tint: true, R: 200, G: 40, B: 40, Opacity: 60, Rotation: 12},
		{Glow: true, Grayscale: true, Brightness: 40, Scale: 150},
		{Outline: true, OutlineR: 255, Glitch: true},
	} {
		marker := courtroom.EncodeStyleMarker(s)
		if marker == "" {
			t.Fatal("EncodeStyleMarker returned nothing for an active style — nothing would be under test")
		}
		if !keepsFace("abc" + marker) {
			t.Errorf("a marked line walked off the chat face — the funky-fonts bug is back for style %+v", s)
		}
	}
}

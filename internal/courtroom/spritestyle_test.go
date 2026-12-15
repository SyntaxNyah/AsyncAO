package courtroom

import (
	"strings"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

// TestSpriteStyleRoundTrip pins encode→decode: a styled message carries its style
// invisibly in the text, and decoding recovers the exact style plus the original
// visible text.
func TestSpriteStyleRoundTrip(t *testing.T) {
	cases := []scene.SpriteStyle{
		{Tint: true, R: 255, G: 60, B: 60},              // red Phoenix
		{Tint: true, R: 80, G: 255, B: 120, Glow: true}, // glowing green
		{Opacity: 40}, // ghostly
		{Tint: true, R: 10, G: 20, B: 30, Opacity: 70, Glow: true, Wobble: true, Spin: true},
		{Wobble: true},
		{Spin: true},
		{Scale: 130},                      // bigger sprite
		{Rotation: 64},                    // tilt
		{FlipH: true},                     // mirror
		{Brightness: 160, HueCycle: true}, // brighter + rainbow
		{Tint: true, R: 1, G: 2, B: 3, Opacity: 50, Glow: true, Wobble: true, Spin: true,
			HueCycle: true, FlipH: true, Brightness: 80, Scale: 120, Rotation: 200}, // the works
	}
	for _, want := range cases {
		marker := EncodeStyleMarker(want)
		if marker == "" {
			t.Fatalf("active style %+v encoded to empty marker", want)
		}
		msg := "Objection!" + marker
		got, clean := DecodeSpriteStyle(msg)
		if got != want {
			t.Errorf("round-trip: got %+v, want %+v", got, want)
		}
		if clean != "Objection!" {
			t.Errorf("clean text = %q, want %q", clean, "Objection!")
		}
	}
}

// TestInactiveStyleEncodesEmpty: a do-nothing style adds nothing to the message
// (so unstyled messages stay byte-identical, and the fast no-marker path holds).
func TestInactiveStyleEncodesEmpty(t *testing.T) {
	for _, s := range []scene.SpriteStyle{{}, {Opacity: 100}} {
		if m := EncodeStyleMarker(s); m != "" {
			t.Errorf("inactive style %+v encoded to %q, want empty", s, m)
		}
	}
}

// TestMarkerIsInvisible is the cross-client guarantee: every rune the encoder
// emits is zero-width, so AO2/webAO render NOTHING — the message text is
// unaffected, not just degraded like the \cN colour markup.
func TestMarkerIsInvisible(t *testing.T) {
	marker := EncodeStyleMarker(scene.SpriteStyle{Tint: true, R: 1, G: 2, B: 3, Opacity: 50, Glow: true, Wobble: true, Spin: true})
	if marker == "" {
		t.Fatal("expected a non-empty marker")
	}
	for _, r := range marker {
		if r != zwStart && octalIndex(r) < 0 {
			t.Errorf("marker contains a non-codec rune U+%04X — standard clients might show it", r)
		}
	}
	// Density guard: the 9-byte payload packs 3 bits/rune → 24 data runes + the
	// sentinel = 25. (A regression to 1 bit/rune is the ~73-rune blip-spam tail that
	// webAO listeners complained about.)
	if n := len([]rune(marker)); n != 25 {
		t.Errorf("marker is %d runes, want 25 (sentinel + 24 at 3 bits/rune)", n)
	}
}

// TestStyleSurvivesWireEscaping is the AsyncAO-side proof: the marker rides
// through the protocol field escape/unescape round-trip (the same path a real MS
// message takes) intact. (Server-side survival is confirmed in live playtest —
// the failure mode is benign: a mangled marker just yields no style.)
func TestStyleSurvivesWireEscaping(t *testing.T) {
	want := scene.SpriteStyle{Tint: true, R: 200, G: 30, B: 240, Opacity: 60, Glow: true}
	// A message that ALSO contains wire-special characters, to be thorough.
	msg := "Take that! 100% #real$ & true" + EncodeStyleMarker(want)
	wire := protocol.EncodeField(msg)
	back := protocol.DecodeField(wire)
	got, clean := DecodeSpriteStyle(back)
	if got != want {
		t.Errorf("after wire round-trip: style = %+v, want %+v", got, want)
	}
	if clean != "Take that! 100% #real$ & true" {
		t.Errorf("after wire round-trip: clean = %q", clean)
	}
}

// TestNoMarkerUntouched: a plain message decodes to the zero style and the
// original text, unchanged.
func TestNoMarkerUntouched(t *testing.T) {
	const plain = "just a normal message, nothing hidden"
	got, clean := DecodeSpriteStyle(plain)
	if got.Active() {
		t.Errorf("plain message produced an active style %+v", got)
	}
	if clean != plain {
		t.Errorf("plain message text changed: %q", clean)
	}
	if StripSpriteStyle(plain) != plain {
		t.Errorf("StripSpriteStyle altered a plain message")
	}
}

// TestStripRemovesAllZeroWidth: the cleaned text has none of the codec runes left
// (so the typewriter, clipboard copy, and callword matcher never see them).
func TestStripRemovesAllZeroWidth(t *testing.T) {
	msg := "a" + EncodeStyleMarker(scene.SpriteStyle{Glow: true}) + "b"
	clean := StripSpriteStyle(msg)
	for _, r := range clean {
		if r == zwStart || octalIndex(r) >= 0 {
			t.Fatalf("clean text still has a codec rune U+%04X", r)
		}
	}
	if clean != "ab" {
		t.Errorf("clean = %q, want %q", clean, "ab")
	}
}

// TestStripsOlderClientMarker pins the mixed-build playtest case: a NEW client must
// fully clean an OLDER client's 1-bit marker (U+2060 framing a run of U+200B/U+200C)
// so no invisible runes leak into the log — 200B/200C are in the new symbol set, so
// strip drops them. (Decode yields no style: the old run mis-parses under the 3-bit
// reader, the intended benign degrade until everyone updates to render styles again.)
func TestStripsOlderClientMarker(t *testing.T) {
	var b strings.Builder
	b.WriteString("hi")
	b.WriteRune(0x2060)       // old sentinel (same rune as the new zwStart)
	for i := 0; i < 72; i++ { // 72 one-bit runes = the old 9-byte encoding
		if i%2 == 0 {
			b.WriteRune(0x200B)
		} else {
			b.WriteRune(0x200C)
		}
	}
	if clean := StripSpriteStyle(b.String()); clean != "hi" {
		t.Errorf("old 1-bit marker not fully stripped: %q (%d runes left)", clean, len([]rune(clean))-2)
	}
}

// TestSpriteStyleVariantFlags pins the per-pixel effect flags (#103 slice 2): they
// round-trip through the wire, and Variant() reports the transform the renderer needs
// (invert wins if both are set; none when neither).
func TestSpriteStyleVariantFlags(t *testing.T) {
	for _, s := range []scene.SpriteStyle{
		{Invert: true},
		{Grayscale: true},
		{Sepia: true},               // #34: flags2 bit round-trips
		{Posterize: true},           // #34
		{Motion: scene.MotionOrbit}, // #34: motion enum in flags2's top 3 bits
		{Motion: scene.MotionDrift}, // #34: the highest motion value used
		{Path: [scene.MaxPathPoints]uint8{0x88, 0xF8, 0x8F, 0x08}, PathLen: 4},  // #34: a custom 4-point path round-trips
		{Sepia: true, Path: [scene.MaxPathPoints]uint8{0x80, 0x8F}, PathLen: 2}, // path forces flags2 present beside an effect
		{Invert: true, Grayscale: true, Tint: true, R: 9, Glow: true},
		{Sepia: true, Posterize: true, Motion: scene.MotionSway, Outline: true, Tint: true, R: 9}, // ride flags2 together
	} {
		if got, _ := DecodeSpriteStyle("hi" + EncodeStyleMarker(s)); got != s {
			t.Errorf("round-trip: got %+v, want %+v", got, s)
		}
	}
	if (scene.SpriteStyle{Sepia: true}).Variant() != scene.VariantSepia {
		t.Error("sepia → VariantSepia")
	}
	if (scene.SpriteStyle{Posterize: true}).Variant() != scene.VariantPosterize {
		t.Error("posterize → VariantPosterize")
	}
	if (scene.SpriteStyle{Invert: true, Sepia: true}).Variant() != scene.VariantInvert {
		t.Error("invert wins over sepia")
	}
	if (scene.SpriteStyle{Invert: true}).Variant() != scene.VariantInvert {
		t.Error("invert → VariantInvert")
	}
	if (scene.SpriteStyle{Grayscale: true}).Variant() != scene.VariantGrayscale {
		t.Error("grayscale → VariantGrayscale")
	}
	if (scene.SpriteStyle{Invert: true, Grayscale: true}).Variant() != scene.VariantInvert {
		t.Error("both set → invert wins")
	}
	if (scene.SpriteStyle{Tint: true}).Variant() != scene.VariantNone {
		t.Error("no per-pixel effect → VariantNone")
	}
}

// TestRestyleWire pins the "10 more restyles" wire (#M5+): a restyle round-trips through the
// marker (alone, beside another effect, and beside a custom path), it OVERRIDES the classic
// per-pixel bools in Variant(), and an out-of-range restyle byte is dropped by the decoder — the
// graceful path for an OLDER client's smaller enum (or a NEWER client's look).
func TestRestyleWire(t *testing.T) {
	for _, s := range []scene.SpriteStyle{
		{Restyle: uint8(scene.VariantNeon)},
		{Restyle: uint8(scene.VariantSolarize), Tint: true, R: 9},
		{Restyle: uint8(scene.VariantInfrared), Path: [scene.MaxPathPoints]uint8{0x88, 0xF8, 0x8F, 0x08}, PathLen: 4},
		{Restyle: uint8(scene.VariantRedscale), Sepia: true, Motion: scene.MotionOrbit},
		{Restyle: uint8(scene.VariantPixelArt)}, // #77 the new pixel-art restyle round-trips
	} {
		if got, _ := DecodeSpriteStyle("hi" + EncodeStyleMarker(s)); got != s {
			t.Errorf("restyle round-trip: got %+v, want %+v", got, s)
		}
	}

	// Variant() priority: the restyle picker wins over Invert/Grayscale/Sepia/Posterize.
	if v := (scene.SpriteStyle{Invert: true, Restyle: uint8(scene.VariantNeon)}).Variant(); v != scene.VariantNeon {
		t.Errorf("restyle should override the classic bools in Variant(), got %v", v)
	}
	if v := (scene.SpriteStyle{Invert: true}).Variant(); v != scene.VariantInvert {
		t.Errorf("no restyle → the classic bool still wins, got %v", v)
	}

	// Degradation: an out-of-range restyle byte drops to none but keeps the rest of the style.
	b := stylePayloadBytes((scene.SpriteStyle{Tint: true, R: 7}))
	b = append(b, 0, 0, uint8(scene.VariantCount)+3) // flags2=0, pathLen=0, an unknown restyle id
	if d := styleFromBytes(b); d.Restyle != 0 || !d.Tint {
		t.Errorf("over-range restyle: got Restyle=%d Tint=%v, want 0 / true", d.Restyle, d.Tint)
	}
}

// TestOutlineColourWire pins the coloured #8 outline (#M5+): a colour round-trips (alone, and
// alongside a restyle or a path), while 0,0,0 stays the default white and sends NO colour bytes
// (an outline-only frame keeps its original size, so older clients are unaffected).
func TestOutlineColourWire(t *testing.T) {
	for _, s := range []scene.SpriteStyle{
		{Outline: true, OutlineR: 255, OutlineG: 80, OutlineB: 40},
		{Outline: true, OutlineR: 10, OutlineG: 200, OutlineB: 255, Restyle: uint8(scene.VariantNeon)},
		{Outline: true, OutlineB: 255, Path: [scene.MaxPathPoints]uint8{0x11, 0x22}, PathLen: 2},
	} {
		if got, _ := DecodeSpriteStyle("x" + EncodeStyleMarker(s)); got != s {
			t.Errorf("outline-colour round-trip: got %+v, want %+v", got, s)
		}
	}
	white := scene.SpriteStyle{Outline: true} // 0,0,0 → default white: no colour bytes, unchanged frame size
	if got, _ := DecodeSpriteStyle("x" + EncodeStyleMarker(white)); got != white {
		t.Errorf("default-white outline changed on the wire: got %+v", got)
	}
	if b := stylePayloadBytes(white); len(b) != spriteStyleBytesV2 {
		t.Errorf("default outline payload = %d bytes, want %d (no colour bytes appended)", len(b), spriteStyleBytesV2)
	}
}

// TestSpriteStyleLongPath pins the raised custom-path cap (#34): a FULL
// maxPathPoints-point path round-trips through the marker, and the decoder drops a
// path whose claimed length exceeds maxPathPoints — which is exactly how an OLDER
// AsyncAO client (a smaller cap) gracefully ignores a longer path from a newer one
// (the wire is length-prefixed, so the rest of the style still decodes).
func TestSpriteStyleLongPath(t *testing.T) {
	var full scene.SpriteStyle
	full.PathLen = scene.MaxPathPoints
	for i := 0; i < scene.MaxPathPoints; i++ {
		full.Path[i] = uint8(i)<<4 | uint8((i*3)&0x0F) // a distinct packed X/Y per point
	}
	if got, _ := DecodeSpriteStyle("hi" + EncodeStyleMarker(full)); got != full {
		t.Fatalf("full %d-point path: got %+v, want %+v", scene.MaxPathPoints, got, full)
	}

	// Over-cap degradation: a frame claiming pl = maxPathPoints+1 drops to no path
	// but keeps the rest of the style — the graceful old-client behaviour.
	over := scene.SpriteStyle{Tint: true, R: 7}
	b := stylePayloadBytes(over)                          // v1 tint payload (no flags2 yet)
	b = append(b, 0)                                      // flags2 = 0 (present so the path region is deterministic)
	b = append(b, scene.MaxPathPoints+1)                  // claimed length, one past the cap
	b = append(b, make([]byte, scene.MaxPathPoints+1)...) // its (ignored) bytes
	if d := styleFromBytes(b); d.PathLen != 0 || !d.Tint {
		t.Fatalf("over-cap path: got PathLen=%d Tint=%v, want 0 / true (dropped path, style kept)", d.PathLen, d.Tint)
	}
}

// TestEncodeChangeMarker pins send-on-change: the marker rides only style CHANGES.
// No change → nothing; a new/changed active style → its marker; turning a style off →
// a CLEAR marker (decodes to the default, non-active); inactive→inactive → nothing.
func TestEncodeChangeMarker(t *testing.T) {
	active := scene.SpriteStyle{Tint: true, R: 9, G: 9, B: 9}
	active2 := scene.SpriteStyle{Tint: true, R: 200, Glow: true}

	if m := EncodeStyleChangeMarker(active, active); m != "" {
		t.Errorf("unchanged style emitted a %d-rune marker, want none", len([]rune(m)))
	}
	if m := EncodeStyleChangeMarker((scene.SpriteStyle{}), scene.SpriteStyle{}); m != "" {
		t.Error("inactive→inactive (never styled) must emit nothing")
	}

	// First active (from nothing) → a marker that decodes back to it.
	m := EncodeStyleChangeMarker(active, scene.SpriteStyle{})
	if got, _ := DecodeSpriteStyle("hi" + m); got != active {
		t.Errorf("new style marker decoded to %+v, want %+v", got, active)
	}
	// Active → a different active → the new style's marker.
	m = EncodeStyleChangeMarker(active2, active)
	if got, _ := DecodeSpriteStyle("x" + m); got != active2 {
		t.Errorf("changed style marker decoded to %+v, want %+v", got, active2)
	}
	// Active → inactive → a CLEAR (a present marker that decodes to a non-active style).
	m = EncodeStyleChangeMarker((scene.SpriteStyle{}), active)
	if m == "" {
		t.Fatal("turning a style off must emit a clear marker")
	}
	if got, _ := DecodeSpriteStyle("y" + m); got.Active() {
		t.Errorf("clear marker decoded to an active style %+v", got)
	}
}

// TestSpriteStyleRememberedAcrossMessages pins send-on-change RECEPTION: a styled
// message sets the speaker's style; a later NO-marker message from the same char keeps
// it; a clear drops it; and different chars are independent.
func TestSpriteStyleRememberedAcrossMessages(t *testing.T) {
	room, _, _, _ := newCourtroomRig(t)
	style := scene.SpriteStyle{Tint: true, R: 200, G: 40, B: 40, Glow: true}
	feed := func(charID int, text string) scene.SpriteStyle {
		msg := &protocol.ChatMessage{
			CharID: charID, CharName: "Phoenix", Emote: "normal",
			Side: "wit", Message: text, EmoteMod: protocol.EmoteModIdle,
		}
		room.HandleEvent(Event{Kind: EventMessage, Message: msg})
		got := room.Scene.Speaker.Style
		room.SkipToIdle() // drain so the next message begins fresh
		return got
	}

	if got := feed(5, "hi"+EncodeStyleMarker(style)); got != style {
		t.Fatalf("styled message: speaker style = %+v, want %+v", got, style)
	}
	if got := feed(5, "still me, no marker"); got != style {
		t.Errorf("no-marker follow-up from same char: style = %+v, want remembered %+v", got, style)
	}
	if got := feed(6, "different speaker"); got.Active() {
		t.Errorf("a never-styled char inherited a style %+v", got)
	}
	// Char 5 turns its style OFF (a clear) → no style now, and it stays off.
	if got := feed(5, "off"+EncodeStyleChangeMarker((scene.SpriteStyle{}), style)); got.Active() {
		t.Errorf("after clear: style = %+v, want none", got)
	}
	if got := feed(5, "still cleared, no marker"); got.Active() {
		t.Errorf("no-marker after clear: style = %+v, want none", got)
	}
}

// TestPairStyleRecalledByPartnerCharID pins that begin() sources a paired partner's
// restyle from RecalledStyle(msg.Pair.CharID) — recall-by-char-id, the only correct
// source since the wire (protocol.PairInfo) carries no partner style. Remember a style
// for the pair partner's char id (1 in pairedMS: MSOtherCharID field 16 = "1^1"), leave
// the speaker (char id 0) unstyled, and confirm the pair layer picks up exactly the
// remembered style while the speaker stays clean — no cross-wiring between the two ids.
func TestPairStyleRecalledByPartnerCharID(t *testing.T) {
	room, sess, _, _ := newCourtroomRig(t)
	setupReadySession(t, sess)
	room.HandleEvent(Event{Kind: EventBackground, Text: sess.Background})

	pairStyle := scene.SpriteStyle{Opacity: 50, Glow: true} // partner-only, distinctive
	room.rememberStyle(1, pairStyle)                        // the pair partner's char id

	room.HandleEvent(Event{Kind: EventMessage, Message: pairedMS(t, sess, "Objection!")})

	if got := room.Scene.Pair.Style; got != pairStyle {
		t.Errorf("pair style = %+v, want RecalledStyle(1) = %+v", got, pairStyle)
	}
	if room.Scene.Speaker.Style.Active() {
		t.Errorf("unstyled speaker inherited a style %+v", room.Scene.Speaker.Style)
	}
}

// TestAlphaModFloorAndDefault pins the opacity clamp: 0/100 are opaque, and an
// explicit low value can't drop below the visible floor (no invisible sprites).
func TestAlphaModFloorAndDefault(t *testing.T) {
	if a := (scene.SpriteStyle{}).AlphaMod(); a != 255 {
		t.Errorf("default opacity AlphaMod = %d, want 255", a)
	}
	if a := (scene.SpriteStyle{Opacity: 100}).AlphaMod(); a != 255 {
		t.Errorf("100%% opacity AlphaMod = %d, want 255", a)
	}
	// 5% is below the floor; it clamps up to minVisibleOpacity, never to ~0.
	floorMod := uint8(scene.MinVisibleOpacity * 255 / 100)
	if a := (scene.SpriteStyle{Opacity: 5}).AlphaMod(); a != floorMod {
		t.Errorf("5%% opacity AlphaMod = %d, want floored %d", a, floorMod)
	}
}

// TestCorruptMarkerIsBenign: a truncated zero-width run yields no style (and the
// text strips clean) rather than a garbage style — a length-limiting server can
// never turn into a corrupted sprite.
func TestCorruptMarkerIsBenign(t *testing.T) {
	full := EncodeStyleMarker(scene.SpriteStyle{Tint: true, R: 9, G: 9, B: 9})
	// Keep the sentinel + only a few bits (simulate truncation).
	truncated := "hi" + string([]rune(full)[:5])
	got, clean := DecodeSpriteStyle(truncated)
	if got.Active() {
		t.Errorf("truncated marker produced an active style %+v", got)
	}
	if !strings.HasPrefix(clean, "hi") {
		t.Errorf("clean text = %q, want it to keep the visible prefix", clean)
	}
}

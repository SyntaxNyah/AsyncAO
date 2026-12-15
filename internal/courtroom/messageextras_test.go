package courtroom

import (
	"reflect"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/scene"
)

func TestLookRoundTrip(t *testing.T) {
	path := [scene.MaxPathPoints]uint8{0x10, 0x20, 0x30}
	for _, style := range []scene.SpriteStyle{
		{Tint: true, R: 255, G: 136, B: 0},
		{Tint: true, R: 1, G: 2, B: 3, Grayscale: true, PaintSplit: 40, Paint2R: 9, Paint2G: 8, Paint2B: 7},
		{Restyle: uint8(scene.VariantNeon), HueCycle: true, Opacity: 60, Brightness: 150, Scale: 80, Rotation: 64},
		{FlipH: true, Glow: true, Wobble: true, Spin: true, DropShadow: true, Outline: true, Motion: scene.MotionPendulum},
		{Outline: true, OutlineR: 255, Path: path, PathLen: 3, Sepia: true},
		{Glitch: true, GlitchMode: scene.GlitchModeCount - 1, GlitchAR: 255, GlitchBB: 255, Invert: true},
		{Glitch: true, Posterize: true},
	} {
		look := StyleLook(style)
		if got := ParseLook(look); got != style {
			t.Errorf("%q came back as %+v, want %+v", look, got, style)
		}
	}
	if look := StyleLook((scene.SpriteStyle{})); look != "" {
		t.Errorf("no style gives %q", look)
	}
}

func TestLookSkipsAndClamps(t *testing.T) {
	got := ParseLook("tint=ff8800;size=3;opacity=5;scale=900;filter=sparkly;motion=orbit;glitch=heavy.ff0000.0000ff;" +
		"path=1;rotate=90")
	want := scene.SpriteStyle{Tint: true, R: 0xff, G: 0x88, Opacity: scene.MinVisibleOpacity, Scale: scene.MaxStyleScale, Motion: scene.MotionOrbit,
		Glitch: true, GlitchMode: 1, GlitchAR: 0xff, GlitchBB: 0xff, Rotation: scene.RotationSteps / 4}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A MEX counts the text as sent, color codes included, but not the spaces at the start.
func TestTextEffectsCountTheSentText(t *testing.T) {
	text := ` \c2hi there`
	shown := []scene.TextEffectSpan{{Start: 4, Len: 5, Effect: TextEffectShake}} // "there" of " hi there"
	effects := WriteTextEffects(text, SentSpans(text, shown))
	if effects != "6.5.shake" {
		t.Fatalf("effects = %q", effects)
	}
	if got := DisplaySpans(text, ReadTextEffects(effects, text)); !reflect.DeepEqual(got, shown) {
		t.Errorf("read back %v, want %v", got, shown)
	}
	// The server took the space away.
	if got := DisplaySpans(text[1:], ReadTextEffects(effects, text[1:])); !reflect.DeepEqual(got,
		[]scene.TextEffectSpan{{Start: 3, Len: 5, Effect: TextEffectShake}}) {
		t.Errorf("without the space %v", got)
	}
	if got := ReadTextEffects("0.99.wave;3.1.nothing;x.1.wave;40.2.wave;1.1.shake", "abc"); !reflect.DeepEqual(got,
		[]scene.TextEffectSpan{{Start: 0, Len: 3, Effect: TextEffectWave}, {Start: 1, Len: 1, Effect: TextEffectShake}}) {
		t.Errorf("unreadable effects gave %v", got)
	}
}

func TestSessionReadsMEX(t *testing.T) {
	room, s, rec, _ := newCourtroomRig(t)
	feed(t, s, "FL#message_extras#%")
	feed(t, s, "DONE#%")
	if h := rec.headers(); len(h) == 0 || h[len(h)-1] != protocol.HeaderMessageExtras || len(rec.packets[len(h)-1].Fields) != 0 {
		t.Fatalf("after DONE the client sent %v, want a MEX that asks", h)
	}

	feed(t, s, "MEX#tint=ff0000;glow#0.2.wave#mirror#%")
	ev := feed(t, s, "MS#1#-#Phoenix#normal#Hello!#def#0#0#0#0#0#0#0#0#0#%")
	msg := ev[0].Message
	if !msg.HasMEX || msg.Look != "tint=ff0000;glow" || msg.TextEffects != "0.2.wave" || msg.PartnerLook != "mirror" {
		t.Fatalf("message %+v", msg)
	}
	room.HandleEvent(ev[0])
	room.SkipToIdle()
	if style := room.Scene.Speaker.Style; !style.Tint || style.R != 255 || !style.Glow {
		t.Errorf("speaker style %+v", style)
	}
	if want := []scene.TextEffectSpan{{Start: 0, Len: 2, Effect: TextEffectWave}}; !reflect.DeepEqual(room.Scene.MessageEffects, want) {
		t.Errorf("effects %v, want %v", room.Scene.MessageEffects, want)
	}

	// A MEX counts only for the packet right after it, and hidden characters count for nothing here.
	feed(t, s, "MEX#glow###%")
	feed(t, s, "HP#1#5#%")
	hidden := "Hi" + EncodeStyleMarker(scene.SpriteStyle{Spin: true})
	ev = feed(t, s, "MS#1#-#Phoenix#normal#"+hidden+"#def#0#0#0#0#0#0#0#0#0#%")
	if msg := ev[0].Message; !msg.HasMEX || msg.Look != "" {
		t.Fatalf("message %+v", msg)
	}
	room.HandleEvent(ev[0])
	room.SkipToIdle()
	if style := room.Scene.Speaker.Style; style.Active() || room.Scene.MessageText != "Hi" {
		t.Errorf("style %+v, text %q", style, room.Scene.MessageText)
	}
}

func TestNoMEXWithoutTheFeature(t *testing.T) {
	_, s, rec, _ := newCourtroomRig(t)
	feed(t, s, "DONE#%")
	for _, p := range rec.packets {
		if p.Header == protocol.HeaderMessageExtras {
			t.Fatal("asked for MEX on a server without it")
		}
	}
	hidden := "Hi" + EncodeStyleMarker(scene.SpriteStyle{Spin: true})
	ev := feed(t, s, "MS#1#-#Phoenix#normal#"+hidden+"#def#0#0#0#0#0#0#0#0#0#%")
	if ev[0].Message.HasMEX {
		t.Error("a message has MEX on a server without it")
	}
}
